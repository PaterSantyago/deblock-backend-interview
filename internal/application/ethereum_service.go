package application

import (
	"context"
	"fmt"
	"time"

	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
)

// EthereumService is the scalable Ethereum monitoring service using granular actors
type EthereumService struct {
	actorSystem    domain.ActorSystem
	coordinatorRef domain.ActorRef
	eventBus       domain.EventBus
	config         domain.EthereumConfig
	dataDir        string
	mongoConfig    *infrastructure.MongoDBConfig
	startTime      time.Time
}

// NewEthereumService creates a new Ethereum service with granular actors
func NewEthereumService(
	actorSystem domain.ActorSystem,
	ethereumClient domain.EthereumClient,
	addressMonitor domain.AddressMonitor,
	transactionOutput domain.TransactionOutput,
	eventBus domain.EventBus,
	config domain.EthereumConfig,
	dataDir string,
) *EthereumService {
	return NewEthereumServiceWithMongoDB(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, dataDir, nil)
}

// NewEthereumServiceWithOutputFactory creates a new Ethereum service using output factory
func NewEthereumServiceWithOutputFactory(
	actorSystem domain.ActorSystem,
	ethereumClient domain.EthereumClient,
	addressMonitor domain.AddressMonitor,
	eventBus domain.EventBus,
	config domain.EthereumConfig,
	dataDir string,
	mongoConfig *infrastructure.MongoDBConfig,
) (*EthereumService, error) {
	// Create output factory
	outputFactory := infrastructure.NewOutputFactory()

	// Validate output configuration
	if err := outputFactory.ValidateOutputConfig(config.OutputConfig); err != nil {
		return nil, fmt.Errorf("invalid output configuration: %w", err)
	}

	// Create transaction output based on configuration
	transactionOutput, err := outputFactory.CreateOutput(config.OutputConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction output: %w", err)
	}

	// Create coordinator actor
	coordinatorActor := NewCoordinatorActorWithMongoDB(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		dataDir,
		mongoConfig,
	)

	// Spawn coordinator actor
	coordinatorRef, err := actorSystem.Spawn(context.Background(), "coordinator", coordinatorActor)
	if err != nil {
		return nil, fmt.Errorf("failed to spawn coordinator actor: %w", err)
	}

	return &EthereumService{
		actorSystem:    actorSystem,
		coordinatorRef: coordinatorRef,
		eventBus:       eventBus,
		config:         config,
		dataDir:        dataDir,
		mongoConfig:    mongoConfig,
		startTime:      time.Now(),
	}, nil
}

// NewEthereumServiceWithMongoDB creates a new Ethereum service with MongoDB support
func NewEthereumServiceWithMongoDB(
	actorSystem domain.ActorSystem,
	ethereumClient domain.EthereumClient,
	addressMonitor domain.AddressMonitor,
	transactionOutput domain.TransactionOutput,
	eventBus domain.EventBus,
	config domain.EthereumConfig,
	dataDir string,
	mongoConfig *infrastructure.MongoDBConfig,
) *EthereumService {
	// Create coordinator actor
	coordinatorActor := NewCoordinatorActorWithMongoDB(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		dataDir,
		mongoConfig,
	)

	// Spawn coordinator actor
	coordinatorRef, err := actorSystem.Spawn(context.Background(), "coordinator", coordinatorActor)
	if err != nil {
		panic(fmt.Sprintf("Failed to spawn coordinator actor: %v", err))
	}

	return &EthereumService{
		actorSystem:    actorSystem,
		coordinatorRef: coordinatorRef,
		eventBus:       eventBus,
		config:         config,
		dataDir:        dataDir,
		mongoConfig:    mongoConfig,
		startTime:      time.Now(),
	}
}

// Start starts the Ethereum monitoring service
func (es *EthereumService) Start(ctx context.Context) error {
	// Start the coordinator which will start all other actors
	return es.coordinatorRef.Tell(ctx, &StartServiceMessage{})
}

// Stop stops the Ethereum monitoring service
func (es *EthereumService) Stop(ctx context.Context) error {
	// Stop the coordinator which will stop all other actors
	return es.coordinatorRef.Tell(ctx, &StopServiceMessage{})
}

// AddAddresses adds addresses to monitor
func (es *EthereumService) AddAddresses(ctx context.Context, mappings []domain.AddressMapping) error {
	return es.coordinatorRef.Tell(ctx, &AddAddressesMessage{Mappings: mappings})
}

// RemoveAddresses removes addresses from monitoring
func (es *EthereumService) RemoveAddresses(ctx context.Context, addresses []domain.EthereumAddress) error {
	return es.coordinatorRef.Tell(ctx, &RemoveAddressesMessage{Addresses: addresses})
}

// GetStatus returns the current service status
func (es *EthereumService) GetStatus(ctx context.Context) (*domain.ServiceStatus, error) {
	// Get metrics from coordinator
	metricsChan := make(chan *ServiceMetrics, 1)
	getStatusMsg := &GetServiceStatusMessage{ResponseChan: metricsChan}

	if err := es.coordinatorRef.Tell(ctx, getStatusMsg); err != nil {
		// If we can't send the message, assume the service is stopped
		return &domain.ServiceStatus{
			IsRunning:          false,
			MonitoredAddresses: 0,
			LastProcessedBlock: 0,
			ProcessedBlocks:    0,
			ProcessedTxs:       0,
			FilteredTxs:        0,
			ErrorCount:         0,
			Uptime:             0,
		}, nil
	}

	select {
	case metrics := <-metricsChan:
		// Convert ServiceMetrics to domain.ServiceStatus
		status := &domain.ServiceStatus{
			IsRunning:          metrics.IsRunning,
			MonitoredAddresses: metrics.MonitoredAddresses,
			LastProcessedBlock: 0, // This would need to be tracked separately
			ProcessedBlocks:    metrics.TotalBlocks,
			ProcessedTxs:       metrics.TotalTransactions,
			FilteredTxs:        metrics.TotalFilteredTxs,
			ErrorCount:         metrics.TotalErrors,
			Uptime:             int64(metrics.Uptime),
		}
		return status, nil
	case <-time.After(5 * time.Second):
		// If timeout, assume the service is stopped
		return &domain.ServiceStatus{
			IsRunning:          false,
			MonitoredAddresses: 0,
			LastProcessedBlock: 0,
			ProcessedBlocks:    0,
			ProcessedTxs:       0,
			FilteredTxs:        0,
			ErrorCount:         0,
			Uptime:             0,
		}, nil
	}
}

// GetMetrics returns detailed metrics
func (es *EthereumService) GetMetrics(ctx context.Context) (*ServiceMetrics, error) {
	metricsChan := make(chan *ServiceMetrics, 1)
	getStatusMsg := &GetServiceStatusMessage{ResponseChan: metricsChan}

	if err := es.coordinatorRef.Tell(ctx, getStatusMsg); err != nil {
		return nil, fmt.Errorf("failed to get metrics: %w", err)
	}

	select {
	case metrics := <-metricsChan:
		return metrics, nil
	case <-time.After(5 * time.Second):
		return nil, fmt.Errorf("timeout waiting for metrics")
	}
}

// SubscribeToEvents subscribes to service events
func (es *EthereumService) SubscribeToEvents(ctx context.Context, eventType string, handler func(context.Context, interface{}) error) error {
	switch eventType {
	case "transaction":
		es.eventBus.SubscribeToTransactionEvents(func(ctx context.Context, event *domain.TransactionEvent) error {
			return handler(ctx, event)
		})
		return nil
	case "block":
		es.eventBus.SubscribeToBlockEvents(func(ctx context.Context, event *domain.BlockEvent) error {
			return handler(ctx, event)
		})
		return nil
	case "error":
		es.eventBus.SubscribeToErrorEvents(func(ctx context.Context, event *domain.ErrorEvent) error {
			return handler(ctx, event)
		})
		return nil
	default:
		return fmt.Errorf("unknown event type: %s", eventType)
	}
}

// GetActorStatus returns the status of a specific actor
func (es *EthereumService) GetActorStatus(ctx context.Context, actorName string) (interface{}, error) {
	// This would need to be implemented based on the specific actor
	// For now, return a placeholder
	return map[string]interface{}{
		"actor":  actorName,
		"status": "running",
	}, nil
}

// ScaleTransactionProcessors scales the number of transaction processors
func (es *EthereumService) ScaleTransactionProcessors(ctx context.Context, count int) error {
	// This would need to be implemented to dynamically scale processors
	// For now, return a placeholder
	return fmt.Errorf("scaling not yet implemented")
}

// GetLoadBalancingInfo returns load balancing information
func (es *EthereumService) GetLoadBalancingInfo(ctx context.Context) (map[string]interface{}, error) {
	// This would need to be implemented to provide load balancing info
	// For now, return a placeholder
	return map[string]interface{}{
		"transaction_processors": 1,
		"load_distribution":      "round_robin",
		"queue_sizes": map[string]int{
			"blocks":       0,
			"transactions": 0,
		},
	}, nil
}
