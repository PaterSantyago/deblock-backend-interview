package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// MetricsCollectorActor collects and aggregates metrics from all actors
type MetricsCollectorActor struct {
	eventBus domain.EventBus

	// State
	isRunning      bool
	startTime      time.Time
	lastUpdateTime time.Time

	// Metrics
	totalBlocks       uint64
	totalTransactions uint64
	totalFilteredTxs  uint64
	totalErrors       uint64
	totalOutputs      uint64

	// Actor-specific metrics
	fetcherStatus   *BlockFetcherStatus
	processorStatus *TransactionProcessorStatus
	outputStatus    *OutputHandlerStatus

	// Concurrency control
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Communication channels
	errorChan chan *domain.ErrorEvent
}

// NewMetricsCollectorActor creates a new metrics collector actor
func NewMetricsCollectorActor(eventBus domain.EventBus) *MetricsCollectorActor {
	return &MetricsCollectorActor{
		eventBus:  eventBus,
		errorChan: make(chan *domain.ErrorEvent, 100),
	}
}

// Receive handles incoming messages
func (mca *MetricsCollectorActor) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *StartMetricsMessage:
		return mca.handleStartMetrics(ctx, m)
	case *StopMetricsMessage:
		return mca.handleStopMetrics(ctx, m)
	case *GetMetricsMessage:
		return mca.handleGetMetrics(ctx, m)
	case *UpdateFetcherStatusMessage:
		return mca.handleUpdateFetcherStatus(ctx, m)
	case *UpdateProcessorStatusMessage:
		return mca.handleUpdateProcessorStatus(ctx, m)
	case *UpdateOutputStatusMessage:
		return mca.handleUpdateOutputStatus(ctx, m)
	default:
		return nil
	}
}

// PreStart is called before the actor starts
func (mca *MetricsCollectorActor) PreStart(ctx context.Context) error {
	mca.mu.Lock()
	defer mca.mu.Unlock()

	mca.startTime = time.Now()
	mca.lastUpdateTime = time.Now()

	return nil
}

// PostStop is called after the actor stops
func (mca *MetricsCollectorActor) PostStop(ctx context.Context) error {
	mca.mu.Lock()
	defer mca.mu.Unlock()

	mca.isRunning = false
	if mca.cancel != nil {
		mca.cancel()
	}

	// Wait for goroutines to finish
	mca.wg.Wait()

	// Close channels
	close(mca.errorChan)

	return nil
}

// GetErrorChannel returns the channel for receiving errors
func (mca *MetricsCollectorActor) GetErrorChannel() <-chan *domain.ErrorEvent {
	return mca.errorChan
}

// handleStartMetrics starts the metrics collection
func (mca *MetricsCollectorActor) handleStartMetrics(ctx context.Context, msg *StartMetricsMessage) error {
	mca.mu.Lock()
	defer mca.mu.Unlock()

	if mca.isRunning {
		return fmt.Errorf("metrics collector is already running")
	}

	mca.isRunning = true
	mca.ctx, mca.cancel = context.WithCancel(ctx)

	// Start metrics collection goroutine
	mca.wg.Add(1)
	go mca.collectMetrics()

	return nil
}

// handleStopMetrics stops the metrics collection
func (mca *MetricsCollectorActor) handleStopMetrics(ctx context.Context, msg *StopMetricsMessage) error {
	mca.mu.Lock()
	defer mca.mu.Unlock()

	if !mca.isRunning {
		return nil
	}

	mca.isRunning = false
	if mca.cancel != nil {
		mca.cancel()
	}

	return nil
}

// handleGetMetrics returns the current metrics
func (mca *MetricsCollectorActor) handleGetMetrics(ctx context.Context, msg *GetMetricsMessage) error {
	mca.mu.RLock()
	defer mca.mu.RUnlock()

	metrics := &ServiceMetrics{
		IsRunning:         mca.isRunning,
		StartTime:         mca.startTime,
		LastUpdateTime:    mca.lastUpdateTime,
		Uptime:            time.Since(mca.startTime).Seconds(),
		TotalBlocks:       mca.totalBlocks,
		TotalTransactions: mca.totalTransactions,
		TotalFilteredTxs:  mca.totalFilteredTxs,
		TotalErrors:       mca.totalErrors,
		TotalOutputs:      mca.totalOutputs,
		FetcherStatus:     mca.fetcherStatus,
		ProcessorStatus:   mca.processorStatus,
		OutputStatus:      mca.outputStatus,
	}

	msg.ResponseChan <- metrics
	return nil
}

// handleUpdateFetcherStatus updates the fetcher status
func (mca *MetricsCollectorActor) handleUpdateFetcherStatus(ctx context.Context, msg *UpdateFetcherStatusMessage) error {
	mca.mu.Lock()
	defer mca.mu.Unlock()

	mca.fetcherStatus = msg.Status
	mca.lastUpdateTime = time.Now()

	return nil
}

// handleUpdateProcessorStatus updates the processor status
func (mca *MetricsCollectorActor) handleUpdateProcessorStatus(ctx context.Context, msg *UpdateProcessorStatusMessage) error {
	mca.mu.Lock()
	defer mca.mu.Unlock()

	mca.processorStatus = msg.Status
	mca.totalBlocks = msg.Status.ProcessedBlocks
	mca.totalTransactions = msg.Status.ProcessedTxs
	mca.totalFilteredTxs = msg.Status.FilteredTxs
	mca.totalErrors += msg.Status.ErrorCount
	mca.lastUpdateTime = time.Now()

	return nil
}

// handleUpdateOutputStatus updates the output status
func (mca *MetricsCollectorActor) handleUpdateOutputStatus(ctx context.Context, msg *UpdateOutputStatusMessage) error {
	mca.mu.Lock()
	defer mca.mu.Unlock()

	mca.outputStatus = msg.Status
	mca.totalOutputs = msg.Status.OutputCount
	mca.totalErrors += msg.Status.ErrorCount
	mca.lastUpdateTime = time.Now()

	return nil
}

// collectMetrics continuously collects and publishes metrics
func (mca *MetricsCollectorActor) collectMetrics() {
	defer mca.wg.Done()

	ticker := time.NewTicker(30 * time.Second) // Collect metrics every 30 seconds
	defer ticker.Stop()

	for {
		select {
		case <-mca.ctx.Done():
			return
		case <-ticker.C:
			mca.publishMetrics()
		}
	}
}

// publishMetrics publishes current metrics
func (mca *MetricsCollectorActor) publishMetrics() {
	mca.mu.RLock()
	_ = &ServiceMetrics{
		IsRunning:         mca.isRunning,
		StartTime:         mca.startTime,
		LastUpdateTime:    mca.lastUpdateTime,
		Uptime:            time.Since(mca.startTime).Seconds(),
		TotalBlocks:       mca.totalBlocks,
		TotalTransactions: mca.totalTransactions,
		TotalFilteredTxs:  mca.totalFilteredTxs,
		TotalErrors:       mca.totalErrors,
		TotalOutputs:      mca.totalOutputs,
		FetcherStatus:     mca.fetcherStatus,
		ProcessorStatus:   mca.processorStatus,
		OutputStatus:      mca.outputStatus,
	}
	mca.mu.RUnlock()

	// Publish metrics event
	if mca.eventBus != nil {
		event := &domain.TransactionEvent{
			Type:      "metrics_update",
			Timestamp: time.Now().Unix(),
		}
		mca.eventBus.PublishTransactionEvent(mca.ctx, event)
	}
}

// Message types for metrics collector actor
type StartMetricsMessage struct{}

type StopMetricsMessage struct{}

type GetMetricsMessage struct {
	ResponseChan chan *ServiceMetrics
}

type UpdateFetcherStatusMessage struct {
	Status *BlockFetcherStatus
}

type UpdateProcessorStatusMessage struct {
	Status *TransactionProcessorStatus
}

type UpdateOutputStatusMessage struct {
	Status *OutputHandlerStatus
}

// ServiceMetrics represents the overall service metrics
type ServiceMetrics struct {
	IsRunning          bool                        `json:"is_running"`
	StartTime          time.Time                   `json:"start_time"`
	LastUpdateTime     time.Time                   `json:"last_update_time"`
	Uptime             float64                     `json:"uptime_seconds"`
	MonitoredAddresses int                         `json:"monitored_addresses"`
	TotalBlocks        uint64                      `json:"total_blocks"`
	TotalTransactions  uint64                      `json:"total_transactions"`
	TotalFilteredTxs   uint64                      `json:"total_filtered_transactions"`
	TotalErrors        uint64                      `json:"total_errors"`
	TotalOutputs       uint64                      `json:"total_outputs"`
	FetcherStatus      *BlockFetcherStatus         `json:"fetcher_status,omitempty"`
	ProcessorStatus    *TransactionProcessorStatus `json:"processor_status,omitempty"`
	OutputStatus       *OutputHandlerStatus        `json:"output_status,omitempty"`
}
