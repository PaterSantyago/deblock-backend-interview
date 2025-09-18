package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// blockProcessor implements the BlockProcessor interface
type blockProcessor struct {
	ethereumClient    domain.EthereumClient
	addressMonitor    domain.AddressMonitor
	transactionOutput domain.TransactionOutput
	eventBus          domain.EventBus
	config            domain.EthereumConfig

	// State
	isRunning          bool
	lastProcessedBlock uint64
	processedBlocks    uint64
	processedTxs       uint64
	filteredTxs        uint64
	errorCount         uint64

	// Concurrency control
	workerPool chan struct{}
	blockQueue chan uint64
	mu         sync.RWMutex
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
}

// NewBlockProcessor creates a new block processor
func NewBlockProcessor(
	ethereumClient domain.EthereumClient,
	addressMonitor domain.AddressMonitor,
	transactionOutput domain.TransactionOutput,
	eventBus domain.EventBus,
	config domain.EthereumConfig,
) domain.BlockProcessor {
	return &blockProcessor{
		ethereumClient:    ethereumClient,
		addressMonitor:    addressMonitor,
		transactionOutput: transactionOutput,
		eventBus:          eventBus,
		config:            config,
		workerPool:        make(chan struct{}, config.Concurrency),
		blockQueue:        make(chan uint64, config.BatchSize*2),
	}
}

// Start starts the block processor
func (bp *blockProcessor) Start(ctx context.Context) error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	if bp.isRunning {
		return fmt.Errorf("block processor is already running")
	}

	bp.ctx, bp.cancel = context.WithCancel(ctx)
	bp.isRunning = true
	bp.lastProcessedBlock = bp.config.StartBlock

	// Start workers
	for i := 0; i < bp.config.Concurrency; i++ {
		bp.wg.Add(1)
		go bp.worker()
	}

	// Start block fetcher
	bp.wg.Add(1)
	go bp.blockFetcher()

	return nil
}

// Stop stops the block processor
func (bp *blockProcessor) Stop(ctx context.Context) error {
	bp.mu.Lock()
	if !bp.isRunning {
		bp.mu.Unlock()
		return nil
	}

	bp.isRunning = false
	if bp.cancel != nil {
		bp.cancel()
	}
	bp.mu.Unlock()

	// Wait for workers to finish with timeout
	done := make(chan struct{})
	go func() {
		bp.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
		// Force shutdown after timeout
		return nil
	}
}

// ProcessBlock processes a block and extracts relevant transactions
func (bp *blockProcessor) ProcessBlock(ctx context.Context, block *domain.Block) error {
	if block == nil {
		return fmt.Errorf("block is nil")
	}

	bp.mu.Lock()
	bp.processedBlocks++
	bp.mu.Unlock()

	// Get monitored addresses
	addresses, err := bp.addressMonitor.GetAddresses(ctx)
	if err != nil {
		return fmt.Errorf("failed to get monitored addresses: %w", err)
	}

	// Create transaction filter
	filter := &domain.TransactionFilter{
		Addresses: addresses,
	}

	// Filter transactions
	relevantTxs, err := bp.filterTransactions(ctx, block, filter)
	if err != nil {
		return fmt.Errorf("failed to filter transactions: %w", err)
	}

	// Process relevant transactions
	for _, tx := range relevantTxs {
		if err := bp.processTransaction(ctx, tx); err != nil {
			// Update error count without holding lock for long
			func() {
				bp.mu.Lock()
				defer bp.mu.Unlock()
				bp.errorCount++
			}()
			continue
		}
	}

	// Update metrics
	func() {
		bp.mu.Lock()
		defer bp.mu.Unlock()
		bp.filteredTxs += uint64(len(relevantTxs))
		bp.lastProcessedBlock = block.Number
	}()

	// Publish block event
	if bp.eventBus != nil {
		event := &domain.BlockEvent{
			Type:      "block_processed",
			Block:     block,
			Timestamp: time.Now().Unix(),
		}
		bp.eventBus.PublishBlockEvent(ctx, event)
	}

	return nil
}

// blockFetcher continuously fetches new blocks
func (bp *blockProcessor) blockFetcher() {
	defer bp.wg.Done()

	blockDelay := bp.config.BlockDelay
	if blockDelay <= 0 {
		blockDelay = 1000 // Default to 1 second
	}
	ticker := time.NewTicker(time.Duration(blockDelay) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-bp.ctx.Done():
			return
		case <-ticker.C:
			if err := bp.fetchNextBlock(); err != nil {
				// Update error count without holding lock for long
				func() {
					bp.mu.Lock()
					defer bp.mu.Unlock()
					bp.errorCount++
				}()

				// Publish error event
				if bp.eventBus != nil {
					event := &domain.ErrorEvent{
						Type:      "block_fetch_error",
						Error:     err.Error(),
						Component: "block_processor",
						Timestamp: time.Now().Unix(),
					}
					bp.eventBus.PublishErrorEvent(bp.ctx, event)
				}
			}
		}
	}
}

// fetchNextBlock fetches the next block to process
func (bp *blockProcessor) fetchNextBlock() error {
	// Get latest block number
	latestBlock, err := bp.ethereumClient.GetLatestBlockNumber(bp.ctx)
	if err != nil {
		return fmt.Errorf("failed to get latest block number: %w", err)
	}

	bp.mu.RLock()
	nextBlock := bp.lastProcessedBlock + 1
	bp.mu.RUnlock()

	// Process blocks in batches
	batchSize := uint64(bp.config.BatchSize)
	if batchSize > bp.config.MaxBlockRange {
		batchSize = bp.config.MaxBlockRange
	}

	endBlock := nextBlock + batchSize - 1
	if endBlock > latestBlock {
		endBlock = latestBlock
	}

	// Queue blocks for processing
	for blockNum := nextBlock; blockNum <= endBlock; blockNum++ {
		select {
		case bp.blockQueue <- blockNum:
		case <-bp.ctx.Done():
			return bp.ctx.Err()
		default:
			// Queue is full, process what we have
			return nil
		}
	}

	return nil
}

// worker processes blocks from the queue
func (bp *blockProcessor) worker() {
	defer bp.wg.Done()

	for {
		select {
		case <-bp.ctx.Done():
			return
		case blockNum := <-bp.blockQueue:
			// Acquire worker slot
			select {
			case bp.workerPool <- struct{}{}:
			case <-bp.ctx.Done():
				return
			}

			// Process block
			bp.processBlockNumber(blockNum)

			// Release worker slot
			<-bp.workerPool
		}
	}
}

// processBlockNumber processes a specific block number
func (bp *blockProcessor) processBlockNumber(blockNum uint64) {
	// Fetch block
	block, err := bp.ethereumClient.GetBlockByNumber(bp.ctx, blockNum)
	if err != nil {
		// Update error count without holding lock for long
		func() {
			bp.mu.Lock()
			defer bp.mu.Unlock()
			bp.errorCount++
		}()

		// Publish error event
		if bp.eventBus != nil {
			event := &domain.ErrorEvent{
				Type:      "block_fetch_error",
				Error:     fmt.Sprintf("failed to fetch block %d: %v", blockNum, err),
				Component: "block_processor",
				Timestamp: time.Now().Unix(),
			}
			bp.eventBus.PublishErrorEvent(bp.ctx, event)
		}
		return
	}

	// Process block
	if err := bp.ProcessBlock(bp.ctx, block); err != nil {
		// Update error count without holding lock for long
		func() {
			bp.mu.Lock()
			defer bp.mu.Unlock()
			bp.errorCount++
		}()

		// Publish error event
		if bp.eventBus != nil {
			event := &domain.ErrorEvent{
				Type:      "block_process_error",
				Error:     fmt.Sprintf("failed to process block %d: %v", blockNum, err),
				Component: "block_processor",
				Timestamp: time.Now().Unix(),
			}
			bp.eventBus.PublishErrorEvent(bp.ctx, event)
		}
	}
}

// filterTransactions filters transactions based on monitored addresses
func (bp *blockProcessor) filterTransactions(ctx context.Context, block *domain.Block, filter *domain.TransactionFilter) ([]*domain.Transaction, error) {
	var relevantTxs []*domain.Transaction

	for i := range block.Transactions {
		tx := &block.Transactions[i]

		// Check if transaction involves monitored addresses
		if bp.isTransactionRelevant(tx, filter) {
			// Set user ID if address is monitored
			if userID, exists := filter.Addresses[tx.From]; exists {
				tx.UserID = userID
			} else if tx.To != nil {
				if userID, exists := filter.Addresses[*tx.To]; exists {
					tx.UserID = userID
				}
			}

			relevantTxs = append(relevantTxs, tx)
		}
	}

	return relevantTxs, nil
}

// isTransactionRelevant checks if a transaction is relevant to monitored addresses
func (bp *blockProcessor) isTransactionRelevant(tx *domain.Transaction, filter *domain.TransactionFilter) bool {
	// Check from address
	if _, exists := filter.Addresses[tx.From]; exists {
		return true
	}

	// Check to address
	if tx.To != nil {
		if _, exists := filter.Addresses[*tx.To]; exists {
			return true
		}
	}

	// Check value filters
	if filter.MinValue != nil && tx.Value.Cmp(filter.MinValue) < 0 {
		return false
	}

	if filter.MaxValue != nil && tx.Value.Cmp(filter.MaxValue) > 0 {
		return false
	}

	return false
}

// processTransaction processes a single transaction
func (bp *blockProcessor) processTransaction(ctx context.Context, tx *domain.Transaction) error {
	// Update metrics
	func() {
		bp.mu.Lock()
		defer bp.mu.Unlock()
		bp.processedTxs++
	}()

	// Output transaction
	if bp.transactionOutput != nil {
		if err := bp.transactionOutput.OutputTransaction(ctx, tx); err != nil {
			return fmt.Errorf("failed to output transaction: %w", err)
		}
	}

	// Publish transaction event
	if bp.eventBus != nil {
		event := &domain.TransactionEvent{
			Type:        "transaction_detected",
			Transaction: tx,
			Timestamp:   time.Now().Unix(),
		}
		bp.eventBus.PublishTransactionEvent(ctx, event)
	}

	return nil
}

// GetStatus returns the current processor status
func (bp *blockProcessor) GetStatus() *domain.ServiceStatus {
	bp.mu.RLock()
	defer bp.mu.RUnlock()

	addresses, _ := bp.addressMonitor.GetAddresses(bp.ctx)

	return &domain.ServiceStatus{
		IsRunning:          bp.isRunning,
		MonitoredAddresses: len(addresses),
		LastProcessedBlock: bp.lastProcessedBlock,
		ProcessedBlocks:    bp.processedBlocks,
		ProcessedTxs:       bp.processedTxs,
		FilteredTxs:        bp.filteredTxs,
		ErrorCount:         bp.errorCount,
		StartTime:          time.Now().Unix(), // This should be set when starting
		Uptime:             int64(time.Since(time.Now()).Seconds()),
	}
}
