package application

import (
	"context"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
)

func TestEthereumService_StartStop(t *testing.T) {
	// Create mock dependencies
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := NewEventBus()
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
		BlockDelay:  1000, // 1 second
	}

	// Create actor system
	actorSystem := NewActorSystem("test-system")

	// Start the actor system
	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create service
	service := NewEthereumServiceWithMongoDB(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
		nil, // No MongoDB config for unit tests
	)

	// Test start
	err = service.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}

	// Test status
	status, err := service.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}

	if !status.IsRunning {
		t.Fatal("Service should be running")
	}

	// Test stop
	err = service.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop service: %v", err)
	}

	// Test status after stop
	status, err = service.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get status after stop: %v", err)
	}

	if status.IsRunning {
		t.Fatal("Service should not be running after stop")
	}
}

func TestEthereumService_AddAddresses(t *testing.T) {
	// Create mock dependencies
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := NewEventBus()
	config := domain.EthereumConfig{
		BlockDelay: 1000, // 1 second
	}

	// Create actor system
	actorSystem := NewActorSystem("test-system")

	// Start the actor system
	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create service
	service := NewEthereumServiceWithMongoDB(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
		nil, // No MongoDB config for unit tests
	)

	// Start service
	err = service.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer service.Stop(ctx)

	// Test adding addresses
	addresses := []domain.AddressMapping{
		{UserID: "user1", Address: "0x1234567890123456789012345678901234567890"},
		{UserID: "user2", Address: "0x2345678901234567890123456789012345678901"},
	}

	err = service.AddAddresses(ctx, addresses)
	if err != nil {
		t.Fatalf("Failed to add addresses: %v", err)
	}
}

func TestEthereumService_WithMongoDB(t *testing.T) {
	// Create actor system
	actorSystem := NewActorSystem("test-system")
	ctx := context.Background()
	actorSystem.Start(ctx)
	defer actorSystem.Stop(ctx)

	// Create mock dependencies
	mockEthereumClient := &MockEthereumClient{}
	mockAddressMonitor := &MockAddressMonitor{}
	mockTransactionOutput := &MockTransactionOutput{}
	eventBus := NewEventBus()

	// Create config
	config := domain.EthereumConfig{
		StartBlock:  1000,
		BatchSize:   10,
		Concurrency: 2,
		BlockDelay:  100,
	}

	// Create MongoDB config (will fallback to file-based if MongoDB not available)
	mongoConfig := &infrastructure.MongoDBConfig{
		URI:            "mongodb://localhost:27017",
		Database:       "test_ethereum_monitor",
		Collection:     "test_block_states",
		ConnectTimeout: 5 * time.Second,
		QueryTimeout:   2 * time.Second,
	}

	// Create service with MongoDB
	service := NewEthereumServiceWithMongoDB(
		actorSystem,
		mockEthereumClient,
		mockAddressMonitor,
		mockTransactionOutput,
		eventBus,
		config,
		"test-data",
		mongoConfig,
	)

	// Test that service was created successfully
	if service == nil {
		t.Fatal("Expected service to be created")
	}

	// Test that service has MongoDB config
	if service.mongoConfig == nil {
		t.Error("Expected MongoDB config to be set")
	}
}

func TestEthereumService_RemoveAddresses(t *testing.T) {
	// Create mock dependencies
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := NewEventBus()
	config := domain.EthereumConfig{
		BlockDelay: 1000, // 1 second
	}

	// Create actor system
	actorSystem := NewActorSystem("test-system")

	// Start the actor system
	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create service
	service := NewEthereumServiceWithMongoDB(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
		nil, // No MongoDB config for unit tests
	)

	// Start service
	err = service.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start service: %v", err)
	}
	defer service.Stop(ctx)

	// Test removing addresses
	addresses := []domain.EthereumAddress{
		"0x1234567890123456789012345678901234567890",
		"0x2345678901234567890123456789012345678901",
	}

	err = service.RemoveAddresses(ctx, addresses)
	if err != nil {
		t.Fatalf("Failed to remove addresses: %v", err)
	}
}
