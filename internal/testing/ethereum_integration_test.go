package testing

import (
	"context"
	"testing"
	"time"

	"deblock-backend-interview/internal/application"
	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
	"deblock-backend-interview/internal/testing/mocks"
)

func TestEthereumMonitoringWorkflow(t *testing.T) {
	// Create configuration
	config := domain.EthereumConfig{
		RPCURL:          "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:      18000000,
		BatchSize:       10,
		Concurrency:     2,
		RetryAttempts:   3,
		RetryDelay:      1000,
		BlockDelay:      1000,
		MaxBlockRange:   100,
		EnableWebSocket: false,
	}

	// Create Ethereum client
	ethereumClient := infrastructure.NewEthereumClient(config)

	// Create actor system
	actorSystem := application.NewActorSystem("ethereum-test")
	ctx := context.Background()

	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create address monitor actor
	addressMonitorActor := application.NewAddressMonitorActor()
	addressMonitorRef, err := actorSystem.Spawn(ctx, "address-monitor", addressMonitorActor)
	if err != nil {
		t.Fatalf("Failed to spawn address monitor actor: %v", err)
	}

	// Create address monitor
	addressMonitor := application.NewAddressMonitor(addressMonitorRef)

	// Create transaction output
	transactionOutput := application.NewConsoleOutput(5)

	// Create event bus
	eventBus := application.NewEventBus()

	// Create Ethereum service
	ethereumService := application.NewEthereumService(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
	)

	// Start the service
	err = ethereumService.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start Ethereum service: %v", err)
	}
	defer ethereumService.Stop(ctx)

	// Add addresses to monitor
	addresses := []domain.AddressMapping{
		{UserID: "user_1", Address: "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"},
		{UserID: "user_2", Address: "0x8ba1f109551bD432803012645Hac136c"},
		{UserID: "user_3", Address: "0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984"},
	}

	err = ethereumService.AddAddresses(ctx, addresses)
	if err != nil {
		t.Fatalf("Failed to add addresses: %v", err)
	}

	// Wait for some processing
	time.Sleep(2 * time.Second)

	// Get service status
	status, err := ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	// Verify status
	if !status.IsRunning {
		t.Fatal("Service should be running")
	}

	if status.MonitoredAddresses != len(addresses) {
		t.Fatalf("Expected %d monitored addresses, got %d", len(addresses), status.MonitoredAddresses)
	}

	t.Logf("Service status: Running=%v, Addresses=%d, LastBlock=%d, ProcessedBlocks=%d, ProcessedTxs=%d, FilteredTxs=%d, Errors=%d",
		status.IsRunning,
		status.MonitoredAddresses,
		status.LastProcessedBlock,
		status.ProcessedBlocks,
		status.ProcessedTxs,
		status.FilteredTxs,
		status.ErrorCount,
	)
}

func TestEthereumService_AddRemoveAddresses(t *testing.T) {
	// Create configuration
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   10,
		Concurrency: 1,
		BlockDelay:  1000,
	}

	// Create mock dependencies
	ethereumClient := mocks.NewEthereumClientMock()
	addressMonitor := mocks.NewAddressMonitorMock()
	transactionOutput := mocks.NewTransactionOutputMock()
	eventBus := application.NewEventBus()

	// Create actor system
	actorSystem := application.NewActorSystem("integration-test-2")

	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create Ethereum service
	ethereumService := application.NewEthereumService(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
	)

	// Start the service
	err = ethereumService.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start Ethereum service: %v", err)
	}
	defer ethereumService.Stop(ctx)

	// Add addresses
	addresses := []domain.AddressMapping{
		{UserID: "user_1", Address: "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"},
		{UserID: "user_2", Address: "0x8ba1f109551bD432803012645Hac136c"},
	}

	err = ethereumService.AddAddresses(ctx, addresses)
	if err != nil {
		t.Fatalf("Failed to add addresses: %v", err)
	}

	// Remove one address
	addressesToRemove := []domain.EthereumAddress{
		"0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
	}

	err = ethereumService.RemoveAddresses(ctx, addressesToRemove)
	if err != nil {
		t.Fatalf("Failed to remove addresses: %v", err)
	}

	// Get status
	status, err := ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	// Verify status
	if !status.IsRunning {
		t.Fatal("Service should be running")
	}

	t.Logf("Service status after add/remove: Running=%v, Addresses=%d",
		status.IsRunning, status.MonitoredAddresses)
}

func TestEthereumService_ConcurrentAddressOperations(t *testing.T) {
	// Create configuration
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   10,
		Concurrency: 1,
		BlockDelay:  1000,
	}

	// Create mock dependencies
	ethereumClient := mocks.NewEthereumClientMock()
	addressMonitor := mocks.NewAddressMonitorMock()
	transactionOutput := mocks.NewTransactionOutputMock()
	eventBus := application.NewEventBus()

	// Create actor system
	actorSystem := application.NewActorSystem("integration-test-3")

	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create Ethereum service
	ethereumService := application.NewEthereumService(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
	)

	// Start the service
	err = ethereumService.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start Ethereum service: %v", err)
	}
	defer ethereumService.Stop(ctx)

	// Test concurrent address operations
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(i int) {
			defer func() { done <- true }()

			addresses := []domain.AddressMapping{
				{UserID: domain.UserID("user_" + string(rune(i))), Address: domain.EthereumAddress("0x" + string(rune(i)) + "0000000000000000000000000000000000000000")},
			}

			err := ethereumService.AddAddresses(ctx, addresses)
			if err != nil {
				t.Errorf("Failed to add addresses %d: %v", i, err)
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Get status
	status, err := ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	// Verify status
	if !status.IsRunning {
		t.Fatal("Service should be running")
	}

	t.Logf("Service status after concurrent operations: Running=%v, Addresses=%d",
		status.IsRunning, status.MonitoredAddresses)
}

func TestEthereumService_ErrorHandling(t *testing.T) {
	// Create configuration
	config := domain.EthereumConfig{
		RPCURL:      "https://invalid-url",
		StartBlock:  18000000,
		BatchSize:   10,
		Concurrency: 1,
		BlockDelay:  1000,
	}

	// Create mock dependencies
	ethereumClient := mocks.NewEthereumClientMock()
	addressMonitor := mocks.NewAddressMonitorMock()
	transactionOutput := mocks.NewTransactionOutputMock()
	eventBus := application.NewEventBus()

	// Create actor system
	actorSystem := application.NewActorSystem("integration-test-4")

	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create Ethereum service
	ethereumService := application.NewEthereumService(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
	)

	// Start the service
	err = ethereumService.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start Ethereum service: %v", err)
	}
	defer ethereumService.Stop(ctx)

	// Wait for some processing
	time.Sleep(1 * time.Second)

	// Get status
	status, err := ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	// Verify status
	if !status.IsRunning {
		t.Fatal("Service should be running")
	}

	t.Logf("Service status with errors: Running=%v, Addresses=%d, Errors=%d",
		status.IsRunning, status.MonitoredAddresses, status.ErrorCount)
}

func TestEthereumService_StatusReporting(t *testing.T) {
	// Create configuration
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   10,
		Concurrency: 1,
		BlockDelay:  1000,
	}

	// Create mock dependencies
	ethereumClient := mocks.NewEthereumClientMock()
	addressMonitor := mocks.NewAddressMonitorMock()
	transactionOutput := mocks.NewTransactionOutputMock()
	eventBus := application.NewEventBus()

	// Create actor system
	actorSystem := application.NewActorSystem("integration-test-5")

	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create Ethereum service
	ethereumService := application.NewEthereumService(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
	)

	// Test status before start
	status, err := ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	if status.IsRunning {
		t.Fatal("Service should not be running before start")
	}

	// Start the service
	err = ethereumService.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start Ethereum service: %v", err)
	}

	// Test status after start
	status, err = ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	if !status.IsRunning {
		t.Fatal("Service should be running after start")
	}

	// Stop the service
	err = ethereumService.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop Ethereum service: %v", err)
	}

	// Test status after stop
	status, err = ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	if status.IsRunning {
		t.Fatal("Service should not be running after stop")
	}
}

func TestEthereumService_TransactionProcessing(t *testing.T) {
	// Create configuration
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   10,
		Concurrency: 1,
		BlockDelay:  1000,
	}

	// Create mock dependencies
	ethereumClient := mocks.NewEthereumClientMock()
	addressMonitor := mocks.NewAddressMonitorMock()
	transactionOutput := mocks.NewTransactionOutputMock()
	eventBus := application.NewEventBus()

	// Create actor system
	actorSystem := application.NewActorSystem("integration-test-6")

	ctx := context.Background()
	err := actorSystem.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}
	defer actorSystem.Stop(ctx)

	// Create Ethereum service
	ethereumService := application.NewEthereumService(
		actorSystem,
		ethereumClient,
		addressMonitor,
		transactionOutput,
		eventBus,
		config,
		"test-data",
	)

	// Start the service
	err = ethereumService.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start Ethereum service: %v", err)
	}
	defer ethereumService.Stop(ctx)

	// Add addresses
	addresses := []domain.AddressMapping{
		{UserID: "user_1", Address: "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"},
		{UserID: "user_2", Address: "0x8ba1f109551bD432803012645Hac136c"},
	}

	err = ethereumService.AddAddresses(ctx, addresses)
	if err != nil {
		t.Fatalf("Failed to add addresses: %v", err)
	}

	// Wait for some processing
	time.Sleep(2 * time.Second)

	// Get status
	status, err := ethereumService.GetStatus(ctx)
	if err != nil {
		t.Fatalf("Failed to get service status: %v", err)
	}

	// Verify status
	if !status.IsRunning {
		t.Fatal("Service should be running")
	}

	t.Logf("Transaction processing status: Running=%v, Addresses=%d, ProcessedBlocks=%d, ProcessedTxs=%d, FilteredTxs=%d",
		status.IsRunning, status.MonitoredAddresses, status.ProcessedBlocks, status.ProcessedTxs, status.FilteredTxs)
}
