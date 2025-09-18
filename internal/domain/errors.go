package domain

// Error definitions.
var (
	// ErrNotImplemented indicates a feature is not implemented.
	ErrNotImplemented = &ActorError{
		Code:    "NOT_IMPLEMENTED",
		Message: "Feature not implemented",
	}
)

// ActorError represents an error in the actor system.
type ActorError struct {
	Code    string
	Message string
	Cause   error
}

// Error implements the error interface.
func (e *ActorError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

// Unwrap returns the underlying error.
func (e *ActorError) Unwrap() error {
	return e.Cause
}
