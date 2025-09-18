package application

import (
	"context"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// ActorEvent represents an event that occurred in an actor
type ActorEvent struct {
	ActorPath string
	EventType ActorEventType
	Timestamp int64
	Data      interface{}
	Error     error
}

// ActorEventType represents the type of actor event
type ActorEventType int

const (
	ActorEventCreated ActorEventType = iota
	ActorEventStarted
	ActorEventStopped
	ActorEventFailed
	ActorEventMessageReceived
	ActorEventMessageProcessed
	ActorEventError
)

// String returns the string representation of the event type
func (aet ActorEventType) String() string {
	switch aet {
	case ActorEventCreated:
		return "created"
	case ActorEventStarted:
		return "started"
	case ActorEventStopped:
		return "stopped"
	case ActorEventFailed:
		return "failed"
	case ActorEventMessageReceived:
		return "message_received"
	case ActorEventMessageProcessed:
		return "message_processed"
	case ActorEventError:
		return "error"
	default:
		return "unknown"
	}
}

// ActorObserver defines the interface for observing actor events
type ActorObserver interface {
	// OnActorEvent is called when an actor event occurs
	OnActorEvent(ctx context.Context, event *ActorEvent) error
}

// ActorEventBus manages actor event subscriptions using Observer pattern
type ActorEventBus struct {
	observers map[string][]ActorObserver
	mu        sync.RWMutex
}

// NewActorEventBus creates a new actor event bus
func NewActorEventBus() *ActorEventBus {
	return &ActorEventBus{
		observers: make(map[string][]ActorObserver),
	}
}

// Subscribe subscribes an observer to events for a specific actor
func (aeb *ActorEventBus) Subscribe(actorPath string, observer ActorObserver) {
	aeb.mu.Lock()
	defer aeb.mu.Unlock()

	aeb.observers[actorPath] = append(aeb.observers[actorPath], observer)
}

// SubscribeToAll subscribes an observer to events for all actors
func (aeb *ActorEventBus) SubscribeToAll(observer ActorObserver) {
	aeb.Subscribe("*", observer)
}

// Unsubscribe unsubscribes an observer from events for a specific actor
func (aeb *ActorEventBus) Unsubscribe(actorPath string, observer ActorObserver) {
	aeb.mu.Lock()
	defer aeb.mu.Unlock()

	observers, exists := aeb.observers[actorPath]
	if !exists {
		return
	}

	for i, obs := range observers {
		if obs == observer {
			aeb.observers[actorPath] = append(observers[:i], observers[i+1:]...)
			break
		}
	}
}

// Publish publishes an actor event to all subscribed observers
func (aeb *ActorEventBus) Publish(ctx context.Context, event *ActorEvent) {
	aeb.mu.RLock()
	defer aeb.mu.RUnlock()

	// Notify observers for this specific actor
	if observers, exists := aeb.observers[event.ActorPath]; exists {
		for _, observer := range observers {
			go func(obs ActorObserver) {
				_ = obs.OnActorEvent(ctx, event)
			}(observer)
		}
	}

	// Notify observers for all actors
	if observers, exists := aeb.observers["*"]; exists {
		for _, observer := range observers {
			go func(obs ActorObserver) {
				_ = obs.OnActorEvent(ctx, event)
			}(observer)
		}
	}
}

// ActorLifecycleObserver provides a base implementation for lifecycle observers
type ActorLifecycleObserver struct {
	eventBus *ActorEventBus
}

// NewActorLifecycleObserver creates a new lifecycle observer
func NewActorLifecycleObserver(eventBus *ActorEventBus) *ActorLifecycleObserver {
	return &ActorLifecycleObserver{
		eventBus: eventBus,
	}
}

// OnActorEvent handles actor events
func (alo *ActorLifecycleObserver) OnActorEvent(ctx context.Context, event *ActorEvent) error {
	// Default implementation does nothing
	// Subclasses can override this method
	return nil
}

// PublishActorEvent publishes an actor event
func (alo *ActorLifecycleObserver) PublishActorEvent(ctx context.Context, actorPath string, eventType ActorEventType, data interface{}, err error) {
	event := &ActorEvent{
		ActorPath: actorPath,
		EventType: eventType,
		Timestamp: 0, // Will be set by the event bus
		Data:      data,
		Error:     err,
	}

	alo.eventBus.Publish(ctx, event)
}

// ActorMetricsObserver collects metrics from actor events
type ActorMetricsObserver struct {
	*ActorLifecycleObserver
	metrics map[string]*ActorMetrics
	mu      sync.RWMutex
}

// NewActorMetricsObserver creates a new metrics observer
func NewActorMetricsObserver(eventBus *ActorEventBus) *ActorMetricsObserver {
	return &ActorMetricsObserver{
		ActorLifecycleObserver: NewActorLifecycleObserver(eventBus),
		metrics:                make(map[string]*ActorMetrics),
	}
}

// ActorMetrics holds metrics for an actor
type ActorMetrics struct {
	ActorPath       string
	MessageCount    int64
	ErrorCount      int64
	LastMessageTime int64
	LastErrorTime   int64
	State           domain.ActorState
	Uptime          int64
}

// OnActorEvent handles actor events and updates metrics
func (amo *ActorMetricsObserver) OnActorEvent(ctx context.Context, event *ActorEvent) error {
	amo.mu.Lock()
	defer amo.mu.Unlock()

	metrics, exists := amo.metrics[event.ActorPath]
	if !exists {
		metrics = &ActorMetrics{
			ActorPath: event.ActorPath,
		}
		amo.metrics[event.ActorPath] = metrics
	}

	switch event.EventType {
	case ActorEventMessageReceived:
		metrics.MessageCount++
		metrics.LastMessageTime = event.Timestamp
	case ActorEventError:
		metrics.ErrorCount++
		metrics.LastErrorTime = event.Timestamp
	case ActorEventStarted:
		metrics.State = domain.ActorStateRunning
	case ActorEventStopped:
		metrics.State = domain.ActorStateStopped
	case ActorEventFailed:
		metrics.State = domain.ActorStateFailed
	}

	return nil
}

// GetMetrics returns metrics for a specific actor
func (amo *ActorMetricsObserver) GetMetrics(actorPath string) *ActorMetrics {
	amo.mu.RLock()
	defer amo.mu.RUnlock()

	metrics, exists := amo.metrics[actorPath]
	if !exists {
		return nil
	}

	// Return a copy to avoid race conditions
	metricsCopy := *metrics
	return &metricsCopy
}

// GetAllMetrics returns metrics for all actors
func (amo *ActorMetricsObserver) GetAllMetrics() map[string]*ActorMetrics {
	amo.mu.RLock()
	defer amo.mu.RUnlock()

	result := make(map[string]*ActorMetrics)
	for path, metrics := range amo.metrics {
		metricsCopy := *metrics
		result[path] = &metricsCopy
	}

	return result
}

// ActorLoggerObserver logs actor events
type ActorLoggerObserver struct {
	*ActorLifecycleObserver
	logger Logger
}

// NewActorLoggerObserver creates a new logger observer
func NewActorLoggerObserver(eventBus *ActorEventBus, logger Logger) *ActorLoggerObserver {
	return &ActorLoggerObserver{
		ActorLifecycleObserver: NewActorLifecycleObserver(eventBus),
		logger:                 logger,
	}
}

// OnActorEvent handles actor events and logs them
func (alo *ActorLoggerObserver) OnActorEvent(ctx context.Context, event *ActorEvent) error {
	switch event.EventType {
	case ActorEventCreated:
		alo.logger.LogActorSpawn("actor-system", event.ActorPath, true, nil)
	case ActorEventStarted:
		alo.logger.LogActorState(event.ActorPath, "Running", nil)
	case ActorEventStopped:
		alo.logger.LogActorState(event.ActorPath, "Stopped", nil)
	case ActorEventFailed:
		alo.logger.LogActorState(event.ActorPath, "Failed", event.Error)
	case ActorEventError:
		alo.logger.LogActorState(event.ActorPath, "Error", event.Error)
	}

	return nil
}

// ActorEventPublisher provides a convenient way to publish actor events
type ActorEventPublisher struct {
	eventBus *ActorEventBus
}

// NewActorEventPublisher creates a new event publisher
func NewActorEventPublisher(eventBus *ActorEventBus) *ActorEventPublisher {
	return &ActorEventPublisher{
		eventBus: eventBus,
	}
}

// PublishCreated publishes an actor created event
func (aep *ActorEventPublisher) PublishCreated(ctx context.Context, actorPath string) {
	aep.eventBus.Publish(ctx, &ActorEvent{
		ActorPath: actorPath,
		EventType: ActorEventCreated,
		Data:      nil,
	})
}

// PublishStarted publishes an actor started event
func (aep *ActorEventPublisher) PublishStarted(ctx context.Context, actorPath string) {
	aep.eventBus.Publish(ctx, &ActorEvent{
		ActorPath: actorPath,
		EventType: ActorEventStarted,
		Data:      nil,
	})
}

// PublishStopped publishes an actor stopped event
func (aep *ActorEventPublisher) PublishStopped(ctx context.Context, actorPath string) {
	aep.eventBus.Publish(ctx, &ActorEvent{
		ActorPath: actorPath,
		EventType: ActorEventStopped,
		Data:      nil,
	})
}

// PublishFailed publishes an actor failed event
func (aep *ActorEventPublisher) PublishFailed(ctx context.Context, actorPath string, err error) {
	aep.eventBus.Publish(ctx, &ActorEvent{
		ActorPath: actorPath,
		EventType: ActorEventFailed,
		Data:      nil,
		Error:     err,
	})
}

// PublishMessageReceived publishes a message received event
func (aep *ActorEventPublisher) PublishMessageReceived(ctx context.Context, actorPath string, msg domain.Message) {
	aep.eventBus.Publish(ctx, &ActorEvent{
		ActorPath: actorPath,
		EventType: ActorEventMessageReceived,
		Data:      msg,
	})
}

// PublishMessageProcessed publishes a message processed event
func (aep *ActorEventPublisher) PublishMessageProcessed(ctx context.Context, actorPath string, msg domain.Message) {
	aep.eventBus.Publish(ctx, &ActorEvent{
		ActorPath: actorPath,
		EventType: ActorEventMessageProcessed,
		Data:      msg,
	})
}

// PublishError publishes an actor error event
func (aep *ActorEventPublisher) PublishError(ctx context.Context, actorPath string, err error) {
	aep.eventBus.Publish(ctx, &ActorEvent{
		ActorPath: actorPath,
		EventType: ActorEventError,
		Data:      nil,
		Error:     err,
	})
}
