package application

import (
	"context"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewMessageHandlerRegistry(t *testing.T) {
	registry := NewMessageHandlerRegistry()

	if registry == nil {
		t.Fatal("MessageHandlerRegistry should not be nil")
	}

	if registry.handlers == nil {
		t.Fatal("Handlers slice should be initialized")
	}

	if len(registry.handlers) != 0 {
		t.Errorf("Expected empty handlers slice, got %d handlers", len(registry.handlers))
	}
}

func TestMessageHandlerRegistry_Register(t *testing.T) {
	registry := NewMessageHandlerRegistry()
	handler := &MockMessageHandler{}

	registry.Register(handler)

	if len(registry.handlers) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(registry.handlers))
	}

	if registry.handlers[0] != handler {
		t.Error("Handler should be registered correctly")
	}
}

func TestMessageHandlerRegistry_Handle_WithHandler(t *testing.T) {
	registry := NewMessageHandlerRegistry()
	handler := &MockMessageHandler{
		canHandle: true,
		handleErr: nil,
	}
	registry.Register(handler)

	ctx := context.Background()
	msg := &TestMessage{Content: "test"}

	err := registry.Handle(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !handler.handleCalled {
		t.Error("Handle should have been called")
	}
}

func TestMessageHandlerRegistry_Handle_NoHandler(t *testing.T) {
	registry := NewMessageHandlerRegistry()

	ctx := context.Background()
	msg := &TestMessage{Content: "test"}

	err := registry.Handle(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	expectedError := "no handler found for message type"
	if err.Error()[:len(expectedError)] != expectedError {
		t.Errorf("Expected error starting with '%s', got %v", expectedError, err)
	}
}

func TestMessageHandlerRegistry_Handle_MultipleHandlers(t *testing.T) {
	registry := NewMessageHandlerRegistry()

	// First handler that can't handle
	handler1 := &MockMessageHandler{
		canHandle: false,
	}
	registry.Register(handler1)

	// Second handler that can handle
	handler2 := &MockMessageHandler{
		canHandle: true,
		handleErr: nil,
	}
	registry.Register(handler2)

	ctx := context.Background()
	msg := &TestMessage{Content: "test"}

	err := registry.Handle(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if handler1.handleCalled {
		t.Error("First handler should not have been called")
	}

	if !handler2.handleCalled {
		t.Error("Second handler should have been called")
	}
}

func TestSystemMessageHandler_CanHandle(t *testing.T) {
	handler := &SystemMessageHandler{}

	// Test system messages
	stopMsg := &domain.StopMessage{}
	if !handler.CanHandle(stopMsg) {
		t.Error("Should handle StopMessage")
	}

	poisonMsg := &domain.PoisonPillMessage{}
	if !handler.CanHandle(poisonMsg) {
		t.Error("Should handle PoisonPillMessage")
	}

	askMsg := &domain.AskMessage{Message: &TestMessage{Content: "test"}}
	if !handler.CanHandle(askMsg) {
		t.Error("Should handle AskMessage")
	}

	// Test non-system messages
	testMsg := &TestMessage{Content: "test"}
	if handler.CanHandle(testMsg) {
		t.Error("Should not handle TestMessage")
	}
}

func TestSystemMessageHandler_Handle_StopMessage(t *testing.T) {
	handler := &SystemMessageHandler{}
	ctx := context.Background()
	msg := &domain.StopMessage{}

	err := handler.Handle(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	expectedError := "actor stopped by stop message"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestSystemMessageHandler_Handle_PoisonPillMessage(t *testing.T) {
	handler := &SystemMessageHandler{}
	ctx := context.Background()
	msg := &domain.PoisonPillMessage{}

	err := handler.Handle(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	expectedError := "actor stopped by poison pill"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestSystemMessageHandler_Handle_AskMessage(t *testing.T) {
	handler := &SystemMessageHandler{}
	ctx := context.Background()
	msg := &domain.AskMessage{Message: &TestMessage{Content: "test"}}

	err := handler.Handle(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	expectedError := "ask message needs to be handled by actor implementation"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestNewGenericMessageHandler(t *testing.T) {
	handlerFunc := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	handler := NewGenericMessageHandler(handlerFunc)

	if handler == nil {
		t.Fatal("GenericMessageHandler should not be nil")
	}

	if handler.handlerFunc == nil {
		t.Fatal("Handler function should not be nil")
	}
}

func TestGenericMessageHandler_CanHandle(t *testing.T) {
	handler := NewGenericMessageHandler(func(ctx context.Context, msg domain.Message) error {
		return nil
	})

	// Should handle all messages
	msg := &TestMessage{Content: "test"}
	if !handler.CanHandle(msg) {
		t.Error("Should handle all messages")
	}
}

func TestGenericMessageHandler_Handle(t *testing.T) {
	handled := false
	handlerFunc := func(ctx context.Context, msg domain.Message) error {
		handled = true
		return nil
	}

	handler := NewGenericMessageHandler(handlerFunc)
	ctx := context.Background()
	msg := &TestMessage{Content: "test"}

	err := handler.Handle(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !handled {
		t.Error("Handler function should have been called")
	}
}

func TestNewTypeBasedMessageHandler(t *testing.T) {
	handler := NewTypeBasedMessageHandler()

	if handler == nil {
		t.Fatal("TypeBasedMessageHandler should not be nil")
	}

	if handler.handlers == nil {
		t.Fatal("Handlers map should be initialized")
	}

	if len(handler.handlers) != 0 {
		t.Errorf("Expected empty handlers map, got %d handlers", len(handler.handlers))
	}
}

func TestTypeBasedMessageHandler_RegisterHandler(t *testing.T) {
	handler := NewTypeBasedMessageHandler()
	handlerFunc := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	handler.RegisterHandler("TestMessage", handlerFunc)

	if len(handler.handlers) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(handler.handlers))
	}

	if handler.handlers["TestMessage"] == nil {
		t.Error("Handler should be registered")
	}
}

func TestTypeBasedMessageHandler_CanHandle(t *testing.T) {
	handler := NewTypeBasedMessageHandler()
	handlerFunc := func(ctx context.Context, msg domain.Message) error {
		return nil
	}
	handler.RegisterHandler("*application.TestMessage", handlerFunc)

	// Test with registered message type
	msg := &TestMessage{Content: "test"}
	if !handler.CanHandle(msg) {
		t.Error("Should handle registered message type")
	}

	// Test with unregistered message type
	unregisteredMsg := &domain.StopMessage{}
	if handler.CanHandle(unregisteredMsg) {
		t.Error("Should not handle unregistered message type")
	}
}

func TestTypeBasedMessageHandler_Handle_RegisteredType(t *testing.T) {
	handler := NewTypeBasedMessageHandler()
	handled := false
	handlerFunc := func(ctx context.Context, msg domain.Message) error {
		handled = true
		return nil
	}
	handler.RegisterHandler("*application.TestMessage", handlerFunc)

	ctx := context.Background()
	msg := &TestMessage{Content: "test"}

	err := handler.Handle(ctx, msg)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !handled {
		t.Error("Handler function should have been called")
	}
}

func TestTypeBasedMessageHandler_Handle_UnregisteredType(t *testing.T) {
	handler := NewTypeBasedMessageHandler()

	ctx := context.Background()
	msg := &TestMessage{Content: "test"}

	err := handler.Handle(ctx, msg)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	expectedError := "no handler registered for message type"
	if err.Error()[:len(expectedError)] != expectedError {
		t.Errorf("Expected error starting with '%s', got %v", expectedError, err)
	}
}

func TestNewMessageHandlerBuilder(t *testing.T) {
	builder := NewMessageHandlerBuilder()

	if builder == nil {
		t.Fatal("MessageHandlerBuilder should not be nil")
	}

	if builder.registry == nil {
		t.Fatal("Registry should not be nil")
	}
}

func TestMessageHandlerBuilder_WithSystemHandler(t *testing.T) {
	builder := NewMessageHandlerBuilder()

	result := builder.WithSystemHandler()

	if result != builder {
		t.Error("Should return self for chaining")
	}

	if len(builder.registry.handlers) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(builder.registry.handlers))
	}

	if _, ok := builder.registry.handlers[0].(*SystemMessageHandler); !ok {
		t.Error("Should register SystemMessageHandler")
	}
}

func TestMessageHandlerBuilder_WithTypeHandler(t *testing.T) {
	builder := NewMessageHandlerBuilder()

	handler := builder.WithTypeHandler()

	if handler == nil {
		t.Fatal("TypeBasedMessageHandler should not be nil")
	}

	if len(builder.registry.handlers) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(builder.registry.handlers))
	}

	if builder.registry.handlers[0] != handler {
		t.Error("Should register the returned handler")
	}
}

func TestMessageHandlerBuilder_WithGenericHandler(t *testing.T) {
	builder := NewMessageHandlerBuilder()
	handlerFunc := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	result := builder.WithGenericHandler(handlerFunc)

	if result != builder {
		t.Error("Should return self for chaining")
	}

	if len(builder.registry.handlers) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(builder.registry.handlers))
	}

	if _, ok := builder.registry.handlers[0].(*GenericMessageHandler); !ok {
		t.Error("Should register GenericMessageHandler")
	}
}

func TestMessageHandlerBuilder_Build(t *testing.T) {
	builder := NewMessageHandlerBuilder()
	builder.WithSystemHandler()

	registry := builder.Build()

	if registry == nil {
		t.Fatal("Registry should not be nil")
	}

	if len(registry.handlers) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(registry.handlers))
	}
}

func TestMessageHandlerBuilder_Chaining(t *testing.T) {
	builder := NewMessageHandlerBuilder()
	handlerFunc := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	registry := builder.
		WithSystemHandler().
		WithGenericHandler(handlerFunc).
		Build()

	if len(registry.handlers) != 2 {
		t.Errorf("Expected 2 handlers, got %d", len(registry.handlers))
	}
}

// MockMessageHandler for testing
type MockMessageHandler struct {
	canHandle    bool
	handleErr    error
	handleCalled bool
}

func (mmh *MockMessageHandler) CanHandle(msg domain.Message) bool {
	return mmh.canHandle
}

func (mmh *MockMessageHandler) Handle(ctx context.Context, msg domain.Message) error {
	mmh.handleCalled = true
	return mmh.handleErr
}
