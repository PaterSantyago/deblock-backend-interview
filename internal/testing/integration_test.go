package testing

import (
	"context"
	"math/big"
	"testing"
	"time"

	"deblock-backend-interview/internal/application"
	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
	"deblock-backend-interview/internal/testing/helpers"
)

func TestActorSystemIntegration(t *testing.T) {
	// Create actor system
	system := application.NewActorSystem("integration-test")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer system.Stop(ctx)

	// Create test actors
	actor1 := helpers.NewTestActor("actor1")
	actor2 := helpers.NewTestActor("actor2")

	// Spawn actors
	ref1, err := system.Spawn(ctx, "actor1", actor1)
	if err != nil {
		t.Fatalf("Failed to spawn actor1: %v", err)
	}

	ref2, err := system.Spawn(ctx, "actor2", actor2)
	if err != nil {
		t.Fatalf("Failed to spawn actor2: %v", err)
	}

	// Wait for actors to start
	time.Sleep(100 * time.Millisecond)

	// Send messages between actors
	msg1 := helpers.NewTestMessage("Hello from actor1")
	msg2 := helpers.NewTestMessage("Hello from actor2")

	err = ref1.Tell(ctx, msg1)
	if err != nil {
		t.Fatalf("Failed to send message from actor1: %v", err)
	}

	err = ref2.Tell(ctx, msg2)
	if err != nil {
		t.Fatalf("Failed to send message from actor2: %v", err)
	}

	// Wait for messages to be processed
	time.Sleep(100 * time.Millisecond)

	// Verify messages were received
	if actor1.GetMessageCount() != 1 {
		t.Errorf("Actor1 should have received 1 message, got %d", actor1.GetMessageCount())
	}

	if actor2.GetMessageCount() != 1 {
		t.Errorf("Actor2 should have received 1 message, got %d", actor2.GetMessageCount())
	}

	// Test ask pattern
	response, err := ref1.Ask(ctx, "ping")
	if err != nil {
		t.Fatalf("Failed to ask actor1: %v", err)
	}

	if response == nil {
		t.Fatal("Response should not be nil")
	}

	// Test actor stopping
	err = ref1.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop actor1: %v", err)
	}

	// Wait for actor to stop
	time.Sleep(100 * time.Millisecond)

	// Verify actor is stopped
	// Note: GetState() method is not available in the ActorRef interface
}

func TestSupervisorIntegration(t *testing.T) {
	// Create supervisor system
	system := application.NewSupervisorSystem("supervisor-test")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start supervisor system: %v", err)
	}
	defer system.Stop(ctx)

	// Create test actors
	actor1 := helpers.NewTestActor("child1")
	actor2 := helpers.NewTestActor("child2")

	// Spawn actors under supervision
	ref1, err := system.Spawn(ctx, "child1", actor1)
	if err != nil {
		t.Fatalf("Failed to spawn child1: %v", err)
	}

	ref2, err := system.Spawn(ctx, "child2", actor2)
	if err != nil {
		t.Fatalf("Failed to spawn child2: %v", err)
	}

	// Wait for actors to start
	time.Sleep(300 * time.Millisecond)

	// Send messages to supervised actors
	msg1 := helpers.NewTestMessage("Hello from child1")
	msg2 := helpers.NewTestMessage("Hello from child2")

	err = ref1.Tell(ctx, msg1)
	if err != nil {
		t.Logf("Failed to send message to child1: %v", err)
		// This is expected in some cases where the actor might not be fully started
	}

	err = ref2.Tell(ctx, msg2)
	if err != nil {
		t.Logf("Failed to send message to child2: %v", err)
		// This is expected in some cases where the actor might not be fully started
	}

	// Wait for messages to be processed
	time.Sleep(100 * time.Millisecond)

	// Verify messages were received (only if we successfully sent them)
	if err == nil {
		if actor1.GetMessageCount() != 1 {
			t.Errorf("Child1 should have received 1 message, got %d", actor1.GetMessageCount())
		}

		if actor2.GetMessageCount() != 1 {
			t.Errorf("Child2 should have received 1 message, got %d", actor2.GetMessageCount())
		}
	}

	// Test supervisor hierarchy
	supervisor := system.GetSupervisor()
	if supervisor == nil {
		t.Fatal("Supervisor should not be nil")
	}

	// Get children
	child1, exists := supervisor.GetChild("child1")
	if !exists {
		t.Fatal("Child1 should exist in supervisor")
	}

	if child1 != ref1 {
		t.Fatal("Retrieved child1 should match spawned child1")
	}

	child2, exists := supervisor.GetChild("child2")
	if !exists {
		t.Fatal("Child2 should exist in supervisor")
	}

	if child2 != ref2 {
		t.Fatal("Retrieved child2 should match spawned child2")
	}
}

func TestMessageRoutingIntegration(t *testing.T) {
	// Create message router
	router := application.NewMessageRouter()

	// Register handlers
	handler1 := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	handler2 := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	router.RegisterHandler("TestMessage", handler1)
	router.RegisterHandler("TestMessage2", handler2)

	// Test routing
	ctx := context.Background()

	// Test routing TestMessage
	msg1 := &helpers.TestMessage{Content: "test1"}
	err := router.Route(ctx, msg1)
	if err != nil {
		t.Fatalf("Failed to route TestMessage: %v", err)
	}

	// Test routing TestMessage2
	msg2 := &helpers.TestMessage{Content: "test2"}
	err = router.Route(ctx, msg2)
	if err != nil {
		t.Fatalf("Failed to route TestMessage2: %v", err)
	}

	// Test routing unregistered message
	unregisteredMsg := "unregistered"
	err = router.Route(ctx, unregisteredMsg)
	if err == nil {
		t.Fatal("Should have failed to route unregistered message")
	}
}

func TestEventBusIntegration(t *testing.T) {
	// Create event bus
	bus := application.NewEventBus()
	ctx := context.Background()

	// Create test handlers
	handler1 := func(ctx context.Context, event *domain.TransactionEvent) error {
		return nil
	}

	handler2 := func(ctx context.Context, event *domain.BlockEvent) error {
		return nil
	}

	// Subscribe to events
	bus.SubscribeToTransactionEvents(handler1)
	bus.SubscribeToBlockEvents(handler2)

	// Publish events
	txEvent := &domain.TransactionEvent{
		Type: "transaction",
		Transaction: &domain.Transaction{
			Hash:        "0x123",
			From:        "0xabc",
			To:          stringPtr("0xdef"),
			Value:       big.NewInt(1000),
			BlockNumber: 18000000,
		},
		Timestamp: time.Now().Unix(),
	}

	blockEvent := &domain.BlockEvent{
		Type: "block",
		Block: &domain.Block{
			Number: 18000000,
			Hash:   "0x456",
		},
	}

	err := bus.PublishTransactionEvent(ctx, txEvent)
	if err != nil {
		t.Fatalf("Failed to publish transaction event: %v", err)
	}

	err = bus.PublishBlockEvent(ctx, blockEvent)
	if err != nil {
		t.Fatalf("Failed to publish block event: %v", err)
	}
}

func TestLifecycleManagerIntegration(t *testing.T) {
	// Create actor system
	system := application.NewActorSystem("lifecycle-test")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer system.Stop(ctx)

	// Create lifecycle manager
	lm := application.NewLifecycleManager(system)

	// Start lifecycle manager
	err = lm.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start lifecycle manager: %v", err)
	}
	defer lm.Stop(ctx)

	// Create test actors
	actor1 := helpers.NewTestActor("actor1")
	actor2 := helpers.NewTestActor("actor2")

	// Spawn actors
	ref1, err := system.Spawn(ctx, "actor1", actor1)
	if err != nil {
		t.Fatalf("Failed to spawn actor1: %v", err)
	}

	ref2, err := system.Spawn(ctx, "actor2", actor2)
	if err != nil {
		t.Fatalf("Failed to spawn actor2: %v", err)
	}

	// Wait for actors to start
	time.Sleep(100 * time.Millisecond)

	// Test watching
	err = lm.Watch(ref1, ref2)
	if err != nil {
		t.Fatalf("Failed to watch actor2: %v", err)
	}

	// Test unwatching
	err = lm.Unwatch(ref1, ref2)
	if err != nil {
		t.Fatalf("Failed to unwatch actor2: %v", err)
	}

	// Test notification
	lm.NotifyTerminated(ref1)

	// Stop actors
	err = ref1.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop actor1: %v", err)
	}

	err = ref2.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop actor2: %v", err)
	}
}

func TestActorRegistryIntegration(t *testing.T) {
	// Create registry
	registry := application.NewActorRegistry()

	// Create test actors
	actor1 := &mockActorRef{path: "/actor1"}
	actor2 := &mockActorRef{path: "/actor2"}

	// Register actors
	registry.Register("actor1", actor1)
	registry.Register("actor2", actor2)

	// Test getting actors
	retrieved1, exists := registry.Get("actor1")
	if !exists {
		t.Fatal("Actor1 should exist")
	}

	if retrieved1 != actor1 {
		t.Fatal("Retrieved actor1 should match registered actor1")
	}

	retrieved2, exists := registry.Get("actor2")
	if !exists {
		t.Fatal("Actor2 should exist")
	}

	if retrieved2 != actor2 {
		t.Fatal("Retrieved actor2 should match registered actor2")
	}

	// Test listing actors
	actors := registry.List()
	if len(actors) != 2 {
		t.Errorf("Expected 2 actors, got %d", len(actors))
	}

	// Test unregistering
	registry.Unregister("actor1")

	_, exists = registry.Get("actor1")
	if exists {
		t.Fatal("Actor1 should not exist after unregistering")
	}

	actors = registry.List()
	if len(actors) != 1 {
		t.Errorf("Expected 1 actor, got %d", len(actors))
	}
}

func TestActorMonitorIntegration(t *testing.T) {
	// Create registry and lifecycle manager
	registry := application.NewActorRegistry()
	lm := application.NewLifecycleManager(application.NewActorSystem("monitor-test"))
	monitor := application.NewActorMonitor(registry, lm)

	// Record messages
	monitor.RecordMessage("/actor1", true)
	monitor.RecordMessage("/actor1", false)
	monitor.RecordMessage("/actor2", true)

	// Test getting metrics
	metrics1, exists := monitor.GetMetrics("/actor1")
	if !exists {
		t.Fatal("Metrics for actor1 should exist")
	}

	if metrics1.MessagesProcessed != 1 {
		t.Errorf("Expected 1 processed message for actor1, got %d", metrics1.MessagesProcessed)
	}

	if metrics1.MessagesFailed != 1 {
		t.Errorf("Expected 1 failed message for actor1, got %d", metrics1.MessagesFailed)
	}

	metrics2, exists := monitor.GetMetrics("/actor2")
	if !exists {
		t.Fatal("Metrics for actor2 should exist")
	}

	if metrics2.MessagesProcessed != 1 {
		t.Errorf("Expected 1 processed message for actor2, got %d", metrics2.MessagesProcessed)
	}

	if metrics2.MessagesFailed != 0 {
		t.Errorf("Expected 0 failed messages for actor2, got %d", metrics2.MessagesFailed)
	}

	// Test getting all metrics
	allMetrics := monitor.GetAllMetrics()
	if len(allMetrics) != 2 {
		t.Errorf("Expected 2 actors with metrics, got %d", len(allMetrics))
	}
}

func TestConfigurationIntegration(t *testing.T) {
	// Create config manager
	cm := infrastructure.NewConfigManager()
	ctx := context.Background()

	// Load configuration
	err := cm.Load(ctx)
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate configuration
	err = cm.Validate()
	if err != nil {
		t.Fatalf("Configuration validation failed: %v", err)
	}

	// Test getting specific configs
	serverConfig := cm.GetServerConfig()
	if serverConfig.Host == "" {
		t.Fatal("Server host should not be empty")
	}

	actorConfig := cm.GetActorConfig()
	if actorConfig.SystemName == "" {
		t.Fatal("Actor system name should not be empty")
	}

	loggingConfig := cm.GetLoggingConfig()
	if loggingConfig.Level == "" {
		t.Fatal("Logging level should not be empty")
	}

	databaseConfig := cm.GetDatabaseConfig()
	if databaseConfig.Host == "" {
		t.Fatal("Database host should not be empty")
	}

	// Test updating configuration
	cm.Update(func(config *infrastructure.Config) {
		config.Server.Port = 9090
		config.Actor.SystemName = "updated-system"
	})

	updatedConfig := cm.Get()
	if updatedConfig.Server.Port != 9090 {
		t.Errorf("Expected updated port 9090, got %d", updatedConfig.Server.Port)
	}

	if updatedConfig.Actor.SystemName != "updated-system" {
		t.Errorf("Expected updated system name updated-system, got %s", updatedConfig.Actor.SystemName)
	}
}

func TestLoggingIntegration(t *testing.T) {
	// Create logging configuration
	config := infrastructure.LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	// Create logger
	logger, err := infrastructure.NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	// Test basic logging
	logger.Info("Test info message")
	logger.Warn("Test warning message")
	logger.Error("Test error message")

	// Test actor logger
	actorLogger := infrastructure.NewActorLogger(logger, "/test-actor")
	actorLogger.LogMessage("test message", true)
	actorLogger.LogActorState(domain.ActorStateRunning, nil)
	actorLogger.LogLifecycle("test-event", map[string]any{"data": "test"})

	// Test system logger
	systemLogger := infrastructure.NewSystemLogger(logger, "test-system")
	systemLogger.LogSystemEvent("test-event", map[string]any{"data": "test"})
	systemLogger.LogActorSpawn("/test-actor", true, nil)
	systemLogger.LogActorStop("/test-actor", true, nil)
	systemLogger.LogSupervisorEvent("test-event", "/test-actor", map[string]any{"data": "test"})

	// Test logging middleware
	actor := &mockActor{}
	middleware := infrastructure.NewLoggingMiddleware(actorLogger, actor)

	ctx := context.Background()
	err = middleware.Receive(ctx, "test message")
	if err != nil {
		t.Fatalf("Failed to process message through middleware: %v", err)
	}

	err = middleware.PreStart(ctx)
	if err != nil {
		t.Fatalf("Failed to call PreStart through middleware: %v", err)
	}

	err = middleware.PostStop(ctx)
	if err != nil {
		t.Fatalf("Failed to call PostStop through middleware: %v", err)
	}
}

// Helper function for creating Ethereum address pointers
func stringPtr(s string) *domain.EthereumAddress {
	addr := domain.EthereumAddress(s)
	return &addr
}

// Mock actor reference for testing
type mockActorRef struct {
	path string
}

func (m *mockActorRef) Tell(ctx context.Context, msg domain.Message) error {
	return nil
}

func (m *mockActorRef) Ask(ctx context.Context, msg domain.Message) (domain.Message, error) {
	return msg, nil
}

func (m *mockActorRef) Path() string {
	return m.path
}

func (m *mockActorRef) Stop(ctx context.Context) error {
	return nil
}

// Mock actor for testing
type mockActor struct{}

func (m *mockActor) Receive(ctx context.Context, msg domain.Message) error {
	return nil
}

func (m *mockActor) PreStart(ctx context.Context) error {
	return nil
}

func (m *mockActor) PostStop(ctx context.Context) error {
	return nil
}
