// Package mocks provides mock implementations for testing.
// This file contains actor reference mocks.
package mocks

import (
	"context"
	"fmt"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// ActorRefMock provides a mock implementation of the actor reference interface.
type ActorRefMock struct {
	path string

	// Call tracking
	TellCalls int
	AskCalls  int
	StopCalls int

	// Behavior control
	TellError   error
	AskError    error
	StopError   error
	AskResponse domain.Message

	// State tracking
	mu        sync.RWMutex
	isStopped bool
	messages  []domain.Message
}

// NewActorRefMock creates a new actor reference mock.
func NewActorRefMock(path string) *ActorRefMock {
	return &ActorRefMock{
		path:        path,
		messages:    make([]domain.Message, 0),
		AskResponse: &TestMessage{Content: "mock response"},
	}
}

// Tell sends a message asynchronously.
func (m *ActorRefMock) Tell(ctx context.Context, msg domain.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TellCalls++

	if m.isStopped {
		return fmt.Errorf("actor is stopped")
	}

	if m.TellError != nil {
		return m.TellError
	}

	m.messages = append(m.messages, msg)
	return nil
}

// Ask sends a message and waits for a response.
func (m *ActorRefMock) Ask(ctx context.Context, msg domain.Message) (domain.Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.AskCalls++

	if m.isStopped {
		return nil, fmt.Errorf("actor is stopped")
	}

	if m.AskError != nil {
		return nil, m.AskError
	}

	m.messages = append(m.messages, msg)
	return m.AskResponse, nil
}

// Path returns the actor path.
func (m *ActorRefMock) Path() string {
	return m.path
}

// Stop stops the actor.
func (m *ActorRefMock) Stop(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.StopCalls++

	if m.StopError != nil {
		return m.StopError
	}

	m.isStopped = true
	return nil
}

// IsStopped returns whether the actor is stopped.
func (m *ActorRefMock) IsStopped() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.isStopped
}

// GetMessages returns all received messages.
func (m *ActorRefMock) GetMessages() []domain.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make([]domain.Message, len(m.messages))
	copy(result, m.messages)
	return result
}

// GetMessageCount returns the number of received messages.
func (m *ActorRefMock) GetMessageCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.messages)
}

// ClearMessages clears all received messages.
func (m *ActorRefMock) ClearMessages() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.messages = m.messages[:0]
}

// SetTellError sets an error to return from Tell.
func (m *ActorRefMock) SetTellError(err error) {
	m.TellError = err
}

// SetAskError sets an error to return from Ask.
func (m *ActorRefMock) SetAskError(err error) {
	m.AskError = err
}

// SetStopError sets an error to return from Stop.
func (m *ActorRefMock) SetStopError(err error) {
	m.StopError = err
}

// SetAskResponse sets the response to return from Ask.
func (m *ActorRefMock) SetAskResponse(response domain.Message) {
	m.AskResponse = response
}

// GetCallCounts returns the number of calls made to each method.
func (m *ActorRefMock) GetCallCounts() (tell, ask, stop int) {
	return m.TellCalls, m.AskCalls, m.StopCalls
}

// ResetCallCounts resets all call counters.
func (m *ActorRefMock) ResetCallCounts() {
	m.TellCalls = 0
	m.AskCalls = 0
	m.StopCalls = 0
}

// Reset resets the mock to its initial state.
func (m *ActorRefMock) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TellCalls = 0
	m.AskCalls = 0
	m.StopCalls = 0
	m.TellError = nil
	m.AskError = nil
	m.StopError = nil
	m.isStopped = false
	m.messages = m.messages[:0]
	m.AskResponse = &TestMessage{Content: "mock response"}
}

// TestMessage is a simple test message implementation.
type TestMessage struct {
	Content string `json:"content"`
	Type    string `json:"type"`
}

// String returns the string representation of the message.
func (tm *TestMessage) String() string {
	return tm.Content
}

// GetType returns the message type.
func (tm *TestMessage) GetType() string {
	if tm.Type == "" {
		return "TestMessage"
	}
	return tm.Type
}
