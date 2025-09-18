package application

import (
	"context"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewActorSystem(t *testing.T) {
	system := NewActorSystem("test-system")

	if system == nil {
		t.Fatal("Actor system should not be nil")
	}

	// Test that system is not started initially
	as := system.(*actorSystem)
	if as.started {
		t.Fatal("Actor system should not be started initially")
	}

	if as.stopped {
		t.Fatal("Actor system should not be stopped initially")
	}
}

func TestActorSystem_Start(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Test starting system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	as := system.(*actorSystem)
	if !as.started {
		t.Fatal("Actor system should be started")
	}

	// Test starting already started system
	err = system.Start(ctx)
	if err == nil {
		t.Fatal("Should not be able to start already started system")
	}
}

func TestActorSystem_Spawn(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Start system first
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Create test actor
	actor := &testActor{name: "test-actor"}

	// Spawn actor
	ref, err := system.Spawn(ctx, "test-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	if ref == nil {
		t.Fatal("Actor reference should not be nil")
	}

	if ref.Path() != "/test-actor" {
		t.Errorf("Expected path /test-actor, got %s", ref.Path())
	}

	// Test spawning actor with same name
	_, err = system.Spawn(ctx, "test-actor", actor)
	if err == nil {
		t.Fatal("Should not be able to spawn actor with same name")
	}
}

func TestActorSystem_SpawnWithoutStart(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Create test actor
	actor := &testActor{name: "test-actor"}

	// Spawn actor without starting system
	ref, err := system.Spawn(ctx, "test-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	if ref == nil {
		t.Fatal("Actor reference should not be nil")
	}

	// Start system
	err = system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Wait a bit for actor to start
	time.Sleep(100 * time.Millisecond)

	// Verify actor is running
	ar := ref.(*actorRef)
	if ar.getState() != domain.ActorStateRunning {
		t.Errorf("Expected actor to be running, got state %s", ar.getState().String())
	}
}

func TestActorSystem_GetActor(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Create and spawn actor
	actor := &testActor{name: "test-actor"}
	ref, err := system.Spawn(ctx, "test-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	// Get actor
	retrieved, exists := system.GetActor("/test-actor")
	if !exists {
		t.Fatal("Actor should exist")
	}

	if retrieved != ref {
		t.Fatal("Retrieved actor should match spawned actor")
	}

	// Get non-existent actor
	_, exists = system.GetActor("/nonexistent")
	if exists {
		t.Fatal("Non-existent actor should not exist")
	}
}

func TestActorSystem_Stop(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Create and spawn actor
	actor := &testActor{name: "test-actor"}
	_, err = system.Spawn(ctx, "test-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	// Stop system
	err = system.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop actor system: %v", err)
	}

	as := system.(*actorSystem)
	if !as.stopped {
		t.Fatal("Actor system should be stopped")
	}

	// Test stopping already stopped system
	err = system.Stop(ctx)
	if err != nil {
		t.Fatalf("Should be able to stop already stopped system: %v", err)
	}
}

func TestActorSystem_Wait(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Stop system in goroutine
	go func() {
		time.Sleep(100 * time.Millisecond)
		system.Stop(ctx)
	}()

	// Wait for system to stop
	err = system.Wait()
	if err != nil {
		t.Fatalf("Wait should not return error: %v", err)
	}
}

func TestActorSystem_ConcurrentSpawn(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Spawn multiple actors concurrently
	numActors := 10
	done := make(chan error, numActors)

	for i := 0; i < numActors; i++ {
		go func(i int) {
			actor := &testActor{name: "test-actor-" + string(rune(i))}
			_, err := system.Spawn(ctx, "test-actor-"+string(rune(i)), actor)
			done <- err
		}(i)
	}

	// Wait for all spawns to complete
	for i := 0; i < numActors; i++ {
		err := <-done
		if err != nil {
			t.Fatalf("Failed to spawn actor %d: %v", i, err)
		}
	}

	// Verify all actors exist
	as := system.(*actorSystem)
	if len(as.actors) != numActors {
		t.Errorf("Expected %d actors, got %d", numActors, len(as.actors))
	}
}

func TestActorSystem_GeneratePath(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)

	// Test path generation
	path := as.generatePath("test-actor")
	expected := "/test-actor"
	if path != expected {
		t.Errorf("Expected path %s, got %s", expected, path)
	}
}

func TestActorSystem_ExtractActorName(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"/actor", "actor"},
		{"/parent/child", "child"},
		{"/root/parent/child", "child"},
		{"", ""},
		{"/", ""},
	}

	for _, test := range tests {
		result := extractActorName(test.path)
		if result != test.expected {
			t.Errorf("Expected %s, got %s for path %s", test.expected, result, test.path)
		}
	}
}
