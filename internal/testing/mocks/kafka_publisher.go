// Package mocks provides mock implementations for testing.
// This file contains Kafka publisher mocks.
package mocks

import (
	"context"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// KafkaPublisherMock provides a mock implementation of the Kafka publisher interface.
type KafkaPublisherMock struct {
	transactions []*domain.Transaction
	mu           sync.RWMutex

	// Call tracking
	OutputTransactionCalls int
	OutputBatchCalls       int
	FlushCalls             int
	CloseCalls             int

	// Error simulation
	ErrorOnOutput bool
	ErrorOnBatch  bool
	ErrorOnFlush  bool
	ErrorOnClose  bool

	// State tracking
	closed    bool
	connected bool
	config    domain.KafkaConfig
	topic     string
}

// NewKafkaPublisherMock creates a new Kafka publisher mock.
func NewKafkaPublisherMock() *KafkaPublisherMock {
	return &KafkaPublisherMock{
		transactions: make([]*domain.Transaction, 0),
		connected:    true,
		config: domain.KafkaConfig{
			Brokers:      []string{"localhost:9092"},
			Topic:        "test-topic",
			ClientID:     "test-client",
			Compression:  "gzip",
			RetryMax:     3,
			RetryBackoff: 100,
			RequiredAcks: 1,
			Timeout:      10000,
		},
		topic: "test-topic",
	}
}

// OutputTransaction outputs a single transaction.
func (m *KafkaPublisherMock) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.OutputTransactionCalls++

	if m.closed {
		return &domain.KafkaError{
			Code:    "PUBLISHER_CLOSED",
			Message: "Kafka publisher is closed",
		}
	}

	if m.ErrorOnOutput {
		return &domain.KafkaError{
			Code:    "OUTPUT_FAILED",
			Message: "Failed to output transaction",
		}
	}

	m.transactions = append(m.transactions, tx)
	return nil
}

// OutputBatch outputs a batch of transactions.
func (m *KafkaPublisherMock) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.OutputBatchCalls++

	if m.closed {
		return &domain.KafkaError{
			Code:    "PUBLISHER_CLOSED",
			Message: "Kafka publisher is closed",
		}
	}

	if m.ErrorOnBatch {
		return &domain.KafkaError{
			Code:    "BATCH_FAILED",
			Message: "Failed to output batch",
		}
	}

	m.transactions = append(m.transactions, transactions...)
	return nil
}

// Flush flushes all pending output.
func (m *KafkaPublisherMock) Flush(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.FlushCalls++

	if m.closed {
		return &domain.KafkaError{
			Code:    "PUBLISHER_CLOSED",
			Message: "Kafka publisher is closed",
		}
	}

	if m.ErrorOnFlush {
		return &domain.KafkaError{
			Code:    "FLUSH_FAILED",
			Message: "Failed to flush",
		}
	}

	// In a real implementation, this would flush to Kafka
	// For testing, we just clear the transactions
	m.transactions = m.transactions[:0]
	return nil
}

// Close closes the Kafka publisher.
func (m *KafkaPublisherMock) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CloseCalls++

	if m.ErrorOnClose {
		return &domain.KafkaError{
			Code:    "CLOSE_FAILED",
			Message: "Failed to close",
		}
	}

	m.closed = true
	m.connected = false
	return nil
}

// IsConnected checks if the publisher is connected to Kafka.
func (m *KafkaPublisherMock) IsConnected() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.connected && !m.closed
}

// GetConfig returns the Kafka configuration.
func (m *KafkaPublisherMock) GetConfig() domain.KafkaConfig {
	return m.config
}

// GetTopic returns the Kafka topic.
func (m *KafkaPublisherMock) GetTopic() string {
	return m.topic
}

// GetTransactions returns all output transactions.
func (m *KafkaPublisherMock) GetTransactions() []*domain.Transaction {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make([]*domain.Transaction, len(m.transactions))
	copy(result, m.transactions)
	return result
}

// GetTransactionCount returns the number of output transactions.
func (m *KafkaPublisherMock) GetTransactionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.transactions)
}

// ClearTransactions clears all stored transactions.
func (m *KafkaPublisherMock) ClearTransactions() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.transactions = m.transactions[:0]
}

// SetErrorOnOutput sets whether to return an error when outputting transactions.
func (m *KafkaPublisherMock) SetErrorOnOutput(err bool) {
	m.ErrorOnOutput = err
}

// SetErrorOnBatch sets whether to return an error when outputting batches.
func (m *KafkaPublisherMock) SetErrorOnBatch(err bool) {
	m.ErrorOnBatch = err
}

// SetErrorOnFlush sets whether to return an error when flushing.
func (m *KafkaPublisherMock) SetErrorOnFlush(err bool) {
	m.ErrorOnFlush = err
}

// SetErrorOnClose sets whether to return an error when closing.
func (m *KafkaPublisherMock) SetErrorOnClose(err bool) {
	m.ErrorOnClose = err
}

// SetConfig sets the Kafka configuration.
func (m *KafkaPublisherMock) SetConfig(config domain.KafkaConfig) {
	m.config = config
}

// SetTopic sets the Kafka topic.
func (m *KafkaPublisherMock) SetTopic(topic string) {
	m.topic = topic
}

// SetConnected sets the connection status.
func (m *KafkaPublisherMock) SetConnected(connected bool) {
	m.connected = connected
}

// GetCallCounts returns the number of calls made to each method.
func (m *KafkaPublisherMock) GetCallCounts() (output, batch, flush, close int) {
	return m.OutputTransactionCalls, m.OutputBatchCalls, m.FlushCalls, m.CloseCalls
}

// ResetCallCounts resets all call counters.
func (m *KafkaPublisherMock) ResetCallCounts() {
	m.OutputTransactionCalls = 0
	m.OutputBatchCalls = 0
	m.FlushCalls = 0
	m.CloseCalls = 0
}

// Reset resets the mock to its initial state.
func (m *KafkaPublisherMock) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.OutputTransactionCalls = 0
	m.OutputBatchCalls = 0
	m.FlushCalls = 0
	m.CloseCalls = 0
	m.ErrorOnOutput = false
	m.ErrorOnBatch = false
	m.ErrorOnFlush = false
	m.ErrorOnClose = false
	m.closed = false
	m.connected = true
	m.transactions = m.transactions[:0]
}

// HasTransaction checks if a specific transaction was output.
func (m *KafkaPublisherMock) HasTransaction(txHash string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, tx := range m.transactions {
		if tx.Hash == txHash {
			return true
		}
	}

	return false
}

// GetTransactionsByUser returns transactions for a specific user.
func (m *KafkaPublisherMock) GetTransactionsByUser(userID domain.UserID) []*domain.Transaction {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []*domain.Transaction
	for _, tx := range m.transactions {
		// This is a simplified check - in reality, you'd need to check
		// if the transaction involves the user's addresses
		if tx.From == domain.EthereumAddress(userID) || (tx.To != nil && *tx.To == domain.EthereumAddress(userID)) {
			result = append(result, tx)
		}
	}

	return result
}
