package application

import (
	"context"
	"sync"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewSingletonManager(t *testing.T) {
	sm := NewSingletonManager()

	if sm == nil {
		t.Fatal("SingletonManager should not be nil")
	}

	if sm.instances == nil {
		t.Fatal("Instances map should be initialized")
	}
}

func TestSingletonManager_Get(t *testing.T) {
	sm := NewSingletonManager()

	// Test getting non-existent instance
	instance, exists := sm.Get("nonexistent")
	if exists {
		t.Error("Expected instance to not exist")
	}
	if instance != nil {
		t.Error("Expected instance to be nil")
	}
}

func TestSingletonManager_Set(t *testing.T) {
	sm := NewSingletonManager()

	testInstance := "test-instance"
	sm.Set("test", testInstance)

	instance, exists := sm.Get("test")
	if !exists {
		t.Error("Expected instance to exist")
	}
	if instance != testInstance {
		t.Errorf("Expected instance %v, got %v", testInstance, instance)
	}
}

func TestSingletonManager_ConcurrentAccess(t *testing.T) {
	sm := NewSingletonManager()

	var wg sync.WaitGroup
	numGoroutines := 10

	// Test concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			sm.Set("key", id)
		}(i)
	}

	wg.Wait()

	// At least one instance should be set
	instance, exists := sm.Get("key")
	if !exists {
		t.Error("Expected at least one instance to be set")
	}
	if instance == nil {
		t.Error("Expected instance to not be nil")
	}
}

func TestLoggerSingleton(t *testing.T) {
	ls := &LoggerSingleton{}

	// Test initial state
	if ls.logger != nil {
		t.Error("Logger should be nil initially")
	}

	// Test getting instance (should create default)
	logger1 := ls.GetInstance()
	if logger1 == nil {
		t.Fatal("Logger should not be nil")
	}

	// Test getting same instance
	logger2 := ls.GetInstance()
	if logger1 != logger2 {
		t.Error("Should return same logger instance")
	}

	// Test setting instance
	customLogger := &DefaultLogger{}
	ls.SetInstance(customLogger)

	logger3 := ls.GetInstance()
	if logger3 != customLogger {
		t.Error("Should return custom logger instance")
	}
}

func TestActorSystemSingleton(t *testing.T) {
	ass := &ActorSystemSingleton{}

	// Test initial state
	if ass.actorSystem != nil {
		t.Error("ActorSystem should be nil initially")
	}

	// Test setting instance
	mockSystem := &MockActorSystem{}
	ass.SetInstance(mockSystem)

	system := ass.GetInstance()
	if system != mockSystem {
		t.Error("Should return set actor system instance")
	}
}

func TestConfigManagerSingleton(t *testing.T) {
	cms := &ConfigManagerSingleton{}

	// Test initial state
	if cms.configManager != nil {
		t.Error("ConfigManager should be nil initially")
	}

	// Test getting instance (should create default)
	config1 := cms.GetInstance()
	if config1 == nil {
		t.Fatal("ConfigManager should not be nil")
	}

	// Test getting same instance
	config2 := cms.GetInstance()
	if config1 != config2 {
		t.Error("Should return same config manager instance")
	}

	// Test setting instance
	customConfig := &DefaultConfigManager{}
	cms.SetInstance(customConfig)

	config3 := cms.GetInstance()
	if config3 != customConfig {
		t.Error("Should return custom config manager instance")
	}
}

func TestLazySingleton(t *testing.T) {
	factory := func() interface{} {
		return "lazy-instance"
	}

	ls := &LazySingleton{
		factory: factory,
	}

	// Test getting instance
	instance1 := ls.GetInstance()
	if instance1 != "lazy-instance" {
		t.Errorf("Expected 'lazy-instance', got %v", instance1)
	}

	// Test getting same instance
	instance2 := ls.GetInstance()
	if instance1 != instance2 {
		t.Error("Should return same instance")
	}
}

func TestLazySingleton_ConcurrentAccess(t *testing.T) {
	factory := func() interface{} {
		time.Sleep(10 * time.Millisecond) // Simulate slow initialization
		return "lazy-instance"
	}

	ls := &LazySingleton{
		factory: factory,
	}

	var wg sync.WaitGroup
	numGoroutines := 10
	instances := make([]interface{}, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			instances[id] = ls.GetInstance()
		}(i)
	}

	wg.Wait()

	// All instances should be the same
	for i := 1; i < numGoroutines; i++ {
		if instances[0] != instances[i] {
			t.Error("All instances should be the same")
		}
	}
}

func TestSingletonRegistry(t *testing.T) {
	sr := NewSingletonRegistry()

	// Test registering singleton
	factory := func() interface{} {
		return "test-instance"
	}
	sr.Register("test", factory)

	// Test getting singleton
	retrieved, exists := sr.Get("test")
	if !exists {
		t.Error("Expected singleton to exist")
	}
	if retrieved != "test-instance" {
		t.Error("Should return same singleton instance")
	}

	// Test getting non-existent singleton
	_, exists = sr.Get("nonexistent")
	if exists {
		t.Error("Expected singleton to not exist")
	}

	// Test listing keys
	keys := sr.GetKeys()
	if len(keys) != 1 {
		t.Errorf("Expected 1 key, got %d", len(keys))
	}
	if keys[0] != "test" {
		t.Errorf("Expected key 'test', got %s", keys[0])
	}
}

func TestDefaultLogger(t *testing.T) {
	logger := &DefaultLogger{}

	// Test all methods (should not panic)
	logger.Debug("debug message", "field1", "value1")
	logger.Info("info message", "field1", "value1")
	logger.Warn("warn message", "field1", "value1")
	logger.Error("error message", "field1", "value1")
	logger.LogActorSpawn("actor1", "TestActor", true, nil)
	logger.LogActorStop("actor1", "normal", true, nil)
	logger.LogActorState("actor1", "running", nil)
}

func TestDefaultConfigManager(t *testing.T) {
	cm := &DefaultConfigManager{
		configs: make(map[string]interface{}),
	}

	// Test setting config
	err := cm.SetConfig("key1", "value1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Test getting config
	value, err := cm.GetConfig("key1")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if value != "value1" {
		t.Errorf("Expected 'value1', got %v", value)
	}

	// Test getting non-existent config
	_, err = cm.GetConfig("nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent config")
	}

	// Test getting all configs
	configs := cm.GetAllConfigs()
	if len(configs) != 1 {
		t.Errorf("Expected 1 config, got %d", len(configs))
	}
	if configs["key1"] != "value1" {
		t.Errorf("Expected 'value1', got %v", configs["key1"])
	}
}

func TestDefaultConfigManager_ConcurrentAccess(t *testing.T) {
	cm := &DefaultConfigManager{
		configs: make(map[string]interface{}),
	}

	var wg sync.WaitGroup
	numGoroutines := 10

	// Test concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			cm.SetConfig("key", id)
		}(i)
	}

	wg.Wait()

	// At least one config should be set
	value, err := cm.GetConfig("key")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if value == nil {
		t.Error("Expected value to not be nil")
	}
}

func TestNewLogger(t *testing.T) {
	logger := NewLogger("test", "INFO", "json")

	if logger == nil {
		t.Fatal("Logger should not be nil")
	}

	// Should be a DefaultLogger
	if _, ok := logger.(*DefaultLogger); !ok {
		t.Fatal("Logger should be DefaultLogger")
	}
}

func TestNewConfigManager(t *testing.T) {
	cm := NewConfigManager()

	if cm == nil {
		t.Fatal("ConfigManager should not be nil")
	}

	// Should be a DefaultConfigManager
	if _, ok := cm.(*DefaultConfigManager); !ok {
		t.Fatal("ConfigManager should be DefaultConfigManager")
	}
}

// MockActorSystem for testing
type MockActorSystem struct{}

func (mas *MockActorSystem) Start(ctx context.Context) error { return nil }
func (mas *MockActorSystem) Stop(ctx context.Context) error  { return nil }
func (mas *MockActorSystem) Spawn(ctx context.Context, name string, actor domain.Actor) (domain.ActorRef, error) {
	return &mockActorRef{path: name}, nil
}
func (mas *MockActorSystem) GetActor(name string) (domain.ActorRef, bool) { return nil, false }
func (mas *MockActorSystem) Wait() error                                  { return nil }
func (mas *MockActorSystem) GetSupervisor() domain.ActorRef               { return nil }
