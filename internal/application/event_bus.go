package application

import (
	"context"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// eventBus implements the EventBus interface
type eventBus struct {
	transactionSubscribers []func(context.Context, *domain.TransactionEvent) error
	blockSubscribers       []func(context.Context, *domain.BlockEvent) error
	errorSubscribers       []func(context.Context, *domain.ErrorEvent) error
	mu                     sync.RWMutex
}

// Ensure eventBus implements domain.EventBus
var _ domain.EventBus = (*eventBus)(nil)

// NewEventBus creates a new event bus
func NewEventBus() domain.EventBus {
	return &eventBus{
		transactionSubscribers: make([]func(context.Context, *domain.TransactionEvent) error, 0),
		blockSubscribers:       make([]func(context.Context, *domain.BlockEvent) error, 0),
		errorSubscribers:       make([]func(context.Context, *domain.ErrorEvent) error, 0),
	}
}

// PublishTransactionEvent publishes a transaction event
func (eb *eventBus) PublishTransactionEvent(ctx context.Context, event *domain.TransactionEvent) error {
	eb.mu.RLock()
	subscribers := make([]func(context.Context, *domain.TransactionEvent) error, len(eb.transactionSubscribers))
	copy(subscribers, eb.transactionSubscribers)
	eb.mu.RUnlock()

	for _, subscriber := range subscribers {
		go func(sub func(context.Context, *domain.TransactionEvent) error) {
			sub(ctx, event)
		}(subscriber)
	}

	return nil
}

// PublishBlockEvent publishes a block event
func (eb *eventBus) PublishBlockEvent(ctx context.Context, event *domain.BlockEvent) error {
	eb.mu.RLock()
	subscribers := make([]func(context.Context, *domain.BlockEvent) error, len(eb.blockSubscribers))
	copy(subscribers, eb.blockSubscribers)
	eb.mu.RUnlock()

	for _, subscriber := range subscribers {
		go func(sub func(context.Context, *domain.BlockEvent) error) {
			sub(ctx, event)
		}(subscriber)
	}

	return nil
}

// PublishErrorEvent publishes an error event
func (eb *eventBus) PublishErrorEvent(ctx context.Context, event *domain.ErrorEvent) error {
	eb.mu.RLock()
	subscribers := make([]func(context.Context, *domain.ErrorEvent) error, len(eb.errorSubscribers))
	copy(subscribers, eb.errorSubscribers)
	eb.mu.RUnlock()

	for _, subscriber := range subscribers {
		go func(sub func(context.Context, *domain.ErrorEvent) error) {
			sub(ctx, event)
		}(subscriber)
	}

	return nil
}

// SubscribeToTransactionEvents subscribes to transaction events
func (eb *eventBus) SubscribeToTransactionEvents(handler func(context.Context, *domain.TransactionEvent) error) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.transactionSubscribers = append(eb.transactionSubscribers, handler)
}

// SubscribeToBlockEvents subscribes to block events
func (eb *eventBus) SubscribeToBlockEvents(handler func(context.Context, *domain.BlockEvent) error) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.blockSubscribers = append(eb.blockSubscribers, handler)
}

// SubscribeToErrorEvents subscribes to error events
func (eb *eventBus) SubscribeToErrorEvents(handler func(context.Context, *domain.ErrorEvent) error) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.errorSubscribers = append(eb.errorSubscribers, handler)
}
