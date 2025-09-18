// Package infrastructure provides infrastructure implementations.
// This file contains multi-output publisher implementation.
package infrastructure

import (
	"context"
	"fmt"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// MultiOutputPublisher implements the TransactionOutput interface for multiple outputs
type MultiOutputPublisher struct {
	outputs []domain.TransactionOutput
	mu      sync.RWMutex
}

// NewMultiOutputPublisher creates a new multi-output publisher
func NewMultiOutputPublisher(outputs ...domain.TransactionOutput) *MultiOutputPublisher {
	return &MultiOutputPublisher{
		outputs: outputs,
	}
}

// AddOutput adds an output to the publisher
func (mop *MultiOutputPublisher) AddOutput(output domain.TransactionOutput) {
	mop.mu.Lock()
	defer mop.mu.Unlock()

	mop.outputs = append(mop.outputs, output)
}

// RemoveOutput removes an output from the publisher
func (mop *MultiOutputPublisher) RemoveOutput(output domain.TransactionOutput) {
	mop.mu.Lock()
	defer mop.mu.Unlock()

	for i, o := range mop.outputs {
		if o == output {
			mop.outputs = append(mop.outputs[:i], mop.outputs[i+1:]...)
			break
		}
	}
}

// GetOutputs returns all outputs
func (mop *MultiOutputPublisher) GetOutputs() []domain.TransactionOutput {
	mop.mu.RLock()
	defer mop.mu.RUnlock()

	outputs := make([]domain.TransactionOutput, len(mop.outputs))
	copy(outputs, mop.outputs)
	return outputs
}

// OutputTransaction outputs a transaction to all configured outputs
func (mop *MultiOutputPublisher) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	mop.mu.RLock()
	outputs := make([]domain.TransactionOutput, len(mop.outputs))
	copy(outputs, mop.outputs)
	mop.mu.RUnlock()

	var errors []error

	for _, output := range outputs {
		if err := output.OutputTransaction(ctx, tx); err != nil {
			errors = append(errors, fmt.Errorf("output error: %w", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to output to %d outputs: %v", len(errors), errors)
	}

	return nil
}

// OutputBatch outputs a batch of transactions to all configured outputs
func (mop *MultiOutputPublisher) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	mop.mu.RLock()
	outputs := make([]domain.TransactionOutput, len(mop.outputs))
	copy(outputs, mop.outputs)
	mop.mu.RUnlock()

	var errors []error

	for _, output := range outputs {
		if err := output.OutputBatch(ctx, transactions); err != nil {
			errors = append(errors, fmt.Errorf("output error: %w", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to output batch to %d outputs: %v", len(errors), errors)
	}

	return nil
}

// Flush flushes all configured outputs
func (mop *MultiOutputPublisher) Flush(ctx context.Context) error {
	mop.mu.RLock()
	outputs := make([]domain.TransactionOutput, len(mop.outputs))
	copy(outputs, mop.outputs)
	mop.mu.RUnlock()

	var errors []error

	for _, output := range outputs {
		if err := output.Flush(ctx); err != nil {
			errors = append(errors, fmt.Errorf("flush error: %w", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to flush %d outputs: %v", len(errors), errors)
	}

	return nil
}

// Close closes all configured outputs
func (mop *MultiOutputPublisher) Close() error {
	mop.mu.Lock()
	defer mop.mu.Unlock()

	var errors []error

	for _, output := range mop.outputs {
		if closer, ok := output.(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil {
				errors = append(errors, fmt.Errorf("close error: %w", err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to close %d outputs: %v", len(errors), errors)
	}

	return nil
}

// GetOutputCount returns the number of configured outputs
func (mop *MultiOutputPublisher) GetOutputCount() int {
	mop.mu.RLock()
	defer mop.mu.RUnlock()

	return len(mop.outputs)
}
