package application

import (
	"context"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewOutputHandlerActor(t *testing.T) {
	// Create mock dependencies
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	txChan := make(chan *domain.Transaction, 10)

	actor := NewOutputHandlerActor(transactionOutput, eventBus, txChan)
	if actor == nil {
		t.Fatal("OutputHandlerActor should not be nil")
	}

	if actor.transactionOutput != transactionOutput {
		t.Error("TransactionOutput should be set correctly")
	}

	if actor.eventBus != eventBus {
		t.Error("EventBus should be set correctly")
	}

	if actor.txChan != txChan {
		t.Error("Transaction channel should be set correctly")
	}
}

func TestOutputHandlerActor_Receive(t *testing.T) {
	// Create mock dependencies
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	txChan := make(chan *domain.Transaction, 10)

	actor := NewOutputHandlerActor(transactionOutput, eventBus, txChan)
	ctx := context.Background()

	// Test receiving a start output message
	msg := &StartOutputMessage{}

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test receiving a stop output message
	stopMsg := &StopOutputMessage{}

	err = actor.Receive(ctx, stopMsg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestOutputHandlerActor_GetErrorChannel(t *testing.T) {
	// Create mock dependencies
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	txChan := make(chan *domain.Transaction, 10)

	actor := NewOutputHandlerActor(transactionOutput, eventBus, txChan)

	// Test getting error channel
	errorChan := actor.GetErrorChannel()
	if errorChan == nil {
		t.Error("Error channel should not be nil")
	}
}

func TestOutputHandlerActor_PreStart(t *testing.T) {
	// Create mock dependencies
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	txChan := make(chan *domain.Transaction, 10)

	actor := NewOutputHandlerActor(transactionOutput, eventBus, txChan)
	ctx := context.Background()

	err := actor.PreStart(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestOutputHandlerActor_PostStop(t *testing.T) {
	// Create mock dependencies
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	txChan := make(chan *domain.Transaction, 10)

	actor := NewOutputHandlerActor(transactionOutput, eventBus, txChan)
	ctx := context.Background()

	err := actor.PostStop(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestOutputHandlerActor_ConcurrentAccess(t *testing.T) {
	// Create mock dependencies
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	txChan := make(chan *domain.Transaction, 10)

	actor := NewOutputHandlerActor(transactionOutput, eventBus, txChan)
	ctx := context.Background()

	// Test concurrent message handling
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			msg := &StartOutputMessage{}
			actor.Receive(ctx, msg)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestOutputHandlerActor_ErrorHandling(t *testing.T) {
	// Create mock dependencies
	transactionOutput := &MockTransactionOutput{}
	eventBus := &MockEventBus{}
	txChan := make(chan *domain.Transaction, 10)

	actor := NewOutputHandlerActor(transactionOutput, eventBus, txChan)
	ctx := context.Background()

	// Test handling unknown message type
	msg := "unknown message"

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error for unknown message type, got %v", err)
	}
}
