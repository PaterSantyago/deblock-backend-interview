package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
)

// BlockStateManager interface for state persistence
type BlockStateManager interface {
	GetStartBlock() (uint64, error)
	SaveLastProcessedBlock(blockNumber uint64) error
	Reset() error
}

// BlockFetcherActor fetches blocks from the Ethereum blockchain
type BlockFetcherActor struct {
	ethereumClient domain.EthereumClient
	config         domain.EthereumConfig
	stateManager   BlockStateManager

	// State
	isRunning     bool
	currentBlock  uint64
	lastFetchTime time.Time
	errorCount    uint64
	fetchCount    uint64

	// Concurrency control
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Communication channels
	blockChan chan *domain.Block
	errorChan chan *domain.ErrorEvent
}

// NewBlockFetcherActor creates a new block fetcher actor
func NewBlockFetcherActor(ethereumClient domain.EthereumClient, config domain.EthereumConfig, dataDir string) *BlockFetcherActor {
	return &BlockFetcherActor{
		ethereumClient: ethereumClient,
		config:         config,
		stateManager:   infrastructure.NewBlockStateManager(dataDir, config),
		blockChan:      make(chan *domain.Block, config.BatchSize),
		errorChan:      make(chan *domain.ErrorEvent, 100),
	}
}

// NewBlockFetcherActorWithMongoDB creates a new block fetcher actor with MongoDB persistence
func NewBlockFetcherActorWithMongoDB(ethereumClient domain.EthereumClient, config domain.EthereumConfig, mongoConfig *infrastructure.MongoDBConfig) *BlockFetcherActor {
	var stateManager BlockStateManager

	if mongoConfig != nil {
		mongoStateManager, err := infrastructure.NewMongoDBBlockStateManager(mongoConfig, config)
		if err != nil {
			// Fallback to file-based persistence
			stateManager = infrastructure.NewBlockStateManager("data", config)
		} else {
			stateManager = mongoStateManager
		}
	} else {
		// Use file-based persistence
		stateManager = infrastructure.NewBlockStateManager("data", config)
	}

	return &BlockFetcherActor{
		ethereumClient: ethereumClient,
		config:         config,
		stateManager:   stateManager,
		blockChan:      make(chan *domain.Block, config.BatchSize),
		errorChan:      make(chan *domain.ErrorEvent, 100),
	}
}

// Receive handles incoming messages
func (bfa *BlockFetcherActor) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *StartFetchingMessage:
		return bfa.handleStartFetching(ctx, m)
	case *StopFetchingMessage:
		return bfa.handleStopFetching(ctx, m)
	case *GetFetcherStatusMessage:
		return bfa.handleGetStatus(ctx, m)
	case *SetCurrentBlockMessage:
		return bfa.handleSetCurrentBlock(ctx, m)
	default:
		return nil
	}
}

// PreStart is called before the actor starts
func (bfa *BlockFetcherActor) PreStart(ctx context.Context) error {
	bfa.mu.Lock()
	defer bfa.mu.Unlock()

	// Load the last processed block from persistence
	startBlock, err := bfa.stateManager.GetStartBlock()
	if err != nil {
		// Fallback to config start block if persistence fails
		startBlock = bfa.config.StartBlock
	}

	bfa.currentBlock = startBlock
	bfa.lastFetchTime = time.Now()

	return nil
}

// PostStop is called after the actor stops
func (bfa *BlockFetcherActor) PostStop(ctx context.Context) error {
	bfa.mu.Lock()
	defer bfa.mu.Unlock()

	bfa.isRunning = false
	if bfa.cancel != nil {
		bfa.cancel()
	}

	// Wait for goroutines to finish
	bfa.wg.Wait()

	// Close channels
	close(bfa.blockChan)
	close(bfa.errorChan)

	return nil
}

// GetBlockChannel returns the channel for receiving blocks
func (bfa *BlockFetcherActor) GetBlockChannel() <-chan *domain.Block {
	return bfa.blockChan
}

// GetErrorChannel returns the channel for receiving errors
func (bfa *BlockFetcherActor) GetErrorChannel() <-chan *domain.ErrorEvent {
	return bfa.errorChan
}

// handleStartFetching starts the block fetching process
func (bfa *BlockFetcherActor) handleStartFetching(ctx context.Context, msg *StartFetchingMessage) error {
	bfa.mu.Lock()
	defer bfa.mu.Unlock()

	if bfa.isRunning {
		return fmt.Errorf("block fetcher is already running")
	}

	bfa.isRunning = true
	bfa.ctx, bfa.cancel = context.WithCancel(ctx)

	// Start fetching goroutine
	bfa.wg.Add(1)
	go bfa.fetchBlocks()

	return nil
}

// handleStopFetching stops the block fetching process
func (bfa *BlockFetcherActor) handleStopFetching(ctx context.Context, msg *StopFetchingMessage) error {
	bfa.mu.Lock()
	defer bfa.mu.Unlock()

	if !bfa.isRunning {
		return nil
	}

	bfa.isRunning = false
	if bfa.cancel != nil {
		bfa.cancel()
	}

	return nil
}

// handleGetStatus returns the current status
func (bfa *BlockFetcherActor) handleGetStatus(ctx context.Context, msg *GetFetcherStatusMessage) error {
	bfa.mu.RLock()
	defer bfa.mu.RUnlock()

	status := &BlockFetcherStatus{
		IsRunning:     bfa.isRunning,
		CurrentBlock:  bfa.currentBlock,
		LastFetchTime: bfa.lastFetchTime,
		ErrorCount:    bfa.errorCount,
		FetchCount:    bfa.fetchCount,
	}

	msg.ResponseChan <- status
	return nil
}

// handleSetCurrentBlock sets the current block number
func (bfa *BlockFetcherActor) handleSetCurrentBlock(ctx context.Context, msg *SetCurrentBlockMessage) error {
	bfa.mu.Lock()
	defer bfa.mu.Unlock()

	bfa.currentBlock = msg.BlockNumber
	return nil
}

// fetchBlocks continuously fetches blocks
func (bfa *BlockFetcherActor) fetchBlocks() {
	defer bfa.wg.Done()

	ticker := time.NewTicker(time.Duration(bfa.config.BlockDelay) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-bfa.ctx.Done():
			return
		case <-ticker.C:
			if err := bfa.fetchNextBlock(); err != nil {
				bfa.handleFetchError(err)
			}
		}
	}
}

// fetchNextBlock fetches the next block to process
func (bfa *BlockFetcherActor) fetchNextBlock() error {
	// Get latest block number
	latestBlock, err := bfa.ethereumClient.GetLatestBlockNumber(bfa.ctx)
	if err != nil {
		return fmt.Errorf("failed to get latest block number: %w", err)
	}

	bfa.mu.RLock()
	nextBlock := bfa.currentBlock + 1
	bfa.mu.RUnlock()

	// Process blocks in batches
	batchSize := uint64(bfa.config.BatchSize)
	if batchSize > bfa.config.MaxBlockRange {
		batchSize = bfa.config.MaxBlockRange
	}

	endBlock := nextBlock + batchSize - 1
	if endBlock > latestBlock {
		endBlock = latestBlock
	}

	// Fetch blocks in batch
	for blockNum := nextBlock; blockNum <= endBlock; blockNum++ {
		block, err := bfa.ethereumClient.GetBlockByNumber(bfa.ctx, blockNum)
		if err != nil {
			bfa.handleFetchError(fmt.Errorf("failed to fetch block %d: %w", blockNum, err))
			continue
		}

		// Send block to channel
		select {
		case bfa.blockChan <- block:
			bfa.updateMetrics(blockNum)
		case <-bfa.ctx.Done():
			return bfa.ctx.Err()
		default:
			// Channel is full, skip this block
			bfa.handleFetchError(fmt.Errorf("block channel is full, skipping block %d", blockNum))
		}
	}

	return nil
}

// updateMetrics updates the fetcher metrics
func (bfa *BlockFetcherActor) updateMetrics(blockNumber uint64) {
	bfa.mu.Lock()
	defer bfa.mu.Unlock()

	bfa.currentBlock = blockNumber
	bfa.lastFetchTime = time.Now()
	bfa.fetchCount++

	// Persist the last processed block
	go func() {
		if err := bfa.stateManager.SaveLastProcessedBlock(blockNumber); err != nil {
			// Log error but don't fail the operation
			// In a real implementation, you'd want to use a proper logger
			fmt.Printf("Warning: Failed to persist block state: %v\n", err)
		}
	}()
}

// handleFetchError handles fetch errors
func (bfa *BlockFetcherActor) handleFetchError(err error) {
	bfa.mu.Lock()
	bfa.errorCount++
	bfa.mu.Unlock()

	// Send error event
	errorEvent := &domain.ErrorEvent{
		Type:      "block_fetch_error",
		Error:     err.Error(),
		Component: "block_fetcher_actor",
		Timestamp: time.Now().Unix(),
	}

	select {
	case bfa.errorChan <- errorEvent:
	case <-bfa.ctx.Done():
		return
	default:
		// Error channel is full, skip
	}
}

// Message types for block fetcher actor
type StartFetchingMessage struct{}

type StopFetchingMessage struct{}

type SetCurrentBlockMessage struct {
	BlockNumber uint64
}

type GetFetcherStatusMessage struct {
	ResponseChan chan *BlockFetcherStatus
}

// BlockFetcherStatus represents the status of the block fetcher
type BlockFetcherStatus struct {
	IsRunning     bool      `json:"is_running"`
	CurrentBlock  uint64    `json:"current_block"`
	LastFetchTime time.Time `json:"last_fetch_time"`
	ErrorCount    uint64    `json:"error_count"`
	FetchCount    uint64    `json:"fetch_count"`
}
