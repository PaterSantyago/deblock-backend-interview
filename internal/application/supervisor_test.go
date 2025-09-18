package application

import (
	"context"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewSupervisor(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	if supervisor == nil {
		t.Fatal("Supervisor should not be nil")
	}

	if supervisor.Path() != "/supervisor" {
		t.Errorf("Expected path /supervisor, got %s", supervisor.Path())
	}

	if supervisor.system != as {
		t.Fatal("Supervisor should have the correct system")
	}

	if supervisor.strategy != strategy {
		t.Fatal("Supervisor should have the correct strategy")
	}
}

func TestSupervisor_Receive(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	// Add supervisor to actor system
	as.actors["/supervisor"] = supervisor.actorRef

	ctx := context.Background()

	// Start the actor system to start the supervisor
	err := as.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Add a child actor first
	actor := &mockActorRef{path: "/child", state: domain.ActorStateRunning}
	_, err = supervisor.AddChild(ctx, "child", actor)
	if err != nil {
		t.Fatalf("Failed to add child actor: %v", err)
	}

	// Test receiving actor failure message
	failureMsg := &domain.ActorFailureMessage{
		ActorPath: "/supervisor/child",
		Error:     &domain.ActorError{Code: "TEST", Message: "test error"},
	}

	err = supervisor.Receive(ctx, failureMsg)
	if err != nil {
		t.Fatalf("Failed to handle actor failure message: %v", err)
	}

	// Test receiving watch message
	watcher := &mockActorRef{path: "/watcher"}
	watchMsg := &domain.WatchMessage{Watcher: watcher}

	err = supervisor.Receive(ctx, watchMsg)
	if err != nil {
		t.Fatalf("Failed to handle watch message: %v", err)
	}

	// Test receiving unwatch message
	unwatchMsg := &domain.UnwatchMessage{Watcher: watcher}

	err = supervisor.Receive(ctx, unwatchMsg)
	if err != nil {
		t.Fatalf("Failed to handle unwatch message: %v", err)
	}

	// Test receiving terminated message
	terminatedMsg := &domain.TerminatedMessage{Actor: actor}

	err = supervisor.Receive(ctx, terminatedMsg)
	if err != nil {
		t.Fatalf("Failed to handle terminated message: %v", err)
	}

	// Test receiving regular message
	regularMsg := "test message"

	err = supervisor.Receive(ctx, regularMsg)
	if err != nil {
		t.Fatalf("Failed to handle regular message: %v", err)
	}
}

func TestSupervisor_PreStart(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()

	// Test PreStart
	err := supervisor.PreStart(ctx)
	if err != nil {
		t.Fatalf("PreStart should not fail: %v", err)
	}
}

func TestSupervisor_PostStop(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	// Add some children
	child1 := &mockActorRef{path: "/child1"}
	child2 := &mockActorRef{path: "/child2"}
	supervisor.children["child1"] = child1
	supervisor.children["child2"] = child2

	ctx := context.Background()

	// Test PostStop
	err := supervisor.PostStop(ctx)
	if err != nil {
		t.Fatalf("PostStop should not fail: %v", err)
	}
}

func TestSupervisor_AddChild(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()
	actor := &testActor{name: "child"}

	// Test adding child
	ref, err := supervisor.AddChild(ctx, "child", actor)
	if err != nil {
		t.Fatalf("Failed to add child: %v", err)
	}

	if ref == nil {
		t.Fatal("Child reference should not be nil")
	}

	if ref.Path() != "/supervisor/child" {
		t.Errorf("Expected child path /supervisor/child, got %s", ref.Path())
	}

	// Test adding child with same name
	_, err = supervisor.AddChild(ctx, "child", actor)
	if err == nil {
		t.Fatal("Should not be able to add child with same name")
	}
}

func TestSupervisor_RemoveChild(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	// Add child
	child := &mockActorRef{path: "/child"}
	supervisor.children["child"] = child

	ctx := context.Background()

	// Test removing child
	err := supervisor.RemoveChild(ctx, "child")
	if err != nil {
		t.Fatalf("Failed to remove child: %v", err)
	}

	// Test removing non-existent child
	err = supervisor.RemoveChild(ctx, "nonexistent")
	if err == nil {
		t.Fatal("Should not be able to remove non-existent child")
	}
}

func TestSupervisor_GetChild(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	// Add child
	child := &mockActorRef{path: "/child"}
	supervisor.children["child"] = child

	// Test getting child
	retrieved, exists := supervisor.GetChild("child")
	if !exists {
		t.Fatal("Child should exist")
	}

	if retrieved != child {
		t.Fatal("Retrieved child should match added child")
	}

	// Test getting non-existent child
	_, exists = supervisor.GetChild("nonexistent")
	if exists {
		t.Fatal("Non-existent child should not exist")
	}
}

func TestSupervisor_SetStrategy(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy1 := domain.NewOneForOneStrategy(3, 10*time.Second)
	strategy2 := domain.NewAllForOneStrategy(5, 15*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy1)

	// Test initial strategy
	if supervisor.GetStrategy() != strategy1 {
		t.Fatal("Initial strategy should be set")
	}

	// Set new strategy
	supervisor.SetStrategy(strategy2)

	// Test new strategy
	if supervisor.GetStrategy() != strategy2 {
		t.Fatal("New strategy should be set")
	}
}

func TestSupervisor_GetStrategy(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	// Test getting strategy
	retrieved := supervisor.GetStrategy()
	if retrieved != strategy {
		t.Fatal("Retrieved strategy should match set strategy")
	}
}

func TestSupervisor_HandleActorFailure(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	// Add supervisor to actor system
	as.actors["/supervisor"] = supervisor.actorRef

	ctx := context.Background()

	// Start the actor system to start the supervisor
	err := as.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Add a child actor first
	actor := &mockActorRef{path: "/child", state: domain.ActorStateRunning}
	_, err = supervisor.AddChild(ctx, "child", actor)
	if err != nil {
		t.Fatalf("Failed to add child actor: %v", err)
	}
	failureMsg := &domain.ActorFailureMessage{
		ActorPath: "/supervisor/child",
		Error:     &domain.ActorError{Code: "TEST", Message: "test error"},
	}

	// Test handling actor failure
	err = supervisor.handleActorFailure(ctx, failureMsg)
	if err != nil {
		t.Fatalf("Failed to handle actor failure: %v", err)
	}
}

func TestSupervisor_HandleWatch(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()
	watcher := &mockActorRef{path: "/watcher"}
	watchMsg := &domain.WatchMessage{Watcher: watcher}

	// Test handling watch
	err := supervisor.handleWatch(ctx, watchMsg)
	if err != nil {
		t.Fatalf("Failed to handle watch: %v", err)
	}
}

func TestSupervisor_HandleUnwatch(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()
	watcher := &mockActorRef{path: "/watcher"}
	unwatchMsg := &domain.UnwatchMessage{Watcher: watcher}

	// Test handling unwatch
	err := supervisor.handleUnwatch(ctx, unwatchMsg)
	if err != nil {
		t.Fatalf("Failed to handle unwatch: %v", err)
	}
}

func TestSupervisor_HandleTerminated(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	// Add child
	child := &mockActorRef{path: "/child"}
	supervisor.children["child"] = child

	ctx := context.Background()
	terminatedMsg := &domain.TerminatedMessage{Actor: child}

	// Test handling terminated
	err := supervisor.handleTerminated(ctx, terminatedMsg)
	if err != nil {
		t.Fatalf("Failed to handle terminated: %v", err)
	}

	// Verify child was removed
	_, exists := supervisor.children["child"]
	if exists {
		t.Fatal("Child should be removed after termination")
	}
}

func TestSupervisor_ResumeActor(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()
	actor := &mockActorRef{path: "/child"}

	// Test resuming actor
	err := supervisor.resumeActor(ctx, actor)
	if err != nil {
		t.Fatalf("Failed to resume actor: %v", err)
	}
}

func TestSupervisor_RestartActor(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()
	actor := &mockActorRef{path: "/child"}

	// Test restarting actor
	err := supervisor.restartActor(ctx, actor)
	if err != nil {
		t.Fatalf("Failed to restart actor: %v", err)
	}
}

func TestSupervisor_StopActor(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()
	actor := &mockActorRef{path: "/child"}

	// Test stopping actor
	err := supervisor.stopActor(ctx, actor)
	if err != nil {
		t.Fatalf("Failed to stop actor: %v", err)
	}
}

func TestSupervisor_EscalateFailure(t *testing.T) {
	system := NewActorSystem("test-system")
	as := system.(*actorSystem)
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	supervisor := NewSupervisor(as, "/supervisor", strategy)

	ctx := context.Background()
	actor := &mockActorRef{path: "/child"}
	err := &domain.ActorError{Code: "TEST", Message: "test error"}

	// Test escalating failure
	escalateErr := supervisor.escalateFailure(ctx, actor, err)
	if escalateErr == nil {
		t.Fatal("Should have failed to escalate failure")
	}
}

func TestNewSupervisorSystem(t *testing.T) {
	system := NewSupervisorSystem("test-system")

	if system == nil {
		t.Fatal("Supervisor system should not be nil")
	}

	if system.actorSystem == nil {
		t.Fatal("Supervisor system should have actor system")
	}

	if system.rootSupervisor == nil {
		t.Fatal("Supervisor system should have root supervisor")
	}
}

func TestSupervisorSystem_Spawn(t *testing.T) {
	system := NewSupervisorSystem("test-system")

	ctx := context.Background()
	actor := &testActor{name: "child"}

	// Test spawning actor
	ref, err := system.Spawn(ctx, "child", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	if ref == nil {
		t.Fatal("Actor reference should not be nil")
	}

	if ref.Path() != "/child" && ref.Path() != "//child" {
		t.Errorf("Expected actor path /child, got %s", ref.Path())
	}
}

func TestSupervisorSystem_GetSupervisor(t *testing.T) {
	system := NewSupervisorSystem("test-system")

	// Test getting supervisor
	supervisor := system.GetSupervisor()
	if supervisor == nil {
		t.Fatal("Supervisor should not be nil")
	}

	if supervisor.Path() != "/" {
		t.Errorf("Expected root supervisor path /, got %s", supervisor.Path())
	}
}

func TestSupervisorSystem_CreateSupervisor(t *testing.T) {
	system := NewSupervisorSystem("test-system")

	ctx := context.Background()
	strategy := domain.NewOneForOneStrategy(3, 10*time.Second)

	// Test creating supervisor
	supervisor, err := system.CreateSupervisor(ctx, "child-supervisor", strategy)
	if err != nil {
		t.Fatalf("Failed to create supervisor: %v", err)
	}

	if supervisor == nil {
		t.Fatal("Supervisor should not be nil")
	}

	if supervisor.Path() != "/child-supervisor" {
		t.Errorf("Expected supervisor path /child-supervisor, got %s", supervisor.Path())
	}

	if supervisor.strategy != strategy {
		t.Fatal("Supervisor should have the correct strategy")
	}
}
