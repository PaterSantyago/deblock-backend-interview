// Package mocks provides mock implementations for testing.
// This file contains transaction output mocks.
package mocks

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// TransactionOutputMock provides a mock implementation of the transaction output interface.
type TransactionOutputMock struct {
	transactions []*domain.Transaction
	mu           sync.RWMutex

	// Call tracking
	OutputTransactionCalls int
	OutputBatchCalls       int
	FlushCalls             int

	// Error simulation
	ErrorOnOutput bool
	ErrorOnBatch  bool
	ErrorOnFlush  bool

	// Behavior control
	BatchSize  int
	AutoFlush  bool
	FlushDelay int // milliseconds
}

// NewTransactionOutputMock creates a new transaction output mock.
func NewTransactionOutputMock() *TransactionOutputMock {
	return &TransactionOutputMock{
		transactions: make([]*domain.Transaction, 0),
		BatchSize:    10,
		AutoFlush:    false,
		FlushDelay:   100,
	}
}

// OutputTransaction outputs a single transaction.
func (m *TransactionOutputMock) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.OutputTransactionCalls++

	if m.ErrorOnOutput {
		return fmt.Errorf("failed to output transaction")
	}

	m.transactions = append(m.transactions, tx)

	// Auto-flush if enabled and batch size reached
	if m.AutoFlush && len(m.transactions) >= m.BatchSize {
		go func() {
			time.Sleep(time.Duration(m.FlushDelay) * time.Millisecond)
			m.Flush(ctx)
		}()
	}

	return nil
}

// OutputBatch outputs a batch of transactions.
func (m *TransactionOutputMock) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.OutputBatchCalls++

	if m.ErrorOnBatch {
		return fmt.Errorf("failed to output batch")
	}

	m.transactions = append(m.transactions, transactions...)
	return nil
}

// Flush flushes all pending transactions.
func (m *TransactionOutputMock) Flush(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.FlushCalls++

	if m.ErrorOnFlush {
		return fmt.Errorf("failed to flush transactions")
	}

	// In a real implementation, this would flush to the output destination
	// For testing, we just clear the transactions
	m.transactions = m.transactions[:0]
	return nil
}

// GetTransactions returns all output transactions.
func (m *TransactionOutputMock) GetTransactions() []*domain.Transaction {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make([]*domain.Transaction, len(m.transactions))
	copy(result, m.transactions)
	return result
}

// GetTransactionCount returns the number of output transactions.
func (m *TransactionOutputMock) GetTransactionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.transactions)
}

// ClearTransactions clears all stored transactions.
func (m *TransactionOutputMock) ClearTransactions() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.transactions = m.transactions[:0]
}

// SetErrorOnOutput sets whether to return an error when outputting transactions.
func (m *TransactionOutputMock) SetErrorOnOutput(err bool) {
	m.ErrorOnOutput = err
}

// SetErrorOnBatch sets whether to return an error when outputting batches.
func (m *TransactionOutputMock) SetErrorOnBatch(err bool) {
	m.ErrorOnBatch = err
}

// SetErrorOnFlush sets whether to return an error when flushing.
func (m *TransactionOutputMock) SetErrorOnFlush(err bool) {
	m.ErrorOnFlush = err
}

// SetBatchSize sets the batch size for auto-flush.
func (m *TransactionOutputMock) SetBatchSize(size int) {
	m.BatchSize = size
}

// SetAutoFlush sets whether to automatically flush when batch size is reached.
func (m *TransactionOutputMock) SetAutoFlush(auto bool) {
	m.AutoFlush = auto
}

// SetFlushDelay sets the delay before auto-flush.
func (m *TransactionOutputMock) SetFlushDelay(delayMs int) {
	m.FlushDelay = delayMs
}

// GetCallCounts returns the number of calls made to each method.
func (m *TransactionOutputMock) GetCallCounts() (output, batch, flush int) {
	return m.OutputTransactionCalls, m.OutputBatchCalls, m.FlushCalls
}

// ResetCallCounts resets all call counters.
func (m *TransactionOutputMock) ResetCallCounts() {
	m.OutputTransactionCalls = 0
	m.OutputBatchCalls = 0
	m.FlushCalls = 0
}

// HasTransaction checks if a specific transaction was output.
func (m *TransactionOutputMock) HasTransaction(txHash string) bool {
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
func (m *TransactionOutputMock) GetTransactionsByUser(userID domain.UserID) []*domain.Transaction {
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
