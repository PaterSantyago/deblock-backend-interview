package domain

import "context"

// MessageHandler defines a function that handles a specific message type.
type MessageHandler func(ctx context.Context, msg Message) error

// MessageRouter routes messages to appropriate handlers.
type MessageRouter interface {
	// RegisterHandler registers a handler for a specific message type.
	RegisterHandler(msgType string, handler MessageHandler)

	// Route routes a message to the appropriate handler.
	Route(ctx context.Context, msg Message) error
}

// MessageBus provides a way to publish and subscribe to messages.
type MessageBus interface {
	// Publish publishes a message to all subscribers.
	Publish(ctx context.Context, topic string, msg Message) error

	// Subscribe subscribes to messages on a topic.
	Subscribe(ctx context.Context, topic string, handler MessageHandler) error

	// Unsubscribe unsubscribes from a topic.
	Unsubscribe(ctx context.Context, topic string) error
}
