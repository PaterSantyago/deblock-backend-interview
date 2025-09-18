package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// TransactionProcessorActor processes transactions from blocks
type TransactionProcessorActor struct {
	addressMonitor    domain.AddressMonitor
	transactionOutput domain.TransactionOutput
	eventBus          domain.EventBus

	// State
	isRunning       bool
	processedBlocks uint64
	processedTxs    uint64
	filteredTxs     uint64
	errorCount      uint64

	// Concurrency control
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Communication channels
	blockChan       <-chan *domain.Block
	processedTxChan chan *domain.Transaction
	errorChan       chan *domain.ErrorEvent
}

// NewTransactionProcessorActor creates a new transaction processor actor
func NewTransactionProcessorActor(
	addressMonitor domain.AddressMonitor,
	transactionOutput domain.TransactionOutput,
	eventBus domain.EventBus,
	blockChan <-chan *domain.Block,
) *TransactionProcessorActor {
	return &TransactionProcessorActor{
		addressMonitor:    addressMonitor,
		transactionOutput: transactionOutput,
		eventBus:          eventBus,
		blockChan:         blockChan,
		processedTxChan:   make(chan *domain.Transaction, 1000),
		errorChan:         make(chan *domain.ErrorEvent, 100),
	}
}

// Receive handles incoming messages
func (tpa *TransactionProcessorActor) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *StartProcessingMessage:
		return tpa.handleStartProcessing(ctx, m)
	case *StopProcessingMessage:
		return tpa.handleStopProcessing(ctx, m)
	case *GetStatusMessage:
		return tpa.handleGetStatus(ctx, m)
	case *ProcessBlockMessage:
		return tpa.handleProcessBlock(ctx, m)
	default:
		return nil
	}
}

// PreStart is called before the actor starts
func (tpa *TransactionProcessorActor) PreStart(ctx context.Context) error {
	return nil
}

// PostStop is called after the actor stops
func (tpa *TransactionProcessorActor) PostStop(ctx context.Context) error {
	tpa.mu.Lock()
	defer tpa.mu.Unlock()

	tpa.isRunning = false
	if tpa.cancel != nil {
		tpa.cancel()
	}

	// Wait for goroutines to finish
	tpa.wg.Wait()

	// Close channels
	close(tpa.processedTxChan)
	close(tpa.errorChan)

	return nil
}

// GetProcessedTxChannel returns the channel for processed transactions
func (tpa *TransactionProcessorActor) GetProcessedTxChannel() <-chan *domain.Transaction {
	return tpa.processedTxChan
}

// GetErrorChannel returns the channel for receiving errors
func (tpa *TransactionProcessorActor) GetErrorChannel() <-chan *domain.ErrorEvent {
	return tpa.errorChan
}

// handleStartProcessing starts the transaction processing
func (tpa *TransactionProcessorActor) handleStartProcessing(ctx context.Context, msg *StartProcessingMessage) error {
	tpa.mu.Lock()
	defer tpa.mu.Unlock()

	if tpa.isRunning {
		return fmt.Errorf("transaction processor is already running")
	}

	tpa.isRunning = true
	tpa.ctx, tpa.cancel = context.WithCancel(ctx)

	// Start processing goroutines
	tpa.wg.Add(1)
	go tpa.processBlocks()

	tpa.wg.Add(1)
	go tpa.processTransactions()

	return nil
}

// handleStopProcessing stops the transaction processing
func (tpa *TransactionProcessorActor) handleStopProcessing(ctx context.Context, msg *StopProcessingMessage) error {
	tpa.mu.Lock()
	defer tpa.mu.Unlock()

	if !tpa.isRunning {
		return nil
	}

	tpa.isRunning = false
	if tpa.cancel != nil {
		tpa.cancel()
	}

	return nil
}

// handleGetStatus returns the current status
func (tpa *TransactionProcessorActor) handleGetStatus(ctx context.Context, msg *GetStatusMessage) error {
	tpa.mu.RLock()
	defer tpa.mu.RUnlock()

	status := &TransactionProcessorStatus{
		IsRunning:       tpa.isRunning,
		ProcessedBlocks: tpa.processedBlocks,
		ProcessedTxs:    tpa.processedTxs,
		FilteredTxs:     tpa.filteredTxs,
		ErrorCount:      tpa.errorCount,
	}

	msg.ResponseChan <- status
	return nil
}

// handleProcessBlock processes a specific block
func (tpa *TransactionProcessorActor) handleProcessBlock(ctx context.Context, msg *ProcessBlockMessage) error {
	return tpa.processBlock(ctx, msg.Block)
}

// processBlocks continuously processes blocks from the input channel
func (tpa *TransactionProcessorActor) processBlocks() {
	defer tpa.wg.Done()

	for {
		select {
		case <-tpa.ctx.Done():
			return
		case block, ok := <-tpa.blockChan:
			if !ok {
				return
			}

			if err := tpa.processBlock(tpa.ctx, block); err != nil {
				tpa.handleError(fmt.Errorf("failed to process block %d: %w", block.Number, err))
			}
		}
	}
}

// processTransactions continuously processes transactions from the output channel
func (tpa *TransactionProcessorActor) processTransactions() {
	defer tpa.wg.Done()

	for {
		select {
		case <-tpa.ctx.Done():
			return
		case tx, ok := <-tpa.processedTxChan:
			if !ok {
				return
			}

			if err := tpa.outputTransaction(tpa.ctx, tx); err != nil {
				tpa.handleError(fmt.Errorf("failed to output transaction %s: %w", tx.Hash, err))
			}
		}
	}
}

// processBlock processes a single block
func (tpa *TransactionProcessorActor) processBlock(ctx context.Context, block *domain.Block) error {
	if block == nil {
		return fmt.Errorf("block is nil")
	}

	// Update metrics
	tpa.mu.Lock()
	tpa.processedBlocks++
	tpa.mu.Unlock()

	// Get monitored addresses
	addresses, err := tpa.addressMonitor.GetAddresses(ctx)
	if err != nil {
		return fmt.Errorf("failed to get monitored addresses: %w", err)
	}

	// Create transaction filter
	filter := &domain.TransactionFilter{
		Addresses: addresses,
	}

	// Filter transactions
	relevantTxs, err := tpa.filterTransactions(ctx, block, filter)
	if err != nil {
		return fmt.Errorf("failed to filter transactions: %w", err)
	}

	// Process relevant transactions
	for _, tx := range relevantTxs {
		// Send to processed transaction channel
		select {
		case tpa.processedTxChan <- tx:
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Channel is full, skip this transaction
			tpa.handleError(fmt.Errorf("processed transaction channel is full, skipping transaction %s", tx.Hash))
		}
	}

	// Update metrics
	tpa.mu.Lock()
	tpa.filteredTxs += uint64(len(relevantTxs))
	tpa.mu.Unlock()

	// Publish block event
	if tpa.eventBus != nil {
		event := &domain.BlockEvent{
			Type:      "block_processed",
			Block:     block,
			Timestamp: time.Now().Unix(),
		}
		tpa.eventBus.PublishBlockEvent(ctx, event)
	}

	return nil
}

// filterTransactions filters transactions based on monitored addresses
func (tpa *TransactionProcessorActor) filterTransactions(ctx context.Context, block *domain.Block, filter *domain.TransactionFilter) ([]*domain.Transaction, error) {
	var relevantTxs []*domain.Transaction

	for i := range block.Transactions {
		tx := &block.Transactions[i]

		// Check if transaction involves monitored addresses
		if tpa.isTransactionRelevant(tx, filter) {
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
func (tpa *TransactionProcessorActor) isTransactionRelevant(tx *domain.Transaction, filter *domain.TransactionFilter) bool {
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

// outputTransaction outputs a single transaction
func (tpa *TransactionProcessorActor) outputTransaction(ctx context.Context, tx *domain.Transaction) error {
	// Update metrics
	tpa.mu.Lock()
	tpa.processedTxs++
	tpa.mu.Unlock()

	// Output transaction
	if tpa.transactionOutput != nil {
		if err := tpa.transactionOutput.OutputTransaction(ctx, tx); err != nil {
			return fmt.Errorf("failed to output transaction: %w", err)
		}
	}

	// Publish transaction event
	if tpa.eventBus != nil {
		event := &domain.TransactionEvent{
			Type:        "transaction_detected",
			Transaction: tx,
			Timestamp:   time.Now().Unix(),
		}
		tpa.eventBus.PublishTransactionEvent(ctx, event)
	}

	return nil
}

// handleError handles processing errors
func (tpa *TransactionProcessorActor) handleError(err error) {
	tpa.mu.Lock()
	tpa.errorCount++
	tpa.mu.Unlock()

	// Send error event
	errorEvent := &domain.ErrorEvent{
		Type:      "transaction_process_error",
		Error:     err.Error(),
		Component: "transaction_processor_actor",
		Timestamp: time.Now().Unix(),
	}

	select {
	case tpa.errorChan <- errorEvent:
	case <-tpa.ctx.Done():
		return
	default:
		// Error channel is full, skip
	}
}

// Message types for transaction processor actor
type StartProcessingMessage struct{}

type StopProcessingMessage struct{}

type ProcessBlockMessage struct {
	Block *domain.Block
}

// TransactionProcessorStatus represents the status of the transaction processor
type TransactionProcessorStatus struct {
	IsRunning       bool   `json:"is_running"`
	ProcessedBlocks uint64 `json:"processed_blocks"`
	ProcessedTxs    uint64 `json:"processed_transactions"`
	FilteredTxs     uint64 `json:"filtered_transactions"`
	ErrorCount      uint64 `json:"error_count"`
}
