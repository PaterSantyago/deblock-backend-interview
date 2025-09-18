package domain

import "context"

// SupervisorContext provides context for supervisor actors.
type SupervisorContext struct {
	*ActorContext
	strategy SupervisorStrategy
	children map[string]ActorRef
}

// NewSupervisorContext creates a new supervisor context.
func NewSupervisorContext(self ActorRef, parent ActorRef, strategy SupervisorStrategy) *SupervisorContext {
	return &SupervisorContext{
		ActorContext: NewActorContext(self, parent),
		strategy:     strategy,
		children:     make(map[string]ActorRef),
	}
}

// AddChild adds a child actor to supervision.
func (sc *SupervisorContext) AddChild(ctx context.Context, name string, actor Actor) (ActorRef, error) {
	// This would be implemented by the actor system
	// For now, return an error indicating it needs to be implemented
	return nil, ErrNotImplemented
}

// RemoveChild removes a child actor from supervision.
func (sc *SupervisorContext) RemoveChild(ctx context.Context, name string) error {
	// This would be implemented by the actor system
	return ErrNotImplemented
}

// GetChild retrieves a child actor by name.
func (sc *SupervisorContext) GetChild(name string) (ActorRef, bool) {
	sc.mu.RLock()
	defer sc.mu.RUnlock()
	child, exists := sc.children[name]
	return child, exists
}

// SetStrategy sets the supervisor strategy.
func (sc *SupervisorContext) SetStrategy(strategy SupervisorStrategy) {
	sc.strategy = strategy
}

// GetStrategy returns the current supervisor strategy.
func (sc *SupervisorContext) GetStrategy() SupervisorStrategy {
	return sc.strategy
}
