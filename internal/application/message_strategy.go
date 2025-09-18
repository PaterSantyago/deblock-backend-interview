package application

import (
	"context"
	"fmt"

	"deblock-backend-interview/internal/domain"
)

// MessageHandler defines the interface for handling specific message types
type MessageHandler interface {
	// CanHandle returns true if this handler can handle the given message
	CanHandle(msg domain.Message) bool

	// Handle processes the message
	Handle(ctx context.Context, msg domain.Message) error
}

// MessageHandlerRegistry manages message handlers using Strategy pattern
type MessageHandlerRegistry struct {
	handlers []MessageHandler
}

// NewMessageHandlerRegistry creates a new message handler registry
func NewMessageHandlerRegistry() *MessageHandlerRegistry {
	return &MessageHandlerRegistry{
		handlers: make([]MessageHandler, 0),
	}
}

// Register adds a message handler to the registry
func (mhr *MessageHandlerRegistry) Register(handler MessageHandler) {
	mhr.handlers = append(mhr.handlers, handler)
}

// Handle processes a message using the appropriate handler
func (mhr *MessageHandlerRegistry) Handle(ctx context.Context, msg domain.Message) error {
	for _, handler := range mhr.handlers {
		if handler.CanHandle(msg) {
			return handler.Handle(ctx, msg)
		}
	}

	// No handler found
	return fmt.Errorf("no handler found for message type %T", msg)
}

// SystemMessageHandler handles system messages
type SystemMessageHandler struct{}

// CanHandle returns true for system messages
func (smh *SystemMessageHandler) CanHandle(msg domain.Message) bool {
	switch msg.(type) {
	case *domain.StopMessage, *domain.PoisonPillMessage, *domain.AskMessage:
		return true
	default:
		return false
	}
}

// Handle processes system messages
func (smh *SystemMessageHandler) Handle(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *domain.StopMessage:
		return fmt.Errorf("actor stopped by stop message")

	case *domain.PoisonPillMessage:
		return fmt.Errorf("actor stopped by poison pill")

	case *domain.AskMessage:
		return smh.handleAskMessage(ctx, m)

	default:
		return fmt.Errorf("unknown system message type: %T", msg)
	}
}

// handleAskMessage handles ask messages
func (smh *SystemMessageHandler) handleAskMessage(ctx context.Context, msg *domain.AskMessage) error {
	// This would need to be implemented by the specific actor
	// For now, return an error indicating it needs to be handled by the actor
	return fmt.Errorf("ask message needs to be handled by actor implementation")
}

// GenericMessageHandler handles generic messages
type GenericMessageHandler struct {
	handlerFunc func(ctx context.Context, msg domain.Message) error
}

// NewGenericMessageHandler creates a new generic message handler
func NewGenericMessageHandler(handlerFunc func(ctx context.Context, msg domain.Message) error) *GenericMessageHandler {
	return &GenericMessageHandler{
		handlerFunc: handlerFunc,
	}
}

// CanHandle returns true for all messages
func (gmh *GenericMessageHandler) CanHandle(msg domain.Message) bool {
	return true
}

// Handle processes the message using the handler function
func (gmh *GenericMessageHandler) Handle(ctx context.Context, msg domain.Message) error {
	return gmh.handlerFunc(ctx, msg)
}

// TypeBasedMessageHandler handles messages based on their type
type TypeBasedMessageHandler struct {
	handlers map[string]func(ctx context.Context, msg domain.Message) error
}

// NewTypeBasedMessageHandler creates a new type-based message handler
func NewTypeBasedMessageHandler() *TypeBasedMessageHandler {
	return &TypeBasedMessageHandler{
		handlers: make(map[string]func(ctx context.Context, msg domain.Message) error),
	}
}

// RegisterHandler registers a handler for a specific message type
func (tbmh *TypeBasedMessageHandler) RegisterHandler(msgType string, handler func(ctx context.Context, msg domain.Message) error) {
	tbmh.handlers[msgType] = handler
}

// CanHandle returns true if there's a handler for the message type
func (tbmh *TypeBasedMessageHandler) CanHandle(msg domain.Message) bool {
	msgType := fmt.Sprintf("%T", msg)
	_, exists := tbmh.handlers[msgType]
	return exists
}

// Handle processes the message using the registered handler
func (tbmh *TypeBasedMessageHandler) Handle(ctx context.Context, msg domain.Message) error {
	msgType := fmt.Sprintf("%T", msg)
	handler, exists := tbmh.handlers[msgType]
	if !exists {
		return fmt.Errorf("no handler registered for message type: %s", msgType)
	}

	return handler(ctx, msg)
}

// MessageHandlerBuilder provides a fluent interface for building message handlers
type MessageHandlerBuilder struct {
	registry *MessageHandlerRegistry
}

// NewMessageHandlerBuilder creates a new message handler builder
func NewMessageHandlerBuilder() *MessageHandlerBuilder {
	return &MessageHandlerBuilder{
		registry: NewMessageHandlerRegistry(),
	}
}

// WithSystemHandler adds a system message handler
func (mhb *MessageHandlerBuilder) WithSystemHandler() *MessageHandlerBuilder {
	mhb.registry.Register(&SystemMessageHandler{})
	return mhb
}

// WithTypeHandler adds a type-based handler
func (mhb *MessageHandlerBuilder) WithTypeHandler() *TypeBasedMessageHandler {
	handler := NewTypeBasedMessageHandler()
	mhb.registry.Register(handler)
	return handler
}

// WithGenericHandler adds a generic handler
func (mhb *MessageHandlerBuilder) WithGenericHandler(handlerFunc func(ctx context.Context, msg domain.Message) error) *MessageHandlerBuilder {
	mhb.registry.Register(NewGenericMessageHandler(handlerFunc))
	return mhb
}

// Build returns the configured message handler registry
func (mhb *MessageHandlerBuilder) Build() *MessageHandlerRegistry {
	return mhb.registry
}
