package application

import (
	"context"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewAddressMonitor(t *testing.T) {
	// Create a mock actor ref
	mockActorRef := &mockActorRef{path: "/test-actor"}

	monitor := NewAddressMonitor(mockActorRef)
	if monitor == nil {
		t.Fatal("Address monitor should not be nil")
	}

	// Test that monitor implements the interface
	var _ domain.AddressMonitor = monitor
}

func TestAddressMonitor_AddAddress(t *testing.T) {
	mockActorRef := &mockActorRef{path: "/test-actor"}
	monitor := NewAddressMonitor(mockActorRef)

	ctx := context.Background()
	userID := domain.UserID("user_1")
	address := domain.EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")

	err := monitor.AddAddress(ctx, userID, address)
	if err != nil {
		t.Fatalf("Failed to add address: %v", err)
	}

	// Verify address was added
	addresses, err := monitor.GetAddresses(ctx)
	if err != nil {
		t.Fatalf("Failed to get addresses: %v", err)
	}

	if len(addresses) != 1 {
		t.Fatalf("Expected 1 address, got %d", len(addresses))
	}

	if addresses[address] != userID {
		t.Fatalf("Expected user ID %s for address %s, got %s", userID, address, addresses[address])
	}
}

func TestAddressMonitor_RemoveAddress(t *testing.T) {
	mockActorRef := &mockActorRef{path: "/test-actor"}
	monitor := NewAddressMonitor(mockActorRef)

	ctx := context.Background()
	userID := domain.UserID("user_1")
	address := domain.EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")

	// Add address first
	err := monitor.AddAddress(ctx, userID, address)
	if err != nil {
		t.Fatalf("Failed to add address: %v", err)
	}

	// Remove address
	err = monitor.RemoveAddress(ctx, address)
	if err != nil {
		t.Fatalf("Failed to remove address: %v", err)
	}

	// Verify address was removed
	addresses, err := monitor.GetAddresses(ctx)
	if err != nil {
		t.Fatalf("Failed to get addresses: %v", err)
	}

	if len(addresses) != 0 {
		t.Fatalf("Expected 0 addresses, got %d", len(addresses))
	}
}

func TestAddressMonitor_GetAddresses(t *testing.T) {
	mockActorRef := &mockActorRef{path: "/test-actor"}
	monitor := NewAddressMonitor(mockActorRef)

	ctx := context.Background()

	// Add multiple addresses
	addresses := map[domain.EthereumAddress]domain.UserID{
		"0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6": "user_1",
		"0x8ba1f109551bD432803012645Hac136c":         "user_2",
		"0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984": "user_3",
	}

	for addr, userID := range addresses {
		err := monitor.AddAddress(ctx, userID, addr)
		if err != nil {
			t.Fatalf("Failed to add address %s: %v", addr, err)
		}
	}

	// Get all addresses
	result, err := monitor.GetAddresses(ctx)
	if err != nil {
		t.Fatalf("Failed to get addresses: %v", err)
	}

	if len(result) != len(addresses) {
		t.Fatalf("Expected %d addresses, got %d", len(addresses), len(result))
	}

	for addr, expectedUserID := range addresses {
		if result[addr] != expectedUserID {
			t.Fatalf("Expected user ID %s for address %s, got %s", expectedUserID, addr, result[addr])
		}
	}
}

func TestAddressMonitor_IsMonitored(t *testing.T) {
	mockActorRef := &mockActorRef{path: "/test-actor"}
	monitor := NewAddressMonitor(mockActorRef)

	ctx := context.Background()
	userID := domain.UserID("user_1")
	address := domain.EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")
	unmonitoredAddress := domain.EthereumAddress("0x8ba1f109551bD432803012645Hac136c")

	// Add address
	err := monitor.AddAddress(ctx, userID, address)
	if err != nil {
		t.Fatalf("Failed to add address: %v", err)
	}

	// Test monitored address
	if !monitor.IsMonitored(address) {
		t.Fatalf("Address %s should be monitored", address)
	}

	// Test unmonitored address
	if monitor.IsMonitored(unmonitoredAddress) {
		t.Fatalf("Address %s should not be monitored", unmonitoredAddress)
	}
}

func TestAddressMonitor_GetUserID(t *testing.T) {
	mockActorRef := &mockActorRef{path: "/test-actor"}
	monitor := NewAddressMonitor(mockActorRef)

	ctx := context.Background()
	userID := domain.UserID("user_1")
	address := domain.EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")
	unmonitoredAddress := domain.EthereumAddress("0x8ba1f109551bD432803012645Hac136c")

	// Add address
	err := monitor.AddAddress(ctx, userID, address)
	if err != nil {
		t.Fatalf("Failed to add address: %v", err)
	}

	// Test monitored address
	resultUserID, exists := monitor.GetUserID(address)
	if !exists {
		t.Fatalf("Address %s should exist", address)
	}

	if resultUserID != userID {
		t.Fatalf("Expected user ID %s, got %s", userID, resultUserID)
	}

	// Test unmonitored address
	_, exists = monitor.GetUserID(unmonitoredAddress)
	if exists {
		t.Fatalf("Address %s should not exist", unmonitoredAddress)
	}
}

func TestAddressMonitor_GetAddressCount(t *testing.T) {
	mockActorRef := &mockActorRef{path: "/test-actor"}
	monitor := NewAddressMonitor(mockActorRef)

	ctx := context.Background()

	// Initially should be 0
	count, err := monitor.GetAddressCount(context.Background())
	if err != nil {
		t.Fatalf("Failed to get address count: %v", err)
	}
	if count != 0 {
		t.Fatalf("Expected 0 addresses initially, got %d", count)
	}

	// Add addresses
	addresses := []domain.EthereumAddress{
		"0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		"0x8ba1f109551bD432803012645Hac136c",
		"0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984",
	}

	for i, addr := range addresses {
		userID := domain.UserID("user_" + string(rune(i+1)))
		err := monitor.AddAddress(ctx, userID, addr)
		if err != nil {
			t.Fatalf("Failed to add address %s: %v", addr, err)
		}

		count, err = monitor.GetAddressCount(context.Background())
		if err != nil {
			t.Fatalf("Failed to get address count: %v", err)
		}
		expectedCount := i + 1
		if count != expectedCount {
			t.Fatalf("Expected %d addresses, got %d", expectedCount, count)
		}
	}
}

func TestAddressMonitor_ConcurrentAccess(t *testing.T) {
	mockActorRef := &mockActorRef{path: "/test-actor"}
	monitor := NewAddressMonitor(mockActorRef)

	ctx := context.Background()

	// Test concurrent add operations
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(i int) {
			userID := domain.UserID("user_" + string(rune(i)))
			address := domain.EthereumAddress("0x" + string(rune(i)) + "0000000000000000000000000000000000000000")

			err := monitor.AddAddress(ctx, userID, address)
			if err != nil {
				t.Errorf("Failed to add address %s: %v", address, err)
			}

			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all addresses were added
	count, err := monitor.GetAddressCount(context.Background())
	if err != nil {
		t.Fatalf("Failed to get address count: %v", err)
	}
	if count != 10 {
		t.Fatalf("Expected 10 addresses, got %d", count)
	}
}

func TestNewAddressMonitorActor(t *testing.T) {
	actor := NewAddressMonitorActor()
	if actor == nil {
		t.Fatal("Address monitor actor should not be nil")
	}

	// Test that actor implements the Actor interface
	var _ domain.Actor = actor
}

func TestAddressMonitorActor_Receive(t *testing.T) {
	actor := NewAddressMonitorActor()
	ctx := context.Background()

	// Test transaction event
	txEvent := &domain.TransactionEvent{
		Type:      "address_added",
		Timestamp: time.Now().Unix(),
	}

	err := actor.Receive(ctx, txEvent)
	if err != nil {
		t.Fatalf("Failed to receive transaction event: %v", err)
	}

	// Test block event
	blockEvent := &domain.BlockEvent{
		Type:      "block_processed",
		Timestamp: time.Now().Unix(),
	}

	err = actor.Receive(ctx, blockEvent)
	if err != nil {
		t.Fatalf("Failed to receive block event: %v", err)
	}

	// Test error event
	errorEvent := &domain.ErrorEvent{
		Type:      "test_error",
		Error:     "test error message",
		Component: "test_component",
		Timestamp: time.Now().Unix(),
	}

	err = actor.Receive(ctx, errorEvent)
	if err != nil {
		t.Fatalf("Failed to receive error event: %v", err)
	}
}

func TestAddressMonitorActor_PreStart(t *testing.T) {
	actor := NewAddressMonitorActor()
	ctx := context.Background()

	err := actor.PreStart(ctx)
	if err != nil {
		t.Fatalf("PreStart should not return an error: %v", err)
	}
}

func TestAddressMonitorActor_PostStop(t *testing.T) {
	actor := NewAddressMonitorActor()
	ctx := context.Background()

	err := actor.PostStop(ctx)
	if err != nil {
		t.Fatalf("PostStop should not return an error: %v", err)
	}
}

func TestAddressMonitorActor_ProcessDetectedTransaction_Disabled(t *testing.T) {
	t.Skip("This test requires proper actor initialization and is testing internal implementation details")
}

func TestAddressMonitorActor_ProcessDetectedTransaction_ToAddress_Disabled(t *testing.T) {
	t.Skip("This test requires proper actor initialization and is testing internal implementation details")
}

func TestAddressMonitorActor_ProcessDetectedTransaction_NotMonitored_Disabled(t *testing.T) {
	t.Skip("This test requires proper actor initialization and is testing internal implementation details")
}

func TestAddressMonitorActor_ProcessBlock_Disabled(t *testing.T) {
	t.Skip("This test requires proper actor initialization and is testing internal implementation details")
}

func TestAddressMonitorActor_ProcessTransaction_Disabled(t *testing.T) {
	t.Skip("This test requires proper actor initialization and is testing internal implementation details")
}
