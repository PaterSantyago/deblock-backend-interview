package domain

import "time"

// ActorState represents the current state of an actor.
type ActorState int

const (
	// ActorStateCreated indicates the actor has been created but not started.
	ActorStateCreated ActorState = iota
	// ActorStateStarting indicates the actor is starting up.
	ActorStateStarting
	// ActorStateRunning indicates the actor is running normally.
	ActorStateRunning
	// ActorStateSuspending indicates the actor is being suspended.
	ActorStateSuspending
	// ActorStateSuspended indicates the actor is suspended.
	ActorStateSuspended
	// ActorStateRestarting indicates the actor is being restarted.
	ActorStateRestarting
	// ActorStateStopping indicates the actor is being stopped.
	ActorStateStopping
	// ActorStateStopped indicates the actor has been stopped.
	ActorStateStopped
	// ActorStateFailed indicates the actor has failed.
	ActorStateFailed
)

// String returns the string representation of the actor state.
func (s ActorState) String() string {
	switch s {
	case ActorStateCreated:
		return "Created"
	case ActorStateStarting:
		return "Starting"
	case ActorStateRunning:
		return "Running"
	case ActorStateSuspending:
		return "Suspending"
	case ActorStateSuspended:
		return "Suspended"
	case ActorStateRestarting:
		return "Restarting"
	case ActorStateStopping:
		return "Stopping"
	case ActorStateStopped:
		return "Stopped"
	case ActorStateFailed:
		return "Failed"
	default:
		return "Unknown"
	}
}

// ActorInfo contains information about an actor.
type ActorInfo struct {
	Path      string
	State     ActorState
	CreatedAt time.Time
	StartedAt *time.Time
	StoppedAt *time.Time
	Error     error
}

// IsRunning returns true if the actor is in a running state.
func (ai *ActorInfo) IsRunning() bool {
	return ai.State == ActorStateRunning
}

// IsStopped returns true if the actor is stopped.
func (ai *ActorInfo) IsStopped() bool {
	return ai.State == ActorStateStopped || ai.State == ActorStateFailed
}

// IsHealthy returns true if the actor is healthy.
func (ai *ActorInfo) IsHealthy() bool {
	return ai.IsRunning() && ai.Error == nil
}
