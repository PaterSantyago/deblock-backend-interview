package testing

import (
	"context"
	"fmt"
	"testing"
	"time"

	"deblock-backend-interview/internal/application"
	"deblock-backend-interview/internal/domain"
)

func TestPerformance_LargeAddressSet(t *testing.T) {
	// Test performance with a large number of addresses
	addressCount := 10000
	addresses := make([]domain.EthereumAddress, addressCount)

	for i := 0; i < addressCount; i++ {
		addresses[i] = domain.EthereumAddress(fmt.Sprintf("0x%08x", i))
	}

	// Create mock actor ref for address monitor
	mockActorRef := &application.MockActorRef{PathValue: "/test-actor"}

	// Create address monitor
	monitor := application.NewAddressMonitor(mockActorRef)

	// Measure time to add addresses
	start := time.Now()
	for _, addr := range addresses {
		monitor.AddAddress(context.Background(), domain.UserID("user1"), addr)
	}
	duration := time.Since(start)

	t.Logf("Added %d addresses in %v", addressCount, duration)

	// Verify all addresses were added
	count, err := monitor.GetAddressCount(context.Background())
	if err != nil {
		t.Fatalf("Failed to get address count: %v", err)
	}
	if count != addressCount {
		t.Errorf("Expected %d addresses, got %d", addressCount, count)
	}

	// Test lookup performance
	start = time.Now()
	for i := 0; i < 1000; i++ {
		addr := addresses[i%len(addresses)]
		monitor.IsMonitored(addr)
	}
	duration = time.Since(start)

	t.Logf("Performed 1000 lookups in %v", duration)
}

func TestPerformance_ConcurrentAddressOperations(t *testing.T) {
	// Create mock actor ref for address monitor
	mockActorRef := &application.MockActorRef{PathValue: "/test-actor"}
	monitor := application.NewAddressMonitor(mockActorRef)
	addressCount := 1000
	concurrency := 10

	// Test concurrent address additions
	done := make(chan bool, concurrency)
	start := time.Now()

	for i := 0; i < concurrency; i++ {
		go func(workerID int) {
			for j := 0; j < addressCount/concurrency; j++ {
				addr := domain.EthereumAddress(fmt.Sprintf("0x%02x%04x", workerID, j))
				monitor.AddAddress(context.Background(), domain.UserID("user1"), addr)
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < concurrency; i++ {
		<-done
	}

	duration := time.Since(start)
	t.Logf("Added %d addresses concurrently in %v", addressCount, duration)

	// Verify all addresses were added
	count, err := monitor.GetAddressCount(context.Background())
	if err != nil {
		t.Fatalf("Failed to get address count: %v", err)
	}
	if count != addressCount {
		t.Errorf("Expected %d addresses, got %d", addressCount, count)
	}
}

func TestPerformance_EventBus(t *testing.T) {
	eventBus := application.NewEventBus()
	subscriberCount := 100
	eventCount := 1000

	// Create a context that we can cancel
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create subscribers
	subscribers := make([]chan domain.TransactionEvent, subscriberCount)
	for i := 0; i < subscriberCount; i++ {
		ch := make(chan domain.TransactionEvent, 100)
		subscribers[i] = ch
		eventBus.SubscribeToTransactionEvents(func(ctx context.Context, event *domain.TransactionEvent) error {
			select {
			case ch <- *event:
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		})
	}

	// Measure publishing time
	start := time.Now()

	for i := 0; i < eventCount; i++ {
		event := &domain.TransactionEvent{
			Transaction: &domain.Transaction{
				Hash:        fmt.Sprintf("0x%08x", i),
				Value:       nil,
				From:        "0x1234567890123456789012345678901234567890",
				To:          &[]domain.EthereumAddress{"0x2345678901234567890123456789012345678901"}[0],
				BlockNumber: uint64(18000000 + i),
				BlockHash:   "test-block",
				Gas:         21000,
				GasPrice:    nil,
				Nonce:       uint64(i),
				Input:       "0x",
			},
			Timestamp: time.Now().Unix(),
		}
		eventBus.PublishTransactionEvent(ctx, event)
	}

	duration := time.Since(start)
	t.Logf("Published %d events to %d subscribers in %v", eventCount, subscriberCount, duration)

	// Wait a bit for all events to be processed
	time.Sleep(100 * time.Millisecond)

	// Cancel context to stop all goroutines
	cancel()

	// Wait a bit more for goroutines to finish
	time.Sleep(50 * time.Millisecond)

	// Clean up
	for _, ch := range subscribers {
		close(ch)
	}
}

func TestPerformance_MemoryUsage(t *testing.T) {
	// Test memory usage with large data structures
	addressCount := 100000
	addresses := make([]domain.EthereumAddress, addressCount)

	for i := 0; i < addressCount; i++ {
		addresses[i] = domain.EthereumAddress(fmt.Sprintf("0x%08x", i))
	}

	// Create mock actor ref for address monitor
	mockActorRef := &application.MockActorRef{PathValue: "/test-actor"}

	// Create address monitor and add addresses
	monitor := application.NewAddressMonitor(mockActorRef)

	start := time.Now()
	for _, addr := range addresses {
		monitor.AddAddress(context.Background(), domain.UserID("user1"), addr)
	}
	duration := time.Since(start)

	t.Logf("Added %d addresses in %v", addressCount, duration)
	t.Logf("Memory usage: %d bytes per address", len(addresses)*len(string(addresses[0])))
}
