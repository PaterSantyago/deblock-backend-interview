package domain

import (
	"context"
	"testing"
	"time"
)

func TestSupervisorDirective_String(t *testing.T) {
	tests := []struct {
		directive SupervisorDirective
		expected  string
	}{
		{ResumeDirective, "Resume"},
		{RestartDirective, "Restart"},
		{StopDirective, "Stop"},
		{EscalateDirective, "Escalate"},
		{SupervisorDirective(999), "Unknown"},
	}

	for _, test := range tests {
		result := test.directive.String()
		if result != test.expected {
			t.Errorf("Expected %s, got %s", test.expected, result)
		}
	}
}

func TestOneForOneStrategy_HandleFailure(t *testing.T) {
	strategy := NewOneForOneStrategy(3, 10*time.Second)

	ctx := context.Background()
	actor := &mockActorRef{path: "/test"}
	err := &ActorError{Code: "TEST", Message: "test error"}

	directive := strategy.HandleFailure(ctx, actor, err)

	if directive != RestartDirective {
		t.Errorf("Expected RestartDirective, got %s", directive.String())
	}
}

func TestAllForOneStrategy_HandleFailure(t *testing.T) {
	strategy := NewAllForOneStrategy(3, 10*time.Second)

	ctx := context.Background()
	actor := &mockActorRef{path: "/test"}
	err := &ActorError{Code: "TEST", Message: "test error"}

	directive := strategy.HandleFailure(ctx, actor, err)

	if directive != RestartDirective {
		t.Errorf("Expected RestartDirective, got %s", directive.String())
	}
}

func TestSupervisorContext_AddChild(t *testing.T) {
	self := &mockActorRef{path: "/supervisor"}
	parent := &mockActorRef{path: "/root"}
	strategy := NewOneForOneStrategy(3, 10*time.Second)

	ctx := NewSupervisorContext(self, parent, strategy)

	// Test adding child (this will fail because it's not implemented in the mock)
	child := &mockActor{}
	_, err := ctx.AddChild(context.Background(), "child", child)

	if err == nil {
		t.Fatal("Expected error for not implemented AddChild")
	}

	if err != ErrNotImplemented {
		t.Errorf("Expected ErrNotImplemented, got %v", err)
	}
}

func TestSupervisorContext_RemoveChild(t *testing.T) {
	self := &mockActorRef{path: "/supervisor"}
	parent := &mockActorRef{path: "/root"}
	strategy := NewOneForOneStrategy(3, 10*time.Second)

	ctx := NewSupervisorContext(self, parent, strategy)

	// Test removing child (this will fail because it's not implemented in the mock)
	err := ctx.RemoveChild(context.Background(), "child")

	if err == nil {
		t.Fatal("Expected error for not implemented RemoveChild")
	}

	if err != ErrNotImplemented {
		t.Errorf("Expected ErrNotImplemented, got %v", err)
	}
}

func TestSupervisorContext_GetChild(t *testing.T) {
	self := &mockActorRef{path: "/supervisor"}
	parent := &mockActorRef{path: "/root"}
	strategy := NewOneForOneStrategy(3, 10*time.Second)

	ctx := NewSupervisorContext(self, parent, strategy)

	// Test getting non-existent child
	child, exists := ctx.GetChild("nonexistent")
	if exists {
		t.Fatal("Child should not exist")
	}
	if child != nil {
		t.Fatal("Child should be nil")
	}
}

func TestSupervisorContext_SetStrategy(t *testing.T) {
	self := &mockActorRef{path: "/supervisor"}
	parent := &mockActorRef{path: "/root"}
	strategy1 := NewOneForOneStrategy(3, 10*time.Second)
	strategy2 := NewAllForOneStrategy(5, 15*time.Second)

	ctx := NewSupervisorContext(self, parent, strategy1)

	// Verify initial strategy
	if ctx.GetStrategy() != strategy1 {
		t.Fatal("Initial strategy should be set")
	}

	// Set new strategy
	ctx.SetStrategy(strategy2)

	// Verify new strategy
	if ctx.GetStrategy() != strategy2 {
		t.Fatal("New strategy should be set")
	}
}

func TestSupervisorContext_GetStrategy(t *testing.T) {
	self := &mockActorRef{path: "/supervisor"}
	parent := &mockActorRef{path: "/root"}
	strategy := NewOneForOneStrategy(3, 10*time.Second)

	ctx := NewSupervisorContext(self, parent, strategy)

	// Verify strategy is returned
	if ctx.GetStrategy() != strategy {
		t.Fatal("Strategy should be returned")
	}
}

func TestActorError_Error(t *testing.T) {
	// Test error with cause
	cause := &ActorError{Code: "CAUSE", Message: "cause error"}
	err := &ActorError{
		Code:    "TEST",
		Message: "test error",
		Cause:   cause,
	}

	expected := "test error: cause error"
	if err.Error() != expected {
		t.Errorf("Expected %s, got %s", expected, err.Error())
	}

	// Test error without cause
	errNoCause := &ActorError{
		Code:    "TEST",
		Message: "test error",
		Cause:   nil,
	}

	expected = "test error"
	if errNoCause.Error() != expected {
		t.Errorf("Expected %s, got %s", expected, errNoCause.Error())
	}
}

func TestActorError_Unwrap(t *testing.T) {
	// Test error with cause
	cause := &ActorError{Code: "CAUSE", Message: "cause error"}
	err := &ActorError{
		Code:    "TEST",
		Message: "test error",
		Cause:   cause,
	}

	if err.Unwrap() != cause {
		t.Fatal("Unwrap should return the cause")
	}

	// Test error without cause
	errNoCause := &ActorError{
		Code:    "TEST",
		Message: "test error",
		Cause:   nil,
	}

	if errNoCause.Unwrap() != nil {
		t.Fatal("Unwrap should return nil when no cause")
	}
}

// Mock actor for testing
type mockActor struct{}

func (m *mockActor) Receive(ctx context.Context, msg Message) error {
	return nil
}

func (m *mockActor) PreStart(ctx context.Context) error {
	return nil
}

func (m *mockActor) PostStop(ctx context.Context) error {
	return nil
}
