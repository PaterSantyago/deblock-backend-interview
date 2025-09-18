// Package output provides transaction output implementations.
// This file contains console output implementation.
package output

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// ConsoleOutput implements the TransactionOutput interface for console output
type ConsoleOutput struct {
	mu        sync.Mutex
	batch     []*domain.Transaction
	batchSize int
}

// NewConsoleOutput creates a new console output handler
func NewConsoleOutput(batchSize int) domain.TransactionOutput {
	return &ConsoleOutput{
		batch:     make([]*domain.Transaction, 0, batchSize),
		batchSize: batchSize,
	}
}

// OutputTransaction outputs a single transaction
func (co *ConsoleOutput) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	co.mu.Lock()
	defer co.mu.Unlock()

	co.batch = append(co.batch, tx)

	// Flush if batch is full
	if len(co.batch) >= co.batchSize {
		return co.flushBatch()
	}

	return nil
}

// OutputBatch outputs a batch of transactions
func (co *ConsoleOutput) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	co.mu.Lock()
	defer co.mu.Unlock()

	co.batch = append(co.batch, transactions...)

	// Flush if batch is full
	if len(co.batch) >= co.batchSize {
		return co.flushBatch()
	}

	return nil
}

// Flush flushes any pending output
func (co *ConsoleOutput) Flush(ctx context.Context) error {
	co.mu.Lock()
	defer co.mu.Unlock()

	return co.flushBatch()
}

// flushBatch flushes the current batch
func (co *ConsoleOutput) flushBatch() error {
	if len(co.batch) == 0 {
		return nil
	}

	// Output each transaction as JSON
	for _, tx := range co.batch {
		data, err := json.Marshal(tx)
		if err != nil {
			return fmt.Errorf("failed to marshal transaction: %w", err)
		}

		fmt.Printf("Transaction: %s\n", string(data))
	}

	// Clear the batch
	co.batch = co.batch[:0]

	return nil
}
