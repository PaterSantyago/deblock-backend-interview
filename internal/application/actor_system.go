package application

import (
	"context"
	"fmt"
	"path"
	"strings"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// actorSystem implements the ActorSystem interface
type actorSystem struct {
	name        string
	actors      map[string]*actorRef
	mu          sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	rootActor   *actorRef
	shutdownCh  chan struct{}
	started     bool
	stopped     bool
	startupTime time.Time
}

// NewActorSystem creates a new actor system
func NewActorSystem(name string) domain.ActorSystem {
	ctx, cancel := context.WithCancel(context.Background())

	return &actorSystem{
		name:       name,
		actors:     make(map[string]*actorRef),
		ctx:        ctx,
		cancel:     cancel,
		shutdownCh: make(chan struct{}),
		started:    false,
		stopped:    false,
	}
}

// Spawn creates a new actor with the given name and implementation
func (as *actorSystem) Spawn(ctx context.Context, name string, actor domain.Actor) (domain.ActorRef, error) {
	as.mu.Lock()
	defer as.mu.Unlock()

	if as.stopped {
		return nil, fmt.Errorf("actor system is stopped")
	}

	// Generate unique path
	actorPath := as.generatePath(name)

	// Check if actor already exists
	if _, exists := as.actors[actorPath]; exists {
		return nil, fmt.Errorf("actor with path %s already exists", actorPath)
	}

	// Create actor reference
	ref := &actorRef{
		BaseActor: NewBaseActor(actorPath),
		actor:     actor,
		system:    as,
		mailbox:   make(chan domain.Message, 1000), // Buffered channel for mailbox
		ctx:       as.ctx,
		cancel:    nil, // Will be set when started
	}

	// Store actor reference
	as.actors[actorPath] = ref

	// Start actor if system is already started
	if as.started {
		if err := as.startActor(ref); err != nil {
			delete(as.actors, actorPath)
			return nil, fmt.Errorf("failed to start actor: %w", err)
		}
	}

	return ref, nil
}

// GetActor retrieves an actor reference by path
func (as *actorSystem) GetActor(path string) (domain.ActorRef, bool) {
	as.mu.RLock()
	defer as.mu.RUnlock()

	ref, exists := as.actors[path]
	return ref, exists
}

// Stop stops all actors and shuts down the system
func (as *actorSystem) Stop(ctx context.Context) error {
	as.mu.Lock()
	defer as.mu.Unlock()

	if as.stopped {
		return nil
	}

	as.stopped = true
	as.cancel()

	// Stop all actors
	for _, ref := range as.actors {
		ref.stop()
	}

	close(as.shutdownCh)
	return nil
}

// Wait blocks until the system is stopped
func (as *actorSystem) Wait() error {
	<-as.shutdownCh
	as.wg.Wait()
	return nil
}

// Start starts the actor system
func (as *actorSystem) Start(ctx context.Context) error {
	as.mu.Lock()
	defer as.mu.Unlock()

	if as.started {
		return fmt.Errorf("actor system already started")
	}

	as.started = true
	as.startupTime = time.Now()

	// Start all existing actors
	for _, ref := range as.actors {
		if err := as.startActor(ref); err != nil {
			as.stopped = true
			as.cancel()
			return fmt.Errorf("failed to start actor %s: %w", ref.Path(), err)
		}
	}

	return nil
}

// generatePath generates a unique path for an actor
func (as *actorSystem) generatePath(name string) string {
	if as.rootActor == nil {
		return "/" + name
	}
	return path.Join(as.rootActor.Path(), name)
}

// startActor starts an individual actor
func (as *actorSystem) startActor(ref *actorRef) error {
	ref.mu.Lock()
	defer ref.mu.Unlock()

	if ref.state != domain.ActorStateCreated {
		return fmt.Errorf("actor %s is not in created state", ref.Path())
	}

	ref.state = domain.ActorStateStarting
	ref.info.State = domain.ActorStateStarting

	// Create context for this actor
	actorCtx, cancel := context.WithCancel(as.ctx)
	ref.cancel = cancel

	// Start actor goroutine
	as.wg.Add(1)
	go ref.run(actorCtx)

	// Call PreStart
	if err := ref.actor.PreStart(actorCtx); err != nil {
		ref.state = domain.ActorStateFailed
		ref.info.State = domain.ActorStateFailed
		ref.info.Error = err
		cancel()
		as.wg.Done()
		return fmt.Errorf("PreStart failed: %w", err)
	}

	ref.state = domain.ActorStateRunning
	ref.info.State = domain.ActorStateRunning
	now := time.Now()
	ref.info.StartedAt = &now

	return nil
}

// removeActor removes an actor from the system
func (as *actorSystem) removeActor(path string) {
	as.mu.Lock()
	defer as.mu.Unlock()

	delete(as.actors, path)
}

// getActorPath returns the path of an actor
func (as *actorSystem) getActorPath(ref *actorRef) string {
	as.mu.RLock()
	defer as.mu.RUnlock()

	for path, actor := range as.actors {
		if actor == ref {
			return path
		}
	}
	return ""
}

// Helper function to extract actor name from path
func extractActorName(actorPath string) string {
	parts := strings.Split(actorPath, "/")
	return parts[len(parts)-1]
}
