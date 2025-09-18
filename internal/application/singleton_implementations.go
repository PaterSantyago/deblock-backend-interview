package application

import "sync"

// LazySingleton provides a lazy singleton implementation.
type LazySingleton struct {
	instance interface{}
	factory  func() interface{}
	mu       sync.RWMutex
}

// NewLazySingleton creates a new lazy singleton.
func NewLazySingleton(factory func() interface{}) *LazySingleton {
	return &LazySingleton{
		factory: factory,
	}
}

// GetInstance returns the singleton instance.
func (ls *LazySingleton) GetInstance() interface{} {
	ls.mu.RLock()
	if ls.instance != nil {
		ls.mu.RUnlock()
		return ls.instance
	}
	ls.mu.RUnlock()

	ls.mu.Lock()
	defer ls.mu.Unlock()

	// Double-check locking
	if ls.instance != nil {
		return ls.instance
	}

	ls.instance = ls.factory()
	return ls.instance
}

// SetInstance sets the singleton instance.
func (ls *LazySingleton) SetInstance(instance interface{}) {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	ls.instance = instance
}

// ThreadSafeSingleton provides a thread-safe singleton implementation.
type ThreadSafeSingleton struct {
	instance interface{}
	factory  func() interface{}
	once     sync.Once
}

// NewThreadSafeSingleton creates a new thread-safe singleton.
func NewThreadSafeSingleton(factory func() interface{}) *ThreadSafeSingleton {
	return &ThreadSafeSingleton{
		factory: factory,
	}
}

// GetInstance returns the singleton instance.
func (tss *ThreadSafeSingleton) GetInstance() interface{} {
	tss.once.Do(func() {
		tss.instance = tss.factory()
	})
	return tss.instance
}

// SetInstance sets the singleton instance.
func (tss *ThreadSafeSingleton) SetInstance(instance interface{}) {
	tss.instance = instance
}

// SingletonRegistry manages multiple singletons.
type SingletonRegistry struct {
	singletons map[string]*LazySingleton
	mu         sync.RWMutex
}

// NewSingletonRegistry creates a new singleton registry.
func NewSingletonRegistry() *SingletonRegistry {
	return &SingletonRegistry{
		singletons: make(map[string]*LazySingleton),
	}
}

// Register registers a singleton factory.
func (sr *SingletonRegistry) Register(key string, factory func() interface{}) {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	sr.singletons[key] = NewLazySingleton(factory)
}

// Get gets a singleton instance.
func (sr *SingletonRegistry) Get(key string) (interface{}, bool) {
	sr.mu.RLock()
	singleton, exists := sr.singletons[key]
	sr.mu.RUnlock()

	if !exists {
		return nil, false
	}

	return singleton.GetInstance(), true
}

// Set sets a singleton instance.
func (sr *SingletonRegistry) Set(key string, instance interface{}) {
	sr.mu.RLock()
	singleton, exists := sr.singletons[key]
	sr.mu.RUnlock()

	if exists {
		singleton.SetInstance(instance)
	}
}

// Remove removes a singleton.
func (sr *SingletonRegistry) Remove(key string) {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	delete(sr.singletons, key)
}

// Clear clears all singletons.
func (sr *SingletonRegistry) Clear() {
	sr.mu.Lock()
	defer sr.mu.Unlock()

	sr.singletons = make(map[string]*LazySingleton)
}

// GetKeys returns all singleton keys.
func (sr *SingletonRegistry) GetKeys() []string {
	sr.mu.RLock()
	defer sr.mu.RUnlock()

	keys := make([]string, 0, len(sr.singletons))
	for key := range sr.singletons {
		keys = append(keys, key)
	}
	return keys
}
