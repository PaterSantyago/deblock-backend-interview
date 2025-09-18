package domain

import (
	"context"
	"testing"
)

func TestActorContext_AddChild(t *testing.T) {
	// Create mock actor refs
	self := &mockActorRef{path: "/parent"}
	parent := &mockActorRef{path: "/root"}
	child := &mockActorRef{path: "/parent/child"}

	ctx := NewActorContext(self, parent)

	// Add child
	ctx.AddChild("child", child)

	// Verify child was added
	retrieved, exists := ctx.GetChild("child")
	if !exists {
		t.Fatal("Child should exist")
	}
	if retrieved != child {
		t.Fatal("Retrieved child should match added child")
	}
}

func TestActorContext_RemoveChild(t *testing.T) {
	// Create mock actor refs
	self := &mockActorRef{path: "/parent"}
	parent := &mockActorRef{path: "/root"}
	child := &mockActorRef{path: "/parent/child"}

	ctx := NewActorContext(self, parent)

	// Add child
	ctx.AddChild("child", child)

	// Verify child exists
	_, exists := ctx.GetChild("child")
	if !exists {
		t.Fatal("Child should exist")
	}

	// Remove child
	ctx.RemoveChild("child")

	// Verify child was removed
	_, exists = ctx.GetChild("child")
	if exists {
		t.Fatal("Child should not exist after removal")
	}
}

func TestActorContext_SetSender(t *testing.T) {
	// Create mock actor refs
	self := &mockActorRef{path: "/actor"}
	parent := &mockActorRef{path: "/parent"}
	sender := &mockActorRef{path: "/sender"}

	ctx := NewActorContext(self, parent)

	// Set sender
	ctx.SetSender(sender)

	// Verify sender was set
	retrieved := ctx.GetSender()
	if retrieved != sender {
		t.Fatal("Retrieved sender should match set sender")
	}
}

func TestActorContext_Concurrency(t *testing.T) {
	// Create mock actor refs
	self := &mockActorRef{path: "/actor"}
	parent := &mockActorRef{path: "/parent"}

	ctx := NewActorContext(self, parent)

	// Test concurrent access
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(i int) {
			child := &mockActorRef{path: "/child" + string(rune(i))}
			ctx.AddChild("child"+string(rune(i)), child)
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all children were added
	for i := 0; i < 10; i++ {
		_, exists := ctx.GetChild("child" + string(rune(i)))
		if !exists {
			t.Fatal("Child should exist after concurrent addition")
		}
	}
}

// Mock actor reference for testing
type mockActorRef struct {
	path string
}

func (m *mockActorRef) Tell(ctx context.Context, msg Message) error {
	return nil
}

func (m *mockActorRef) Ask(ctx context.Context, msg Message) (Message, error) {
	return nil, nil
}

func (m *mockActorRef) Path() string {
	return m.path
}

func (m *mockActorRef) Stop(ctx context.Context) error {
	return nil
}
