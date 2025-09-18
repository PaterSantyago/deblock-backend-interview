package domain

import "time"

// SystemMessage represents internal system messages.
type SystemMessage interface {
	Message
}

// StartMessage is sent to start an actor.
type StartMessage struct{}

// StopMessage is sent to stop an actor.
type StopMessage struct{}

// PoisonPillMessage immediately stops an actor.
type PoisonPillMessage struct{}

// WatchMessage is sent to watch an actor.
type WatchMessage struct {
	Watcher ActorRef
}

// UnwatchMessage is sent to unwatch an actor.
type UnwatchMessage struct {
	Watcher ActorRef
}

// TerminatedMessage is sent when an actor terminates.
type TerminatedMessage struct {
	Actor ActorRef
}

// AskMessage wraps a message for ask pattern.
type AskMessage struct {
	Message   Message
	ReplyChan chan Message
	Timeout   time.Duration
}

// ResponseMessage wraps a response for ask pattern.
type ResponseMessage struct {
	Message Message
	Error   error
}

// ActorFailureMessage is sent when an actor fails.
type ActorFailureMessage struct {
	ActorPath string
	Error     error
}

// RestartMessage is sent to restart an actor.
type RestartMessage struct{}

// ResumeMessage is sent to resume a suspended actor.
type ResumeMessage struct{}

// SuspendMessage is sent to suspend an actor.
type SuspendMessage struct{}

// HeartbeatMessage is used for actor health checks.
type HeartbeatMessage struct {
	Timestamp time.Time
}

// HeartbeatResponseMessage is the response to a heartbeat.
type HeartbeatResponseMessage struct {
	Timestamp time.Time
	Status    string
}
