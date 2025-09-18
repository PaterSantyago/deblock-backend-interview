package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestRetry(t *testing.T) {
	operation := func() (string, error) {
		return "success", nil
	}

	future := Retry(operation, 3, 100*time.Millisecond)

	if future == nil {
		t.Fatal("Future should not be nil")
	}

	ctx := context.Background()
	result := future.Await(ctx)

	if result.IsErr() {
		t.Errorf("Expected success, got error: %v", result.UnwrapOr(""))
	}

	if result.Unwrap() != "success" {
		t.Errorf("Expected 'success', got %s", result.Unwrap())
	}
}

func TestRetry_WithRetries(t *testing.T) {
	attempts := 0
	operation := func() (string, error) {
		attempts++
		if attempts < 3 {
			return "", errors.New("temporary error")
		}
		return "success", nil
	}

	future := Retry(operation, 3, 10*time.Millisecond)

	ctx := context.Background()
	result := future.Await(ctx)

	if result.IsErr() {
		t.Errorf("Expected success, got error: %v", result.UnwrapOr(""))
	}

	if result.Unwrap() != "success" {
		t.Errorf("Expected 'success', got %s", result.Unwrap())
	}

	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestRetry_MaxRetriesExceeded(t *testing.T) {
	operation := func() (string, error) {
		return "", errors.New("permanent error")
	}

	future := Retry(operation, 2, 10*time.Millisecond)

	ctx := context.Background()
	result := future.Await(ctx)

	if !result.IsErr() {
		t.Error("Expected error, got success")
	}
}

func TestNewCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker[string](3, 100*time.Millisecond)

	if cb == nil {
		t.Fatal("CircuitBreaker should not be nil")
	}

	if cb.maxFailures != 3 {
		t.Errorf("Expected maxFailures 3, got %d", cb.maxFailures)
	}

	if cb.timeout != 100*time.Millisecond {
		t.Errorf("Expected timeout 100ms, got %v", cb.timeout)
	}
}

func TestCircuitBreaker_Execute_ClosedState(t *testing.T) {
	cb := NewCircuitBreaker[string](2, 100*time.Millisecond)

	operation := func() (string, error) {
		return "success", nil
	}

	result, err := cb.Execute(operation)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result != "success" {
		t.Errorf("Expected 'success', got %s", result)
	}

	if cb.GetState() != CircuitBreakerClosed {
		t.Errorf("Expected state %v, got %v", CircuitBreakerClosed, cb.GetState())
	}
}

func TestCircuitBreaker_Execute_OpenState(t *testing.T) {
	cb := NewCircuitBreaker[string](2, 100*time.Millisecond)

	// Trigger failures to open circuit
	operation := func() (string, error) {
		return "", errors.New("operation failed")
	}

	// Execute until circuit opens
	for i := 0; i < 3; i++ {
		cb.Execute(operation)
	}

	if cb.GetState() != CircuitBreakerOpen {
		t.Errorf("Expected state %v, got %v", CircuitBreakerOpen, cb.GetState())
	}

	// Try to execute when circuit is open
	result, err := cb.Execute(operation)

	if err == nil {
		t.Error("Expected error when circuit is open")
	}

	if result != "" {
		t.Errorf("Expected empty result, got %s", result)
	}
}

func TestCircuitBreaker_Execute_HalfOpenState(t *testing.T) {
	cb := NewCircuitBreaker[string](1, 10*time.Millisecond)

	// Open circuit
	operation := func() (string, error) {
		return "", errors.New("operation failed")
	}
	cb.Execute(operation)

	// Verify circuit is open
	if cb.GetState() != CircuitBreakerOpen {
		t.Errorf("Expected state %v, got %v", CircuitBreakerOpen, cb.GetState())
	}

	// Wait for circuit to transition to half-open
	time.Sleep(15 * time.Millisecond)

	// Execute successful operation - this should trigger half-open transition
	successOperation := func() (string, error) {
		return "success", nil
	}

	result, err := cb.Execute(successOperation)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result != "success" {
		t.Errorf("Expected 'success', got %s", result)
	}

	// After successful operation, circuit should be closed
	if cb.GetState() != CircuitBreakerClosed {
		t.Errorf("Expected state %v, got %v", CircuitBreakerClosed, cb.GetState())
	}
}

func TestNewActorRefWithGenerics(t *testing.T) {
	mockRef := &MockActorRef{}

	ar := NewActorRefWithGenerics[string](mockRef)

	if ar == nil {
		t.Fatal("ActorRefWithGenerics should not be nil")
	}

	if ar.actorRef != mockRef {
		t.Fatal("ActorRef should be set correctly")
	}
}

func TestActorRefWithGenerics_Tell(t *testing.T) {
	mockRef := &MockActorRef{}
	ar := NewActorRefWithGenerics[string](mockRef)

	ctx := context.Background()
	msg := "test"

	err := ar.Tell(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	expectedError := "generic actor reference not implemented"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestActorRefWithGenerics_Ask(t *testing.T) {
	mockRef := &MockActorRef{}
	ar := NewActorRefWithGenerics[string](mockRef)

	ctx := context.Background()
	msg := "test"

	result, err := ar.Ask(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	expectedError := "generic actor reference not implemented"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}

	if result != "" {
		t.Errorf("Expected empty result, got %v", result)
	}
}

func TestActorRefWithGenerics_Path(t *testing.T) {
	mockRef := &MockActorRef{PathValue: "/test"}
	ar := NewActorRefWithGenerics[string](mockRef)

	path := ar.Path()

	if path != "/test" {
		t.Errorf("Expected path '/test', got %s", path)
	}
}

func TestActorRefWithGenerics_Stop(t *testing.T) {
	mockRef := &MockActorRef{}
	ar := NewActorRefWithGenerics[string](mockRef)

	ctx := context.Background()
	err := ar.Stop(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// MockActorRef from test_utils.go doesn't track stop calls
	// This test just verifies the method doesn't panic
}

func TestActorRefWithGenerics_GetState(t *testing.T) {
	mockRef := &MockActorRef{}
	ar := NewActorRefWithGenerics[string](mockRef)

	state := ar.GetState()

	if state != domain.ActorStateCreated {
		t.Errorf("Expected state %v, got %v", domain.ActorStateCreated, state)
	}
}

func TestActorRefWithGenerics_GetInfo(t *testing.T) {
	mockRef := &MockActorRef{PathValue: "/test"}
	ar := NewActorRefWithGenerics[string](mockRef)

	info := ar.GetInfo()

	if info == nil {
		t.Fatal("Info should not be nil")
	}

	if info.Path != "/test" {
		t.Errorf("Expected path '/test', got %s", info.Path)
	}

	if info.State != domain.ActorStateCreated {
		t.Errorf("Expected state %v, got %v", domain.ActorStateCreated, info.State)
	}
}
