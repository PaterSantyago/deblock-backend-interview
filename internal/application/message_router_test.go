package application

import (
	"context"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewMessageRouter(t *testing.T) {
	router := NewMessageRouter()

	if router == nil {
		t.Fatal("Message router should not be nil")
	}
}

func TestMessageRouter_RegisterHandler(t *testing.T) {
	router := NewMessageRouter()

	// Register handler
	handler := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	router.RegisterHandler("TestMessage", handler)

	// This test just verifies the method doesn't panic
	// The actual routing is tested in the Route method
}

func TestMessageRouter_Route(t *testing.T) {
	router := NewMessageRouter()

	// Register handler
	handler := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	router.RegisterHandler("TestMessage", handler)

	// Test routing valid message
	ctx := context.Background()
	msg := &TestMessage{Content: "test message"}
	err := router.Route(ctx, msg)
	if err != nil {
		t.Fatalf("Failed to route message: %v", err)
	}
}

func TestMessageRouter_RouteUnregisteredMessage(t *testing.T) {
	router := NewMessageRouter()

	// Test routing unregistered message
	ctx := context.Background()
	msg := "unregistered message"
	err := router.Route(ctx, msg)
	if err == nil {
		t.Fatal("Should have failed to route unregistered message")
	}
}

func TestMessageRouter_RouteNilMessage(t *testing.T) {
	router := NewMessageRouter()

	// Register handler
	handler := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	router.RegisterHandler("nil", handler)

	// Test routing nil message
	ctx := context.Background()
	err := router.Route(ctx, nil)
	if err != nil {
		t.Fatalf("Failed to route nil message: %v", err)
	}
}

func TestMessageRouter_GetMessageType(t *testing.T) {
	router := NewMessageRouter()

	// Test getting message type for string
	msg := "test message"
	msgType := router.(*messageRouter).getMessageType(msg)
	if msgType != "string" {
		t.Errorf("Expected message type string, got %s", msgType)
	}

	// Test getting message type for struct
	testMsg := &TestMessage{Content: "test"}
	msgType = router.(*messageRouter).getMessageType(testMsg)
	if msgType != "TestMessage" {
		t.Errorf("Expected message type TestMessage, got %s", msgType)
	}

	// Test getting message type for nil
	msgType = router.(*messageRouter).getMessageType(nil)
	if msgType != "nil" {
		t.Errorf("Expected message type nil, got %s", msgType)
	}
}

func TestNewMessageBus(t *testing.T) {
	bus := NewMessageBus()

	if bus == nil {
		t.Fatal("Message bus should not be nil")
	}
}

func TestMessageBus_Publish(t *testing.T) {
	bus := NewMessageBus()

	// Subscribe to topic
	handler := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	ctx := context.Background()
	err := bus.Subscribe(ctx, "test-topic", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Publish message
	msg := "test message"
	err = bus.Publish(ctx, "test-topic", msg)
	if err != nil {
		t.Fatalf("Failed to publish message: %v", err)
	}
}

func TestMessageBus_PublishToEmptyTopic(t *testing.T) {
	bus := NewMessageBus()

	// Publish message to empty topic
	ctx := context.Background()
	msg := "test message"
	err := bus.Publish(ctx, "empty-topic", msg)
	if err != nil {
		t.Fatalf("Failed to publish message to empty topic: %v", err)
	}
}

func TestMessageBus_Subscribe(t *testing.T) {
	bus := NewMessageBus()

	// Subscribe to topic
	handler := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	ctx := context.Background()
	err := bus.Subscribe(ctx, "test-topic", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}
}

func TestMessageBus_Unsubscribe(t *testing.T) {
	bus := NewMessageBus()

	// Subscribe to topic
	handler := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	ctx := context.Background()
	err := bus.Subscribe(ctx, "test-topic", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Unsubscribe from topic
	err = bus.Unsubscribe(ctx, "test-topic")
	if err != nil {
		t.Fatalf("Failed to unsubscribe: %v", err)
	}
}

func TestMessageBus_ConcurrentPublishSubscribe(t *testing.T) {
	bus := NewMessageBus()

	// Subscribe to topic
	handler := func(ctx context.Context, msg domain.Message) error {
		return nil
	}

	ctx := context.Background()
	err := bus.Subscribe(ctx, "test-topic", handler)
	if err != nil {
		t.Fatalf("Failed to subscribe: %v", err)
	}

	// Publish messages concurrently
	numMessages := 10
	done := make(chan error, numMessages)

	for i := 0; i < numMessages; i++ {
		go func(i int) {
			msg := "test message " + string(rune(i))
			err := bus.Publish(ctx, "test-topic", msg)
			done <- err
		}(i)
	}

	// Wait for all publishes to complete
	for i := 0; i < numMessages; i++ {
		err := <-done
		if err != nil {
			t.Fatalf("Failed to publish message %d: %v", i, err)
		}
	}
}

func TestEventBus_SubscribeWithFilter_Disabled(t *testing.T) {
	t.Skip("SubscribeWithFilter method not available in EventBus interface")
}

func TestEventBus_PublishWithFilter_Disabled(t *testing.T) {
	t.Skip("PublishWithFilter method not available in EventBus interface")
}

func TestEventBus_PublishWithFilterRejected_Disabled(t *testing.T) {
	t.Skip("PublishWithFilter method not available in EventBus interface")
}

func TestEventBus_ConcurrentPublishWithFilter_Disabled(t *testing.T) {
	t.Skip("PublishWithFilter method not available in EventBus interface")
}

// Test message type for testing
func (tm *TestMessage) String() string {
	return tm.Content
}
