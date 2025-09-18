package domain

import "context"

// SupervisorDirective defines what action to take when an actor fails.
type SupervisorDirective int

const (
	// ResumeDirective resumes the actor.
	ResumeDirective SupervisorDirective = iota
	// RestartDirective restarts the actor.
	RestartDirective
	// StopDirective stops the actor.
	StopDirective
	// EscalateDirective escalates the failure to the parent supervisor.
	EscalateDirective
)

// String returns the string representation of the supervisor directive.
func (d SupervisorDirective) String() string {
	switch d {
	case ResumeDirective:
		return "Resume"
	case RestartDirective:
		return "Restart"
	case StopDirective:
		return "Stop"
	case EscalateDirective:
		return "Escalate"
	default:
		return "Unknown"
	}
}

// SupervisorStrategy defines how to handle actor failures.
type SupervisorStrategy interface {
	// HandleFailure determines how to handle a failed actor.
	HandleFailure(ctx context.Context, actor ActorRef, err error) SupervisorDirective
}

// Supervisor manages child actors and handles their failures.
type Supervisor interface {
	Actor

	// AddChild adds a child actor to supervision.
	AddChild(ctx context.Context, name string, actor Actor) (ActorRef, error)

	// RemoveChild removes a child actor from supervision.
	RemoveChild(ctx context.Context, name string) error

	// GetChild retrieves a child actor by name.
	GetChild(name string) (ActorRef, bool)

	// SetStrategy sets the supervisor strategy.
	SetStrategy(strategy SupervisorStrategy)

	// GetStrategy returns the current supervisor strategy.
	GetStrategy() SupervisorStrategy
}
