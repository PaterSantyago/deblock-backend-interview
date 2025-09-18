package application

import (
	"context"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestActorRef_Tell(t *testing.T) {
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

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	// Test telling message
	msg := "test message"
	err = ref.Tell(ctx, msg)
	if err != nil {
		t.Fatalf("Failed to tell message: %v", err)
	}

	// Wait for message to be processed
	time.Sleep(100 * time.Millisecond)

	// Verify message was received
	ar := ref.(*actorRef)
	if ar.getState() != domain.ActorStateRunning {
		t.Errorf("Expected actor to be running, got state %s", ar.getState().String())
	}
}

func TestActorRef_TellToStoppedActor(t *testing.T) {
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

	// Stop actor
	err = ref.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop actor: %v", err)
	}

	// Wait for actor to stop
	time.Sleep(100 * time.Millisecond)

	// Test telling message to stopped actor
	msg := "test message"
	err = ref.Tell(ctx, msg)
	if err == nil {
		t.Fatal("Should not be able to tell message to stopped actor")
	}
}

func TestActorRef_Ask(t *testing.T) {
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

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	// Test asking message
	msg := "test message"
	response, err := ref.Ask(ctx, msg)
	if err != nil {
		t.Fatalf("Failed to ask message: %v", err)
	}

	if response == nil {
		t.Fatal("Response should not be nil")
	}
}

func TestActorRef_AskWithTimeout(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Create and spawn actor that takes time to respond
	actor := &slowTestActor{name: "slow-actor", delay: 2 * time.Second}
	ref, err := system.Spawn(ctx, "slow-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	// Test asking message with short timeout
	msg := "test message"
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()

	_, err = ref.Ask(ctx, msg)
	if err == nil {
		t.Fatal("Should have timed out")
	}
}

func TestActorRef_Path(t *testing.T) {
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

	// Test path
	expected := "/test-actor"
	if ref.Path() != expected {
		t.Errorf("Expected path %s, got %s", expected, ref.Path())
	}
}

func TestActorRef_Stop(t *testing.T) {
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

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	// Test stopping actor
	err = ref.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop actor: %v", err)
	}

	// Wait for actor to stop
	time.Sleep(100 * time.Millisecond)

	// Verify actor is stopped
	ar := ref.(*actorRef)
	if ar.getState() != domain.ActorStateStopped {
		t.Errorf("Expected actor to be stopped, got state %s", ar.getState().String())
	}
}

func TestActorRef_HandleMessage(t *testing.T) {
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

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	ar := ref.(*actorRef)

	// Test handling regular message
	msg := "test message"
	err = ar.handleMessage(ctx, msg)
	if err != nil {
		t.Fatalf("Failed to handle regular message: %v", err)
	}

	// Test handling stop message
	stopMsg := &domain.StopMessage{}
	err = ar.handleMessage(ctx, stopMsg)
	if err == nil {
		t.Fatal("Should have returned error for stop message")
	}

	// Test handling poison pill message
	poisonMsg := &domain.PoisonPillMessage{}
	err = ar.handleMessage(ctx, poisonMsg)
	if err == nil {
		t.Fatal("Should have returned error for poison pill message")
	}

	// Test handling ask message
	replyChan := make(chan domain.Message, 1)
	askMsg := &domain.AskMessage{
		Message:   "ask message",
		ReplyChan: replyChan,
		Timeout:   30 * time.Second,
	}

	err = ar.handleMessage(ctx, askMsg)
	if err != nil {
		t.Fatalf("Failed to handle ask message: %v", err)
	}

	// Wait for response
	select {
	case response := <-replyChan:
		if response == nil {
			t.Fatal("Response should not be nil")
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for response")
	}
}

func TestActorRef_HandleMessageWithError(t *testing.T) {
	system := NewActorSystem("test-system")
	ctx := context.Background()

	// Start system
	err := system.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start actor system: %v", err)
	}

	// Create and spawn actor that returns error
	actor := &testActor{name: "test-actor", receiveErr: &domain.ActorError{Code: "TEST", Message: "test error"}}
	ref, err := system.Spawn(ctx, "test-actor", actor)
	if err != nil {
		t.Fatalf("Failed to spawn actor: %v", err)
	}

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	ar := ref.(*actorRef)

	// Test handling message that causes error
	msg := "test message"
	err = ar.handleMessage(ctx, msg)
	if err == nil {
		t.Fatal("Should have returned error for message that causes error")
	}
}

func TestActorRef_GetState(t *testing.T) {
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

	ar := ref.(*actorRef)

	// Test initial state (actor might be running if system is started)
	state := ar.getState()
	if state != domain.ActorStateCreated && state != domain.ActorStateRunning {
		t.Errorf("Expected initial state Created or Running, got %s", state.String())
	}

	// Wait for actor to start
	time.Sleep(100 * time.Millisecond)

	// Test running state
	state = ar.getState()
	if state != domain.ActorStateRunning {
		t.Errorf("Expected running state, got %s", state.String())
	}
}

func TestActorRef_GetInfo(t *testing.T) {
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

	ar := ref.(*actorRef)

	// Test getting info
	info := ar.getInfo()
	if info == nil {
		t.Fatal("Info should not be nil")
	}

	if info.Path != "/test-actor" {
		t.Errorf("Expected path /test-actor, got %s", info.Path)
	}

	if info.State != domain.ActorStateCreated && info.State != domain.ActorStateRunning {
		t.Errorf("Expected state Created or Running, got %s", info.State.String())
	}
}

// Test actor implementation
type testActor struct {
	name        string
	preStartErr error
	postStopErr error
	receiveErr  error
}

func (ta *testActor) Receive(ctx context.Context, msg domain.Message) error {
	if ta.receiveErr != nil {
		return ta.receiveErr
	}
	return nil
}

func (ta *testActor) PreStart(ctx context.Context) error {
	return ta.preStartErr
}

func (ta *testActor) PostStop(ctx context.Context) error {
	return ta.postStopErr
}

// Slow test actor that takes time to respond
type slowTestActor struct {
	name  string
	delay time.Duration
}

func (sta *slowTestActor) Receive(ctx context.Context, msg domain.Message) error {
	time.Sleep(sta.delay)
	return nil
}

func (sta *slowTestActor) PreStart(ctx context.Context) error {
	return nil
}

func (sta *slowTestActor) PostStop(ctx context.Context) error {
	return nil
}
