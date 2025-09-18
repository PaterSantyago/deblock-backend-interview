package application

import (
	"sync"

	"deblock-backend-interview/internal/domain"
)

// EventBusSingleton provides a singleton event bus.
type EventBusSingleton struct {
	eventBus domain.EventBus
	mu       sync.RWMutex
}

// GetInstance returns the singleton event bus instance.
func (ebs *EventBusSingleton) GetInstance() domain.EventBus {
	ebs.mu.RLock()
	if ebs.eventBus != nil {
		ebs.mu.RUnlock()
		return ebs.eventBus
	}
	ebs.mu.RUnlock()

	ebs.mu.Lock()
	defer ebs.mu.Unlock()

	// Double-check locking
	if ebs.eventBus != nil {
		return ebs.eventBus
	}

	ebs.eventBus = NewEventBus()
	return ebs.eventBus
}

// SetInstance sets the event bus instance.
func (ebs *EventBusSingleton) SetInstance(eventBus domain.EventBus) {
	ebs.mu.Lock()
	defer ebs.mu.Unlock()

	ebs.eventBus = eventBus
}

// LoggerSingleton provides a singleton logger.
type LoggerSingleton struct {
	logger Logger
	mu     sync.RWMutex
}

// GetInstance returns the singleton logger instance.
func (ls *LoggerSingleton) GetInstance() Logger {
	ls.mu.RLock()
	if ls.logger != nil {
		ls.mu.RUnlock()
		return ls.logger
	}
	ls.mu.RUnlock()

	ls.mu.Lock()
	defer ls.mu.Unlock()

	// Double-check locking
	if ls.logger != nil {
		return ls.logger
	}

	// Create default logger
	ls.logger = NewLogger("actor-system", "INFO", "json")
	return ls.logger
}

// SetInstance sets the logger instance.
func (ls *LoggerSingleton) SetInstance(logger Logger) {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	ls.logger = logger
}

// ActorSystemSingleton provides a singleton actor system.
type ActorSystemSingleton struct {
	actorSystem domain.ActorSystem
	mu          sync.RWMutex
}

// GetInstance returns the singleton actor system instance.
func (ass *ActorSystemSingleton) GetInstance() domain.ActorSystem {
	ass.mu.RLock()
	if ass.actorSystem != nil {
		ass.mu.RUnlock()
		return ass.actorSystem
	}
	ass.mu.RUnlock()

	ass.mu.Lock()
	defer ass.mu.Unlock()

	// Double-check locking
	if ass.actorSystem != nil {
		return ass.actorSystem
	}

	ass.actorSystem = NewActorSystem("singleton-system")
	return ass.actorSystem
}

// SetInstance sets the actor system instance.
func (ass *ActorSystemSingleton) SetInstance(actorSystem domain.ActorSystem) {
	ass.mu.Lock()
	defer ass.mu.Unlock()

	ass.actorSystem = actorSystem
}

// ConfigManagerSingleton provides a singleton configuration manager.
type ConfigManagerSingleton struct {
	configManager ConfigManager
	mu            sync.RWMutex
}

// GetInstance returns the singleton configuration manager instance.
func (cms *ConfigManagerSingleton) GetInstance() ConfigManager {
	cms.mu.RLock()
	if cms.configManager != nil {
		cms.mu.RUnlock()
		return cms.configManager
	}
	cms.mu.RUnlock()

	cms.mu.Lock()
	defer cms.mu.Unlock()

	// Double-check locking
	if cms.configManager != nil {
		return cms.configManager
	}

	cms.configManager = NewConfigManager()
	return cms.configManager
}

// SetInstance sets the configuration manager instance.
func (cms *ConfigManagerSingleton) SetInstance(configManager ConfigManager) {
	cms.mu.Lock()
	defer cms.mu.Unlock()

	cms.configManager = configManager
}

// Global singletons.
var (
	eventBusSingleton      = &EventBusSingleton{}
	loggerSingleton        = &LoggerSingleton{}
	actorSystemSingleton   = &ActorSystemSingleton{}
	configManagerSingleton = &ConfigManagerSingleton{}
)

// GetEventBus returns the singleton event bus.
func GetEventBus() domain.EventBus {
	return eventBusSingleton.GetInstance()
}

// SetEventBus sets the singleton event bus.
func SetEventBus(eventBus domain.EventBus) {
	eventBusSingleton.SetInstance(eventBus)
}

// GetLogger returns the singleton logger.
func GetLogger() Logger {
	return loggerSingleton.GetInstance()
}

// SetLogger sets the singleton logger.
func SetLogger(logger Logger) {
	loggerSingleton.SetInstance(logger)
}

// GetActorSystem returns the singleton actor system.
func GetActorSystem() domain.ActorSystem {
	return actorSystemSingleton.GetInstance()
}

// SetActorSystem sets the singleton actor system.
func SetActorSystem(actorSystem domain.ActorSystem) {
	actorSystemSingleton.SetInstance(actorSystem)
}

// GetConfigManager returns the singleton configuration manager.
func GetConfigManager() ConfigManager {
	return configManagerSingleton.GetInstance()
}

// SetConfigManager sets the singleton configuration manager.
func SetConfigManager(configManager ConfigManager) {
	configManagerSingleton.SetInstance(configManager)
}
