package application

import (
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestNewEventBus(t *testing.T) {
	eventBus := NewEventBus()
	if eventBus == nil {
		t.Fatal("Event bus should not be nil")
	}

	// Test that event bus implements the interface
	var _ domain.EventBus = eventBus
}

func TestEventBus_PublishTransactionEvent(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create a transaction event
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	event := &domain.TransactionEvent{
		Type:        "transaction_detected",
		Transaction: tx,
		Timestamp:   time.Now().Unix(),
	}

	// Publish event
	err := eventBus.PublishTransactionEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish transaction event: %v", err)
	}
}

func TestEventBus_PublishBlockEvent(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create a block event
	block := &domain.Block{
		Number:           18000001,
		Hash:             "0x1234567890abcdef",
		ParentHash:       "0xabcdef1234567890",
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     []domain.Transaction{},
		TransactionCount: 0,
	}

	event := &domain.BlockEvent{
		Type:      "block_processed",
		Block:     block,
		Timestamp: time.Now().Unix(),
	}

	// Publish event
	err := eventBus.PublishBlockEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish block event: %v", err)
	}
}

func TestEventBus_PublishErrorEvent(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create an error event
	event := &domain.ErrorEvent{
		Type:      "block_fetch_error",
		Error:     "connection timeout",
		Component: "ethereum_client",
		Timestamp: time.Now().Unix(),
	}

	// Publish event
	err := eventBus.PublishErrorEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish error event: %v", err)
	}
}

func TestEventBus_SubscribeToTransactionEvents(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create a channel to receive events
	receivedEvents := make(chan *domain.TransactionEvent, 1)

	// Subscribe to transaction events
	eventBus.SubscribeToTransactionEvents(func(ctx context.Context, event *domain.TransactionEvent) error {
		receivedEvents <- event
		return nil
	})

	// Create and publish a transaction event
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	event := &domain.TransactionEvent{
		Type:        "transaction_detected",
		Transaction: tx,
		Timestamp:   time.Now().Unix(),
	}

	err := eventBus.PublishTransactionEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish transaction event: %v", err)
	}

	// Wait for event to be received
	select {
	case receivedEvent := <-receivedEvents:
		if receivedEvent.Type != event.Type {
			t.Fatalf("Expected event type %s, got %s", event.Type, receivedEvent.Type)
		}
		if receivedEvent.Transaction.Hash != event.Transaction.Hash {
			t.Fatalf("Expected transaction hash %s, got %s", event.Transaction.Hash, receivedEvent.Transaction.Hash)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive transaction event within 1 second")
	}
}

func TestEventBus_SubscribeToBlockEvents(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create a channel to receive events
	receivedEvents := make(chan *domain.BlockEvent, 1)

	// Subscribe to block events
	eventBus.SubscribeToBlockEvents(func(ctx context.Context, event *domain.BlockEvent) error {
		receivedEvents <- event
		return nil
	})

	// Create and publish a block event
	block := &domain.Block{
		Number:           18000001,
		Hash:             "0x1234567890abcdef",
		ParentHash:       "0xabcdef1234567890",
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     []domain.Transaction{},
		TransactionCount: 0,
	}

	event := &domain.BlockEvent{
		Type:      "block_processed",
		Block:     block,
		Timestamp: time.Now().Unix(),
	}

	err := eventBus.PublishBlockEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish block event: %v", err)
	}

	// Wait for event to be received
	select {
	case receivedEvent := <-receivedEvents:
		if receivedEvent.Type != event.Type {
			t.Fatalf("Expected event type %s, got %s", event.Type, receivedEvent.Type)
		}
		if receivedEvent.Block.Number != event.Block.Number {
			t.Fatalf("Expected block number %d, got %d", event.Block.Number, receivedEvent.Block.Number)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive block event within 1 second")
	}
}

func TestEventBus_SubscribeToErrorEvents(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create a channel to receive events
	receivedEvents := make(chan *domain.ErrorEvent, 1)

	// Subscribe to error events
	eventBus.SubscribeToErrorEvents(func(ctx context.Context, event *domain.ErrorEvent) error {
		receivedEvents <- event
		return nil
	})

	// Create and publish an error event
	event := &domain.ErrorEvent{
		Type:      "block_fetch_error",
		Error:     "connection timeout",
		Component: "ethereum_client",
		Timestamp: time.Now().Unix(),
	}

	err := eventBus.PublishErrorEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish error event: %v", err)
	}

	// Wait for event to be received
	select {
	case receivedEvent := <-receivedEvents:
		if receivedEvent.Type != event.Type {
			t.Fatalf("Expected event type %s, got %s", event.Type, receivedEvent.Type)
		}
		if receivedEvent.Error != event.Error {
			t.Fatalf("Expected error %s, got %s", event.Error, receivedEvent.Error)
		}
		if receivedEvent.Component != event.Component {
			t.Fatalf("Expected component %s, got %s", event.Component, receivedEvent.Component)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive error event within 1 second")
	}
}

func TestEventBus_MultipleSubscribers(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create channels to receive events
	receivedEvents1 := make(chan *domain.TransactionEvent, 1)
	receivedEvents2 := make(chan *domain.TransactionEvent, 1)

	// Subscribe multiple handlers
	eventBus.SubscribeToTransactionEvents(func(ctx context.Context, event *domain.TransactionEvent) error {
		receivedEvents1 <- event
		return nil
	})

	eventBus.SubscribeToTransactionEvents(func(ctx context.Context, event *domain.TransactionEvent) error {
		receivedEvents2 <- event
		return nil
	})

	// Create and publish a transaction event
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	event := &domain.TransactionEvent{
		Type:        "transaction_detected",
		Transaction: tx,
		Timestamp:   time.Now().Unix(),
	}

	err := eventBus.PublishTransactionEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish transaction event: %v", err)
	}

	// Wait for both events to be received
	select {
	case <-receivedEvents1:
		// First subscriber received the event
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive transaction event in first subscriber within 1 second")
	}

	select {
	case <-receivedEvents2:
		// Second subscriber received the event
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive transaction event in second subscriber within 1 second")
	}
}

func TestEventBus_ConcurrentPublishing(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create a channel to receive events
	receivedEvents := make(chan *domain.TransactionEvent, 10)

	// Subscribe to transaction events
	eventBus.SubscribeToTransactionEvents(func(ctx context.Context, event *domain.TransactionEvent) error {
		receivedEvents <- event
		return nil
	})

	// Publish multiple events concurrently
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			tx := &domain.Transaction{
				Hash:        "0x" + string(rune(i)) + "0000000000000000000000000000000000000000000000000000000000000000",
				From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
				To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
				Value:       big.NewInt(int64(i) * 1000000000000000000),
				BlockNumber: uint64(18000000 + i),
				BlockHash:   "0x1234567890abcdef",
				Gas:         21000,
				GasPrice:    big.NewInt(20000000000),
				Nonce:       uint64(42 + i),
				Input:       "0x",
				UserID:      domain.UserID("user_" + string(rune(i))),
			}

			event := &domain.TransactionEvent{
				Type:        "transaction_detected",
				Transaction: tx,
				Timestamp:   time.Now().Unix(),
			}

			err := eventBus.PublishTransactionEvent(ctx, event)
			if err != nil {
				t.Errorf("Failed to publish transaction event %d: %v", i, err)
			}
		}(i)
	}

	// Wait for all goroutines to complete
	wg.Wait()

	// Wait for all events to be received
	timeout := time.After(2 * time.Second)
	receivedCount := 0
	for receivedCount < 10 {
		select {
		case <-receivedEvents:
			receivedCount++
		case <-timeout:
			t.Fatalf("Expected to receive 10 events, got %d", receivedCount)
		}
	}
}

func TestEventBus_EmptySubscribers(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Publish events without any subscribers
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	event := &domain.TransactionEvent{
		Type:        "transaction_detected",
		Transaction: tx,
		Timestamp:   time.Now().Unix(),
	}

	// Should not fail even without subscribers
	err := eventBus.PublishTransactionEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to publish transaction event: %v", err)
	}
}

func TestEventBus_AllEventTypes(t *testing.T) {
	eventBus := NewEventBus()
	ctx := context.Background()

	// Create channels to receive events
	receivedTxEvents := make(chan *domain.TransactionEvent, 1)
	receivedBlockEvents := make(chan *domain.BlockEvent, 1)
	receivedErrorEvents := make(chan *domain.ErrorEvent, 1)

	// Subscribe to all event types
	eventBus.SubscribeToTransactionEvents(func(ctx context.Context, event *domain.TransactionEvent) error {
		receivedTxEvents <- event
		return nil
	})

	eventBus.SubscribeToBlockEvents(func(ctx context.Context, event *domain.BlockEvent) error {
		receivedBlockEvents <- event
		return nil
	})

	eventBus.SubscribeToErrorEvents(func(ctx context.Context, event *domain.ErrorEvent) error {
		receivedErrorEvents <- event
		return nil
	})

	// Publish all event types
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	txEvent := &domain.TransactionEvent{
		Type:        "transaction_detected",
		Transaction: tx,
		Timestamp:   time.Now().Unix(),
	}

	block := &domain.Block{
		Number:           18000001,
		Hash:             "0x1234567890abcdef",
		ParentHash:       "0xabcdef1234567890",
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     []domain.Transaction{},
		TransactionCount: 0,
	}

	blockEvent := &domain.BlockEvent{
		Type:      "block_processed",
		Block:     block,
		Timestamp: time.Now().Unix(),
	}

	errorEvent := &domain.ErrorEvent{
		Type:      "block_fetch_error",
		Error:     "connection timeout",
		Component: "ethereum_client",
		Timestamp: time.Now().Unix(),
	}

	// Publish all events
	err := eventBus.PublishTransactionEvent(ctx, txEvent)
	if err != nil {
		t.Fatalf("Failed to publish transaction event: %v", err)
	}

	err = eventBus.PublishBlockEvent(ctx, blockEvent)
	if err != nil {
		t.Fatalf("Failed to publish block event: %v", err)
	}

	err = eventBus.PublishErrorEvent(ctx, errorEvent)
	if err != nil {
		t.Fatalf("Failed to publish error event: %v", err)
	}

	// Wait for all events to be received
	select {
	case <-receivedTxEvents:
		// Transaction event received
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive transaction event within 1 second")
	}

	select {
	case <-receivedBlockEvents:
		// Block event received
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive block event within 1 second")
	}

	select {
	case <-receivedErrorEvents:
		// Error event received
	case <-time.After(1 * time.Second):
		t.Fatal("Expected to receive error event within 1 second")
	}
}
