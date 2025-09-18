package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewBaseActor(t *testing.T) {
	path := "/test-actor"
	actor := NewBaseActor(path)

	if actor == nil {
		t.Fatal("BaseActor should not be nil")
	}

	if actor.GetState() != domain.ActorStateCreated {
		t.Errorf("Expected state %v, got %v", domain.ActorStateCreated, actor.GetState())
	}

	info := actor.GetInfo()
	if info == nil {
		t.Fatal("Actor info should not be nil")
	}

	if info.Path != path {
		t.Errorf("Expected path %s, got %s", path, info.Path)
	}

	if info.State != domain.ActorStateCreated {
		t.Errorf("Expected state %v, got %v", domain.ActorStateCreated, info.State)
	}
}

func TestBaseActor_GetState(t *testing.T) {
	actor := NewBaseActor("/test")

	state := actor.GetState()
	if state != domain.ActorStateCreated {
		t.Errorf("Expected state %v, got %v", domain.ActorStateCreated, state)
	}
}

func TestBaseActor_GetInfo(t *testing.T) {
	path := "/test-actor"
	actor := NewBaseActor(path)

	info := actor.GetInfo()
	if info == nil {
		t.Fatal("Actor info should not be nil")
	}

	if info.Path != path {
		t.Errorf("Expected path %s, got %s", path, info.Path)
	}

	// Test that returned info is a copy
	info.Path = "/modified"
	originalInfo := actor.GetInfo()
	if originalInfo.Path != path {
		t.Error("Actor info should be a copy, not a reference")
	}
}

func TestBaseActor_SetState(t *testing.T) {
	actor := NewBaseActor("/test")

	actor.SetState(domain.ActorStateRunning)

	if actor.GetState() != domain.ActorStateRunning {
		t.Errorf("Expected state %v, got %v", domain.ActorStateRunning, actor.GetState())
	}

	info := actor.GetInfo()
	if info.State != domain.ActorStateRunning {
		t.Errorf("Expected info state %v, got %v", domain.ActorStateRunning, info.State)
	}
}

func TestBaseActor_SetError(t *testing.T) {
	actor := NewBaseActor("/test")
	testErr := errors.New("test error")

	actor.SetError(testErr)

	if actor.GetError() != testErr {
		t.Errorf("Expected error %v, got %v", testErr, actor.GetError())
	}

	info := actor.GetInfo()
	if info.Error != testErr {
		t.Errorf("Expected info error %v, got %v", testErr, info.Error)
	}
}

func TestBaseActor_GetError(t *testing.T) {
	actor := NewBaseActor("/test")

	if actor.GetError() != nil {
		t.Error("Expected no error initially")
	}

	testErr := errors.New("test error")
	actor.SetError(testErr)

	if actor.GetError() != testErr {
		t.Errorf("Expected error %v, got %v", testErr, actor.GetError())
	}
}

func TestBaseActor_IsRunning(t *testing.T) {
	actor := NewBaseActor("/test")

	if actor.IsRunning() {
		t.Error("Actor should not be running initially")
	}

	actor.SetState(domain.ActorStateRunning)
	if !actor.IsRunning() {
		t.Error("Actor should be running")
	}

	actor.SetState(domain.ActorStateStopped)
	if actor.IsRunning() {
		t.Error("Actor should not be running when stopped")
	}
}

func TestBaseActor_IsStopped(t *testing.T) {
	actor := NewBaseActor("/test")

	if actor.IsStopped() {
		t.Error("Actor should not be stopped initially")
	}

	actor.SetState(domain.ActorStateStopped)
	if !actor.IsStopped() {
		t.Error("Actor should be stopped")
	}

	actor.SetState(domain.ActorStateFailed)
	if !actor.IsStopped() {
		t.Error("Actor should be stopped when failed")
	}

	actor.SetState(domain.ActorStateRunning)
	if actor.IsStopped() {
		t.Error("Actor should not be stopped when running")
	}
}

func TestBaseActor_GetUptime(t *testing.T) {
	actor := NewBaseActor("/test")

	// Initially no uptime
	uptime := actor.GetUptime()
	if uptime != 0 {
		t.Errorf("Expected uptime 0, got %v", uptime)
	}

	// Mark as started
	actor.MarkStarted()
	time.Sleep(10 * time.Millisecond)

	uptime = actor.GetUptime()
	if uptime <= 0 {
		t.Errorf("Expected positive uptime, got %v", uptime)
	}

	// Mark as stopped
	actor.MarkStopped()
	time.Sleep(10 * time.Millisecond)

	uptime = actor.GetUptime()
	if uptime <= 0 {
		t.Errorf("Expected positive uptime after stop, got %v", uptime)
	}
}

func TestBaseActor_MarkStarted(t *testing.T) {
	actor := NewBaseActor("/test")

	actor.MarkStarted()

	if actor.GetState() != domain.ActorStateRunning {
		t.Errorf("Expected state %v, got %v", domain.ActorStateRunning, actor.GetState())
	}

	info := actor.GetInfo()
	if info.State != domain.ActorStateRunning {
		t.Errorf("Expected info state %v, got %v", domain.ActorStateRunning, info.State)
	}
}

func TestBaseActor_MarkStopped(t *testing.T) {
	actor := NewBaseActor("/test")

	actor.MarkStopped()

	if actor.GetState() != domain.ActorStateStopped {
		t.Errorf("Expected state %v, got %v", domain.ActorStateStopped, actor.GetState())
	}

	info := actor.GetInfo()
	if info.State != domain.ActorStateStopped {
		t.Errorf("Expected info state %v, got %v", domain.ActorStateStopped, info.State)
	}

	if info.StoppedAt == nil {
		t.Error("Expected StoppedAt to be set")
	}
}

func TestBaseActor_MarkFailed(t *testing.T) {
	actor := NewBaseActor("/test")
	testErr := errors.New("test error")

	actor.MarkFailed(testErr)

	if actor.GetState() != domain.ActorStateFailed {
		t.Errorf("Expected state %v, got %v", domain.ActorStateFailed, actor.GetState())
	}

	if actor.GetError() != testErr {
		t.Errorf("Expected error %v, got %v", testErr, actor.GetError())
	}

	info := actor.GetInfo()
	if info.State != domain.ActorStateFailed {
		t.Errorf("Expected info state %v, got %v", domain.ActorStateFailed, info.State)
	}

	if info.Error != testErr {
		t.Errorf("Expected info error %v, got %v", testErr, info.Error)
	}

	if info.StoppedAt == nil {
		t.Error("Expected StoppedAt to be set")
	}
}

// Mock lifecycle for testing
type mockLifecycle struct {
	preStartCalled  bool
	postStopCalled  bool
	receiveCalled   bool
	preStartError   error
	postStopError   error
	receiveError    error
	receivedMessage domain.Message
}

func (ml *mockLifecycle) PreStart(ctx context.Context) error {
	ml.preStartCalled = true
	return ml.preStartError
}

func (ml *mockLifecycle) PostStop(ctx context.Context) error {
	ml.postStopCalled = true
	return ml.postStopError
}

func (ml *mockLifecycle) Receive(ctx context.Context, msg domain.Message) error {
	ml.receiveCalled = true
	ml.receivedMessage = msg
	return ml.receiveError
}

func TestNewActorWithLifecycle(t *testing.T) {
	path := "/test-actor"
	lifecycle := &mockLifecycle{}

	actor := NewActorWithLifecycle(path, lifecycle)

	if actor == nil {
		t.Fatal("ActorWithLifecycle should not be nil")
	}

	if actor.BaseActor == nil {
		t.Fatal("BaseActor should not be nil")
	}

	if actor.lifecycle != lifecycle {
		t.Fatal("Lifecycle should be set correctly")
	}
}

func TestActorWithLifecycle_PreStart(t *testing.T) {
	lifecycle := &mockLifecycle{}
	actor := NewActorWithLifecycle("/test", lifecycle)

	ctx := context.Background()
	err := actor.PreStart(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !lifecycle.preStartCalled {
		t.Error("PreStart should have been called")
	}

	if !actor.IsRunning() {
		t.Error("Actor should be running after PreStart")
	}
}

func TestActorWithLifecycle_PreStart_WithError(t *testing.T) {
	lifecycle := &mockLifecycle{
		preStartError: errors.New("prestart error"),
	}
	actor := NewActorWithLifecycle("/test", lifecycle)

	ctx := context.Background()
	err := actor.PreStart(ctx)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if !lifecycle.preStartCalled {
		t.Error("PreStart should have been called")
	}
}

func TestActorWithLifecycle_PostStop(t *testing.T) {
	lifecycle := &mockLifecycle{}
	actor := NewActorWithLifecycle("/test", lifecycle)

	ctx := context.Background()
	err := actor.PostStop(ctx)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !lifecycle.postStopCalled {
		t.Error("PostStop should have been called")
	}

	if !actor.IsStopped() {
		t.Error("Actor should be stopped after PostStop")
	}
}

func TestActorWithLifecycle_Receive(t *testing.T) {
	lifecycle := &mockLifecycle{}
	actor := NewActorWithLifecycle("/test", lifecycle)

	ctx := context.Background()
	msg := &TestMessage{Content: "test"}
	err := actor.Receive(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !lifecycle.receiveCalled {
		t.Error("Receive should have been called")
	}

	if lifecycle.receivedMessage != msg {
		t.Error("Received message should match")
	}
}

func TestNewActorWithErrorHandling(t *testing.T) {
	path := "/test-actor"
	lifecycle := &mockLifecycle{}
	errorHandler := &DefaultErrorHandler{}

	actor := NewActorWithErrorHandling(path, lifecycle, errorHandler)

	if actor == nil {
		t.Fatal("ActorWithErrorHandling should not be nil")
	}

	if actor.BaseActor == nil {
		t.Fatal("BaseActor should not be nil")
	}

	if actor.lifecycle != lifecycle {
		t.Fatal("Lifecycle should be set correctly")
	}

	if actor.errorHandler != errorHandler {
		t.Fatal("ErrorHandler should be set correctly")
	}
}

func TestNewActorWithErrorHandling_WithNilErrorHandler(t *testing.T) {
	path := "/test-actor"
	lifecycle := &mockLifecycle{}

	actor := NewActorWithErrorHandling(path, lifecycle, nil)

	if actor == nil {
		t.Fatal("ActorWithErrorHandling should not be nil")
	}

	if actor.errorHandler == nil {
		t.Fatal("ErrorHandler should not be nil")
	}

	// Should be a DefaultErrorHandler
	if _, ok := actor.errorHandler.(*DefaultErrorHandler); !ok {
		t.Fatal("ErrorHandler should be DefaultErrorHandler")
	}
}

func TestActorWithErrorHandling_Receive_WithError(t *testing.T) {
	lifecycle := &mockLifecycle{
		receiveError: errors.New("receive error"),
	}
	actor := NewActorWithErrorHandling("/test", lifecycle, &DefaultErrorHandler{})

	ctx := context.Background()
	msg := &TestMessage{Content: "test"}
	err := actor.Receive(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if !lifecycle.receiveCalled {
		t.Error("Receive should have been called")
	}

	if !actor.IsStopped() {
		t.Error("Actor should be stopped after error")
	}
}

func TestDefaultErrorHandler_HandleError(t *testing.T) {
	handler := &DefaultErrorHandler{}
	ctx := context.Background()
	originalErr := errors.New("original error")
	msg := &TestMessage{Content: "test"}

	err := handler.HandleError(ctx, originalErr, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if !errors.Is(err, originalErr) {
		t.Error("Expected wrapped error")
	}
}

func TestBaseActor_ConcurrentAccess(t *testing.T) {
	actor := NewBaseActor("/test")

	// Test concurrent state changes
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			defer func() { done <- true }()

			actor.SetState(domain.ActorStateRunning)
			actor.SetError(errors.New("test error"))
			actor.GetState()
			actor.GetError()
			actor.IsRunning()
			actor.IsStopped()
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify final state
	if actor.GetState() != domain.ActorStateRunning {
		t.Errorf("Expected state %v, got %v", domain.ActorStateRunning, actor.GetState())
	}

	if actor.GetError() == nil {
		t.Error("Expected error to be set")
	}
}
