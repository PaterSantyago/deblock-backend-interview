// This file contains general test helper functions.
package helpers

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"deblock-backend-interview/internal/domain"
)

// TestHelper provides utilities for testing.
type TestHelper struct {
	system *TestActorSystem
}

// NewTestHelper creates a new test helper.
func NewTestHelper() *TestHelper {
	return &TestHelper{
		system: NewTestActorSystem(),
	}
}

// CreateActor creates a test actor.
func (th *TestHelper) CreateActor(name string) (*TestActor, domain.ActorRef, error) {
	actor := NewTestActor(name)
	ref, err := th.system.Spawn(context.Background(), name, actor)
	return actor, ref, err
}

// CreateSupervisor creates a test supervisor.
func (th *TestHelper) CreateSupervisor(name string) (*TestSupervisor, domain.ActorRef, error) {
	supervisor := NewTestSupervisor(name)
	ref, err := th.system.Spawn(context.Background(), name, supervisor)
	return supervisor, ref, err
}

// SendMessage sends a message to an actor.
func (th *TestHelper) SendMessage(actor domain.ActorRef, content string) error {
	msg := NewTestMessage(content)
	return actor.Tell(context.Background(), msg)
}

// SendMessageAndWait sends a message and waits for a response.
func (th *TestHelper) SendMessageAndWait(actor domain.ActorRef, content string) (domain.Message, error) {
	msg := NewTestMessage(content)
	return actor.Ask(context.Background(), msg)
}

// GetActor returns an actor by name.
func (th *TestHelper) GetActor(name string) (domain.ActorRef, bool) {
	return th.system.GetActor(name)
}

// WaitForMessages waits for an actor to receive a certain number of messages.
func (th *TestHelper) WaitForMessages(actor *TestActor, count int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		if actor.GetMessageCount() >= count {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}

	return fmt.Errorf("timeout waiting for %d messages", count)
}

// AssertMessageCount asserts that an actor has received a certain number of messages.
func (th *TestHelper) AssertMessageCount(actor *TestActor, expected int) error {
	actual := actor.GetMessageCount()
	if actual != expected {
		return fmt.Errorf("expected %d messages, got %d", expected, actual)
	}
	return nil
}

// AssertMessageContent asserts that a message has specific content.
func (th *TestHelper) AssertMessageContent(actor *TestActor, index int, expected string) error {
	messages := actor.GetMessages()
	if index >= len(messages) {
		return fmt.Errorf("message index %d out of range", index)
	}

	msg, ok := messages[index].(*TestMessage)
	if !ok {
		return fmt.Errorf("message at index %d is not a TestMessage", index)
	}

	if msg.Content != expected {
		return fmt.Errorf("expected message content %q, got %q", expected, msg.Content)
	}

	return nil
}

// CreateTestAddresses creates a set of test addresses for testing.
func CreateTestAddresses(count int) []domain.AddressMapping {
	addresses := make([]domain.AddressMapping, count)

	for i := 0; i < count; i++ {
		addresses[i] = domain.AddressMapping{
			UserID:  domain.UserID(fmt.Sprintf("user_%d", i)),
			Address: domain.EthereumAddress(fmt.Sprintf("0x%040d", i)),
		}
	}

	return addresses
}

// CreateTestTransactions creates a set of test transactions for testing.
func CreateTestTransactions(count int, blockNumber uint64) []*domain.Transaction {
	transactions := make([]*domain.Transaction, count)

	for i := 0; i < count; i++ {
		transactions[i] = &domain.Transaction{
			Hash:        fmt.Sprintf("0x%064d", i),
			From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
			To:          stringPtr("0x8ba1f109551bD432803012645Hac136c"),
			Value:       big.NewInt(1000000000000000000), // 1 ETH
			BlockNumber: blockNumber,
			BlockHash:   fmt.Sprintf("0x%064d", blockNumber),
			Gas:         21000,
			GasPrice:    big.NewInt(20000000000), // 20 gwei
			Nonce:       uint64(i),
			Input:       "0x",
		}
	}

	return transactions
}

// CreateTestBlock creates a test block for testing.
func CreateTestBlock(blockNumber uint64, txCount int) *domain.Block {
	transactions := CreateTestTransactions(txCount, blockNumber)

	return &domain.Block{
		Number:           blockNumber,
		Hash:             fmt.Sprintf("0x%064d", blockNumber),
		ParentHash:       fmt.Sprintf("0x%064d", blockNumber-1),
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     convertToTransactionSlice(transactions),
		TransactionCount: txCount,
	}
}

// Helper function for creating Ethereum address pointers
func stringPtr(s string) *domain.EthereumAddress {
	addr := domain.EthereumAddress(s)
	return &addr
}

// Helper function to convert []*domain.Transaction to []domain.Transaction
func convertToTransactionSlice(transactions []*domain.Transaction) []domain.Transaction {
	result := make([]domain.Transaction, len(transactions))
	for i, tx := range transactions {
		result[i] = *tx
	}
	return result
}

// WaitForCondition waits for a condition to be true or timeout.
func WaitForCondition(condition func() bool, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		if condition() {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}

	return fmt.Errorf("timeout waiting for condition")
}

// RetryOperation retries an operation until it succeeds or max attempts reached.
func RetryOperation(operation func() error, maxAttempts int, delay time.Duration) error {
	var lastErr error

	for i := 0; i < maxAttempts; i++ {
		if err := operation(); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if i < maxAttempts-1 {
			time.Sleep(delay)
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %v", maxAttempts, lastErr)
}
