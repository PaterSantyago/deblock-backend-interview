package application

import (
	"context"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// addressMonitor implements the AddressMonitor interface
type addressMonitor struct {
	addresses map[domain.EthereumAddress]domain.UserID
	mu        sync.RWMutex
	actorRef  domain.ActorRef
}

// NewAddressMonitor creates a new address monitor
func NewAddressMonitor(actorRef domain.ActorRef) domain.AddressMonitor {
	return &addressMonitor{
		addresses: make(map[domain.EthereumAddress]domain.UserID),
		actorRef:  actorRef,
	}
}

// AddAddress adds an address to monitor
func (am *addressMonitor) AddAddress(ctx context.Context, userID domain.UserID, address domain.EthereumAddress) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.addresses[address] = userID

	// Notify the actor about the new address
	event := &domain.TransactionEvent{
		Type:      "address_added",
		Timestamp: time.Now().Unix(),
	}

	return am.actorRef.Tell(ctx, event)
}

// RemoveAddress removes an address from monitoring
func (am *addressMonitor) RemoveAddress(ctx context.Context, address domain.EthereumAddress) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	delete(am.addresses, address)

	// Notify the actor about the removed address
	event := &domain.TransactionEvent{
		Type:      "address_removed",
		Timestamp: time.Now().Unix(),
	}

	return am.actorRef.Tell(ctx, event)
}

// GetAddresses returns all monitored addresses
func (am *addressMonitor) GetAddresses(ctx context.Context) (map[domain.EthereumAddress]domain.UserID, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	addresses := make(map[domain.EthereumAddress]domain.UserID)
	for addr, userID := range am.addresses {
		addresses[addr] = userID
	}

	return addresses, nil
}

// IsMonitored checks if an address is being monitored
func (am *addressMonitor) IsMonitored(address domain.EthereumAddress) bool {
	am.mu.RLock()
	defer am.mu.RUnlock()

	_, exists := am.addresses[address]
	return exists
}

// GetUserID returns the user ID for an address
func (am *addressMonitor) GetUserID(address domain.EthereumAddress) (domain.UserID, bool) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	userID, exists := am.addresses[address]
	return userID, exists
}

// GetAddressCount returns the number of monitored addresses
func (am *addressMonitor) GetAddressCount(ctx context.Context) (int, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	return len(am.addresses), nil
}

// AddressMonitorActor is an actor that manages address monitoring
type AddressMonitorActor struct {
	monitor *addressMonitor
}

// NewAddressMonitorActor creates a new address monitor actor
func NewAddressMonitorActor() *AddressMonitorActor {
	// Create a temporary actor ref for the monitor
	// In a real implementation, this would be properly initialized
	return &AddressMonitorActor{
		monitor: &addressMonitor{
			addresses: make(map[domain.EthereumAddress]domain.UserID),
		},
	}
}

// Receive handles incoming messages
func (ama *AddressMonitorActor) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *domain.TransactionEvent:
		return ama.handleTransactionEvent(ctx, m)
	case *domain.BlockEvent:
		return ama.handleBlockEvent(ctx, m)
	case *domain.ErrorEvent:
		return ama.handleErrorEvent(ctx, m)
	default:
		// Handle other message types
		return nil
	}
}

// PreStart is called before the actor starts
func (ama *AddressMonitorActor) PreStart(ctx context.Context) error {
	return nil
}

// PostStop is called after the actor stops
func (ama *AddressMonitorActor) PostStop(ctx context.Context) error {
	return nil
}

// handleTransactionEvent handles transaction events
func (ama *AddressMonitorActor) handleTransactionEvent(ctx context.Context, event *domain.TransactionEvent) error {
	switch event.Type {
	case "address_added":
		// Handle address added event
		return nil
	case "address_removed":
		// Handle address removed event
		return nil
	case "transaction_detected":
		// Handle transaction detected event
		return ama.processDetectedTransaction(ctx, event.Transaction)
	default:
		return nil
	}
}

// handleBlockEvent handles block events
func (ama *AddressMonitorActor) handleBlockEvent(ctx context.Context, event *domain.BlockEvent) error {
	// Process block for monitored addresses
	return ama.processBlock(ctx, event.Block)
}

// handleErrorEvent handles error events
func (ama *AddressMonitorActor) handleErrorEvent(ctx context.Context, event *domain.ErrorEvent) error {
	// Log or handle errors
	return nil
}

// processDetectedTransaction processes a detected transaction
func (ama *AddressMonitorActor) processDetectedTransaction(ctx context.Context, tx *domain.Transaction) error {
	if tx == nil {
		return nil
	}

	// Check if the transaction involves any monitored addresses
	userID, isFromMonitored := ama.monitor.GetUserID(tx.From)
	if isFromMonitored {
		tx.UserID = userID
		// Process the transaction
		return ama.processTransaction(ctx, tx)
	}

	if tx.To != nil {
		userID, isToMonitored := ama.monitor.GetUserID(*tx.To)
		if isToMonitored {
			tx.UserID = userID
			// Process the transaction
			return ama.processTransaction(ctx, tx)
		}
	}

	return nil
}

// processBlock processes a block for monitored addresses
func (ama *AddressMonitorActor) processBlock(ctx context.Context, block *domain.Block) error {
	if block == nil {
		return nil
	}

	// Process each transaction in the block
	for i := range block.Transactions {
		tx := &block.Transactions[i]
		if err := ama.processDetectedTransaction(ctx, tx); err != nil {
			// Log error but continue processing
			continue
		}
	}

	return nil
}

// processTransaction processes a single transaction
func (ama *AddressMonitorActor) processTransaction(ctx context.Context, tx *domain.Transaction) error {
	// This is where you would implement the actual transaction processing logic
	// For example, sending to output handlers, storing in database, etc.

	// For now, we'll just log the transaction
	// In a real implementation, you would:
	// 1. Send to output handlers
	// 2. Store in database
	// 3. Send notifications
	// 4. Update metrics

	return nil
}

// GetMonitor returns the address monitor
func (ama *AddressMonitorActor) GetMonitor() *addressMonitor {
	return ama.monitor
}
