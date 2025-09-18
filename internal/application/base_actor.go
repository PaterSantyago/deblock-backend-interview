package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// BaseActor provides common functionality for all actors
// Implements Template Method pattern for actor lifecycle management
type BaseActor struct {
	mu        sync.RWMutex
	state     domain.ActorState
	info      *domain.ActorInfo
	startTime time.Time
	error     error
}

// NewBaseActor creates a new base actor
func NewBaseActor(path string) *BaseActor {
	now := time.Now()
	return &BaseActor{
		state: domain.ActorStateCreated,
		info: &domain.ActorInfo{
			Path:      path,
			State:     domain.ActorStateCreated,
			CreatedAt: now,
		},
		startTime: now,
	}
}

// GetState returns the current actor state
func (ba *BaseActor) GetState() domain.ActorState {
	ba.mu.RLock()
	defer ba.mu.RUnlock()
	return ba.state
}

// GetInfo returns the actor information
func (ba *BaseActor) GetInfo() *domain.ActorInfo {
	ba.mu.RLock()
	defer ba.mu.RUnlock()

	// Return a copy to avoid race conditions
	info := *ba.info
	return &info
}

// SetState sets the actor state
func (ba *BaseActor) SetState(state domain.ActorState) {
	ba.mu.Lock()
	defer ba.mu.Unlock()
	ba.state = state
	ba.info.State = state
}

// SetError sets the actor error
func (ba *BaseActor) SetError(err error) {
	ba.mu.Lock()
	defer ba.mu.Unlock()
	ba.error = err
	ba.info.Error = err
}

// GetError returns the actor error
func (ba *BaseActor) GetError() error {
	ba.mu.RLock()
	defer ba.mu.RUnlock()
	return ba.error
}

// IsRunning returns true if the actor is running
func (ba *BaseActor) IsRunning() bool {
	return ba.GetState() == domain.ActorStateRunning
}

// IsStopped returns true if the actor is stopped
func (ba *BaseActor) IsStopped() bool {
	state := ba.GetState()
	return state == domain.ActorStateStopped || state == domain.ActorStateFailed
}

// GetUptime returns the actor uptime
func (ba *BaseActor) GetUptime() time.Duration {
	ba.mu.RLock()
	defer ba.mu.RUnlock()

	if ba.state == domain.ActorStateRunning {
		return time.Since(ba.startTime)
	}

	if ba.info.StoppedAt != nil {
		return ba.info.StoppedAt.Sub(ba.startTime)
	}

	return 0
}

// MarkStarted marks the actor as started
func (ba *BaseActor) MarkStarted() {
	ba.mu.Lock()
	defer ba.mu.Unlock()
	ba.state = domain.ActorStateRunning
	ba.info.State = domain.ActorStateRunning
	ba.startTime = time.Now()
}

// MarkStopped marks the actor as stopped
func (ba *BaseActor) MarkStopped() {
	ba.mu.Lock()
	defer ba.mu.Unlock()
	ba.state = domain.ActorStateStopped
	ba.info.State = domain.ActorStateStopped
	now := time.Now()
	ba.info.StoppedAt = &now
}

// MarkFailed marks the actor as failed
func (ba *BaseActor) MarkFailed(err error) {
	ba.mu.Lock()
	defer ba.mu.Unlock()
	ba.state = domain.ActorStateFailed
	ba.info.State = domain.ActorStateFailed
	ba.error = err
	ba.info.Error = err
	now := time.Now()
	ba.info.StoppedAt = &now
}

// ActorLifecycle defines the lifecycle methods that actors must implement
type ActorLifecycle interface {
	// PreStart is called before the actor starts
	PreStart(ctx context.Context) error

	// PostStop is called after the actor stops
	PostStop(ctx context.Context) error

	// Receive handles incoming messages
	Receive(ctx context.Context, msg domain.Message) error
}

// ActorWithLifecycle combines BaseActor with ActorLifecycle
type ActorWithLifecycle struct {
	*BaseActor
	lifecycle ActorLifecycle
}

// NewActorWithLifecycle creates a new actor with lifecycle management
func NewActorWithLifecycle(path string, lifecycle ActorLifecycle) *ActorWithLifecycle {
	return &ActorWithLifecycle{
		BaseActor: NewBaseActor(path),
		lifecycle: lifecycle,
	}
}

// PreStart calls the lifecycle PreStart method
func (awl *ActorWithLifecycle) PreStart(ctx context.Context) error {
	awl.MarkStarted()
	return awl.lifecycle.PreStart(ctx)
}

// PostStop calls the lifecycle PostStop method
func (awl *ActorWithLifecycle) PostStop(ctx context.Context) error {
	awl.MarkStopped()
	return awl.lifecycle.PostStop(ctx)
}

// Receive calls the lifecycle Receive method
func (awl *ActorWithLifecycle) Receive(ctx context.Context, msg domain.Message) error {
	return awl.lifecycle.Receive(ctx, msg)
}

// ActorWithErrorHandling provides error handling capabilities
type ActorWithErrorHandling struct {
	*BaseActor
	lifecycle    ActorLifecycle
	errorHandler ErrorHandler
}

// ErrorHandler defines the interface for error handling
type ErrorHandler interface {
	HandleError(ctx context.Context, err error, msg domain.Message) error
}

// DefaultErrorHandler provides default error handling
type DefaultErrorHandler struct{}

// HandleError handles errors with default behavior
func (deh *DefaultErrorHandler) HandleError(ctx context.Context, err error, msg domain.Message) error {
	// Log the error and return it
	return fmt.Errorf("actor error: %w", err)
}

// NewActorWithErrorHandling creates a new actor with error handling
func NewActorWithErrorHandling(path string, lifecycle ActorLifecycle, errorHandler ErrorHandler) *ActorWithErrorHandling {
	if errorHandler == nil {
		errorHandler = &DefaultErrorHandler{}
	}

	return &ActorWithErrorHandling{
		BaseActor:    NewBaseActor(path),
		lifecycle:    lifecycle,
		errorHandler: errorHandler,
	}
}

// PreStart calls the lifecycle PreStart method
func (aweh *ActorWithErrorHandling) PreStart(ctx context.Context) error {
	aweh.MarkStarted()
	return aweh.lifecycle.PreStart(ctx)
}

// PostStop calls the lifecycle PostStop method
func (aweh *ActorWithErrorHandling) PostStop(ctx context.Context) error {
	aweh.MarkStopped()
	return aweh.lifecycle.PostStop(ctx)
}

// Receive calls the lifecycle Receive method with error handling
func (aweh *ActorWithErrorHandling) Receive(ctx context.Context, msg domain.Message) error {
	err := aweh.lifecycle.Receive(ctx, msg)
	if err != nil {
		aweh.MarkFailed(err)
		return aweh.errorHandler.HandleError(ctx, err, msg)
	}
	return nil
}
