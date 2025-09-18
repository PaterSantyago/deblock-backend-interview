package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// Result represents a result that can be either a value or an error
type Result[T any] struct {
	Value T
	Error error
}

// Ok creates a successful result
func Ok[T any](value T) Result[T] {
	return Result[T]{Value: value, Error: nil}
}

// Err creates an error result
func Err[T any](err error) Result[T] {
	var zero T
	return Result[T]{Value: zero, Error: err}
}

// IsOk returns true if the result is successful
func (r Result[T]) IsOk() bool {
	return r.Error == nil
}

// IsErr returns true if the result is an error
func (r Result[T]) IsErr() bool {
	return r.Error != nil
}

// Unwrap returns the value or panics if there's an error
func (r Result[T]) Unwrap() T {
	if r.Error != nil {
		panic(r.Error)
	}
	return r.Value
}

// UnwrapOr returns the value or the default value if there's an error
func (r Result[T]) UnwrapOr(defaultValue T) T {
	if r.Error != nil {
		return defaultValue
	}
	return r.Value
}

// UnwrapOrElse returns the value or the result of the function if there's an error
func (r Result[T]) UnwrapOrElse(fn func() T) T {
	if r.Error != nil {
		return fn()
	}
	return r.Value
}

// Map applies a function to the value if it's successful
func (r Result[T]) Map(fn func(T) T) Result[T] {
	if r.Error != nil {
		return r
	}
	return Ok(fn(r.Value))
}

// MapErr applies a function to the error if it's an error
func (r Result[T]) MapErr(fn func(error) error) Result[T] {
	if r.Error == nil {
		return r
	}
	return Err[T](fn(r.Error))
}

// AndThen applies a function that returns a Result if the current result is successful
func (r Result[T]) AndThen(fn func(T) Result[T]) Result[T] {
	if r.Error != nil {
		return r
	}
	return fn(r.Value)
}

// Option represents an optional value
type Option[T any] struct {
	value *T
}

// Some creates an option with a value
func Some[T any](value T) Option[T] {
	return Option[T]{value: &value}
}

// None creates an option with no value
func None[T any]() Option[T] {
	return Option[T]{value: nil}
}

// IsSome returns true if the option has a value
func (o Option[T]) IsSome() bool {
	return o.value != nil
}

// IsNone returns true if the option has no value
func (o Option[T]) IsNone() bool {
	return o.value == nil
}

// Unwrap returns the value or panics if there's no value
func (o Option[T]) Unwrap() T {
	if o.value == nil {
		panic("option is none")
	}
	return *o.value
}

// UnwrapOr returns the value or the default value if there's no value
func (o Option[T]) UnwrapOr(defaultValue T) T {
	if o.value == nil {
		return defaultValue
	}
	return *o.value
}

// UnwrapOrElse returns the value or the result of the function if there's no value
func (o Option[T]) UnwrapOrElse(fn func() T) T {
	if o.value == nil {
		return fn()
	}
	return *o.value
}

// Map applies a function to the value if it exists
func (o Option[T]) Map(fn func(T) T) Option[T] {
	if o.value == nil {
		return o
	}
	return Some(fn(*o.value))
}

// Filter returns the option if the predicate is true, otherwise None
func (o Option[T]) Filter(predicate func(T) bool) Option[T] {
	if o.value == nil || !predicate(*o.value) {
		return None[T]()
	}
	return o
}

// Future represents a future value that will be available later
type Future[T any] struct {
	result chan Result[T]
	once   sync.Once
}

// NewFuture creates a new future
func NewFuture[T any]() *Future[T] {
	return &Future[T]{
		result: make(chan Result[T], 1),
	}
}

// Resolve resolves the future with a value
func (f *Future[T]) Resolve(value T) {
	f.once.Do(func() {
		f.result <- Ok(value)
		close(f.result)
	})
}

// Reject rejects the future with an error
func (f *Future[T]) Reject(err error) {
	f.once.Do(func() {
		f.result <- Err[T](err)
		close(f.result)
	})
}

// Await waits for the future to be resolved or rejected
func (f *Future[T]) Await(ctx context.Context) Result[T] {
	select {
	case result := <-f.result:
		return result
	case <-ctx.Done():
		return Err[T](ctx.Err())
	}
}

// AwaitWithTimeout waits for the future with a timeout
func (f *Future[T]) AwaitWithTimeout(ctx context.Context, timeout time.Duration) Result[T] {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return f.Await(ctx)
}

// Promise represents a promise that can be resolved or rejected
type Promise[T any] struct {
	future *Future[T]
}

// NewPromise creates a new promise
func NewPromise[T any]() *Promise[T] {
	return &Promise[T]{
		future: NewFuture[T](),
	}
}

// Resolve resolves the promise with a value
func (p *Promise[T]) Resolve(value T) {
	p.future.Resolve(value)
}

// Reject rejects the promise with an error
func (p *Promise[T]) Reject(err error) {
	p.future.Reject(err)
}

// Future returns the future associated with this promise
func (p *Promise[T]) Future() *Future[T] {
	return p.future
}

// Async executes a function asynchronously and returns a future
func Async[T any](fn func() (T, error)) *Future[T] {
	future := NewFuture[T]()

	go func() {
		value, err := fn()
		if err != nil {
			future.Reject(err)
		} else {
			future.Resolve(value)
		}
	}()

	return future
}

// AsyncWithContext executes a function asynchronously with context and returns a future
func AsyncWithContext[T any](ctx context.Context, fn func(context.Context) (T, error)) *Future[T] {
	future := NewFuture[T]()

	go func() {
		value, err := fn(ctx)
		if err != nil {
			future.Reject(err)
		} else {
			future.Resolve(value)
		}
	}()

	return future
}

// All waits for all futures to complete
func All[T any](futures ...*Future[T]) *Future[[]T] {
	return Async(func() ([]T, error) {
		results := make([]T, len(futures))
		for i, future := range futures {
			result := future.Await(context.Background())
			if result.IsErr() {
				return nil, result.Error
			}
			results[i] = result.Value
		}
		return results, nil
	})
}

// Race waits for the first future to complete
func Race[T any](futures ...*Future[T]) *Future[T] {
	return Async(func() (T, error) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		results := make(chan Result[T], len(futures))

		for _, future := range futures {
			go func(f *Future[T]) {
				results <- f.Await(ctx)
			}(future)
		}

		first := <-results
		cancel() // Cancel all other futures

		if first.IsErr() {
			var zero T
			return zero, first.Error
		}
		return first.Value, nil
	})
}

// Retry retries a function until it succeeds or max attempts is reached
func Retry[T any](fn func() (T, error), maxAttempts int, delay time.Duration) *Future[T] {
	return Async(func() (T, error) {
		var lastErr error

		for i := 0; i < maxAttempts; i++ {
			value, err := fn()
			if err == nil {
				return value, nil
			}

			lastErr = err
			if i < maxAttempts-1 {
				time.Sleep(delay)
			}
		}

		var zero T
		return zero, fmt.Errorf("max attempts reached, last error: %w", lastErr)
	})
}

// RetryWithContext retries a function with context until it succeeds or max attempts is reached
func RetryWithContext[T any](ctx context.Context, fn func(context.Context) (T, error), maxAttempts int, delay time.Duration) *Future[T] {
	return AsyncWithContext(ctx, func(ctx context.Context) (T, error) {
		var lastErr error

		for i := 0; i < maxAttempts; i++ {
			value, err := fn(ctx)
			if err == nil {
				return value, nil
			}

			lastErr = err
			if i < maxAttempts-1 {
				select {
				case <-time.After(delay):
					// Continue to retry
				case <-ctx.Done():
					var zero T
					return zero, ctx.Err()
				}
			}
		}

		var zero T
		return zero, fmt.Errorf("max attempts reached, last error: %w", lastErr)
	})
}

// CircuitBreaker provides circuit breaker functionality
type CircuitBreaker[T any] struct {
	maxFailures int
	timeout     time.Duration
	failures    int
	lastFailure time.Time
	state       CircuitBreakerState
	mu          sync.RWMutex
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker[T any](maxFailures int, timeout time.Duration) *CircuitBreaker[T] {
	return &CircuitBreaker[T]{
		maxFailures: maxFailures,
		timeout:     timeout,
		state:       CircuitBreakerClosed,
	}
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker[T]) Execute(fn func() (T, error)) (T, error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == CircuitBreakerOpen {
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = CircuitBreakerHalfOpen
		} else {
			var zero T
			return zero, fmt.Errorf("circuit breaker is open")
		}
	}

	value, err := fn()

	if err != nil {
		cb.failures++
		cb.lastFailure = time.Now()

		if cb.failures >= cb.maxFailures {
			cb.state = CircuitBreakerOpen
		}
	} else {
		cb.failures = 0
		cb.state = CircuitBreakerClosed
	}

	return value, err
}

// GetState returns the current circuit breaker state
func (cb *CircuitBreaker[T]) GetState() CircuitBreakerState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Reset resets the circuit breaker
func (cb *CircuitBreaker[T]) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures = 0
	cb.state = CircuitBreakerClosed
}

// ActorRefWithGenerics provides a generic actor reference
type ActorRefWithGenerics[T any] struct {
	actorRef domain.ActorRef
}

// NewActorRefWithGenerics creates a new generic actor reference
func NewActorRefWithGenerics[T any](actorRef domain.ActorRef) *ActorRefWithGenerics[T] {
	return &ActorRefWithGenerics[T]{
		actorRef: actorRef,
	}
}

// Tell sends a message asynchronously
func (ar *ActorRefWithGenerics[T]) Tell(ctx context.Context, msg T) error {
	// Convert to domain.Message - this would need to be implemented based on your message system
	// For now, return an error indicating it needs to be implemented
	return fmt.Errorf("generic actor reference not implemented")
}

// Ask sends a message and waits for a response
func (ar *ActorRefWithGenerics[T]) Ask(ctx context.Context, msg T) (T, error) {
	// Convert to domain.Message - this would need to be implemented based on your message system
	// For now, return an error indicating it needs to be implemented
	var zero T
	return zero, fmt.Errorf("generic actor reference not implemented")
}

// Path returns the actor path
func (ar *ActorRefWithGenerics[T]) Path() string {
	return ar.actorRef.Path()
}

// Stop stops the actor
func (ar *ActorRefWithGenerics[T]) Stop(ctx context.Context) error {
	return ar.actorRef.Stop(ctx)
}

// GetState returns the actor state (placeholder - ActorRef doesn't expose state)
func (ar *ActorRefWithGenerics[T]) GetState() domain.ActorState {
	// ActorRef doesn't expose state directly
	// This would need to be implemented through the actor system
	return domain.ActorStateCreated
}

// GetInfo returns the actor info (placeholder - ActorRef doesn't expose info)
func (ar *ActorRefWithGenerics[T]) GetInfo() *domain.ActorInfo {
	// ActorRef doesn't expose info directly
	// This would need to be implemented through the actor system
	return &domain.ActorInfo{
		Path:  ar.actorRef.Path(),
		State: domain.ActorStateCreated,
	}
}
