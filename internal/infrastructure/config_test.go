package infrastructure

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestNewConfigManager(t *testing.T) {
	cm := NewConfigManager()

	if cm == nil {
		t.Fatal("Config manager should not be nil")
	}

	if cm.config == nil {
		t.Fatal("Config should be initialized")
	}
}

func TestConfigManager_Load(t *testing.T) {
	// Set environment variables
	os.Setenv("SERVER_HOST", "test-host")
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("SERVER_READ_TIMEOUT", "60s")
	os.Setenv("SERVER_WRITE_TIMEOUT", "60s")
	os.Setenv("SERVER_IDLE_TIMEOUT", "180s")
	os.Setenv("ACTOR_SYSTEM_NAME", "test-system")
	os.Setenv("ACTOR_MAILBOX_SIZE", "2000")
	os.Setenv("ACTOR_HEARTBEAT_INTERVAL", "60s")
	os.Setenv("ACTOR_ASK_TIMEOUT", "60s")
	os.Setenv("ACTOR_SUPERVISOR_STRATEGY", "all-for-one")
	os.Setenv("ACTOR_MAX_RETRIES", "5")
	os.Setenv("ACTOR_RESTART_TIMEOUT", "20s")
	os.Setenv("ACTOR_MAX_CHILDREN", "200")
	os.Setenv("LOG_LEVEL", "debug")
	os.Setenv("LOG_FORMAT", "text")
	os.Setenv("LOG_OUTPUT", "stderr")
	os.Setenv("LOG_MAX_SIZE", "200")
	os.Setenv("LOG_MAX_BACKUPS", "5")
	os.Setenv("LOG_MAX_AGE", "30")
	os.Setenv("DB_HOST", "test-db-host")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_DATABASE", "test-db")
	os.Setenv("DB_USERNAME", "test-user")
	os.Setenv("DB_PASSWORD", "test-pass")
	os.Setenv("DB_SSL_MODE", "require")

	defer func() {
		// Clean up environment variables
		os.Unsetenv("SERVER_HOST")
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("SERVER_READ_TIMEOUT")
		os.Unsetenv("SERVER_WRITE_TIMEOUT")
		os.Unsetenv("SERVER_IDLE_TIMEOUT")
		os.Unsetenv("ACTOR_SYSTEM_NAME")
		os.Unsetenv("ACTOR_MAILBOX_SIZE")
		os.Setenv("ACTOR_HEARTBEAT_INTERVAL", "")
		os.Unsetenv("ACTOR_ASK_TIMEOUT")
		os.Unsetenv("ACTOR_SUPERVISOR_STRATEGY")
		os.Unsetenv("ACTOR_MAX_RETRIES")
		os.Unsetenv("ACTOR_RESTART_TIMEOUT")
		os.Unsetenv("ACTOR_MAX_CHILDREN")
		os.Unsetenv("LOG_LEVEL")
		os.Unsetenv("LOG_FORMAT")
		os.Unsetenv("LOG_OUTPUT")
		os.Unsetenv("LOG_MAX_SIZE")
		os.Unsetenv("LOG_MAX_BACKUPS")
		os.Unsetenv("LOG_MAX_AGE")
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_DATABASE")
		os.Unsetenv("DB_USERNAME")
		os.Unsetenv("DB_PASSWORD")
		os.Unsetenv("DB_SSL_MODE")
	}()

	cm := NewConfigManager()
	ctx := context.Background()

	err := cm.Load(ctx)
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	config := cm.Get()

	// Test server configuration
	if config.Server.Host != "test-host" {
		t.Errorf("Expected server host test-host, got %s", config.Server.Host)
	}

	if config.Server.Port != 9090 {
		t.Errorf("Expected server port 9090, got %d", config.Server.Port)
	}

	if config.Server.ReadTimeout != 60*time.Second {
		t.Errorf("Expected server read timeout 60s, got %v", config.Server.ReadTimeout)
	}

	if config.Server.WriteTimeout != 60*time.Second {
		t.Errorf("Expected server write timeout 60s, got %v", config.Server.WriteTimeout)
	}

	if config.Server.IdleTimeout != 180*time.Second {
		t.Errorf("Expected server idle timeout 180s, got %v", config.Server.IdleTimeout)
	}

	// Test actor configuration
	if config.Actor.SystemName != "test-system" {
		t.Errorf("Expected actor system name test-system, got %s", config.Actor.SystemName)
	}

	if config.Actor.MailboxSize != 2000 {
		t.Errorf("Expected actor mailbox size 2000, got %d", config.Actor.MailboxSize)
	}

	if config.Actor.HeartbeatInterval != 60*time.Second {
		t.Errorf("Expected actor heartbeat interval 60s, got %v", config.Actor.HeartbeatInterval)
	}

	if config.Actor.AskTimeout != 60*time.Second {
		t.Errorf("Expected actor ask timeout 60s, got %v", config.Actor.AskTimeout)
	}

	if config.Actor.SupervisorStrategy != "all-for-one" {
		t.Errorf("Expected actor supervisor strategy all-for-one, got %s", config.Actor.SupervisorStrategy)
	}

	if config.Actor.MaxRetries != 5 {
		t.Errorf("Expected actor max retries 5, got %d", config.Actor.MaxRetries)
	}

	if config.Actor.RestartTimeout != 20*time.Second {
		t.Errorf("Expected actor restart timeout 20s, got %v", config.Actor.RestartTimeout)
	}

	if config.Actor.MaxChildren != 200 {
		t.Errorf("Expected actor max children 200, got %d", config.Actor.MaxChildren)
	}

	// Test logging configuration
	if config.Logging.Level != "debug" {
		t.Errorf("Expected log level debug, got %s", config.Logging.Level)
	}

	if config.Logging.Format != "text" {
		t.Errorf("Expected log format text, got %s", config.Logging.Format)
	}

	if config.Logging.Output != "stderr" {
		t.Errorf("Expected log output stderr, got %s", config.Logging.Output)
	}

	if config.Logging.MaxSize != 200 {
		t.Errorf("Expected log max size 200, got %d", config.Logging.MaxSize)
	}

	if config.Logging.MaxBackups != 5 {
		t.Errorf("Expected log max backups 5, got %d", config.Logging.MaxBackups)
	}

	if config.Logging.MaxAge != 30 {
		t.Errorf("Expected log max age 30, got %d", config.Logging.MaxAge)
	}

	// Test database configuration
	if config.Database.Host != "test-db-host" {
		t.Errorf("Expected database host test-db-host, got %s", config.Database.Host)
	}

	if config.Database.Port != 5433 {
		t.Errorf("Expected database port 5433, got %d", config.Database.Port)
	}

	if config.Database.Database != "test-db" {
		t.Errorf("Expected database name test-db, got %s", config.Database.Database)
	}

	if config.Database.Username != "test-user" {
		t.Errorf("Expected database username test-user, got %s", config.Database.Username)
	}

	if config.Database.Password != "test-pass" {
		t.Errorf("Expected database password test-pass, got %s", config.Database.Password)
	}

	if config.Database.SSLMode != "require" {
		t.Errorf("Expected database SSL mode require, got %s", config.Database.SSLMode)
	}
}

func TestConfigManager_LoadWithDefaults(t *testing.T) {
	// Clear environment variables
	os.Clearenv()

	cm := NewConfigManager()
	ctx := context.Background()

	err := cm.Load(ctx)
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	config := cm.Get()

	// Test default values
	if config.Server.Host != "localhost" {
		t.Errorf("Expected default server host localhost, got %s", config.Server.Host)
	}

	if config.Server.Port != 8080 {
		t.Errorf("Expected default server port 8080, got %d", config.Server.Port)
	}

	if config.Actor.SystemName != "microservice" {
		t.Errorf("Expected default actor system name microservice, got %s", config.Actor.SystemName)
	}

	if config.Actor.MailboxSize != 1000 {
		t.Errorf("Expected default actor mailbox size 1000, got %d", config.Actor.MailboxSize)
	}

	if config.Logging.Level != "info" {
		t.Errorf("Expected default log level info, got %s", config.Logging.Level)
	}

	if config.Logging.Format != "json" {
		t.Errorf("Expected default log format json, got %s", config.Logging.Format)
	}

	if config.Logging.Output != "stdout" {
		t.Errorf("Expected default log output stdout, got %s", config.Logging.Output)
	}
}

func TestConfigManager_Validate(t *testing.T) {
	cm := NewConfigManager()

	// Load default configuration first
	err := cm.Load(context.Background())
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	// Test valid configuration
	err = cm.Validate()
	if err != nil {
		t.Fatalf("Valid configuration should not fail validation: %v", err)
	}

	// Test invalid server port
	cm.config.Server.Port = 0
	err = cm.Validate()
	if err == nil {
		t.Fatal("Invalid server port should fail validation")
	}

	// Reset port
	cm.config.Server.Port = 8080

	// Test invalid mailbox size
	cm.config.Actor.MailboxSize = 0
	err = cm.Validate()
	if err == nil {
		t.Fatal("Invalid mailbox size should fail validation")
	}

	// Reset mailbox size
	cm.config.Actor.MailboxSize = 1000

	// Test invalid max retries
	cm.config.Actor.MaxRetries = -1
	err = cm.Validate()
	if err == nil {
		t.Fatal("Invalid max retries should fail validation")
	}

	// Reset max retries
	cm.config.Actor.MaxRetries = 3

	// Test invalid max children
	cm.config.Actor.MaxChildren = 0
	err = cm.Validate()
	if err == nil {
		t.Fatal("Invalid max children should fail validation")
	}
}

func TestConfigManager_GetServerConfig(t *testing.T) {
	cm := NewConfigManager()

	// Load default configuration first
	err := cm.Load(context.Background())
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	config := cm.GetServerConfig()

	if config.Host != "localhost" {
		t.Errorf("Expected default server host localhost, got %s", config.Host)
	}

	if config.Port != 8080 {
		t.Errorf("Expected default server port 8080, got %d", config.Port)
	}
}

func TestConfigManager_GetActorConfig(t *testing.T) {
	cm := NewConfigManager()

	// Load default configuration first
	err := cm.Load(context.Background())
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	config := cm.GetActorConfig()

	if config.SystemName != "microservice" {
		t.Errorf("Expected default actor system name microservice, got %s", config.SystemName)
	}

	if config.MailboxSize != 1000 {
		t.Errorf("Expected default actor mailbox size 1000, got %d", config.MailboxSize)
	}
}

func TestConfigManager_GetLoggingConfig(t *testing.T) {
	cm := NewConfigManager()

	// Load default configuration first
	err := cm.Load(context.Background())
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	config := cm.GetLoggingConfig()

	if config.Level != "info" {
		t.Errorf("Expected default log level info, got %s", config.Level)
	}

	if config.Format != "json" {
		t.Errorf("Expected default log format json, got %s", config.Format)
	}
}

func TestConfigManager_GetDatabaseConfig(t *testing.T) {
	cm := NewConfigManager()

	// Load default configuration first
	err := cm.Load(context.Background())
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	config := cm.GetDatabaseConfig()

	if config.Host != "localhost" {
		t.Errorf("Expected default database host localhost, got %s", config.Host)
	}

	if config.Port != 5432 {
		t.Errorf("Expected default database port 5432, got %d", config.Port)
	}
}

func TestConfigManager_Update(t *testing.T) {
	cm := NewConfigManager()

	// Update configuration
	cm.Update(func(config *Config) {
		config.Server.Port = 9090
		config.Actor.SystemName = "updated-system"
	})

	config := cm.Get()

	if config.Server.Port != 9090 {
		t.Errorf("Expected updated server port 9090, got %d", config.Server.Port)
	}

	if config.Actor.SystemName != "updated-system" {
		t.Errorf("Expected updated actor system name updated-system, got %s", config.Actor.SystemName)
	}
}

func TestGetEnv(t *testing.T) {
	// Test with existing environment variable
	os.Setenv("TEST_VAR", "test-value")
	defer os.Unsetenv("TEST_VAR")

	result := getEnv("TEST_VAR", "default-value")
	if result != "test-value" {
		t.Errorf("Expected test-value, got %s", result)
	}

	// Test with non-existing environment variable
	result = getEnv("NON_EXISTING_VAR", "default-value")
	if result != "default-value" {
		t.Errorf("Expected default-value, got %s", result)
	}
}

func TestGetEnvAsInt(t *testing.T) {
	// Test with valid integer
	os.Setenv("TEST_INT", "42")
	defer os.Unsetenv("TEST_INT")

	result := getEnvAsInt("TEST_INT", 0)
	if result != 42 {
		t.Errorf("Expected 42, got %d", result)
	}

	// Test with invalid integer
	os.Setenv("TEST_INVALID_INT", "not-a-number")
	defer os.Unsetenv("TEST_INVALID_INT")

	result = getEnvAsInt("TEST_INVALID_INT", 10)
	if result != 10 {
		t.Errorf("Expected 10, got %d", result)
	}

	// Test with non-existing environment variable
	result = getEnvAsInt("NON_EXISTING_INT", 20)
	if result != 20 {
		t.Errorf("Expected 20, got %d", result)
	}
}

func TestGetEnvAsDuration(t *testing.T) {
	// Test with valid duration
	os.Setenv("TEST_DURATION", "30s")
	defer os.Unsetenv("TEST_DURATION")

	result := getEnvAsDuration("TEST_DURATION", 10*time.Second)
	if result != 30*time.Second {
		t.Errorf("Expected 30s, got %v", result)
	}

	// Test with invalid duration
	os.Setenv("TEST_INVALID_DURATION", "not-a-duration")
	defer os.Unsetenv("TEST_INVALID_DURATION")

	result = getEnvAsDuration("TEST_INVALID_DURATION", 5*time.Second)
	if result != 5*time.Second {
		t.Errorf("Expected 5s, got %v", result)
	}

	// Test with non-existing environment variable
	result = getEnvAsDuration("NON_EXISTING_DURATION", 15*time.Second)
	if result != 15*time.Second {
		t.Errorf("Expected 15s, got %v", result)
	}
}

func TestNewFileConfigProvider(t *testing.T) {
	provider := NewFileConfigProvider("test-config.json")

	if provider == nil {
		t.Fatal("File config provider should not be nil")
	}

	if provider.filePath != "test-config.json" {
		t.Errorf("Expected file path test-config.json, got %s", provider.filePath)
	}

	if provider.config == nil {
		t.Fatal("Config should be initialized")
	}
}

func TestFileConfigProvider_Load(t *testing.T) {
	provider := NewFileConfigProvider("test-config.json")

	ctx := context.Background()
	err := provider.Load(ctx)

	// This should fail because file loading is not implemented
	if err == nil {
		t.Fatal("Should have failed for unimplemented file loading")
	}
}

func TestFileConfigProvider_Get(t *testing.T) {
	provider := NewFileConfigProvider("test-config.json")

	config := provider.Get()

	if config == nil {
		t.Fatal("Config should not be nil")
	}
}

func TestFileConfigProvider_Validate(t *testing.T) {
	provider := NewFileConfigProvider("test-config.json")

	err := provider.Validate()
	// This should not fail because validation is not implemented
	if err != nil {
		t.Fatalf("Validation should not fail: %v", err)
	}
}
