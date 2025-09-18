package application

import (
	"fmt"
	"sync"
)

// Logger interface for logging.
type Logger interface {
	Debug(msg string, fields ...interface{})
	Info(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	LogActorSpawn(actorName string, actorType string, success bool, err error)
	LogActorStop(actorName string, reason string, success bool, err error)
	LogActorState(actorName string, state string, err error)
}

// ConfigManager interface for configuration management.
type ConfigManager interface {
	GetConfig(key string) (interface{}, error)
	SetConfig(key string, value interface{}) error
	GetAllConfigs() map[string]interface{}
}

// NewLogger creates a new logger instance.
func NewLogger(name string, level string, format string) Logger {
	return &DefaultLogger{}
}

// DefaultLogger provides a default logger implementation.
type DefaultLogger struct{}

func (dl *DefaultLogger) Debug(msg string, fields ...interface{})                                   {}
func (dl *DefaultLogger) Info(msg string, fields ...interface{})                                    {}
func (dl *DefaultLogger) Warn(msg string, fields ...interface{})                                    {}
func (dl *DefaultLogger) Error(msg string, fields ...interface{})                                   {}
func (dl *DefaultLogger) LogActorSpawn(actorName string, actorType string, success bool, err error) {}
func (dl *DefaultLogger) LogActorStop(actorName string, reason string, success bool, err error)     {}
func (dl *DefaultLogger) LogActorState(actorName string, state string, err error)                   {}

// NewConfigManager creates a new configuration manager instance.
func NewConfigManager() ConfigManager {
	return &DefaultConfigManager{
		configs: make(map[string]interface{}),
	}
}

// DefaultConfigManager provides a default configuration manager implementation.
type DefaultConfigManager struct {
	configs map[string]interface{}
	mu      sync.RWMutex
}

func (dcm *DefaultConfigManager) GetConfig(key string) (interface{}, error) {
	dcm.mu.RLock()
	defer dcm.mu.RUnlock()
	value, exists := dcm.configs[key]
	if !exists {
		return nil, fmt.Errorf("config key %s not found", key)
	}
	return value, nil
}

func (dcm *DefaultConfigManager) SetConfig(key string, value interface{}) error {
	dcm.mu.Lock()
	defer dcm.mu.Unlock()
	dcm.configs[key] = value
	return nil
}

func (dcm *DefaultConfigManager) GetAllConfigs() map[string]interface{} {
	dcm.mu.RLock()
	defer dcm.mu.RUnlock()
	result := make(map[string]interface{})
	for k, v := range dcm.configs {
		result[k] = v
	}
	return result
}
