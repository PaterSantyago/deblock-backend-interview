package application

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// supervisor implements the Supervisor interface
type supervisor struct {
	*actorRef
	children map[string]domain.ActorRef
	strategy domain.SupervisorStrategy
	mu       sync.RWMutex
}

// NewSupervisor creates a new supervisor actor
func NewSupervisor(system *actorSystem, path string, strategy domain.SupervisorStrategy) *supervisor {
	actorRef := &actorRef{
		BaseActor: NewBaseActor(path),
		system:    system,
		mailbox:   make(chan domain.Message, 1000),
		ctx:       system.ctx,
	}

	supervisor := &supervisor{
		actorRef: actorRef,
		children: make(map[string]domain.ActorRef),
		strategy: strategy,
	}

	// Set the actor field to the supervisor itself
	actorRef.actor = supervisor

	return supervisor
}

// Receive handles incoming messages
func (s *supervisor) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *domain.ActorFailureMessage:
		return s.handleActorFailure(ctx, m)
	case *domain.WatchMessage:
		return s.handleWatch(ctx, m)
	case *domain.UnwatchMessage:
		return s.handleUnwatch(ctx, m)
	case *domain.TerminatedMessage:
		return s.handleTerminated(ctx, m)
	default:
		// Handle as regular actor - for now just return nil
		return nil
	}
}

// PreStart is called before the supervisor starts
func (s *supervisor) PreStart(ctx context.Context) error {
	return nil
}

// PostStop is called after the supervisor stops
func (s *supervisor) PostStop(ctx context.Context) error {
	// Stop all children
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, child := range s.children {
		child.Stop(ctx)
	}

	return nil
}

// AddChild adds a child actor to supervision
func (s *supervisor) AddChild(ctx context.Context, name string, actor domain.Actor) (domain.ActorRef, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if child already exists
	if _, exists := s.children[name]; exists {
		return nil, fmt.Errorf("child actor %s already exists", name)
	}

	// Create child path
	childPath := s.Path() + "/" + name

	// Create child actor reference
	childRef := &actorRef{
		BaseActor: NewBaseActor(childPath),
		actor:     actor,
		system:    s.system,
		mailbox:   make(chan domain.Message, 1000),
		ctx:       s.ctx,
	}

	// Store child
	s.children[name] = childRef

	// Start child if supervisor is running
	if s.state == domain.ActorStateRunning {
		if err := s.system.startActor(childRef); err != nil {
			delete(s.children, name)
			return nil, fmt.Errorf("failed to start child actor: %w", err)
		}
	}

	return childRef, nil
}

// RemoveChild removes a child actor from supervision
func (s *supervisor) RemoveChild(ctx context.Context, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	child, exists := s.children[name]
	if !exists {
		return fmt.Errorf("child actor %s not found", name)
	}

	// Stop child
	if err := child.Stop(ctx); err != nil {
		return fmt.Errorf("failed to stop child actor: %w", err)
	}

	// Remove from children
	delete(s.children, name)

	return nil
}

// GetChild retrieves a child actor by name
func (s *supervisor) GetChild(name string) (domain.ActorRef, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	child, exists := s.children[name]
	return child, exists
}

// extractActorName extracts the actor name from a full path
func (s *supervisor) extractActorName(path string) string {
	// Remove the supervisor's path prefix to get just the child name
	supervisorPath := s.Path()
	if strings.HasPrefix(path, supervisorPath+"/") {
		return strings.TrimPrefix(path, supervisorPath+"/")
	}
	// If path doesn't start with supervisor path, return as is
	return path
}

// SetStrategy sets the supervisor strategy
func (s *supervisor) SetStrategy(strategy domain.SupervisorStrategy) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.strategy = strategy
}

// GetStrategy returns the current supervisor strategy
func (s *supervisor) GetStrategy() domain.SupervisorStrategy {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.strategy
}

// handleActorFailure handles actor failure messages
func (s *supervisor) handleActorFailure(ctx context.Context, msg *domain.ActorFailureMessage) error {
	s.mu.RLock()
	strategy := s.strategy
	s.mu.RUnlock()

	// Extract actor name from path
	actorName := s.extractActorName(msg.ActorPath)

	// Find the actor by name
	actor, exists := s.GetChild(actorName)
	if !exists {
		return fmt.Errorf("actor not found: %s", msg.ActorPath)
	}

	directive := strategy.HandleFailure(ctx, actor, msg.Error)

	switch directive {
	case domain.ResumeDirective:
		return s.resumeActor(ctx, actor)
	case domain.RestartDirective:
		return s.restartActor(ctx, actor)
	case domain.StopDirective:
		return s.stopActor(ctx, actor)
	case domain.EscalateDirective:
		return s.escalateFailure(ctx, actor, msg.Error)
	default:
		return fmt.Errorf("unknown supervisor directive: %v", directive)
	}
}

// handleWatch handles watch messages
func (s *supervisor) handleWatch(ctx context.Context, msg *domain.WatchMessage) error {
	// For now, just acknowledge the watch
	// In a real implementation, you'd track watchers
	return nil
}

// handleUnwatch handles unwatch messages
func (s *supervisor) handleUnwatch(ctx context.Context, msg *domain.UnwatchMessage) error {
	// For now, just acknowledge the unwatch
	// In a real implementation, you'd remove watchers
	return nil
}

// handleTerminated handles terminated messages
func (s *supervisor) handleTerminated(ctx context.Context, msg *domain.TerminatedMessage) error {
	// Remove from children if it's a child
	s.mu.Lock()
	defer s.mu.Unlock()

	for name, child := range s.children {
		if child == msg.Actor {
			delete(s.children, name)
			break
		}
	}

	return nil
}

// resumeActor resumes a suspended actor
func (s *supervisor) resumeActor(ctx context.Context, actor domain.ActorRef) error {
	// Send resume message
	return actor.Tell(ctx, &domain.ResumeMessage{})
}

// restartActor restarts a failed actor
func (s *supervisor) restartActor(ctx context.Context, actor domain.ActorRef) error {
	// Send restart message
	return actor.Tell(ctx, &domain.RestartMessage{})
}

// stopActor stops an actor
func (s *supervisor) stopActor(ctx context.Context, actor domain.ActorRef) error {
	return actor.Stop(ctx)
}

// escalateFailure escalates a failure to the parent supervisor
func (s *supervisor) escalateFailure(ctx context.Context, actor domain.ActorRef, err error) error {
	// In a real implementation, you'd send a failure message to the parent
	// For now, just log the escalation
	return fmt.Errorf("escalating failure for actor %s: %w", actor.Path(), err)
}

// SupervisorSystem provides a supervisor system for managing actors
type SupervisorSystem struct {
	*actorSystem
	rootSupervisor *supervisor
}

// NewSupervisorSystem creates a new supervisor system
func NewSupervisorSystem(name string) *SupervisorSystem {
	actorSystem := NewActorSystem(name).(*actorSystem)

	// Create root supervisor
	rootSupervisor := NewSupervisor(actorSystem, "/", domain.NewOneForOneStrategy(3, 10*time.Second))

	return &SupervisorSystem{
		actorSystem:    actorSystem,
		rootSupervisor: rootSupervisor,
	}
}

// Spawn creates a new actor under supervision
func (ss *SupervisorSystem) Spawn(ctx context.Context, name string, actor domain.Actor) (domain.ActorRef, error) {
	return ss.rootSupervisor.AddChild(ctx, name, actor)
}

// GetSupervisor returns the root supervisor
func (ss *SupervisorSystem) GetSupervisor() *supervisor {
	return ss.rootSupervisor
}

// CreateSupervisor creates a new supervisor actor
func (ss *SupervisorSystem) CreateSupervisor(ctx context.Context, name string, strategy domain.SupervisorStrategy) (*supervisor, error) {
	supervisor := NewSupervisor(ss.actorSystem, "/"+name, strategy)

	// Add to root supervisor
	_, err := ss.rootSupervisor.AddChild(ctx, name, supervisor)
	if err != nil {
		return nil, err
	}

	return supervisor, nil
}
