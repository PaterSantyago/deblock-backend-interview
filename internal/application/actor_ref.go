package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// actorRef implements the ActorRef interface
type actorRef struct {
	*BaseActor
	actor   domain.Actor
	system  *actorSystem
	mailbox chan domain.Message
	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.RWMutex
}

// Tell sends a message asynchronously (fire-and-forget)
func (ar *actorRef) Tell(ctx context.Context, msg domain.Message) error {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	if !ar.IsRunning() {
		return fmt.Errorf("actor %s is not running", ar.Path())
	}

	select {
	case ar.mailbox <- msg:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("actor %s mailbox is full", ar.Path())
	}
}

// Ask sends a message and waits for a response
func (ar *actorRef) Ask(ctx context.Context, msg domain.Message) (domain.Message, error) {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	if !ar.IsRunning() {
		return nil, fmt.Errorf("actor %s is not running", ar.Path())
	}

	// Create a channel for the response
	replyChan := make(chan domain.Message, 1)

	// Wrap the message with reply information
	askMsg := &domain.AskMessage{
		Message:   msg,
		ReplyChan: replyChan,
		Timeout:   30 * time.Second, // Default timeout
	}

	// Send the ask message
	select {
	case ar.mailbox <- askMsg:
		// Message sent successfully
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, fmt.Errorf("actor %s mailbox is full", ar.Path())
	}

	// Wait for response
	select {
	case response := <-replyChan:
		return response, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(askMsg.Timeout):
		return nil, fmt.Errorf("ask timeout for actor %s", ar.Path())
	}
}

// Path returns the actor's path
func (ar *actorRef) Path() string {
	return ar.BaseActor.GetInfo().Path
}

// Stop stops the actor
func (ar *actorRef) Stop(ctx context.Context) error {
	ar.mu.Lock()
	defer ar.mu.Unlock()

	if ar.IsStopped() {
		return nil // Already stopped
	}

	ar.SetState(domain.ActorStateStopping)

	// Send stop message
	select {
	case ar.mailbox <- &domain.StopMessage{}:
		// Message sent
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Mailbox might be full, but we'll still try to stop
	}

	// Cancel the actor's context
	if ar.cancel != nil {
		ar.cancel()
	}

	return nil
}

// run is the main actor loop
func (ar *actorRef) run(ctx context.Context) {
	defer func() {
		ar.MarkStopped()

		// Call PostStop
		if err := ar.actor.PostStop(ctx); err != nil {
			ar.SetError(err)
		}

		// Remove from system
		ar.system.removeActor(ar.Path())

		ar.system.wg.Done()
	}()

	for {
		select {
		case msg := <-ar.mailbox:
			// Handle the message
			if err := ar.handleMessage(ctx, msg); err != nil {
				ar.MarkFailed(err)
				return
			}

		case <-ctx.Done():
			// Context cancelled, stop the actor
			return
		}
	}
}

// handleMessage handles a single message
func (ar *actorRef) handleMessage(ctx context.Context, msg domain.Message) error {
	// Handle system messages
	switch m := msg.(type) {
	case *domain.StopMessage:
		return fmt.Errorf("actor stopped by stop message")

	case *domain.PoisonPillMessage:
		return fmt.Errorf("actor stopped by poison pill")

	case *domain.AskMessage:
		// Handle ask pattern
		err := ar.actor.Receive(ctx, m.Message)
		if err != nil {
			// Send error response
			select {
			case m.ReplyChan <- &domain.ResponseMessage{Error: err}:
			case <-time.After(1 * time.Second):
				// Timeout sending response
			}
			return err
		}

		// Send success response
		select {
		case m.ReplyChan <- &domain.ResponseMessage{Message: m.Message}:
		case <-time.After(1 * time.Second):
			// Timeout sending response
		}
		return nil

	default:
		// Handle regular messages
		return ar.actor.Receive(ctx, msg)
	}
}

// stop stops the actor (internal method)
func (ar *actorRef) stop() {
	ar.mu.Lock()
	defer ar.mu.Unlock()

	if ar.cancel != nil {
		ar.cancel()
	}
}

// getState returns the current state of the actor
func (ar *actorRef) getState() domain.ActorState {
	return ar.GetState()
}

// getInfo returns the actor information
func (ar *actorRef) getInfo() *domain.ActorInfo {
	return ar.GetInfo()
}
