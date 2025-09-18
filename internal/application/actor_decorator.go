package application

import (
	"context"
	"fmt"
	"time"

	"deblock-backend-interview/internal/domain"
)

// ActorDecorator defines the interface for actor decorators using Decorator pattern
type ActorDecorator interface {
	domain.Actor
	SetWrappedActor(actor domain.Actor)
}

// BaseActorDecorator provides a base implementation for actor decorators
type BaseActorDecorator struct {
	wrappedActor domain.Actor
}

// SetWrappedActor sets the wrapped actor
func (bad *BaseActorDecorator) SetWrappedActor(actor domain.Actor) {
	bad.wrappedActor = actor
}

// PreStart calls the wrapped actor's PreStart method
func (bad *BaseActorDecorator) PreStart(ctx context.Context) error {
	if bad.wrappedActor != nil {
		return bad.wrappedActor.PreStart(ctx)
	}
	return nil
}

// PostStop calls the wrapped actor's PostStop method
func (bad *BaseActorDecorator) PostStop(ctx context.Context) error {
	if bad.wrappedActor != nil {
		return bad.wrappedActor.PostStop(ctx)
	}
	return nil
}

// Receive calls the wrapped actor's Receive method
func (bad *BaseActorDecorator) Receive(ctx context.Context, msg domain.Message) error {
	if bad.wrappedActor != nil {
		return bad.wrappedActor.Receive(ctx, msg)
	}
	return nil
}

// LoggingDecorator adds logging functionality to an actor
type LoggingDecorator struct {
	*BaseActorDecorator
	logger Logger
}

// NewLoggingDecorator creates a new logging decorator
func NewLoggingDecorator(logger Logger) *LoggingDecorator {
	return &LoggingDecorator{
		BaseActorDecorator: &BaseActorDecorator{},
		logger:             logger,
	}
}

// PreStart logs the actor start
func (ld *LoggingDecorator) PreStart(ctx context.Context) error {
	ld.logger.LogActorSpawn("actor-system", "decorated-actor", true, nil)
	return ld.BaseActorDecorator.PreStart(ctx)
}

// PostStop logs the actor stop
func (ld *LoggingDecorator) PostStop(ctx context.Context) error {
	ld.logger.LogActorStop("actor-system", "decorated-actor", true, nil)
	return ld.BaseActorDecorator.PostStop(ctx)
}

// Receive logs message processing
func (ld *LoggingDecorator) Receive(ctx context.Context, msg domain.Message) error {
	start := time.Now()

	err := ld.BaseActorDecorator.Receive(ctx, msg)

	duration := time.Since(start)
	if err != nil {
		ld.logger.LogActorState("decorated-actor", "Error", err)
	} else {
		ld.logger.LogActorState("decorated-actor", "Running", nil)
	}

	// Log message processing time
	ld.logger.LogActorState("decorated-actor", "MessageProcessed", fmt.Errorf("duration: %v", duration))

	return err
}

// MetricsDecorator adds metrics collection to an actor
type MetricsDecorator struct {
	*BaseActorDecorator
	metricsCollector *ActorMetricsObserver
	actorPath        string
}

// NewMetricsDecorator creates a new metrics decorator
func NewMetricsDecorator(metricsCollector *ActorMetricsObserver, actorPath string) *MetricsDecorator {
	return &MetricsDecorator{
		BaseActorDecorator: &BaseActorDecorator{},
		metricsCollector:   metricsCollector,
		actorPath:          actorPath,
	}
}

// PreStart records the actor start in metrics
func (md *MetricsDecorator) PreStart(ctx context.Context) error {
	md.metricsCollector.PublishActorEvent(ctx, md.actorPath, ActorEventStarted, nil, nil)
	return md.BaseActorDecorator.PreStart(ctx)
}

// PostStop records the actor stop in metrics
func (md *MetricsDecorator) PostStop(ctx context.Context) error {
	md.metricsCollector.PublishActorEvent(ctx, md.actorPath, ActorEventStopped, nil, nil)
	return md.BaseActorDecorator.PostStop(ctx)
}

// Receive records message processing in metrics
func (md *MetricsDecorator) Receive(ctx context.Context, msg domain.Message) error {
	md.metricsCollector.PublishActorEvent(ctx, md.actorPath, ActorEventMessageReceived, msg, nil)

	err := md.BaseActorDecorator.Receive(ctx, msg)

	if err != nil {
		md.metricsCollector.PublishActorEvent(ctx, md.actorPath, ActorEventError, nil, err)
	} else {
		md.metricsCollector.PublishActorEvent(ctx, md.actorPath, ActorEventMessageProcessed, msg, nil)
	}

	return err
}

// ErrorHandlingDecorator adds error handling to an actor
type ErrorHandlingDecorator struct {
	*BaseActorDecorator
	errorHandler ErrorHandler
}

// NewErrorHandlingDecorator creates a new error handling decorator
func NewErrorHandlingDecorator(errorHandler ErrorHandler) *ErrorHandlingDecorator {
	return &ErrorHandlingDecorator{
		BaseActorDecorator: &BaseActorDecorator{},
		errorHandler:       errorHandler,
	}
}

// Receive handles errors from the wrapped actor
func (ehd *ErrorHandlingDecorator) Receive(ctx context.Context, msg domain.Message) error {
	err := ehd.BaseActorDecorator.Receive(ctx, msg)
	if err != nil {
		return ehd.errorHandler.HandleError(ctx, err, msg)
	}
	return nil
}

// RetryDecorator adds retry functionality to an actor
type RetryDecorator struct {
	*BaseActorDecorator
	maxRetries int
	retryDelay time.Duration
}

// NewRetryDecorator creates a new retry decorator
func NewRetryDecorator(maxRetries int, retryDelay time.Duration) *RetryDecorator {
	return &RetryDecorator{
		BaseActorDecorator: &BaseActorDecorator{},
		maxRetries:         maxRetries,
		retryDelay:         retryDelay,
	}
}

// Receive retries failed message processing
func (rd *RetryDecorator) Receive(ctx context.Context, msg domain.Message) error {
	var lastErr error

	for i := 0; i <= rd.maxRetries; i++ {
		err := rd.BaseActorDecorator.Receive(ctx, msg)
		if err == nil {
			return nil
		}

		lastErr = err

		if i < rd.maxRetries {
			// Wait before retrying
			select {
			case <-time.After(rd.retryDelay):
				// Continue to retry
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	return fmt.Errorf("max retries exceeded, last error: %w", lastErr)
}

// TimeoutDecorator adds timeout functionality to an actor
type TimeoutDecorator struct {
	*BaseActorDecorator
	timeout time.Duration
}

// NewTimeoutDecorator creates a new timeout decorator
func NewTimeoutDecorator(timeout time.Duration) *TimeoutDecorator {
	return &TimeoutDecorator{
		BaseActorDecorator: &BaseActorDecorator{},
		timeout:            timeout,
	}
}

// Receive adds timeout to message processing
func (td *TimeoutDecorator) Receive(ctx context.Context, msg domain.Message) error {
	ctx, cancel := context.WithTimeout(ctx, td.timeout)
	defer cancel()

	return td.BaseActorDecorator.Receive(ctx, msg)
}

// CircuitBreakerDecorator adds circuit breaker functionality to an actor
type CircuitBreakerDecorator struct {
	*BaseActorDecorator
	failureThreshold int
	timeout          time.Duration
	failureCount     int
	lastFailureTime  time.Time
	state            CircuitBreakerState
}

// CircuitBreakerState represents the state of the circuit breaker
type CircuitBreakerState int

const (
	CircuitBreakerClosed CircuitBreakerState = iota
	CircuitBreakerOpen
	CircuitBreakerHalfOpen
)

// NewCircuitBreakerDecorator creates a new circuit breaker decorator
func NewCircuitBreakerDecorator(failureThreshold int, timeout time.Duration) *CircuitBreakerDecorator {
	return &CircuitBreakerDecorator{
		BaseActorDecorator: &BaseActorDecorator{},
		failureThreshold:   failureThreshold,
		timeout:            timeout,
		state:              CircuitBreakerClosed,
	}
}

// Receive processes messages with circuit breaker logic
func (cbd *CircuitBreakerDecorator) Receive(ctx context.Context, msg domain.Message) error {
	if cbd.state == CircuitBreakerOpen {
		if time.Since(cbd.lastFailureTime) > cbd.timeout {
			cbd.state = CircuitBreakerHalfOpen
		} else {
			return fmt.Errorf("circuit breaker is open")
		}
	}

	err := cbd.BaseActorDecorator.Receive(ctx, msg)

	if err != nil {
		cbd.failureCount++
		cbd.lastFailureTime = time.Now()

		if cbd.failureCount >= cbd.failureThreshold {
			cbd.state = CircuitBreakerOpen
		}
	} else {
		cbd.failureCount = 0
		cbd.state = CircuitBreakerClosed
	}

	return err
}

// DecoratorChain allows chaining multiple decorators
type DecoratorChain struct {
	decorators []ActorDecorator
}

// NewDecoratorChain creates a new decorator chain
func NewDecoratorChain() *DecoratorChain {
	return &DecoratorChain{
		decorators: make([]ActorDecorator, 0),
	}
}

// AddDecorator adds a decorator to the chain
func (dc *DecoratorChain) AddDecorator(decorator ActorDecorator) *DecoratorChain {
	dc.decorators = append(dc.decorators, decorator)
	return dc
}

// Build builds the decorator chain
func (dc *DecoratorChain) Build(baseActor domain.Actor) domain.Actor {
	if len(dc.decorators) == 0 {
		return baseActor
	}

	// Set up the chain
	for i := 0; i < len(dc.decorators); i++ {
		if i == 0 {
			dc.decorators[i].SetWrappedActor(baseActor)
		} else {
			dc.decorators[i].SetWrappedActor(dc.decorators[i-1])
		}
	}

	// Return the last decorator in the chain
	return dc.decorators[len(dc.decorators)-1]
}

// DecoratorBuilder provides a fluent interface for building decorator chains
type DecoratorBuilder struct {
	chain *DecoratorChain
}

// NewDecoratorBuilder creates a new decorator builder
func NewDecoratorBuilder() *DecoratorBuilder {
	return &DecoratorBuilder{
		chain: NewDecoratorChain(),
	}
}

// WithLogging adds logging decorator
func (db *DecoratorBuilder) WithLogging(logger Logger) *DecoratorBuilder {
	db.chain.AddDecorator(NewLoggingDecorator(logger))
	return db
}

// WithMetrics adds metrics decorator
func (db *DecoratorBuilder) WithMetrics(metricsCollector *ActorMetricsObserver, actorPath string) *DecoratorBuilder {
	db.chain.AddDecorator(NewMetricsDecorator(metricsCollector, actorPath))
	return db
}

// WithErrorHandling adds error handling decorator
func (db *DecoratorBuilder) WithErrorHandling(errorHandler ErrorHandler) *DecoratorBuilder {
	db.chain.AddDecorator(NewErrorHandlingDecorator(errorHandler))
	return db
}

// WithRetry adds retry decorator
func (db *DecoratorBuilder) WithRetry(maxRetries int, retryDelay time.Duration) *DecoratorBuilder {
	db.chain.AddDecorator(NewRetryDecorator(maxRetries, retryDelay))
	return db
}

// WithTimeout adds timeout decorator
func (db *DecoratorBuilder) WithTimeout(timeout time.Duration) *DecoratorBuilder {
	db.chain.AddDecorator(NewTimeoutDecorator(timeout))
	return db
}

// WithCircuitBreaker adds circuit breaker decorator
func (db *DecoratorBuilder) WithCircuitBreaker(failureThreshold int, timeout time.Duration) *DecoratorBuilder {
	db.chain.AddDecorator(NewCircuitBreakerDecorator(failureThreshold, timeout))
	return db
}

// Build builds the decorator chain
func (db *DecoratorBuilder) Build(baseActor domain.Actor) domain.Actor {
	return db.chain.Build(baseActor)
}
