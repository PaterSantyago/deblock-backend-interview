package domain

import "context"

// Message represents a message sent between actors.
type Message interface{}

// Actor defines the interface that all actors must implement.
type Actor interface {
	// Receive handles incoming messages.
	Receive(ctx context.Context, msg Message) error

	// PreStart is called before the actor starts processing messages.
	PreStart(ctx context.Context) error

	// PostStop is called after the actor stops processing messages.
	PostStop(ctx context.Context) error
}

// ActorRef provides a reference to an actor for message sending.
type ActorRef interface {
	// Tell sends a message asynchronously (fire-and-forget).
	Tell(ctx context.Context, msg Message) error

	// Ask sends a message and waits for a response.
	Ask(ctx context.Context, msg Message) (Message, error)

	// Path returns the actor's path.
	Path() string

	// Stop stops the actor.
	Stop(ctx context.Context) error
}

// ActorSystem manages the lifecycle of actors.
type ActorSystem interface {
	// Start starts the actor system.
	Start(ctx context.Context) error

	// Spawn creates a new actor with the given name and implementation.
	Spawn(ctx context.Context, name string, actor Actor) (ActorRef, error)

	// GetActor retrieves an actor reference by path.
	GetActor(path string) (ActorRef, bool)

	// Stop stops all actors and shuts down the system.
	Stop(ctx context.Context) error

	// Wait blocks until the system is stopped.
	Wait() error
}
