package application

import (
	"context"
	"fmt"

	"deblock-backend-interview/internal/domain"
)

// ActorBuilder provides a fluent interface for building actors using Builder pattern
type ActorBuilder struct {
	config         ActorConfig
	messageHandler *MessageHandlerRegistry
	errorHandler   ErrorHandler
	observers      []ActorObserver
}

// NewActorBuilder creates a new actor builder
func NewActorBuilder() *ActorBuilder {
	return &ActorBuilder{
		config: ActorConfig{
			MessageHandler: NewMessageHandlerRegistry(),
		},
		observers: make([]ActorObserver, 0),
	}
}

// WithName sets the actor name
func (ab *ActorBuilder) WithName(name string) *ActorBuilder {
	ab.config.Name = name
	return ab
}

// WithPath sets the actor path
func (ab *ActorBuilder) WithPath(path string) *ActorBuilder {
	ab.config.Path = path
	return ab
}

// WithConfig sets the actor configuration
func (ab *ActorBuilder) WithConfig(config interface{}) *ActorBuilder {
	ab.config.Config = config
	return ab
}

// WithMessageHandler sets the message handler
func (ab *ActorBuilder) WithMessageHandler(handler *MessageHandlerRegistry) *ActorBuilder {
	ab.config.MessageHandler = handler
	return ab
}

// WithErrorHandler sets the error handler
func (ab *ActorBuilder) WithErrorHandler(handler ErrorHandler) *ActorBuilder {
	ab.config.ErrorHandler = handler
	return ab
}

// WithObserver adds an observer
func (ab *ActorBuilder) WithObserver(observer ActorObserver) *ActorBuilder {
	ab.observers = append(ab.observers, observer)
	return ab
}

// WithSystemMessageHandler adds a system message handler
func (ab *ActorBuilder) WithSystemMessageHandler() *ActorBuilder {
	ab.config.MessageHandler.Register(&SystemMessageHandler{})
	return ab
}

// WithTypeMessageHandler adds a type-based message handler
func (ab *ActorBuilder) WithTypeMessageHandler() *TypeBasedMessageHandler {
	handler := NewTypeBasedMessageHandler()
	ab.config.MessageHandler.Register(handler)
	return handler
}

// WithGenericMessageHandler adds a generic message handler
func (ab *ActorBuilder) WithGenericMessageHandler(handlerFunc func(ctx context.Context, msg domain.Message) error) *ActorBuilder {
	ab.config.MessageHandler.Register(NewGenericMessageHandler(handlerFunc))
	return ab
}

// WithDefaultErrorHandler adds a default error handler
func (ab *ActorBuilder) WithDefaultErrorHandler() *ActorBuilder {
	ab.config.ErrorHandler = &DefaultErrorHandler{}
	return ab
}

// BuildCoordinator builds a coordinator actor
func (ab *ActorBuilder) BuildCoordinator(ctx context.Context) (domain.Actor, error) {
	factory := NewCoordinatorActorFactory()
	return factory.CreateActor(ctx, ab.config)
}

// BuildBlockFetcher builds a block fetcher actor
func (ab *ActorBuilder) BuildBlockFetcher(ctx context.Context) (domain.Actor, error) {
	factory := NewBlockFetcherActorFactory()
	return factory.CreateActor(ctx, ab.config)
}

// BuildTransactionProcessor builds a transaction processor actor
func (ab *ActorBuilder) BuildTransactionProcessor(ctx context.Context) (domain.Actor, error) {
	factory := NewTransactionProcessorActorFactory()
	return factory.CreateActor(ctx, ab.config)
}

// BuildOutputHandler builds an output handler actor
func (ab *ActorBuilder) BuildOutputHandler(ctx context.Context) (domain.Actor, error) {
	factory := NewOutputHandlerActorFactory()
	return factory.CreateActor(ctx, ab.config)
}

// BuildMetricsCollector builds a metrics collector actor
func (ab *ActorBuilder) BuildMetricsCollector(ctx context.Context) (domain.Actor, error) {
	factory := NewMetricsCollectorActorFactory()
	return factory.CreateActor(ctx, ab.config)
}

// BuildWithFactory builds an actor using a specific factory
func (ab *ActorBuilder) BuildWithFactory(ctx context.Context, factory ActorFactory) (domain.Actor, error) {
	return factory.CreateActor(ctx, ab.config)
}

// BuildWithRegistry builds an actor using a factory registry
func (ab *ActorBuilder) BuildWithRegistry(ctx context.Context, registry *ActorFactoryRegistry, actorType string) (domain.Actor, error) {
	return registry.CreateActor(ctx, actorType, ab.config)
}

// CoordinatorBuilder provides a specialized builder for coordinator actors
type CoordinatorBuilder struct {
	*ActorBuilder
	ethereumClient    domain.EthereumClient
	addressMonitor    domain.AddressMonitor
	transactionOutput domain.TransactionOutput
	eventBus          domain.EventBus
	ethereumConfig    domain.EthereumConfig
}

// NewCoordinatorBuilder creates a new coordinator builder
func NewCoordinatorBuilder() *CoordinatorBuilder {
	return &CoordinatorBuilder{
		ActorBuilder: NewActorBuilder(),
	}
}

// WithEthereumClient sets the Ethereum client
func (cb *CoordinatorBuilder) WithEthereumClient(client domain.EthereumClient) *CoordinatorBuilder {
	cb.ethereumClient = client
	return cb
}

// WithAddressMonitor sets the address monitor
func (cb *CoordinatorBuilder) WithAddressMonitor(monitor domain.AddressMonitor) *CoordinatorBuilder {
	cb.addressMonitor = monitor
	return cb
}

// WithTransactionOutput sets the transaction output
func (cb *CoordinatorBuilder) WithTransactionOutput(output domain.TransactionOutput) *CoordinatorBuilder {
	cb.transactionOutput = output
	return cb
}

// WithEventBus sets the event bus
func (cb *CoordinatorBuilder) WithEventBus(bus domain.EventBus) *CoordinatorBuilder {
	cb.eventBus = bus
	return cb
}

// WithEthereumConfig sets the Ethereum configuration
func (cb *CoordinatorBuilder) WithEthereumConfig(config domain.EthereumConfig) *CoordinatorBuilder {
	cb.ethereumConfig = config
	return cb
}

// Build builds the coordinator actor
func (cb *CoordinatorBuilder) Build(ctx context.Context) (domain.Actor, error) {
	if cb.ethereumClient == nil {
		return nil, fmt.Errorf("ethereum client is required")
	}
	if cb.addressMonitor == nil {
		return nil, fmt.Errorf("address monitor is required")
	}
	if cb.transactionOutput == nil {
		return nil, fmt.Errorf("transaction output is required")
	}
	if cb.eventBus == nil {
		return nil, fmt.Errorf("event bus is required")
	}

	coordinatorConfig := &CoordinatorConfig{
		ActorSystem:       nil, // Will be set by the factory
		EthereumClient:    cb.ethereumClient,
		AddressMonitor:    cb.addressMonitor,
		TransactionOutput: cb.transactionOutput,
		EventBus:          cb.eventBus,
		EthereumConfig:    cb.ethereumConfig,
	}

	cb.config.Config = coordinatorConfig

	factory := NewCoordinatorActorFactory()
	return factory.CreateActor(ctx, cb.config)
}

// BlockFetcherBuilder provides a specialized builder for block fetcher actors
type BlockFetcherBuilder struct {
	*ActorBuilder
	ethereumClient domain.EthereumClient
	ethereumConfig domain.EthereumConfig
}

// NewBlockFetcherBuilder creates a new block fetcher builder
func NewBlockFetcherBuilder() *BlockFetcherBuilder {
	return &BlockFetcherBuilder{
		ActorBuilder: NewActorBuilder(),
	}
}

// WithEthereumClient sets the Ethereum client
func (bfb *BlockFetcherBuilder) WithEthereumClient(client domain.EthereumClient) *BlockFetcherBuilder {
	bfb.ethereumClient = client
	return bfb
}

// WithEthereumConfig sets the Ethereum configuration
func (bfb *BlockFetcherBuilder) WithEthereumConfig(config domain.EthereumConfig) *BlockFetcherBuilder {
	bfb.ethereumConfig = config
	return bfb
}

// Build builds the block fetcher actor
func (bfb *BlockFetcherBuilder) Build(ctx context.Context) (domain.Actor, error) {
	if bfb.ethereumClient == nil {
		return nil, fmt.Errorf("ethereum client is required")
	}

	fetcherConfig := &BlockFetcherConfig{
		EthereumClient: bfb.ethereumClient,
		EthereumConfig: bfb.ethereumConfig,
	}

	bfb.config.Config = fetcherConfig

	factory := NewBlockFetcherActorFactory()
	return factory.CreateActor(ctx, bfb.config)
}

// TransactionProcessorBuilder provides a specialized builder for transaction processor actors
type TransactionProcessorBuilder struct {
	*ActorBuilder
	addressMonitor    domain.AddressMonitor
	transactionOutput domain.TransactionOutput
	eventBus          domain.EventBus
	blockChannel      <-chan *domain.Block
}

// NewTransactionProcessorBuilder creates a new transaction processor builder
func NewTransactionProcessorBuilder() *TransactionProcessorBuilder {
	return &TransactionProcessorBuilder{
		ActorBuilder: NewActorBuilder(),
	}
}

// WithAddressMonitor sets the address monitor
func (tpb *TransactionProcessorBuilder) WithAddressMonitor(monitor domain.AddressMonitor) *TransactionProcessorBuilder {
	tpb.addressMonitor = monitor
	return tpb
}

// WithTransactionOutput sets the transaction output
func (tpb *TransactionProcessorBuilder) WithTransactionOutput(output domain.TransactionOutput) *TransactionProcessorBuilder {
	tpb.transactionOutput = output
	return tpb
}

// WithEventBus sets the event bus
func (tpb *TransactionProcessorBuilder) WithEventBus(bus domain.EventBus) *TransactionProcessorBuilder {
	tpb.eventBus = bus
	return tpb
}

// WithBlockChannel sets the block channel
func (tpb *TransactionProcessorBuilder) WithBlockChannel(channel <-chan *domain.Block) *TransactionProcessorBuilder {
	tpb.blockChannel = channel
	return tpb
}

// Build builds the transaction processor actor
func (tpb *TransactionProcessorBuilder) Build(ctx context.Context) (domain.Actor, error) {
	if tpb.addressMonitor == nil {
		return nil, fmt.Errorf("address monitor is required")
	}
	if tpb.transactionOutput == nil {
		return nil, fmt.Errorf("transaction output is required")
	}
	if tpb.eventBus == nil {
		return nil, fmt.Errorf("event bus is required")
	}
	if tpb.blockChannel == nil {
		return nil, fmt.Errorf("block channel is required")
	}

	processorConfig := &TransactionProcessorConfig{
		AddressMonitor:    tpb.addressMonitor,
		TransactionOutput: tpb.transactionOutput,
		EventBus:          tpb.eventBus,
		BlockChannel:      tpb.blockChannel,
	}

	tpb.config.Config = processorConfig

	factory := NewTransactionProcessorActorFactory()
	return factory.CreateActor(ctx, tpb.config)
}

// ActorBuilderDirector provides a high-level interface for building actors
type ActorBuilderDirector struct {
	registry *ActorFactoryRegistry
}

// NewActorBuilderDirector creates a new actor builder director
func NewActorBuilderDirector() *ActorBuilderDirector {
	return &ActorBuilderDirector{
		registry: DefaultActorFactoryRegistry(),
	}
}

// BuildActor builds an actor using the director
func (abd *ActorBuilderDirector) BuildActor(ctx context.Context, actorType string, config ActorConfig) (domain.Actor, error) {
	return abd.registry.CreateActor(ctx, actorType, config)
}

// BuildCoordinator builds a coordinator actor using the director
func (abd *ActorBuilderDirector) BuildCoordinator(ctx context.Context, config *CoordinatorConfig) (domain.Actor, error) {
	actorConfig := ActorConfig{
		Config: config,
	}
	return abd.BuildActor(ctx, "coordinator", actorConfig)
}

// BuildBlockFetcher builds a block fetcher actor using the director
func (abd *ActorBuilderDirector) BuildBlockFetcher(ctx context.Context, config *BlockFetcherConfig) (domain.Actor, error) {
	actorConfig := ActorConfig{
		Config: config,
	}
	return abd.BuildActor(ctx, "block-fetcher", actorConfig)
}

// BuildTransactionProcessor builds a transaction processor actor using the director
func (abd *ActorBuilderDirector) BuildTransactionProcessor(ctx context.Context, config *TransactionProcessorConfig) (domain.Actor, error) {
	actorConfig := ActorConfig{
		Config: config,
	}
	return abd.BuildActor(ctx, "transaction-processor", actorConfig)
}

// BuildOutputHandler builds an output handler actor using the director
func (abd *ActorBuilderDirector) BuildOutputHandler(ctx context.Context, config *OutputHandlerConfig) (domain.Actor, error) {
	actorConfig := ActorConfig{
		Config: config,
	}
	return abd.BuildActor(ctx, "output-handler", actorConfig)
}

// BuildMetricsCollector builds a metrics collector actor using the director
func (abd *ActorBuilderDirector) BuildMetricsCollector(ctx context.Context, config *MetricsCollectorConfig) (domain.Actor, error) {
	actorConfig := ActorConfig{
		Config: config,
	}
	return abd.BuildActor(ctx, "metrics-collector", actorConfig)
}
