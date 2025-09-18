package infrastructure

import (
	"context"
	"os"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewLogger(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	if logger == nil {
		t.Fatal("Logger should not be nil")
	}

	if logger.config != config {
		t.Fatal("Logger should have the correct config")
	}
}

func TestNewLoggerWithFileOutput(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "file",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	if logger == nil {
		t.Fatal("Logger should not be nil")
	}

	// Clean up log file
	defer os.Remove("logs/microservice.log")
	defer os.Remove("logs")
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		level    string
		expected string
	}{
		{"debug", "DEBUG"},
		{"info", "INFO"},
		{"warn", "WARN"},
		{"warning", "WARN"},
		{"error", "ERROR"},
		{"unknown", "INFO"},
	}

	for _, test := range tests {
		result := parseLogLevel(test.level)
		if result.String() != test.expected {
			t.Errorf("Expected log level %s, got %s", test.expected, result.String())
		}
	}
}

func TestLogger_WithContext(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	ctx := context.Background()
	contextLogger := logger.WithContext(ctx)

	if contextLogger == nil {
		t.Fatal("Context logger should not be nil")
	}

	if contextLogger.config != config {
		t.Fatal("Context logger should have the same config")
	}
}

func TestLogger_WithActor(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := logger.WithActor("/test-actor")

	if actorLogger == nil {
		t.Fatal("Actor logger should not be nil")
	}

	if actorLogger.config != config {
		t.Fatal("Actor logger should have the same config")
	}
}

func TestLogger_WithFields(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	fields := map[string]any{
		"key1": "value1",
		"key2": "value2",
	}

	fieldsLogger := logger.WithFields(fields)

	if fieldsLogger == nil {
		t.Fatal("Fields logger should not be nil")
	}

	if fieldsLogger.config != config {
		t.Fatal("Fields logger should have the same config")
	}
}

func TestNewActorLogger(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	if actorLogger == nil {
		t.Fatal("Actor logger should not be nil")
	}

	if actorLogger.Logger == nil {
		t.Fatal("Actor logger should have a logger")
	}

	if actorLogger.actorPath != "/test-actor" {
		t.Errorf("Expected actor path /test-actor, got %s", actorLogger.actorPath)
	}
}

func TestActorLogger_LogMessage(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	// Test logging successful message
	msg := "test message"
	actorLogger.LogMessage(msg, true)

	// Test logging failed message
	actorLogger.LogMessage(msg, false)

	// This test just verifies the method doesn't panic
}

func TestActorLogger_LogActorState(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	// Test logging state change without error
	actorLogger.LogActorState(domain.ActorStateRunning, nil)

	// Test logging state change with error
	err = &domain.ActorError{Code: "TEST", Message: "test error"}
	actorLogger.LogActorState(domain.ActorStateFailed, err)

	// This test just verifies the method doesn't panic
}

func TestActorLogger_LogLifecycle(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	// Test logging lifecycle event
	details := map[string]any{
		"event": "test-event",
		"data":  "test-data",
	}

	actorLogger.LogLifecycle("test-event", details)

	// This test just verifies the method doesn't panic
}

func TestNewSystemLogger(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	systemLogger := NewSystemLogger(logger, "test-system")

	if systemLogger == nil {
		t.Fatal("System logger should not be nil")
	}

	if systemLogger.Logger == nil {
		t.Fatal("System logger should have a logger")
	}

	if systemLogger.systemName != "test-system" {
		t.Errorf("Expected system name test-system, got %s", systemLogger.systemName)
	}
}

func TestSystemLogger_LogSystemEvent(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	systemLogger := NewSystemLogger(logger, "test-system")

	// Test logging system event
	details := map[string]any{
		"event": "test-event",
		"data":  "test-data",
	}

	systemLogger.LogSystemEvent("test-event", details)

	// This test just verifies the method doesn't panic
}

func TestSystemLogger_LogActorSpawn(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	systemLogger := NewSystemLogger(logger, "test-system")

	// Test logging successful actor spawn
	systemLogger.LogActorSpawn("/test-actor", true, nil)

	// Test logging failed actor spawn
	err = &domain.ActorError{Code: "TEST", Message: "test error"}
	systemLogger.LogActorSpawn("/test-actor", false, err)

	// This test just verifies the method doesn't panic
}

func TestSystemLogger_LogActorStop(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	systemLogger := NewSystemLogger(logger, "test-system")

	// Test logging successful actor stop
	systemLogger.LogActorStop("/test-actor", true, nil)

	// Test logging failed actor stop
	err = &domain.ActorError{Code: "TEST", Message: "test error"}
	systemLogger.LogActorStop("/test-actor", false, err)

	// This test just verifies the method doesn't panic
}

func TestSystemLogger_LogSupervisorEvent(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	systemLogger := NewSystemLogger(logger, "test-system")

	// Test logging supervisor event
	details := map[string]any{
		"event": "test-event",
		"data":  "test-data",
	}

	systemLogger.LogSupervisorEvent("test-event", "/test-actor", details)

	// This test just verifies the method doesn't panic
}

func TestNewLoggingMiddleware(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	// Create mock actor
	actor := &mockActor{}

	middleware := NewLoggingMiddleware(actorLogger, actor)

	if middleware == nil {
		t.Fatal("Logging middleware should not be nil")
	}

	if middleware.logger != actorLogger {
		t.Fatal("Middleware should have the correct logger")
	}

	if middleware.next != actor {
		t.Fatal("Middleware should have the correct next actor")
	}
}

func TestLoggingMiddleware_Receive(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	// Create mock actor
	actor := &mockActor{}

	middleware := NewLoggingMiddleware(actorLogger, actor)

	ctx := context.Background()
	msg := "test message"

	// Test successful message processing
	err = middleware.Receive(ctx, msg)
	if err != nil {
		t.Fatalf("Failed to process message: %v", err)
	}

	// Test failed message processing
	actor.receiveErr = &domain.ActorError{Code: "TEST", Message: "test error"}
	err = middleware.Receive(ctx, msg)
	if err == nil {
		t.Fatal("Should have returned error for failed message processing")
	}
}

func TestLoggingMiddleware_PreStart(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	// Create mock actor
	actor := &mockActor{}

	middleware := NewLoggingMiddleware(actorLogger, actor)

	ctx := context.Background()

	// Test PreStart
	err = middleware.PreStart(ctx)
	if err != nil {
		t.Fatalf("Failed to call PreStart: %v", err)
	}
}

func TestLoggingMiddleware_PostStop(t *testing.T) {
	config := LoggingConfig{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
	}

	logger, err := NewLogger(config)
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	actorLogger := NewActorLogger(logger, "/test-actor")

	// Create mock actor
	actor := &mockActor{}

	middleware := NewLoggingMiddleware(actorLogger, actor)

	ctx := context.Background()

	// Test PostStop
	err = middleware.PostStop(ctx)
	if err != nil {
		t.Fatalf("Failed to call PostStop: %v", err)
	}
}

// Mock actor for testing
type mockActor struct {
	receiveErr error
}

func (m *mockActor) Receive(ctx context.Context, msg domain.Message) error {
	return m.receiveErr
}

func (m *mockActor) PreStart(ctx context.Context) error {
	return nil
}

func (m *mockActor) PostStop(ctx context.Context) error {
	return nil
}
