package domain

import (
	"context"
	"time"
)

// OneForOneStrategy restarts only the failed actor.
type OneForOneStrategy struct {
	MaxRetries int
	Timeout    time.Duration
}

// NewOneForOneStrategy creates a new one-for-one strategy.
func NewOneForOneStrategy(maxRetries int, timeout time.Duration) *OneForOneStrategy {
	return &OneForOneStrategy{
		MaxRetries: maxRetries,
		Timeout:    timeout,
	}
}

// HandleFailure implements SupervisorStrategy for OneForOneStrategy.
func (s *OneForOneStrategy) HandleFailure(ctx context.Context, actor ActorRef, err error) SupervisorDirective {
	// For now, always restart on failure
	// In a real implementation, you'd track retry counts and timeouts
	return RestartDirective
}

// AllForOneStrategy restarts all actors when one fails.
type AllForOneStrategy struct {
	MaxRetries int
	Timeout    time.Duration
}

// NewAllForOneStrategy creates a new all-for-one strategy.
func NewAllForOneStrategy(maxRetries int, timeout time.Duration) *AllForOneStrategy {
	return &AllForOneStrategy{
		MaxRetries: maxRetries,
		Timeout:    timeout,
	}
}

// HandleFailure implements SupervisorStrategy for AllForOneStrategy.
func (s *AllForOneStrategy) HandleFailure(ctx context.Context, actor ActorRef, err error) SupervisorDirective {
	// For now, always restart on failure
	// In a real implementation, you'd track retry counts and timeouts
	return RestartDirective
}
