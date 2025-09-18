package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// OutputHandlerActor manages transaction output operations
type OutputHandlerActor struct {
	transactionOutput domain.TransactionOutput
	eventBus          domain.EventBus

	// State
	isRunning      bool
	outputCount    uint64
	errorCount     uint64
	lastOutputTime time.Time

	// Concurrency control
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Communication channels
	txChan    <-chan *domain.Transaction
	errorChan chan *domain.ErrorEvent
}

// NewOutputHandlerActor creates a new output handler actor
func NewOutputHandlerActor(
	transactionOutput domain.TransactionOutput,
	eventBus domain.EventBus,
	txChan <-chan *domain.Transaction,
) *OutputHandlerActor {
	return &OutputHandlerActor{
		transactionOutput: transactionOutput,
		eventBus:          eventBus,
		txChan:            txChan,
		errorChan:         make(chan *domain.ErrorEvent, 100),
	}
}

// Receive handles incoming messages
func (oha *OutputHandlerActor) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *StartOutputMessage:
		return oha.handleStartOutput(ctx, m)
	case *StopOutputMessage:
		return oha.handleStopOutput(ctx, m)
	case *GetStatusMessage:
		return oha.handleGetStatus(ctx, m)
	case *FlushOutputMessage:
		return oha.handleFlushOutput(ctx, m)
	default:
		return nil
	}
}

// PreStart is called before the actor starts
func (oha *OutputHandlerActor) PreStart(ctx context.Context) error {
	return nil
}

// PostStop is called after the actor stops
func (oha *OutputHandlerActor) PostStop(ctx context.Context) error {
	oha.mu.Lock()
	defer oha.mu.Unlock()

	oha.isRunning = false
	if oha.cancel != nil {
		oha.cancel()
	}

	// Wait for goroutines to finish
	oha.wg.Wait()

	// Close channels
	close(oha.errorChan)

	return nil
}

// GetErrorChannel returns the channel for receiving errors
func (oha *OutputHandlerActor) GetErrorChannel() <-chan *domain.ErrorEvent {
	return oha.errorChan
}

// handleStartOutput starts the output handling
func (oha *OutputHandlerActor) handleStartOutput(ctx context.Context, msg *StartOutputMessage) error {
	oha.mu.Lock()
	defer oha.mu.Unlock()

	if oha.isRunning {
		return fmt.Errorf("output handler is already running")
	}

	oha.isRunning = true
	oha.ctx, oha.cancel = context.WithCancel(ctx)

	// Start output processing goroutine
	oha.wg.Add(1)
	go oha.processOutputs()

	return nil
}

// handleStopOutput stops the output handling
func (oha *OutputHandlerActor) handleStopOutput(ctx context.Context, msg *StopOutputMessage) error {
	oha.mu.Lock()
	defer oha.mu.Unlock()

	if !oha.isRunning {
		return nil
	}

	oha.isRunning = false
	if oha.cancel != nil {
		oha.cancel()
	}

	return nil
}

// handleGetStatus returns the current status
func (oha *OutputHandlerActor) handleGetStatus(ctx context.Context, msg *GetStatusMessage) error {
	oha.mu.RLock()
	defer oha.mu.RUnlock()

	status := &OutputHandlerStatus{
		IsRunning:      oha.isRunning,
		OutputCount:    oha.outputCount,
		ErrorCount:     oha.errorCount,
		LastOutputTime: oha.lastOutputTime,
	}

	msg.ResponseChan <- status
	return nil
}

// handleFlushOutput flushes pending output
func (oha *OutputHandlerActor) handleFlushOutput(ctx context.Context, msg *FlushOutputMessage) error {
	if oha.transactionOutput != nil {
		return oha.transactionOutput.Flush(ctx)
	}
	return nil
}

// processOutputs continuously processes transactions from the input channel
func (oha *OutputHandlerActor) processOutputs() {
	defer oha.wg.Done()

	for {
		select {
		case <-oha.ctx.Done():
			return
		case tx, ok := <-oha.txChan:
			if !ok {
				return
			}

			if err := oha.outputTransaction(oha.ctx, tx); err != nil {
				oha.handleError(fmt.Errorf("failed to output transaction %s: %w", tx.Hash, err))
			}
		}
	}
}

// outputTransaction outputs a single transaction
func (oha *OutputHandlerActor) outputTransaction(ctx context.Context, tx *domain.Transaction) error {
	// Output transaction
	if oha.transactionOutput != nil {
		if err := oha.transactionOutput.OutputTransaction(ctx, tx); err != nil {
			return fmt.Errorf("failed to output transaction: %w", err)
		}
	}

	// Update metrics
	oha.mu.Lock()
	oha.outputCount++
	oha.lastOutputTime = time.Now()
	oha.mu.Unlock()

	// Publish transaction event
	if oha.eventBus != nil {
		event := &domain.TransactionEvent{
			Type:        "transaction_output",
			Transaction: tx,
			Timestamp:   time.Now().Unix(),
		}
		oha.eventBus.PublishTransactionEvent(ctx, event)
	}

	return nil
}

// handleError handles output errors
func (oha *OutputHandlerActor) handleError(err error) {
	oha.mu.Lock()
	oha.errorCount++
	oha.mu.Unlock()

	// Send error event
	errorEvent := &domain.ErrorEvent{
		Type:      "output_error",
		Error:     err.Error(),
		Component: "output_handler_actor",
		Timestamp: time.Now().Unix(),
	}

	select {
	case oha.errorChan <- errorEvent:
	case <-oha.ctx.Done():
		return
	default:
		// Error channel is full, skip
	}
}

// Message types for output handler actor
type StartOutputMessage struct{}

type StopOutputMessage struct{}

type FlushOutputMessage struct{}

// OutputHandlerStatus represents the status of the output handler
type OutputHandlerStatus struct {
	IsRunning      bool      `json:"is_running"`
	OutputCount    uint64    `json:"output_count"`
	ErrorCount     uint64    `json:"error_count"`
	LastOutputTime time.Time `json:"last_output_time"`
}
