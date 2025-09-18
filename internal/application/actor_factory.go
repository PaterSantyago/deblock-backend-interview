package application

import (
	"context"
	"fmt"

	"deblock-backend-interview/internal/domain"
)

// ActorFactory defines the interface for creating actors
type ActorFactory interface {
	// CreateActor creates a new actor instance
	CreateActor(ctx context.Context, config ActorConfig) (domain.Actor, error)

	// GetActorType returns the type of actor this factory creates
	GetActorType() string
}

// ActorConfig holds configuration for actor creation
type ActorConfig struct {
	Name           string
	Path           string
	Config         interface{}
	MessageHandler *MessageHandlerRegistry
	ErrorHandler   ErrorHandler
}

// BaseActorFactory provides common functionality for actor factories
type BaseActorFactory struct {
	actorType string
}

// NewBaseActorFactory creates a new base actor factory
func NewBaseActorFactory(actorType string) *BaseActorFactory {
	return &BaseActorFactory{
		actorType: actorType,
	}
}

// GetActorType returns the actor type
func (baf *BaseActorFactory) GetActorType() string {
	return baf.actorType
}

// CreateBaseActor creates a base actor with common configuration
func (baf *BaseActorFactory) CreateBaseActor(config ActorConfig) *BaseActor {
	return NewBaseActor(config.Path)
}

// CreateActorWithLifecycle creates an actor with lifecycle management
func (baf *BaseActorFactory) CreateActorWithLifecycle(config ActorConfig, lifecycle ActorLifecycle) *ActorWithLifecycle {
	return NewActorWithLifecycle(config.Path, lifecycle)
}

// CreateActorWithErrorHandling creates an actor with error handling
func (baf *BaseActorFactory) CreateActorWithErrorHandling(config ActorConfig, lifecycle ActorLifecycle, errorHandler ErrorHandler) *ActorWithErrorHandling {
	return NewActorWithErrorHandling(config.Path, lifecycle, errorHandler)
}

// CoordinatorActorFactory creates coordinator actors
type CoordinatorActorFactory struct {
	*BaseActorFactory
}

// NewCoordinatorActorFactory creates a new coordinator actor factory
func NewCoordinatorActorFactory() *CoordinatorActorFactory {
	return &CoordinatorActorFactory{
		BaseActorFactory: NewBaseActorFactory("coordinator"),
	}
}

// CreateActor creates a new coordinator actor
func (caf *CoordinatorActorFactory) CreateActor(ctx context.Context, config ActorConfig) (domain.Actor, error) {
	coordinatorConfig, ok := config.Config.(*CoordinatorConfig)
	if !ok {
		return nil, fmt.Errorf("invalid config type for coordinator actor: %T", config.Config)
	}

	coordinator := NewCoordinatorActor(
		coordinatorConfig.ActorSystem,
		coordinatorConfig.EthereumClient,
		coordinatorConfig.AddressMonitor,
		coordinatorConfig.TransactionOutput,
		coordinatorConfig.EventBus,
		coordinatorConfig.EthereumConfig,
		coordinatorConfig.DataDir,
	)

	return coordinator, nil
}

// CoordinatorConfig holds configuration for coordinator actors
type CoordinatorConfig struct {
	ActorSystem       domain.ActorSystem
	EthereumClient    domain.EthereumClient
	AddressMonitor    domain.AddressMonitor
	TransactionOutput domain.TransactionOutput
	EventBus          domain.EventBus
	EthereumConfig    domain.EthereumConfig
	DataDir           string
}

// BlockFetcherActorFactory creates block fetcher actors
type BlockFetcherActorFactory struct {
	*BaseActorFactory
}

// NewBlockFetcherActorFactory creates a new block fetcher actor factory
func NewBlockFetcherActorFactory() *BlockFetcherActorFactory {
	return &BlockFetcherActorFactory{
		BaseActorFactory: NewBaseActorFactory("block-fetcher"),
	}
}

// CreateActor creates a new block fetcher actor
func (bfaf *BlockFetcherActorFactory) CreateActor(ctx context.Context, config ActorConfig) (domain.Actor, error) {
	fetcherConfig, ok := config.Config.(*BlockFetcherConfig)
	if !ok {
		return nil, fmt.Errorf("invalid config type for block fetcher actor: %T", config.Config)
	}

	fetcher := NewBlockFetcherActor(fetcherConfig.EthereumClient, fetcherConfig.EthereumConfig, fetcherConfig.DataDir)

	return fetcher, nil
}

// BlockFetcherConfig holds configuration for block fetcher actors
type BlockFetcherConfig struct {
	EthereumClient domain.EthereumClient
	EthereumConfig domain.EthereumConfig
	DataDir        string
}

// TransactionProcessorActorFactory creates transaction processor actors
type TransactionProcessorActorFactory struct {
	*BaseActorFactory
}

// NewTransactionProcessorActorFactory creates a new transaction processor actor factory
func NewTransactionProcessorActorFactory() *TransactionProcessorActorFactory {
	return &TransactionProcessorActorFactory{
		BaseActorFactory: NewBaseActorFactory("transaction-processor"),
	}
}

// CreateActor creates a new transaction processor actor
func (tpaf *TransactionProcessorActorFactory) CreateActor(ctx context.Context, config ActorConfig) (domain.Actor, error) {
	processorConfig, ok := config.Config.(*TransactionProcessorConfig)
	if !ok {
		return nil, fmt.Errorf("invalid config type for transaction processor actor: %T", config.Config)
	}

	processor := NewTransactionProcessorActor(
		processorConfig.AddressMonitor,
		processorConfig.TransactionOutput,
		processorConfig.EventBus,
		processorConfig.BlockChannel,
	)

	return processor, nil
}

// TransactionProcessorConfig holds configuration for transaction processor actors
type TransactionProcessorConfig struct {
	AddressMonitor    domain.AddressMonitor
	TransactionOutput domain.TransactionOutput
	EventBus          domain.EventBus
	BlockChannel      <-chan *domain.Block
}

// OutputHandlerActorFactory creates output handler actors
type OutputHandlerActorFactory struct {
	*BaseActorFactory
}

// NewOutputHandlerActorFactory creates a new output handler actor factory
func NewOutputHandlerActorFactory() *OutputHandlerActorFactory {
	return &OutputHandlerActorFactory{
		BaseActorFactory: NewBaseActorFactory("output-handler"),
	}
}

// CreateActor creates a new output handler actor
func (ohaf *OutputHandlerActorFactory) CreateActor(ctx context.Context, config ActorConfig) (domain.Actor, error) {
	outputConfig, ok := config.Config.(*OutputHandlerConfig)
	if !ok {
		return nil, fmt.Errorf("invalid config type for output handler actor: %T", config.Config)
	}

	outputHandler := NewOutputHandlerActor(
		outputConfig.TransactionOutput,
		outputConfig.EventBus,
		outputConfig.ProcessedTxChannel,
	)

	return outputHandler, nil
}

// OutputHandlerConfig holds configuration for output handler actors
type OutputHandlerConfig struct {
	TransactionOutput  domain.TransactionOutput
	EventBus           domain.EventBus
	ProcessedTxChannel <-chan *domain.Transaction
}

// MetricsCollectorActorFactory creates metrics collector actors
type MetricsCollectorActorFactory struct {
	*BaseActorFactory
}

// NewMetricsCollectorActorFactory creates a new metrics collector actor factory
func NewMetricsCollectorActorFactory() *MetricsCollectorActorFactory {
	return &MetricsCollectorActorFactory{
		BaseActorFactory: NewBaseActorFactory("metrics-collector"),
	}
}

// CreateActor creates a new metrics collector actor
func (mcaf *MetricsCollectorActorFactory) CreateActor(ctx context.Context, config ActorConfig) (domain.Actor, error) {
	metricsConfig, ok := config.Config.(*MetricsCollectorConfig)
	if !ok {
		return nil, fmt.Errorf("invalid config type for metrics collector actor: %T", config.Config)
	}

	metricsCollector := NewMetricsCollectorActor(metricsConfig.EventBus)

	return metricsCollector, nil
}

// MetricsCollectorConfig holds configuration for metrics collector actors
type MetricsCollectorConfig struct {
	EventBus domain.EventBus
}

// ActorFactoryRegistry manages actor factories using Registry pattern
type ActorFactoryRegistry struct {
	factories map[string]ActorFactory
}

// NewActorFactoryRegistry creates a new actor factory registry
func NewActorFactoryRegistry() *ActorFactoryRegistry {
	return &ActorFactoryRegistry{
		factories: make(map[string]ActorFactory),
	}
}

// Register registers an actor factory
func (afr *ActorFactoryRegistry) Register(factory ActorFactory) {
	afr.factories[factory.GetActorType()] = factory
}

// CreateActor creates an actor using the appropriate factory
func (afr *ActorFactoryRegistry) CreateActor(ctx context.Context, actorType string, config ActorConfig) (domain.Actor, error) {
	factory, exists := afr.factories[actorType]
	if !exists {
		return nil, fmt.Errorf("no factory registered for actor type: %s", actorType)
	}

	return factory.CreateActor(ctx, config)
}

// GetSupportedTypes returns the list of supported actor types
func (afr *ActorFactoryRegistry) GetSupportedTypes() []string {
	types := make([]string, 0, len(afr.factories))
	for actorType := range afr.factories {
		types = append(types, actorType)
	}
	return types
}

// DefaultActorFactoryRegistry creates a registry with all default factories
func DefaultActorFactoryRegistry() *ActorFactoryRegistry {
	registry := NewActorFactoryRegistry()

	// Register all default factories
	registry.Register(NewCoordinatorActorFactory())
	registry.Register(NewBlockFetcherActorFactory())
	registry.Register(NewTransactionProcessorActorFactory())
	registry.Register(NewOutputHandlerActorFactory())
	registry.Register(NewMetricsCollectorActorFactory())

	return registry
}
