package application

import "sync"

// SingletonManager manages singleton instances using Singleton pattern.
type SingletonManager struct {
	instances map[string]interface{}
	mu        sync.RWMutex
}

// NewSingletonManager creates a new singleton manager.
func NewSingletonManager() *SingletonManager {
	return &SingletonManager{
		instances: make(map[string]interface{}),
	}
}

// GetOrCreate gets an existing instance or creates a new one.
func (sm *SingletonManager) GetOrCreate(key string, factory func() interface{}) interface{} {
	sm.mu.RLock()
	instance, exists := sm.instances[key]
	sm.mu.RUnlock()

	if exists {
		return instance
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Double-check locking
	if instance, exists := sm.instances[key]; exists {
		return instance
	}

	instance = factory()
	sm.instances[key] = instance
	return instance
}

// Get gets an existing instance.
func (sm *SingletonManager) Get(key string) (interface{}, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	instance, exists := sm.instances[key]
	return instance, exists
}

// Set sets an instance.
func (sm *SingletonManager) Set(key string, instance interface{}) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.instances[key] = instance
}

// Remove removes an instance.
func (sm *SingletonManager) Remove(key string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	delete(sm.instances, key)
}

// Clear clears all instances.
func (sm *SingletonManager) Clear() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sm.instances = make(map[string]interface{})
}
