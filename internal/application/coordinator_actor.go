package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
)

// CoordinatorActor orchestrates the entire Ethereum monitoring workflow
type CoordinatorActor struct {
	actorSystem       domain.ActorSystem
	ethereumClient    domain.EthereumClient
	addressMonitor    domain.AddressMonitor
	transactionOutput domain.TransactionOutput
	eventBus          domain.EventBus
	config            domain.EthereumConfig
	dataDir           string
	mongoConfig       *infrastructure.MongoDBConfig

	// Actor references
	fetcherRef   domain.ActorRef
	processorRef domain.ActorRef
	outputRef    domain.ActorRef
	metricsRef   domain.ActorRef

	// State
	isRunning          bool
	startTime          time.Time
	monitoredAddresses int

	// Concurrency control
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Communication channels
	errorChan chan *domain.ErrorEvent
}

// NewCoordinatorActor creates a new coordinator actor
func NewCoordinatorActor(
	actorSystem domain.ActorSystem,
	ethereumClient domain.EthereumClient,
	addressMonitor domain.AddressMonitor,
	transactionOutput domain.TransactionOutput,
	eventBus domain.EventBus,
	config domain.EthereumConfig,
	dataDir string,
) *CoordinatorActor {
	return NewCoordinatorActorWithMongoDB(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, dataDir, nil)
}

// NewCoordinatorActorWithMongoDB creates a new coordinator actor with MongoDB support
func NewCoordinatorActorWithMongoDB(
	actorSystem domain.ActorSystem,
	ethereumClient domain.EthereumClient,
	addressMonitor domain.AddressMonitor,
	transactionOutput domain.TransactionOutput,
	eventBus domain.EventBus,
	config domain.EthereumConfig,
	dataDir string,
	mongoConfig *infrastructure.MongoDBConfig,
) *CoordinatorActor {
	return &CoordinatorActor{
		actorSystem:       actorSystem,
		ethereumClient:    ethereumClient,
		addressMonitor:    addressMonitor,
		transactionOutput: transactionOutput,
		eventBus:          eventBus,
		config:            config,
		dataDir:           dataDir,
		mongoConfig:       mongoConfig,
		errorChan:         make(chan *domain.ErrorEvent, 100),
	}
}

// Receive handles incoming messages
func (ca *CoordinatorActor) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *StartServiceMessage:
		return ca.handleStartService(ctx, m)
	case *StopServiceMessage:
		return ca.handleStopService(ctx, m)
	case *GetServiceStatusMessage:
		return ca.handleGetServiceStatus(ctx, m)
	case *AddAddressesMessage:
		return ca.handleAddAddresses(ctx, m)
	case *RemoveAddressesMessage:
		return ca.handleRemoveAddresses(ctx, m)
	default:
		return nil
	}
}

// PreStart is called before the actor starts
func (ca *CoordinatorActor) PreStart(ctx context.Context) error {
	return nil
}

// PostStop is called after the actor stops
func (ca *CoordinatorActor) PostStop(ctx context.Context) error {
	ca.mu.Lock()
	defer ca.mu.Unlock()

	ca.isRunning = false
	if ca.cancel != nil {
		ca.cancel()
	}

	// Wait for goroutines to finish
	ca.wg.Wait()

	// Close channels
	close(ca.errorChan)

	return nil
}

// GetErrorChannel returns the channel for receiving errors
func (ca *CoordinatorActor) GetErrorChannel() <-chan *domain.ErrorEvent {
	return ca.errorChan
}

// handleStartService starts the entire service
func (ca *CoordinatorActor) handleStartService(ctx context.Context, msg *StartServiceMessage) error {
	ca.mu.Lock()
	defer ca.mu.Unlock()

	if ca.isRunning {
		return fmt.Errorf("service is already running")
	}

	ca.isRunning = true
	ca.startTime = time.Now()
	ca.ctx, ca.cancel = context.WithCancel(ctx)

	// Create and start all actors
	if err := ca.createActors(); err != nil {
		ca.isRunning = false
		return fmt.Errorf("failed to create actors: %w", err)
	}

	if err := ca.startActors(); err != nil {
		ca.isRunning = false
		return fmt.Errorf("failed to start actors: %w", err)
	}

	// Start error monitoring
	ca.wg.Add(1)
	go ca.monitorErrors()

	return nil
}

// handleStopService stops the entire service
func (ca *CoordinatorActor) handleStopService(ctx context.Context, msg *StopServiceMessage) error {
	ca.mu.Lock()
	defer ca.mu.Unlock()

	if !ca.isRunning {
		return nil
	}

	ca.isRunning = false
	if ca.cancel != nil {
		ca.cancel()
	}

	// Stop all actors
	ca.stopActors()

	return nil
}

// handleGetServiceStatus returns the current service status
func (ca *CoordinatorActor) handleGetServiceStatus(ctx context.Context, msg *GetServiceStatusMessage) error {
	ca.mu.RLock()
	defer ca.mu.RUnlock()

	// Always return the current running state from coordinator
	baseMetrics := &ServiceMetrics{
		IsRunning:          ca.isRunning,
		StartTime:          ca.startTime,
		Uptime:             time.Since(ca.startTime).Seconds(),
		MonitoredAddresses: ca.monitoredAddresses,
	}

	// Try to get additional metrics from metrics collector if available and running
	if ca.metricsRef != nil && ca.isRunning {
		metricsChan := make(chan *ServiceMetrics, 1)
		getMetricsMsg := &GetMetricsMessage{ResponseChan: metricsChan}

		ca.metricsRef.Tell(ctx, getMetricsMsg)

		select {
		case metrics := <-metricsChan:
			// Merge metrics from collector with coordinator state
			baseMetrics.TotalBlocks = metrics.TotalBlocks
			baseMetrics.TotalTransactions = metrics.TotalTransactions
			baseMetrics.TotalFilteredTxs = metrics.TotalFilteredTxs
			baseMetrics.TotalErrors = metrics.TotalErrors
		case <-time.After(2 * time.Second):
			// Use base metrics if collector doesn't respond
		}
	}

	msg.ResponseChan <- baseMetrics
	return nil
}

// handleAddAddresses adds addresses to monitor
func (ca *CoordinatorActor) handleAddAddresses(ctx context.Context, msg *AddAddressesMessage) error {
	ca.mu.Lock()
	defer ca.mu.Unlock()

	for _, mapping := range msg.Mappings {
		if err := ca.addressMonitor.AddAddress(ctx, mapping.UserID, mapping.Address); err != nil {
			return err
		}
	}
	ca.monitoredAddresses += len(msg.Mappings)
	return nil
}

// handleRemoveAddresses removes addresses from monitoring
func (ca *CoordinatorActor) handleRemoveAddresses(ctx context.Context, msg *RemoveAddressesMessage) error {
	ca.mu.Lock()
	defer ca.mu.Unlock()

	for _, address := range msg.Addresses {
		if err := ca.addressMonitor.RemoveAddress(ctx, address); err != nil {
			return err
		}
	}
	ca.monitoredAddresses -= len(msg.Addresses)
	if ca.monitoredAddresses < 0 {
		ca.monitoredAddresses = 0
	}
	return nil
}

// createActors creates all the required actors
func (ca *CoordinatorActor) createActors() error {
	// Create block fetcher actor
	var fetcherActor *BlockFetcherActor
	if ca.mongoConfig != nil {
		fetcherActor = NewBlockFetcherActorWithMongoDB(ca.ethereumClient, ca.config, ca.mongoConfig)
	} else {
		fetcherActor = NewBlockFetcherActor(ca.ethereumClient, ca.config, ca.dataDir)
	}
	fetcherRef, err := ca.actorSystem.Spawn(ca.ctx, "block-fetcher", fetcherActor)
	if err != nil {
		return fmt.Errorf("failed to spawn block fetcher: %w", err)
	}
	ca.fetcherRef = fetcherRef

	// Create transaction processor actor
	processorActor := NewTransactionProcessorActor(
		ca.addressMonitor,
		ca.transactionOutput,
		ca.eventBus,
		fetcherActor.GetBlockChannel(),
	)
	processorRef, err := ca.actorSystem.Spawn(ca.ctx, "transaction-processor", processorActor)
	if err != nil {
		return fmt.Errorf("failed to spawn transaction processor: %w", err)
	}
	ca.processorRef = processorRef

	// Create output handler actor
	outputActor := NewOutputHandlerActor(
		ca.transactionOutput,
		ca.eventBus,
		processorActor.GetProcessedTxChannel(),
	)
	outputRef, err := ca.actorSystem.Spawn(ca.ctx, "output-handler", outputActor)
	if err != nil {
		return fmt.Errorf("failed to spawn output handler: %w", err)
	}
	ca.outputRef = outputRef

	// Create metrics collector actor
	metricsActor := NewMetricsCollectorActor(ca.eventBus)
	metricsRef, err := ca.actorSystem.Spawn(ca.ctx, "metrics-collector", metricsActor)
	if err != nil {
		return fmt.Errorf("failed to spawn metrics collector: %w", err)
	}
	ca.metricsRef = metricsRef

	return nil
}

// startActors starts all the actors
func (ca *CoordinatorActor) startActors() error {
	// Start block fetcher
	if err := ca.fetcherRef.Tell(ca.ctx, &StartFetchingMessage{}); err != nil {
		return fmt.Errorf("failed to start block fetcher: %w", err)
	}

	// Start transaction processor
	if err := ca.processorRef.Tell(ca.ctx, &StartProcessingMessage{}); err != nil {
		return fmt.Errorf("failed to start transaction processor: %w", err)
	}

	// Start output handler
	if err := ca.outputRef.Tell(ca.ctx, &StartOutputMessage{}); err != nil {
		return fmt.Errorf("failed to start output handler: %w", err)
	}

	// Start metrics collector
	if err := ca.metricsRef.Tell(ca.ctx, &StartMetricsMessage{}); err != nil {
		return fmt.Errorf("failed to start metrics collector: %w", err)
	}

	return nil
}

// stopActors stops all the actors
func (ca *CoordinatorActor) stopActors() {
	// Stop metrics collector
	if ca.metricsRef != nil {
		ca.metricsRef.Tell(ca.ctx, &StopMetricsMessage{})
	}

	// Stop output handler
	if ca.outputRef != nil {
		ca.outputRef.Tell(ca.ctx, &StopOutputMessage{})
	}

	// Stop transaction processor
	if ca.processorRef != nil {
		ca.processorRef.Tell(ca.ctx, &StopProcessingMessage{})
	}

	// Stop block fetcher
	if ca.fetcherRef != nil {
		ca.fetcherRef.Tell(ca.ctx, &StopFetchingMessage{})
	}
}

// monitorErrors monitors errors from all actors
func (ca *CoordinatorActor) monitorErrors() {
	defer ca.wg.Done()

	for {
		select {
		case <-ca.ctx.Done():
			return
		case errorEvent := <-ca.errorChan:
			// Handle error event
			ca.handleError(errorEvent)
		}
	}
}

// handleError handles error events
func (ca *CoordinatorActor) handleError(errorEvent *domain.ErrorEvent) {
	// Log error or take appropriate action
	// For now, just pass it through to the event bus
	if ca.eventBus != nil {
		ca.eventBus.PublishErrorEvent(ca.ctx, errorEvent)
	}
}

// Message types for coordinator actor
type StartServiceMessage struct{}

type StopServiceMessage struct{}

type GetServiceStatusMessage struct {
	ResponseChan chan *ServiceMetrics
}
