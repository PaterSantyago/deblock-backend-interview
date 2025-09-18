package application

import (
	"context"
	"testing"
)

func TestNewMetricsCollectorActor(t *testing.T) {
	eventBus := &MockEventBus{}
	actor := NewMetricsCollectorActor(eventBus)
	if actor == nil {
		t.Fatal("MetricsCollectorActor should not be nil")
	}

	if actor.eventBus != eventBus {
		t.Error("EventBus should be set correctly")
	}
}

func TestMetricsCollectorActor_Receive(t *testing.T) {
	eventBus := &MockEventBus{}
	actor := NewMetricsCollectorActor(eventBus)
	ctx := context.Background()

	// Test receiving a start metrics message
	msg := &StartMetricsMessage{}

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test receiving a stop metrics message
	stopMsg := &StopMetricsMessage{}

	err = actor.Receive(ctx, stopMsg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestMetricsCollectorActor_GetErrorChannel(t *testing.T) {
	eventBus := &MockEventBus{}
	actor := NewMetricsCollectorActor(eventBus)

	// Test getting error channel
	errorChan := actor.GetErrorChannel()
	if errorChan == nil {
		t.Error("Error channel should not be nil")
	}
}

func TestMetricsCollectorActor_PreStart(t *testing.T) {
	eventBus := &MockEventBus{}
	actor := NewMetricsCollectorActor(eventBus)
	ctx := context.Background()

	err := actor.PreStart(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if actor.startTime.IsZero() {
		t.Error("Start time should be set")
	}
}

func TestMetricsCollectorActor_PostStop(t *testing.T) {
	eventBus := &MockEventBus{}
	actor := NewMetricsCollectorActor(eventBus)
	ctx := context.Background()

	err := actor.PostStop(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestMetricsCollectorActor_ConcurrentAccess(t *testing.T) {
	eventBus := &MockEventBus{}
	actor := NewMetricsCollectorActor(eventBus)
	ctx := context.Background()

	// Test concurrent message handling
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			msg := &StartMetricsMessage{}
			actor.Receive(ctx, msg)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestMetricsCollectorActor_ErrorHandling(t *testing.T) {
	eventBus := &MockEventBus{}
	actor := NewMetricsCollectorActor(eventBus)
	ctx := context.Background()

	// Test handling unknown message type
	msg := "unknown message"

	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error for unknown message type, got %v", err)
	}
}
