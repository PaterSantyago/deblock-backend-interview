package application

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// messageRouter implements the MessageRouter interface
type messageRouter struct {
	handlers map[string]domain.MessageHandler
	mu       sync.RWMutex
}

// NewMessageRouter creates a new message router
func NewMessageRouter() domain.MessageRouter {
	return &messageRouter{
		handlers: make(map[string]domain.MessageHandler),
	}
}

// RegisterHandler registers a handler for a specific message type
func (mr *messageRouter) RegisterHandler(msgType string, handler domain.MessageHandler) {
	mr.mu.Lock()
	defer mr.mu.Unlock()

	mr.handlers[msgType] = handler
}

// Route routes a message to the appropriate handler
func (mr *messageRouter) Route(ctx context.Context, msg domain.Message) error {
	mr.mu.RLock()
	defer mr.mu.RUnlock()

	msgType := mr.getMessageType(msg)
	handler, exists := mr.handlers[msgType]

	if !exists {
		return fmt.Errorf("no handler registered for message type: %s", msgType)
	}

	return handler(ctx, msg)
}

// getMessageType extracts the message type from a message
func (mr *messageRouter) getMessageType(msg domain.Message) string {
	if msg == nil {
		return "nil"
	}

	// Get the type name
	t := reflect.TypeOf(msg)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	return t.Name()
}

// messageBus implements the MessageBus interface
type messageBus struct {
	subscribers map[string][]domain.MessageHandler
	mu          sync.RWMutex
}

// NewMessageBus creates a new message bus
func NewMessageBus() domain.MessageBus {
	return &messageBus{
		subscribers: make(map[string][]domain.MessageHandler),
	}
}

// Publish publishes a message to all subscribers
func (mb *messageBus) Publish(ctx context.Context, topic string, msg domain.Message) error {
	mb.mu.RLock()
	handlers := make([]domain.MessageHandler, len(mb.subscribers[topic]))
	copy(handlers, mb.subscribers[topic])
	mb.mu.RUnlock()

	// Execute handlers concurrently
	var wg sync.WaitGroup
	errChan := make(chan error, len(handlers))

	for _, handler := range handlers {
		wg.Add(1)
		go func(h domain.MessageHandler) {
			defer wg.Done()
			if err := h(ctx, msg); err != nil {
				errChan <- err
			}
		}(handler)
	}

	wg.Wait()
	close(errChan)

	// Collect errors
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("message bus errors: %v", errors)
	}

	return nil
}

// Subscribe subscribes to messages on a topic
func (mb *messageBus) Subscribe(ctx context.Context, topic string, handler domain.MessageHandler) error {
	mb.mu.Lock()
	defer mb.mu.Unlock()

	mb.subscribers[topic] = append(mb.subscribers[topic], handler)
	return nil
}

// Unsubscribe unsubscribes from a topic
func (mb *messageBus) Unsubscribe(ctx context.Context, topic string) error {
	mb.mu.Lock()
	defer mb.mu.Unlock()

	delete(mb.subscribers, topic)
	return nil
}

// EventBus provides a more sophisticated event bus with filtering
type EventBus struct {
	*messageBus
	filters map[string]func(domain.Message) bool
}

// SubscribeWithFilter subscribes to messages on a topic with a filter
func (eb *EventBus) SubscribeWithFilter(ctx context.Context, topic string, handler domain.MessageHandler, filter func(domain.Message) bool) error {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	// Create a filtered handler
	filteredHandler := func(ctx context.Context, msg domain.Message) error {
		if filter != nil && !filter(msg) {
			return nil // Skip this message
		}
		return handler(ctx, msg)
	}

	eb.subscribers[topic] = append(eb.subscribers[topic], filteredHandler)
	return nil
}

// PublishWithFilter publishes a message with a filter
func (eb *EventBus) PublishWithFilter(ctx context.Context, topic string, msg domain.Message, filter func(domain.Message) bool) error {
	eb.mu.RLock()
	handlers := make([]domain.MessageHandler, len(eb.subscribers[topic]))
	copy(handlers, eb.subscribers[topic])
	eb.mu.RUnlock()

	// Apply filter if provided
	if filter != nil && !filter(msg) {
		return nil // Message filtered out
	}

	// Execute handlers
	var wg sync.WaitGroup
	errChan := make(chan error, len(handlers))

	for _, handler := range handlers {
		wg.Add(1)
		go func(h domain.MessageHandler) {
			defer wg.Done()
			if err := h(ctx, msg); err != nil {
				errChan <- err
			}
		}(handler)
	}

	wg.Wait()
	close(errChan)

	// Collect errors
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("event bus errors: %v", errors)
	}

	return nil
}
