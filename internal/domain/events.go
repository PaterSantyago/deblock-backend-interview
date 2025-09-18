package domain

import "context"

// TransactionEvent represents a transaction event.
type TransactionEvent struct {
	Type        string       `json:"type"`
	Transaction *Transaction `json:"transaction"`
	Block       *Block       `json:"block,omitempty"`
	Timestamp   int64        `json:"timestamp"`
}

// BlockEvent represents a block event.
type BlockEvent struct {
	Type      string `json:"type"`
	Block     *Block `json:"block"`
	Timestamp int64  `json:"timestamp"`
}

// ErrorEvent represents an error event.
type ErrorEvent struct {
	Type      string `json:"type"`
	Error     string `json:"error"`
	Component string `json:"component"`
	Timestamp int64  `json:"timestamp"`
}

// EventBus defines the interface for event publishing.
type EventBus interface {
	// PublishTransactionEvent publishes a transaction event.
	PublishTransactionEvent(ctx context.Context, event *TransactionEvent) error

	// PublishBlockEvent publishes a block event.
	PublishBlockEvent(ctx context.Context, event *BlockEvent) error

	// PublishErrorEvent publishes an error event.
	PublishErrorEvent(ctx context.Context, event *ErrorEvent) error

	// SubscribeToTransactionEvents subscribes to transaction events.
	SubscribeToTransactionEvents(handler func(context.Context, *TransactionEvent) error)

	// SubscribeToBlockEvents subscribes to block events.
	SubscribeToBlockEvents(handler func(context.Context, *BlockEvent) error)

	// SubscribeToErrorEvents subscribes to error events.
	SubscribeToErrorEvents(handler func(context.Context, *ErrorEvent) error)
}

// KafkaError represents a Kafka-specific error.
type KafkaError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error implements the error interface.
func (e *KafkaError) Error() string {
	return e.Message
}
