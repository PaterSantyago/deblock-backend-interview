package application

import (
	"context"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewTransactionLoadBalancer(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		Concurrency: 5,
		BatchSize:   100,
	}
	blockChan := make(chan *domain.Block, 10)

	balancer := NewTransactionLoadBalancer(actorSystem, eventBus, config, blockChan)
	if balancer == nil {
		t.Fatal("TransactionLoadBalancer should not be nil")
	}

	if balancer.actorSystem != actorSystem {
		t.Error("ActorSystem should be set correctly")
	}

	if balancer.eventBus != eventBus {
		t.Error("EventBus should be set correctly")
	}

	if balancer.config.Concurrency != config.Concurrency {
		t.Error("Config concurrency should be set correctly")
	}

	if balancer.blockChan != blockChan {
		t.Error("Block channel should be set correctly")
	}

	if balancer.processorCount != config.Concurrency {
		t.Errorf("Expected processor count %d, got %d", config.Concurrency, balancer.processorCount)
	}
}

func TestTransactionLoadBalancer_Receive(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		Concurrency: 5,
		BatchSize:   100,
	}
	blockChan := make(chan *domain.Block, 10)

	balancer := NewTransactionLoadBalancer(actorSystem, eventBus, config, blockChan)
	ctx := context.Background()

	// Test receiving a start load balancer message
	msg := &StartLoadBalancerMessage{}

	err := balancer.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test receiving a stop load balancer message
	stopMsg := &StopLoadBalancerMessage{}

	err = balancer.Receive(ctx, stopMsg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestTransactionLoadBalancer_GetErrorChannel(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		Concurrency: 5,
		BatchSize:   100,
	}
	blockChan := make(chan *domain.Block, 10)

	balancer := NewTransactionLoadBalancer(actorSystem, eventBus, config, blockChan)

	// Test getting error channel
	errorChan := balancer.GetErrorChannel()
	if errorChan == nil {
		t.Error("Error channel should not be nil")
	}
}

func TestTransactionLoadBalancer_PreStart(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		Concurrency: 5,
		BatchSize:   100,
	}
	blockChan := make(chan *domain.Block, 10)

	balancer := NewTransactionLoadBalancer(actorSystem, eventBus, config, blockChan)
	ctx := context.Background()

	err := balancer.PreStart(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestTransactionLoadBalancer_PostStop(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		Concurrency: 5,
		BatchSize:   100,
	}
	blockChan := make(chan *domain.Block, 10)

	balancer := NewTransactionLoadBalancer(actorSystem, eventBus, config, blockChan)
	ctx := context.Background()

	err := balancer.PostStop(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestTransactionLoadBalancer_ConcurrentAccess(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		Concurrency: 5,
		BatchSize:   100,
	}
	blockChan := make(chan *domain.Block, 10)

	balancer := NewTransactionLoadBalancer(actorSystem, eventBus, config, blockChan)
	ctx := context.Background()

	// Test concurrent message handling
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			msg := &StartLoadBalancerMessage{}
			balancer.Receive(ctx, msg)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestTransactionLoadBalancer_ErrorHandling(t *testing.T) {
	// Create mock dependencies
	actorSystem := &MockActorSystem{}
	eventBus := &MockEventBus{}
	config := domain.EthereumConfig{
		Concurrency: 5,
		BatchSize:   100,
	}
	blockChan := make(chan *domain.Block, 10)

	balancer := NewTransactionLoadBalancer(actorSystem, eventBus, config, blockChan)
	ctx := context.Background()

	// Test handling unknown message type
	msg := "unknown message"

	err := balancer.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error for unknown message type, got %v", err)
	}
}
