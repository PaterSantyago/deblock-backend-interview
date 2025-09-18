package application

import (
	"context"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewGracefulShutdown(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 30*time.Second)

	if gs == nil {
		t.Fatal("Graceful shutdown should not be nil")
	}

	if gs.system != as {
		t.Fatal("Graceful shutdown should have the correct system")
	}

	if gs.shutdownTimeout != 30*time.Second {
		t.Errorf("Expected shutdown timeout 30s, got %v", gs.shutdownTimeout)
	}

	if len(gs.shutdownSteps) == 0 {
		t.Fatal("Default shutdown steps should be added")
	}
}

func TestGracefulShutdown_AddStep(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 30*time.Second)

	// Add custom step
	step := ShutdownStep{
		Name:        "custom-step",
		Execute:     func(ctx context.Context) error { return nil },
		Timeout:     5 * time.Second,
		Required:    true,
		Description: "Custom shutdown step",
	}

	gs.AddStep(step)

	// Verify step was added
	if len(gs.shutdownSteps) != 5 { // 4 default + 1 custom
		t.Errorf("Expected 5 shutdown steps, got %d", len(gs.shutdownSteps))
	}

	// Verify custom step is last
	lastStep := gs.shutdownSteps[len(gs.shutdownSteps)-1]
	if lastStep.Name != "custom-step" {
		t.Errorf("Expected last step to be custom-step, got %s", lastStep.Name)
	}
}

func TestGracefulShutdown_Shutdown(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 30*time.Second)

	ctx := context.Background()

	// Test shutdown
	err := gs.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Failed to shutdown: %v", err)
	}

	// Verify system is stopped
	if !as.stopped {
		t.Fatal("System should be stopped after shutdown")
	}
}

func TestGracefulShutdown_ShutdownWithTimeout(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 100*time.Millisecond)

	// Add slow step
	slowStep := ShutdownStep{
		Name: "slow-step",
		Execute: func(ctx context.Context) error {
			// Check if context is cancelled
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(200 * time.Millisecond):
				return nil
			}
		},
		Timeout:  50 * time.Millisecond,
		Required: true,
	}

	gs.AddStep(slowStep)

	ctx := context.Background()

	// Test shutdown with timeout
	err := gs.Shutdown(ctx)
	if err == nil {
		t.Fatal("Should have timed out")
	}
}

func TestGracefulShutdown_ShutdownWithRequiredStepFailure(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 30*time.Second)

	// Add failing required step
	failingStep := ShutdownStep{
		Name: "failing-step",
		Execute: func(ctx context.Context) error {
			return &domain.ActorError{Code: "TEST", Message: "test error"}
		},
		Timeout:  5 * time.Second,
		Required: true,
	}

	gs.AddStep(failingStep)

	ctx := context.Background()

	// Test shutdown with required step failure
	err := gs.Shutdown(ctx)
	if err == nil {
		t.Fatal("Should have failed due to required step failure")
	}
}

func TestGracefulShutdown_ShutdownWithNonRequiredStepFailure(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 30*time.Second)

	// Add failing non-required step
	failingStep := ShutdownStep{
		Name: "failing-step",
		Execute: func(ctx context.Context) error {
			return &domain.ActorError{Code: "TEST", Message: "test error"}
		},
		Timeout:  5 * time.Second,
		Required: false,
	}

	gs.AddStep(failingStep)

	ctx := context.Background()

	// Test shutdown with non-required step failure
	err := gs.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Should not fail due to non-required step failure: %v", err)
	}
}

func TestNewShutdownManager(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	sm := NewShutdownManager(as, 30*time.Second)

	if sm == nil {
		t.Fatal("Shutdown manager should not be nil")
	}

	if sm.gracefulShutdown == nil {
		t.Fatal("Shutdown manager should have graceful shutdown")
	}

	if sm.shutdownCh == nil {
		t.Fatal("Shutdown manager should have shutdown channel")
	}

	if sm.shuttingDown {
		t.Fatal("Shutdown manager should not be shutting down initially")
	}
}

func TestShutdownManager_Shutdown(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	sm := NewShutdownManager(as, 30*time.Second)

	ctx := context.Background()

	// Test shutdown
	err := sm.Shutdown(ctx)
	if err != nil {
		t.Fatalf("Failed to shutdown: %v", err)
	}

	// Verify shutdown state
	if !sm.IsShuttingDown() {
		t.Fatal("Shutdown manager should be shutting down")
	}

	// Test shutdown when already shutting down
	err = sm.Shutdown(ctx)
	if err == nil {
		t.Fatal("Should not be able to shutdown when already shutting down")
	}
}

func TestShutdownManager_IsShuttingDown(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	sm := NewShutdownManager(as, 30*time.Second)

	// Test initial state
	if sm.IsShuttingDown() {
		t.Fatal("Shutdown manager should not be shutting down initially")
	}

	// Test after shutdown
	ctx := context.Background()
	sm.Shutdown(ctx)

	if !sm.IsShuttingDown() {
		t.Fatal("Shutdown manager should be shutting down after shutdown")
	}
}

func TestShutdownManager_WaitForShutdown(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	sm := NewShutdownManager(as, 30*time.Second)

	// Test wait for shutdown in goroutine
	done := make(chan bool)
	go func() {
		sm.WaitForShutdown()
		done <- true
	}()

	// Shutdown in another goroutine
	go func() {
		time.Sleep(100 * time.Millisecond)
		sm.Shutdown(context.Background())
	}()

	// Wait for shutdown to complete
	select {
	case <-done:
		// Shutdown completed
	case <-time.After(1 * time.Second):
		t.Fatal("WaitForShutdown should have completed")
	}
}

func TestShutdownManager_AddShutdownStep(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	sm := NewShutdownManager(as, 30*time.Second)

	// Add custom step
	step := ShutdownStep{
		Name:        "custom-step",
		Execute:     func(ctx context.Context) error { return nil },
		Timeout:     5 * time.Second,
		Required:    true,
		Description: "Custom shutdown step",
	}

	sm.AddShutdownStep(step)

	// Verify step was added
	steps := sm.GetShutdownSteps()
	if len(steps) != 5 { // 4 default + 1 custom
		t.Errorf("Expected 5 shutdown steps, got %d", len(steps))
	}

	// Verify custom step is last
	lastStep := steps[len(steps)-1]
	if lastStep.Name != "custom-step" {
		t.Errorf("Expected last step to be custom-step, got %s", lastStep.Name)
	}
}

func TestShutdownManager_GetShutdownSteps(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	sm := NewShutdownManager(as, 30*time.Second)

	// Get shutdown steps
	steps := sm.GetShutdownSteps()

	if len(steps) != 4 {
		t.Errorf("Expected 4 default shutdown steps, got %d", len(steps))
	}

	// Verify step names
	expectedNames := []string{
		"stop_accepting_new_actors",
		"drain_actor_mailboxes",
		"stop_actors",
		"cleanup_resources",
	}

	for i, expectedName := range expectedNames {
		if steps[i].Name != expectedName {
			t.Errorf("Expected step %d to be %s, got %s", i, expectedName, steps[i].Name)
		}
	}
}

func TestGracefulShutdown_StopAcceptingNewActors(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 30*time.Second)

	ctx := context.Background()

	// Test stop accepting new actors
	err := gs.stopAcceptingNewActors(ctx)
	if err != nil {
		t.Fatalf("Failed to stop accepting new actors: %v", err)
	}

	// Verify system is stopped
	if !as.stopped {
		t.Fatal("System should be stopped")
	}
}

func TestGracefulShutdown_DrainActorMailboxes(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	// Start system
	ctx := context.Background()
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start system: %v", err)
	}

	// Create and spawn actor
	actor := &testActor{name: "test-actor"}
	_, err = system.Spawn(ctx, "test-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	gs := NewGracefulShutdown(as, 30*time.Second)

	// Test drain actor mailboxes
	err = gs.drainActorMailboxes(ctx)
	if err != nil {
		t.Fatalf("Failed to drain actor mailboxes: %v", err)
	}

	// Clean up
	system.Stop(ctx)
}

func TestGracefulShutdown_StopActors(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	// Start system
	ctx := context.Background()
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start system: %v", err)
	}

	// Create and spawn actor
	actor := &testActor{name: "test-actor"}
	_, err = system.Spawn(ctx, "test-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	gs := NewGracefulShutdown(as, 30*time.Second)

	// Test stop actors
	err = gs.stopActors(ctx)
	if err != nil {
		t.Fatalf("Failed to stop actors: %v", err)
	}

	// Clean up
	system.Stop(ctx)
}

func TestGracefulShutdown_CleanupResources(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	gs := NewGracefulShutdown(as, 30*time.Second)

	ctx := context.Background()

	// Test cleanup resources
	err := gs.cleanupResources(ctx)
	if err != nil {
		t.Fatalf("Failed to cleanup resources: %v", err)
	}

	// Verify system context is cancelled
	select {
	case <-as.ctx.Done():
		// Context is cancelled
	default:
		t.Fatal("System context should be cancelled")
	}
}
