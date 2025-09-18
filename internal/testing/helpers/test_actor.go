// Package helpers provides test helper functions and utilities.
package helpers

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// TestActor is a simple actor implementation for testing.
type TestActor struct {
	name        string
	messages    []domain.Message
	mu          sync.RWMutex
	preStartErr error
	postStopErr error
	receiveErr  error
	shouldStop  bool
}

// NewTestActor creates a new test actor.
func NewTestActor(name string) *TestActor {
	return &TestActor{
		name:     name,
		messages: make([]domain.Message, 0),
	}
}

// Receive handles incoming messages.
func (ta *TestActor) Receive(ctx context.Context, msg domain.Message) error {
	ta.mu.Lock()
	defer ta.mu.Unlock()

	ta.messages = append(ta.messages, msg)

	// Check if we should return an error
	if ta.receiveErr != nil {
		return ta.receiveErr
	}

	// Check if we should stop
	if ta.shouldStop {
		return fmt.Errorf("actor %s stopping", ta.name)
	}

	return nil
}

// PreStart is called before the actor starts.
func (ta *TestActor) PreStart(ctx context.Context) error {
	return ta.preStartErr
}

// PostStop is called after the actor stops.
func (ta *TestActor) PostStop(ctx context.Context) error {
	return ta.postStopErr
}

// GetMessages returns all received messages.
func (ta *TestActor) GetMessages() []domain.Message {
	ta.mu.RLock()
	defer ta.mu.RUnlock()

	messages := make([]domain.Message, len(ta.messages))
	copy(messages, ta.messages)
	return messages
}

// GetMessageCount returns the number of received messages.
func (ta *TestActor) GetMessageCount() int {
	ta.mu.RLock()
	defer ta.mu.RUnlock()

	return len(ta.messages)
}

// SetPreStartError sets an error to return from PreStart.
func (ta *TestActor) SetPreStartError(err error) {
	ta.preStartErr = err
}

// SetPostStopError sets an error to return from PostStop.
func (ta *TestActor) SetPostStopError(err error) {
	ta.postStopErr = err
}

// SetReceiveError sets an error to return from Receive.
func (ta *TestActor) SetReceiveError(err error) {
	ta.receiveErr = err
}

// SetShouldStop sets whether the actor should stop.
func (ta *TestActor) SetShouldStop(shouldStop bool) {
	ta.shouldStop = shouldStop
}

// ClearMessages clears all received messages.
func (ta *TestActor) ClearMessages() {
	ta.mu.Lock()
	defer ta.mu.Unlock()

	ta.messages = ta.messages[:0]
}

// TestSupervisor is a test supervisor implementation.
type TestSupervisor struct {
	*TestActor
	children map[string]domain.ActorRef
	strategy domain.SupervisorStrategy
}

// NewTestSupervisor creates a new test supervisor.
func NewTestSupervisor(name string) *TestSupervisor {
	return &TestSupervisor{
		TestActor: NewTestActor(name),
		children:  make(map[string]domain.ActorRef),
		strategy:  domain.NewOneForOneStrategy(3, 10*time.Second),
	}
}

// AddChild adds a child actor.
func (ts *TestSupervisor) AddChild(name string, child domain.ActorRef) {
	ts.children[name] = child
}

// GetChild retrieves a child actor.
func (ts *TestSupervisor) GetChild(name string) (domain.ActorRef, bool) {
	child, exists := ts.children[name]
	return child, exists
}

// SetStrategy sets the supervisor strategy.
func (ts *TestSupervisor) SetStrategy(strategy domain.SupervisorStrategy) {
	ts.strategy = strategy
}

// GetStrategy returns the supervisor strategy.
func (ts *TestSupervisor) GetStrategy() domain.SupervisorStrategy {
	return ts.strategy
}

// TestMessage is a simple test message.
type TestMessage struct {
	Content string    `json:"content"`
	Time    time.Time `json:"time"`
	Type    string    `json:"type"`
}

// NewTestMessage creates a new test message.
func NewTestMessage(content string) *TestMessage {
	return &TestMessage{
		Content: content,
		Time:    time.Now(),
		Type:    "TestMessage",
	}
}

// String returns the string representation of the message.
func (tm *TestMessage) String() string {
	return tm.Content
}

// GetType returns the message type.
func (tm *TestMessage) GetType() string {
	return tm.Type
}

// TestActorSystem is a test actor system implementation.
type TestActorSystem struct {
	actors map[string]domain.ActorRef
	mu     sync.RWMutex
}

// NewTestActorSystem creates a new test actor system.
func NewTestActorSystem() *TestActorSystem {
	return &TestActorSystem{
		actors: make(map[string]domain.ActorRef),
	}
}

// Spawn creates a new actor.
func (tas *TestActorSystem) Spawn(ctx context.Context, name string, actor domain.Actor) (domain.ActorRef, error) {
	tas.mu.Lock()
	defer tas.mu.Unlock()

	if _, exists := tas.actors[name]; exists {
		return nil, fmt.Errorf("actor %s already exists", name)
	}

	// Create a simple test actor reference
	ref := &testActorRef{
		name:  name,
		actor: actor,
	}

	tas.actors[name] = ref
	return ref, nil
}

// GetActor retrieves an actor by name.
func (tas *TestActorSystem) GetActor(name string) (domain.ActorRef, bool) {
	tas.mu.RLock()
	defer tas.mu.RUnlock()

	actor, exists := tas.actors[name]
	return actor, exists
}

// Stop stops all actors.
func (tas *TestActorSystem) Stop(ctx context.Context) error {
	tas.mu.Lock()
	defer tas.mu.Unlock()

	tas.actors = make(map[string]domain.ActorRef)
	return nil
}

// Wait blocks until the system is stopped.
func (tas *TestActorSystem) Wait() error {
	return nil
}

// testActorRef is a simple test actor reference.
type testActorRef struct {
	name  string
	actor domain.Actor
}

// Tell sends a message asynchronously.
func (tar *testActorRef) Tell(ctx context.Context, msg domain.Message) error {
	return tar.actor.Receive(ctx, msg)
}

// Ask sends a message and waits for a response.
func (tar *testActorRef) Ask(ctx context.Context, msg domain.Message) (domain.Message, error) {
	// For testing, just call Receive and return the message
	if err := tar.actor.Receive(ctx, msg); err != nil {
		return nil, err
	}
	return msg, nil
}

// Path returns the actor path.
func (tar *testActorRef) Path() string {
	return "/" + tar.name
}

// Stop stops the actor.
func (tar *testActorRef) Stop(ctx context.Context) error {
	return tar.actor.PostStop(ctx)
}
