package application

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// GracefulShutdown manages graceful shutdown of the actor system
type GracefulShutdown struct {
	system          *actorSystem
	shutdownTimeout time.Duration
	shutdownSteps   []ShutdownStep
	mu              sync.RWMutex
}

// ShutdownStep represents a step in the shutdown process
type ShutdownStep struct {
	Name        string
	Execute     func(ctx context.Context) error
	Timeout     time.Duration
	Required    bool
	Description string
}

// NewGracefulShutdown creates a new graceful shutdown manager
func NewGracefulShutdown(system *actorSystem, timeout time.Duration) *GracefulShutdown {
	gs := &GracefulShutdown{
		system:          system,
		shutdownTimeout: timeout,
		shutdownSteps:   make([]ShutdownStep, 0),
	}

	// Add default shutdown steps
	gs.addDefaultSteps()

	return gs
}

// addDefaultSteps adds default shutdown steps
func (gs *GracefulShutdown) addDefaultSteps() {
	gs.AddStep(ShutdownStep{
		Name:        "stop_accepting_new_actors",
		Execute:     gs.stopAcceptingNewActors,
		Timeout:     5 * time.Second,
		Required:    true,
		Description: "Stop accepting new actor spawns",
	})

	gs.AddStep(ShutdownStep{
		Name:        "drain_actor_mailboxes",
		Execute:     gs.drainActorMailboxes,
		Timeout:     10 * time.Second,
		Required:    false,
		Description: "Drain remaining messages from actor mailboxes",
	})

	gs.AddStep(ShutdownStep{
		Name:        "stop_actors",
		Execute:     gs.stopActors,
		Timeout:     15 * time.Second,
		Required:    true,
		Description: "Stop all running actors",
	})

	gs.AddStep(ShutdownStep{
		Name:        "cleanup_resources",
		Execute:     gs.cleanupResources,
		Timeout:     5 * time.Second,
		Required:    false,
		Description: "Clean up system resources",
	})
}

// AddStep adds a shutdown step
func (gs *GracefulShutdown) AddStep(step ShutdownStep) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	gs.shutdownSteps = append(gs.shutdownSteps, step)
}

// Shutdown performs graceful shutdown
func (gs *GracefulShutdown) Shutdown(ctx context.Context) error {
	gs.mu.RLock()
	steps := make([]ShutdownStep, len(gs.shutdownSteps))
	copy(steps, gs.shutdownSteps)
	gs.mu.RUnlock()

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx, gs.shutdownTimeout)
	defer cancel()

	// Execute shutdown steps
	for i, step := range steps {
		if err := gs.executeStep(shutdownCtx, step, i+1, len(steps)); err != nil {
			if step.Required {
				return fmt.Errorf("required shutdown step %s failed: %w", step.Name, err)
			}
			// Log non-required step failures but continue
		}
	}

	return nil
}

// executeStep executes a single shutdown step
func (gs *GracefulShutdown) executeStep(ctx context.Context, step ShutdownStep, stepNum, totalSteps int) error {
	// Create step context with timeout
	stepCtx, cancel := context.WithTimeout(ctx, step.Timeout)
	defer cancel()

	// Execute the step
	err := step.Execute(stepCtx)
	if err != nil {
		return fmt.Errorf("step %d/%d (%s) failed: %w", stepNum, totalSteps, step.Name, err)
	}

	return nil
}

// stopAcceptingNewActors stops accepting new actor spawns
func (gs *GracefulShutdown) stopAcceptingNewActors(ctx context.Context) error {
	gs.system.mu.Lock()
	defer gs.system.mu.Unlock()

	gs.system.stopped = true
	return nil
}

// drainActorMailboxes drains remaining messages from actor mailboxes
func (gs *GracefulShutdown) drainActorMailboxes(ctx context.Context) error {
	gs.system.mu.RLock()
	actors := make([]*actorRef, 0, len(gs.system.actors))
	for _, actor := range gs.system.actors {
		actors = append(actors, actor)
	}
	gs.system.mu.RUnlock()

	// Process remaining messages in mailboxes
	for _, actor := range actors {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Try to process one message from each actor's mailbox
			select {
			case msg := <-actor.mailbox:
				// Process the message
				actor.handleMessage(ctx, msg)
			default:
				// No messages in mailbox
			}
		}
	}

	return nil
}

// stopActors stops all running actors
func (gs *GracefulShutdown) stopActors(ctx context.Context) error {
	gs.system.mu.RLock()
	actors := make([]*actorRef, 0, len(gs.system.actors))
	for _, actor := range gs.system.actors {
		actors = append(actors, actor)
	}
	gs.system.mu.RUnlock()

	// Stop all actors concurrently
	var wg sync.WaitGroup
	errChan := make(chan error, len(actors))

	for _, actor := range actors {
		wg.Add(1)
		go func(a *actorRef) {
			defer wg.Done()
			if err := a.Stop(ctx); err != nil {
				errChan <- fmt.Errorf("failed to stop actor %s: %w", a.Path(), err)
			}
		}(actor)
	}

	wg.Wait()
	close(errChan)

	// Collect errors
	var errors []error
	for err := range errChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to stop %d actors: %v", len(errors), errors)
	}

	return nil
}

// cleanupResources cleans up system resources
func (gs *GracefulShutdown) cleanupResources(ctx context.Context) error {
	// Cancel the system context
	gs.system.cancel()

	// Clear actors map
	gs.system.mu.Lock()
	gs.system.actors = make(map[string]*actorRef)
	gs.system.mu.Unlock()

	return nil
}

// ShutdownManager provides a higher-level shutdown management interface
type ShutdownManager struct {
	gracefulShutdown *GracefulShutdown
	shutdownCh       chan struct{}
	mu               sync.RWMutex
	shuttingDown     bool
}

// NewShutdownManager creates a new shutdown manager
func NewShutdownManager(system *actorSystem, timeout time.Duration) *ShutdownManager {
	return &ShutdownManager{
		gracefulShutdown: NewGracefulShutdown(system, timeout),
		shutdownCh:       make(chan struct{}),
		shuttingDown:     false,
	}
}

// Shutdown initiates graceful shutdown
func (sm *ShutdownManager) Shutdown(ctx context.Context) error {
	sm.mu.Lock()
	if sm.shuttingDown {
		sm.mu.Unlock()
		return fmt.Errorf("shutdown already in progress")
	}
	sm.shuttingDown = true
	sm.mu.Unlock()

	// Perform graceful shutdown
	err := sm.gracefulShutdown.Shutdown(ctx)

	// Signal shutdown complete
	close(sm.shutdownCh)

	return err
}

// IsShuttingDown returns true if shutdown is in progress
func (sm *ShutdownManager) IsShuttingDown() bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.shuttingDown
}

// WaitForShutdown blocks until shutdown is complete
func (sm *ShutdownManager) WaitForShutdown() {
	<-sm.shutdownCh
}

// AddShutdownStep adds a custom shutdown step
func (sm *ShutdownManager) AddShutdownStep(step ShutdownStep) {
	sm.gracefulShutdown.AddStep(step)
}

// GetShutdownSteps returns all shutdown steps
func (sm *ShutdownManager) GetShutdownSteps() []ShutdownStep {
	sm.gracefulShutdown.mu.RLock()
	defer sm.gracefulShutdown.mu.RUnlock()

	steps := make([]ShutdownStep, len(sm.gracefulShutdown.shutdownSteps))
	copy(steps, sm.gracefulShutdown.shutdownSteps)
	return steps
}
