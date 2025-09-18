package infrastructure

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds the application configuration
type Config struct {
	Server   ServerConfig   `json:"server"`
	Actor    ActorConfig    `json:"actor"`
	Logging  LoggingConfig  `json:"logging"`
	Database DatabaseConfig `json:"database"`
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Host         string        `json:"host"`
	Port         int           `json:"port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	IdleTimeout  time.Duration `json:"idle_timeout"`
}

// ActorConfig holds actor system configuration
type ActorConfig struct {
	SystemName         string        `json:"system_name"`
	MailboxSize        int           `json:"mailbox_size"`
	HeartbeatInterval  time.Duration `json:"heartbeat_interval"`
	AskTimeout         time.Duration `json:"ask_timeout"`
	SupervisorStrategy string        `json:"supervisor_strategy"`
	MaxRetries         int           `json:"max_retries"`
	RestartTimeout     time.Duration `json:"restart_timeout"`
	MaxChildren        int           `json:"max_children"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level      string `json:"level"`
	Format     string `json:"format"`
	Output     string `json:"output"`
	MaxSize    int    `json:"max_size"`
	MaxBackups int    `json:"max_backups"`
	MaxAge     int    `json:"max_age"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password"`
	SSLMode  string `json:"ssl_mode"`
}

// ConfigManager manages application configuration
type ConfigManager struct {
	config *Config
}

// NewConfigManager creates a new configuration manager
func NewConfigManager() *ConfigManager {
	return &ConfigManager{
		config: &Config{},
	}
}

// Load loads configuration from environment variables
func (cm *ConfigManager) Load(ctx context.Context) error {
	cm.config = &Config{
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "localhost"),
			Port:         getEnvAsInt("SERVER_PORT", 8080),
			ReadTimeout:  getEnvAsDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvAsDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getEnvAsDuration("SERVER_IDLE_TIMEOUT", 120*time.Second),
		},
		Actor: ActorConfig{
			SystemName:         getEnv("ACTOR_SYSTEM_NAME", "microservice"),
			MailboxSize:        getEnvAsInt("ACTOR_MAILBOX_SIZE", 1000),
			HeartbeatInterval:  getEnvAsDuration("ACTOR_HEARTBEAT_INTERVAL", 30*time.Second),
			AskTimeout:         getEnvAsDuration("ACTOR_ASK_TIMEOUT", 30*time.Second),
			SupervisorStrategy: getEnv("ACTOR_SUPERVISOR_STRATEGY", "one-for-one"),
			MaxRetries:         getEnvAsInt("ACTOR_MAX_RETRIES", 3),
			RestartTimeout:     getEnvAsDuration("ACTOR_RESTART_TIMEOUT", 10*time.Second),
			MaxChildren:        getEnvAsInt("ACTOR_MAX_CHILDREN", 100),
		},
		Logging: LoggingConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			Format:     getEnv("LOG_FORMAT", "json"),
			Output:     getEnv("LOG_OUTPUT", "stdout"),
			MaxSize:    getEnvAsInt("LOG_MAX_SIZE", 100),
			MaxBackups: getEnvAsInt("LOG_MAX_BACKUPS", 3),
			MaxAge:     getEnvAsInt("LOG_MAX_AGE", 28),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvAsInt("DB_PORT", 5432),
			Database: getEnv("DB_DATABASE", "microservice"),
			Username: getEnv("DB_USERNAME", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
	}

	return nil
}

// Get returns the current configuration
func (cm *ConfigManager) Get() *Config {
	return cm.config
}

// GetServerConfig returns the server configuration
func (cm *ConfigManager) GetServerConfig() ServerConfig {
	return cm.config.Server
}

// GetActorConfig returns the actor configuration
func (cm *ConfigManager) GetActorConfig() ActorConfig {
	return cm.config.Actor
}

// GetLoggingConfig returns the logging configuration
func (cm *ConfigManager) GetLoggingConfig() LoggingConfig {
	return cm.config.Logging
}

// GetDatabaseConfig returns the database configuration
func (cm *ConfigManager) GetDatabaseConfig() DatabaseConfig {
	return cm.config.Database
}

// Update updates the configuration
func (cm *ConfigManager) Update(updater func(*Config)) {
	updater(cm.config)
}

// Validate validates the configuration
func (cm *ConfigManager) Validate() error {
	if cm.config.Server.Port <= 0 || cm.config.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", cm.config.Server.Port)
	}

	if cm.config.Actor.MailboxSize <= 0 {
		return fmt.Errorf("invalid mailbox size: %d", cm.config.Actor.MailboxSize)
	}

	if cm.config.Actor.MaxRetries < 0 {
		return fmt.Errorf("invalid max retries: %d", cm.config.Actor.MaxRetries)
	}

	if cm.config.Actor.MaxChildren <= 0 {
		return fmt.Errorf("invalid max children: %d", cm.config.Actor.MaxChildren)
	}

	return nil
}

// Helper functions for environment variable parsing

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// ConfigProvider defines an interface for configuration providers
type ConfigProvider interface {
	Load(ctx context.Context) error
	Get() *Config
	Validate() error
}

// FileConfigProvider loads configuration from a file
type FileConfigProvider struct {
	filePath string
	config   *Config
}

// NewFileConfigProvider creates a new file configuration provider
func NewFileConfigProvider(filePath string) *FileConfigProvider {
	return &FileConfigProvider{
		filePath: filePath,
		config:   &Config{},
	}
}

// Load loads configuration from a file
func (fcp *FileConfigProvider) Load(ctx context.Context) error {
	// This would implement file loading (JSON, YAML, etc.)
	// For now, return an error indicating it needs to be implemented
	return fmt.Errorf("file configuration provider not implemented")
}

// Get returns the current configuration
func (fcp *FileConfigProvider) Get() *Config {
	return fcp.config
}

// Validate validates the configuration
func (fcp *FileConfigProvider) Validate() error {
	// This would implement validation logic
	return nil
}
