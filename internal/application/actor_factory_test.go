package application

import (
	"context"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewBaseActorFactory(t *testing.T) {
	actorType := "test-actor"
	factory := NewBaseActorFactory(actorType)

	if factory == nil {
		t.Fatal("BaseActorFactory should not be nil")
	}

	if factory.actorType != actorType {
		t.Errorf("Expected actor type %s, got %s", actorType, factory.actorType)
	}
}

func TestBaseActorFactory_GetActorType(t *testing.T) {
	actorType := "test-actor"
	factory := NewBaseActorFactory(actorType)

	result := factory.GetActorType()
	if result != actorType {
		t.Errorf("Expected actor type %s, got %s", actorType, result)
	}
}

func TestBaseActorFactory_CreateBaseActor(t *testing.T) {
	factory := NewBaseActorFactory("test")
	config := ActorConfig{
		Path: "/test-actor",
	}

	actor := factory.CreateBaseActor(config)

	if actor == nil {
		t.Fatal("BaseActor should not be nil")
	}

	if actor.GetInfo().Path != "/test-actor" {
		t.Errorf("Expected path '/test-actor', got %s", actor.GetInfo().Path)
	}
}

func TestBaseActorFactory_CreateActorWithLifecycle(t *testing.T) {
	factory := NewBaseActorFactory("test")
	config := ActorConfig{
		Path: "/test-actor",
	}
	lifecycle := &MockLifecycle{}

	actor := factory.CreateActorWithLifecycle(config, lifecycle)

	if actor == nil {
		t.Fatal("ActorWithLifecycle should not be nil")
	}

	if actor.BaseActor == nil {
		t.Fatal("BaseActor should not be nil")
	}

	if actor.lifecycle != lifecycle {
		t.Fatal("Lifecycle should be set correctly")
	}
}

func TestBaseActorFactory_CreateActorWithErrorHandling(t *testing.T) {
	factory := NewBaseActorFactory("test")
	config := ActorConfig{
		Path: "/test-actor",
	}
	lifecycle := &MockLifecycle{}
	errorHandler := &DefaultErrorHandler{}

	actor := factory.CreateActorWithErrorHandling(config, lifecycle, errorHandler)

	if actor == nil {
		t.Fatal("ActorWithErrorHandling should not be nil")
	}

	if actor.BaseActor == nil {
		t.Fatal("BaseActor should not be nil")
	}

	if actor.lifecycle != lifecycle {
		t.Fatal("Lifecycle should be set correctly")
	}

	if actor.errorHandler != errorHandler {
		t.Fatal("ErrorHandler should be set correctly")
	}
}

func TestNewCoordinatorActorFactory(t *testing.T) {
	factory := NewCoordinatorActorFactory()

	if factory == nil {
		t.Fatal("CoordinatorActorFactory should not be nil")
	}

	if factory.GetActorType() != "coordinator" {
		t.Errorf("Expected actor type 'coordinator', got %s", factory.GetActorType())
	}
}

func TestCoordinatorActorFactory_CreateActor(t *testing.T) {
	factory := NewCoordinatorActorFactory()
	config := ActorConfig{
		Config: &CoordinatorConfig{
			ActorSystem:       &MockActorSystem{},
			EthereumClient:    &MockEthereumClient{},
			AddressMonitor:    &MockAddressMonitor{},
			TransactionOutput: &MockTransactionOutput{},
			EventBus:          NewEventBus(),
			EthereumConfig:    domain.EthereumConfig{},
		},
	}

	ctx := context.Background()
	actor, err := factory.CreateActor(ctx, config)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if actor == nil {
		t.Fatal("Actor should not be nil")
	}
}

func TestCoordinatorActorFactory_CreateActor_InvalidConfig(t *testing.T) {
	factory := NewCoordinatorActorFactory()
	config := ActorConfig{
		Config: "invalid-config",
	}

	ctx := context.Background()
	actor, err := factory.CreateActor(ctx, config)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if actor != nil {
		t.Error("Actor should be nil")
	}

	expectedError := "invalid config type for coordinator actor"
	if err.Error()[:len(expectedError)] != expectedError {
		t.Errorf("Expected error starting with '%s', got %v", expectedError, err)
	}
}

func TestNewBlockFetcherActorFactory(t *testing.T) {
	factory := NewBlockFetcherActorFactory()

	if factory == nil {
		t.Fatal("BlockFetcherActorFactory should not be nil")
	}

	if factory.GetActorType() != "block-fetcher" {
		t.Errorf("Expected actor type 'block-fetcher', got %s", factory.GetActorType())
	}
}

func TestBlockFetcherActorFactory_CreateActor(t *testing.T) {
	factory := NewBlockFetcherActorFactory()
	config := ActorConfig{
		Config: &BlockFetcherConfig{
			EthereumClient: &MockEthereumClient{},
			EthereumConfig: domain.EthereumConfig{},
		},
	}

	ctx := context.Background()
	actor, err := factory.CreateActor(ctx, config)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if actor == nil {
		t.Fatal("Actor should not be nil")
	}
}

func TestBlockFetcherActorFactory_CreateActor_InvalidConfig(t *testing.T) {
	factory := NewBlockFetcherActorFactory()
	config := ActorConfig{
		Config: "invalid-config",
	}

	ctx := context.Background()
	actor, err := factory.CreateActor(ctx, config)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if actor != nil {
		t.Error("Actor should be nil")
	}
}

func TestNewTransactionProcessorActorFactory(t *testing.T) {
	factory := NewTransactionProcessorActorFactory()

	if factory == nil {
		t.Fatal("TransactionProcessorActorFactory should not be nil")
	}

	if factory.GetActorType() != "transaction-processor" {
		t.Errorf("Expected actor type 'transaction-processor', got %s", factory.GetActorType())
	}
}

func TestTransactionProcessorActorFactory_CreateActor(t *testing.T) {
	factory := NewTransactionProcessorActorFactory()
	config := ActorConfig{
		Config: &TransactionProcessorConfig{
			AddressMonitor:    &MockAddressMonitor{},
			TransactionOutput: &MockTransactionOutput{},
			EventBus:          NewEventBus(),
			BlockChannel:      make(<-chan *domain.Block),
		},
	}

	ctx := context.Background()
	actor, err := factory.CreateActor(ctx, config)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if actor == nil {
		t.Fatal("Actor should not be nil")
	}
}

func TestNewOutputHandlerActorFactory(t *testing.T) {
	factory := NewOutputHandlerActorFactory()

	if factory == nil {
		t.Fatal("OutputHandlerActorFactory should not be nil")
	}

	if factory.GetActorType() != "output-handler" {
		t.Errorf("Expected actor type 'output-handler', got %s", factory.GetActorType())
	}
}

func TestOutputHandlerActorFactory_CreateActor(t *testing.T) {
	factory := NewOutputHandlerActorFactory()
	config := ActorConfig{
		Config: &OutputHandlerConfig{
			TransactionOutput:  &MockTransactionOutput{},
			EventBus:           NewEventBus(),
			ProcessedTxChannel: make(<-chan *domain.Transaction),
		},
	}

	ctx := context.Background()
	actor, err := factory.CreateActor(ctx, config)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if actor == nil {
		t.Fatal("Actor should not be nil")
	}
}

func TestNewMetricsCollectorActorFactory(t *testing.T) {
	factory := NewMetricsCollectorActorFactory()

	if factory == nil {
		t.Fatal("MetricsCollectorActorFactory should not be nil")
	}

	if factory.GetActorType() != "metrics-collector" {
		t.Errorf("Expected actor type 'metrics-collector', got %s", factory.GetActorType())
	}
}

func TestMetricsCollectorActorFactory_CreateActor(t *testing.T) {
	factory := NewMetricsCollectorActorFactory()
	config := ActorConfig{
		Config: &MetricsCollectorConfig{
			EventBus: NewEventBus(),
		},
	}

	ctx := context.Background()
	actor, err := factory.CreateActor(ctx, config)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if actor == nil {
		t.Fatal("Actor should not be nil")
	}
}

func TestNewActorFactoryRegistry(t *testing.T) {
	registry := NewActorFactoryRegistry()

	if registry == nil {
		t.Fatal("ActorFactoryRegistry should not be nil")
	}

	if registry.factories == nil {
		t.Fatal("Factories map should be initialized")
	}

	if len(registry.factories) != 0 {
		t.Errorf("Expected empty factories map, got %d factories", len(registry.factories))
	}
}

func TestActorFactoryRegistry_Register(t *testing.T) {
	registry := NewActorFactoryRegistry()
	factory := &MockActorFactory{
		actorType: "test",
		actor:     &MockActor{},
	}

	registry.Register(factory)

	if len(registry.factories) != 1 {
		t.Errorf("Expected 1 factory, got %d", len(registry.factories))
	}

	if registry.factories["test"] != factory {
		t.Error("Factory should be registered correctly")
	}
}

func TestActorFactoryRegistry_CreateActor(t *testing.T) {
	registry := NewActorFactoryRegistry()
	factory := &MockActorFactory{
		actorType: "test",
		actor:     &MockActor{},
	}
	registry.Register(factory)

	config := ActorConfig{
		Name: "test-actor",
		Path: "/test-actor",
	}

	ctx := context.Background()
	actor, err := registry.CreateActor(ctx, "test", config)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if actor == nil {
		t.Fatal("Actor should not be nil")
	}

	if !factory.createActorCalled {
		t.Error("CreateActor should have been called")
	}
}

func TestActorFactoryRegistry_CreateActor_UnregisteredType(t *testing.T) {
	registry := NewActorFactoryRegistry()

	config := ActorConfig{
		Name: "test-actor",
		Path: "/test-actor",
	}

	ctx := context.Background()
	actor, err := registry.CreateActor(ctx, "nonexistent", config)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if actor != nil {
		t.Error("Actor should be nil")
	}

	expectedError := "no factory registered for actor type: nonexistent"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestActorFactoryRegistry_GetSupportedTypes(t *testing.T) {
	registry := NewActorFactoryRegistry()

	factory1 := &MockActorFactory{
		actorType: "type1",
		actor:     &MockActor{},
	}
	factory2 := &MockActorFactory{
		actorType: "type2",
		actor:     &MockActor{},
	}

	registry.Register(factory1)
	registry.Register(factory2)

	types := registry.GetSupportedTypes()

	if len(types) != 2 {
		t.Errorf("Expected 2 types, got %d", len(types))
	}

	// Check that both types are present
	found1, found2 := false, false
	for _, t := range types {
		if t == "type1" {
			found1 = true
		}
		if t == "type2" {
			found2 = true
		}
	}

	if !found1 {
		t.Error("Type 'type1' should be present")
	}
	if !found2 {
		t.Error("Type 'type2' should be present")
	}
}

func TestDefaultActorFactoryRegistry(t *testing.T) {
	registry := DefaultActorFactoryRegistry()

	if registry == nil {
		t.Fatal("ActorFactoryRegistry should not be nil")
	}

	expectedTypes := []string{
		"coordinator",
		"block-fetcher",
		"transaction-processor",
		"output-handler",
		"metrics-collector",
	}

	types := registry.GetSupportedTypes()

	if len(types) != len(expectedTypes) {
		t.Errorf("Expected %d types, got %d", len(expectedTypes), len(types))
	}

	// Check that all expected types are present
	for _, expectedType := range expectedTypes {
		found := false
		for _, t := range types {
			if t == expectedType {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Type '%s' should be present", expectedType)
		}
	}
}

// MockActorFactory for testing
type MockActorFactory struct {
	actorType         string
	actor             domain.Actor
	createActorCalled bool
}

func (maf *MockActorFactory) CreateActor(ctx context.Context, config ActorConfig) (domain.Actor, error) {
	maf.createActorCalled = true
	return maf.actor, nil
}

func (maf *MockActorFactory) GetActorType() string {
	return maf.actorType
}

// MockActor for testing
type MockActor struct{}

func (ma *MockActor) PreStart(ctx context.Context) error                    { return nil }
func (ma *MockActor) PostStop(ctx context.Context) error                    { return nil }
func (ma *MockActor) Receive(ctx context.Context, msg domain.Message) error { return nil }

// MockLifecycle for testing
type MockLifecycle struct{}

func (ml *MockLifecycle) PreStart(ctx context.Context) error                    { return nil }
func (ml *MockLifecycle) PostStop(ctx context.Context) error                    { return nil }
func (ml *MockLifecycle) Receive(ctx context.Context, msg domain.Message) error { return nil }
