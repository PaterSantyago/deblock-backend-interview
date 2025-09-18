package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// LifecycleManager manages actor lifecycle events
type LifecycleManager struct {
	system          domain.ActorSystem
	watchers        map[string][]domain.ActorRef // actor path -> watchers
	mu              sync.RWMutex
	eventBus        domain.EventBus
	heartbeatTicker *time.Ticker
	stopHeartbeat   chan struct{}
}

// NewLifecycleManager creates a new lifecycle manager
func NewLifecycleManager(system domain.ActorSystem) *LifecycleManager {
	return &LifecycleManager{
		system:   system,
		watchers: make(map[string][]domain.ActorRef),
		eventBus: NewEventBus(),
	}
}

// Start starts the lifecycle manager
func (lm *LifecycleManager) Start(ctx context.Context) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	// Check if already started
	if lm.heartbeatTicker != nil {
		return nil
	}

	// Start heartbeat monitoring
	lm.heartbeatTicker = time.NewTicker(30 * time.Second)
	lm.stopHeartbeat = make(chan struct{})

	go lm.heartbeatLoop(ctx)

	return nil
}

// Stop stops the lifecycle manager
func (lm *LifecycleManager) Stop(ctx context.Context) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	if lm.heartbeatTicker != nil {
		lm.heartbeatTicker.Stop()
		lm.heartbeatTicker = nil
	}

	if lm.stopHeartbeat != nil {
		close(lm.stopHeartbeat)
	}

	return nil
}

// Watch adds a watcher for an actor
func (lm *LifecycleManager) Watch(watcher, target domain.ActorRef) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	targetPath := target.Path()
	lm.watchers[targetPath] = append(lm.watchers[targetPath], watcher)

	// Send watch message to target
	return target.Tell(context.Background(), &domain.WatchMessage{Watcher: watcher})
}

// Unwatch removes a watcher from an actor
func (lm *LifecycleManager) Unwatch(watcher, target domain.ActorRef) error {
	lm.mu.Lock()
	defer lm.mu.Unlock()

	targetPath := target.Path()
	watchers := lm.watchers[targetPath]

	// Remove watcher
	for i, w := range watchers {
		if w == watcher {
			lm.watchers[targetPath] = append(watchers[:i], watchers[i+1:]...)
			break
		}
	}

	// Send unwatch message to target
	return target.Tell(context.Background(), &domain.UnwatchMessage{Watcher: watcher})
}

// NotifyTerminated notifies watchers that an actor has terminated
func (lm *LifecycleManager) NotifyTerminated(actor domain.ActorRef) {
	lm.mu.RLock()
	watchers := make([]domain.ActorRef, len(lm.watchers[actor.Path()]))
	copy(watchers, lm.watchers[actor.Path()])
	lm.mu.RUnlock()

	// Notify all watchers
	for _, watcher := range watchers {
		watcher.Tell(context.Background(), &domain.TerminatedMessage{Actor: actor})
	}

	// Remove from watchers map
	lm.mu.Lock()
	delete(lm.watchers, actor.Path())
	lm.mu.Unlock()
}

// heartbeatLoop sends heartbeat messages to all actors
func (lm *LifecycleManager) heartbeatLoop(ctx context.Context) {
	for {
		// Check if ticker is still valid
		if lm.heartbeatTicker == nil {
			return
		}

		select {
		case <-lm.heartbeatTicker.C:
			lm.sendHeartbeats(ctx)
		case <-lm.stopHeartbeat:
			return
		case <-ctx.Done():
			return
		}
	}
}

// sendHeartbeats sends heartbeat messages to all actors
func (lm *LifecycleManager) sendHeartbeats(ctx context.Context) {
	// TODO: Implement heartbeat functionality when actor system interface supports it
	// For now, this is a no-op since we can't access internal actor system fields
}

// ActorRegistry provides actor discovery and management
type ActorRegistry struct {
	actors map[string]domain.ActorRef
	mu     sync.RWMutex
}

// NewActorRegistry creates a new actor registry
func NewActorRegistry() *ActorRegistry {
	return &ActorRegistry{
		actors: make(map[string]domain.ActorRef),
	}
}

// Register registers an actor in the registry
func (ar *ActorRegistry) Register(name string, actor domain.ActorRef) {
	ar.mu.Lock()
	defer ar.mu.Unlock()

	ar.actors[name] = actor
}

// Unregister removes an actor from the registry
func (ar *ActorRegistry) Unregister(name string) {
	ar.mu.Lock()
	defer ar.mu.Unlock()

	delete(ar.actors, name)
}

// Get retrieves an actor from the registry
func (ar *ActorRegistry) Get(name string) (domain.ActorRef, bool) {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	actor, exists := ar.actors[name]
	return actor, exists
}

// List returns all registered actors
func (ar *ActorRegistry) List() map[string]domain.ActorRef {
	ar.mu.RLock()
	defer ar.mu.RUnlock()

	actors := make(map[string]domain.ActorRef)
	for name, actor := range ar.actors {
		actors[name] = actor
	}
	return actors
}

// ActorMonitor provides monitoring capabilities for actors
type ActorMonitor struct {
	registry         *ActorRegistry
	lifecycleManager *LifecycleManager
	metrics          map[string]*ActorLifecycleMetrics
	mu               sync.RWMutex
}

// ActorLifecycleMetrics contains metrics for an actor lifecycle
type ActorLifecycleMetrics struct {
	MessagesProcessed int64
	MessagesFailed    int64
	LastMessageTime   time.Time
	StartTime         time.Time
	Uptime            time.Duration
}

// NewActorMonitor creates a new actor monitor
func NewActorMonitor(registry *ActorRegistry, lifecycleManager *LifecycleManager) *ActorMonitor {
	return &ActorMonitor{
		registry:         registry,
		lifecycleManager: lifecycleManager,
		metrics:          make(map[string]*ActorLifecycleMetrics),
	}
}

// RecordMessage records a processed message
func (am *ActorMonitor) RecordMessage(actorPath string, success bool) {
	am.mu.Lock()
	defer am.mu.Unlock()

	metrics, exists := am.metrics[actorPath]
	if !exists {
		metrics = &ActorLifecycleMetrics{
			StartTime: time.Now(),
		}
		am.metrics[actorPath] = metrics
	}

	if success {
		metrics.MessagesProcessed++
	} else {
		metrics.MessagesFailed++
	}

	metrics.LastMessageTime = time.Now()
	metrics.Uptime = time.Since(metrics.StartTime)
}

// GetMetrics returns metrics for an actor
func (am *ActorMonitor) GetMetrics(actorPath string) (*ActorLifecycleMetrics, bool) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	metrics, exists := am.metrics[actorPath]
	return metrics, exists
}

// GetAllMetrics returns metrics for all actors
func (am *ActorMonitor) GetAllMetrics() map[string]*ActorLifecycleMetrics {
	am.mu.RLock()
	defer am.mu.RUnlock()

	metrics := make(map[string]*ActorLifecycleMetrics)
	for path, m := range am.metrics {
		metrics[path] = m
	}
	return metrics
}

// HealthChecker provides health checking for actors
type HealthChecker struct {
	monitor *ActorMonitor
	timeout time.Duration
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(monitor *ActorMonitor, timeout time.Duration) *HealthChecker {
	return &HealthChecker{
		monitor: monitor,
		timeout: timeout,
	}
}

// CheckHealth checks the health of an actor
func (hc *HealthChecker) CheckHealth(ctx context.Context, actor domain.ActorRef) error {
	// Send heartbeat and wait for response
	heartbeat := &domain.HeartbeatMessage{
		Timestamp: time.Now(),
	}

	response, err := actor.Ask(ctx, heartbeat)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}

	// Check if response is a heartbeat response
	if _, ok := response.(*domain.HeartbeatResponseMessage); !ok {
		return fmt.Errorf("invalid heartbeat response")
	}

	return nil
}

// CheckAllHealth checks the health of all actors
func (hc *HealthChecker) CheckAllHealth(ctx context.Context) map[string]error {
	results := make(map[string]error)

	actors := hc.monitor.registry.List()
	for name, actor := range actors {
		checkCtx, cancel := context.WithTimeout(ctx, hc.timeout)
		err := hc.CheckHealth(checkCtx, actor)
		results[name] = err
		cancel()
	}

	return results
}
