package application

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewCoordinatorActor(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	if actor == nil {
		t.Fatal("CoordinatorActor should not be nil")
	}
}

func TestCoordinatorActor_Receive(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	ctx := context.Background()

	// Test receiving a start message
	startMsg := domain.StartMessage{}

	err := actor.Receive(ctx, startMsg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test receiving a stop message
	stopMsg := domain.StopMessage{}

	err = actor.Receive(ctx, stopMsg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestCoordinatorActor_HandleStartMessage(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	ctx := context.Background()

	// Test with valid start message
	msg := domain.StartMessage{}

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestCoordinatorActor_HandleStopMessage(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	ctx := context.Background()

	msg := domain.StopMessage{}

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestCoordinatorActor_HandleBlockMessage(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	ctx := context.Background()

	// Create a mock block
	block := domain.Block{
		Number:     18000000,
		Hash:       "test-hash",
		Timestamp:  uint64(time.Now().Unix()),
		GasLimit:   30000000,
		GasUsed:    15000000,
		ParentHash: "parent-hash",
		Transactions: []domain.Transaction{
			{
				Hash:  "tx-hash",
				Value: big.NewInt(1000000000000000000), // 1 ETH
			},
		},
	}

	// Test with block message
	msg := block

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestCoordinatorActor_HandleErrorMessage(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	ctx := context.Background()

	// Test with error message
	msg := domain.ActorFailureMessage{
		ActorPath: "/test",
		Error:     errors.New("test error"),
	}

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestCoordinatorActor_GetStatus(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)

	// Test that actor was created successfully
	if actor == nil {
		t.Fatal("Actor should not be nil")
	}
}

func TestCoordinatorActor_ConcurrentAccess(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	ctx := context.Background()

	// Test concurrent message handling
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			msg := domain.StartMessage{}
			actor.Receive(ctx, msg)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestCoordinatorActor_ErrorHandling(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	ethereumClient := &MockEthereumClient{}
	addressMonitor := &MockAddressMonitor{}
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		RPCURL:      "https://eth-mainnet.g.alchemy.com/v2/demo",
		StartBlock:  18000000,
		BatchSize:   100,
		Concurrency: 10,
	}
	persistencePath := "test-data"

	actor := NewCoordinatorActor(actorSystem, ethereumClient, addressMonitor, transactionOutput, eventBus, config, persistencePath)
	ctx := context.Background()

	// Test handling unknown message type
	msg := "unknown message"

	err := actor.Receive(ctx, msg)
	// The coordinator handles unknown messages gracefully without returning errors
	if err != nil {
		t.Errorf("Unexpected error for unknown message type: %v", err)
	}
}
