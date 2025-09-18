package infrastructure

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"deblock-backend-interview/internal/domain"
)

// Logger provides structured logging for the actor system
type Logger struct {
	logger *slog.Logger
	config LoggingConfig
}

// NewLogger creates a new logger
func NewLogger(config LoggingConfig) (*Logger, error) {
	var writer io.Writer
	var err error

	switch config.Output {
	case "stdout":
		writer = os.Stdout
	case "stderr":
		writer = os.Stderr
	case "file":
		// Create logs directory if it doesn't exist
		if err := os.MkdirAll("logs", 0o755); err != nil {
			return nil, fmt.Errorf("failed to create logs directory: %w", err)
		}

		logFile := filepath.Join("logs", "microservice.log")
		writer, err = os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
	default:
		writer = os.Stdout
	}

	var handler slog.Handler
	switch config.Format {
	case "json":
		handler = slog.NewJSONHandler(writer, &slog.HandlerOptions{
			Level: parseLogLevel(config.Level),
		})
	case "text":
		handler = slog.NewTextHandler(writer, &slog.HandlerOptions{
			Level: parseLogLevel(config.Level),
		})
	default:
		handler = slog.NewJSONHandler(writer, &slog.HandlerOptions{
			Level: parseLogLevel(config.Level),
		})
	}

	return &Logger{
		logger: slog.New(handler),
		config: config,
	}, nil
}

// parseLogLevel parses log level from string
func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, args ...any) {
	l.logger.Debug(msg, args...)
}

// Info logs an info message
func (l *Logger) Info(msg string, args ...any) {
	l.logger.Info(msg, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, args ...any) {
	l.logger.Warn(msg, args...)
}

// Error logs an error message
func (l *Logger) Error(msg string, args ...any) {
	l.logger.Error(msg, args...)
}

// WithContext creates a logger with context
func (l *Logger) WithContext(ctx context.Context) *Logger {
	return &Logger{
		logger: l.logger.With("context", ctx),
		config: l.config,
	}
}

// WithActor creates a logger with actor context
func (l *Logger) WithActor(actorPath string) *Logger {
	return &Logger{
		logger: l.logger.With("actor", actorPath),
		config: l.config,
	}
}

// WithFields creates a logger with additional fields
func (l *Logger) WithFields(fields map[string]any) *Logger {
	args := make([]any, 0, len(fields)*2)
	for k, v := range fields {
		args = append(args, k, v)
	}

	return &Logger{
		logger: l.logger.With(args...),
		config: l.config,
	}
}

// ActorLogger provides specialized logging for actors
type ActorLogger struct {
	*Logger
	actorPath string
}

// NewActorLogger creates a new actor logger
func NewActorLogger(logger *Logger, actorPath string) *ActorLogger {
	return &ActorLogger{
		Logger:    logger.WithActor(actorPath),
		actorPath: actorPath,
	}
}

// LogMessage logs a message being processed
func (al *ActorLogger) LogMessage(msg domain.Message, success bool) {
	fields := map[string]any{
		"message_type": fmt.Sprintf("%T", msg),
		"success":      success,
		"timestamp":    time.Now(),
	}

	if success {
		al.Info("Message processed successfully", fields)
	} else {
		al.Error("Message processing failed", fields)
	}
}

// LogActorState logs actor state changes
func (al *ActorLogger) LogActorState(state domain.ActorState, err error) {
	fields := map[string]any{
		"state":     state.String(),
		"timestamp": time.Now(),
	}

	if err != nil {
		fields["error"] = err.Error()
		al.Error("Actor state changed", fields)
	} else {
		al.Info("Actor state changed", fields)
	}
}

// LogLifecycle logs actor lifecycle events
func (al *ActorLogger) LogLifecycle(event string, details map[string]any) {
	fields := map[string]any{
		"event":     event,
		"timestamp": time.Now(),
	}

	for k, v := range details {
		fields[k] = v
	}

	al.Info("Actor lifecycle event", fields)
}

// SystemLogger provides logging for the actor system
type SystemLogger struct {
	*Logger
	systemName string
}

// NewSystemLogger creates a new system logger
func NewSystemLogger(logger *Logger, systemName string) *SystemLogger {
	return &SystemLogger{
		Logger:     logger.WithFields(map[string]any{"system": systemName}),
		systemName: systemName,
	}
}

// LogSystemEvent logs system-level events
func (sl *SystemLogger) LogSystemEvent(event string, details map[string]any) {
	fields := map[string]any{
		"event":     event,
		"timestamp": time.Now(),
	}

	for k, v := range details {
		fields[k] = v
	}

	sl.Info("System event", fields)
}

// LogActorSpawn logs actor spawning
func (sl *SystemLogger) LogActorSpawn(actorPath string, success bool, err error) {
	fields := map[string]any{
		"actor_path": actorPath,
		"success":    success,
		"timestamp":  time.Now(),
	}

	if err != nil {
		fields["error"] = err.Error()
		sl.Error("Actor spawn failed", fields)
	} else {
		sl.Info("Actor spawned", fields)
	}
}

// LogActorStop logs actor stopping
func (sl *SystemLogger) LogActorStop(actorPath string, success bool, err error) {
	fields := map[string]any{
		"actor_path": actorPath,
		"success":    success,
		"timestamp":  time.Now(),
	}

	if err != nil {
		fields["error"] = err.Error()
		sl.Error("Actor stop failed", fields)
	} else {
		sl.Info("Actor stopped", fields)
	}
}

// LogSupervisorEvent logs supervisor events
func (sl *SystemLogger) LogSupervisorEvent(event string, actorPath string, details map[string]any) {
	fields := map[string]any{
		"event":      event,
		"actor_path": actorPath,
		"timestamp":  time.Now(),
	}

	for k, v := range details {
		fields[k] = v
	}

	sl.Info("Supervisor event", fields)
}

// LoggingMiddleware provides middleware for actor message logging
type LoggingMiddleware struct {
	logger *ActorLogger
	next   domain.Actor
}

// NewLoggingMiddleware creates a new logging middleware
func NewLoggingMiddleware(logger *ActorLogger, next domain.Actor) *LoggingMiddleware {
	return &LoggingMiddleware{
		logger: logger,
		next:   next,
	}
}

// Receive implements the Actor interface with logging
func (lm *LoggingMiddleware) Receive(ctx context.Context, msg domain.Message) error {
	start := time.Now()

	lm.logger.Debug("Processing message", "message_type", fmt.Sprintf("%T", msg))

	err := lm.next.Receive(ctx, msg)

	duration := time.Since(start)
	lm.logger.LogMessage(msg, err == nil)

	if err != nil {
		lm.logger.Error("Message processing failed", "error", err, "duration", duration)
	} else {
		lm.logger.Debug("Message processed successfully", "duration", duration)
	}

	return err
}

// PreStart implements the Actor interface
func (lm *LoggingMiddleware) PreStart(ctx context.Context) error {
	lm.logger.LogLifecycle("pre_start", nil)
	return lm.next.PreStart(ctx)
}

// PostStop implements the Actor interface
func (lm *LoggingMiddleware) PostStop(ctx context.Context) error {
	lm.logger.LogLifecycle("post_stop", nil)
	return lm.next.PostStop(ctx)
}
