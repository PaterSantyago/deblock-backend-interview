package application

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// jsonOutput implements the TransactionOutput interface for JSON output
type jsonOutput struct {
	file      *os.File
	encoder   *json.Encoder
	mu        sync.Mutex
	batch     []*domain.Transaction
	batchSize int
}

// NewJSONOutput creates a new JSON output handler
func NewJSONOutput(filename string, batchSize int) (domain.TransactionOutput, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to open output file: %w", err)
	}

	return &jsonOutput{
		file:      file,
		encoder:   json.NewEncoder(file),
		batch:     make([]*domain.Transaction, 0, batchSize),
		batchSize: batchSize,
	}, nil
}

// OutputTransaction outputs a single transaction
func (jo *jsonOutput) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	jo.mu.Lock()
	defer jo.mu.Unlock()

	jo.batch = append(jo.batch, tx)

	// Flush if batch is full
	if len(jo.batch) >= jo.batchSize {
		return jo.flushBatch()
	}

	return nil
}

// OutputBatch outputs a batch of transactions
func (jo *jsonOutput) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	jo.mu.Lock()
	defer jo.mu.Unlock()

	jo.batch = append(jo.batch, transactions...)

	// Flush if batch is full
	if len(jo.batch) >= jo.batchSize {
		return jo.flushBatch()
	}

	return nil
}

// Flush flushes any pending output
func (jo *jsonOutput) Flush(ctx context.Context) error {
	jo.mu.Lock()
	defer jo.mu.Unlock()

	return jo.flushBatch()
}

// flushBatch flushes the current batch
func (jo *jsonOutput) flushBatch() error {
	if len(jo.batch) == 0 {
		return nil
	}

	// Create output record
	output := map[string]interface{}{
		"timestamp":    time.Now().Unix(),
		"count":        len(jo.batch),
		"transactions": jo.batch,
	}

	// Write to file
	if err := jo.encoder.Encode(output); err != nil {
		return fmt.Errorf("failed to encode batch: %w", err)
	}

	// Clear batch
	jo.batch = jo.batch[:0]

	return nil
}

// Close closes the output file
func (jo *jsonOutput) Close() error {
	jo.mu.Lock()
	defer jo.mu.Unlock()

	// Flush any remaining data
	if err := jo.flushBatch(); err != nil {
		return err
	}

	return jo.file.Close()
}

// consoleOutput implements the TransactionOutput interface for console output
type consoleOutput struct {
	mu        sync.Mutex
	batch     []*domain.Transaction
	batchSize int
}

// NewConsoleOutput creates a new console output handler
func NewConsoleOutput(batchSize int) domain.TransactionOutput {
	return &consoleOutput{
		batch:     make([]*domain.Transaction, 0, batchSize),
		batchSize: batchSize,
	}
}

// OutputTransaction outputs a single transaction
func (co *consoleOutput) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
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
func (co *consoleOutput) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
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
func (co *consoleOutput) Flush(ctx context.Context) error {
	co.mu.Lock()
	defer co.mu.Unlock()

	return co.flushBatch()
}

// flushBatch flushes the current batch
func (co *consoleOutput) flushBatch() error {
	if len(co.batch) == 0 {
		return nil
	}

	// Output each transaction
	for _, tx := range co.batch {
		toStr := "nil"
		if tx.To != nil {
			toStr = string(*tx.To)
		}
		fmt.Printf("Transaction: UserID=%s, From=%s, To=%s, Amount=%s, Hash=%s, Block=%d\n",
			tx.UserID,
			tx.From,
			toStr,
			tx.Value.String(),
			tx.Hash,
			tx.BlockNumber,
		)
	}

	// Clear batch
	co.batch = co.batch[:0]

	return nil
}

// databaseOutput implements the TransactionOutput interface for database output
type databaseOutput struct {
	// In a real implementation, this would contain database connection
	// and batch insertion logic
	mu        sync.Mutex
	batch     []*domain.Transaction
	batchSize int
}

// NewDatabaseOutput creates a new database output handler
func NewDatabaseOutput(batchSize int) domain.TransactionOutput {
	return &databaseOutput{
		batch:     make([]*domain.Transaction, 0, batchSize),
		batchSize: batchSize,
	}
}

// OutputTransaction outputs a single transaction
func (do *databaseOutput) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	do.mu.Lock()
	defer do.mu.Unlock()

	do.batch = append(do.batch, tx)

	// Flush if batch is full
	if len(do.batch) >= do.batchSize {
		return do.flushBatch()
	}

	return nil
}

// OutputBatch outputs a batch of transactions
func (do *databaseOutput) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	do.mu.Lock()
	defer do.mu.Unlock()

	do.batch = append(do.batch, transactions...)

	// Flush if batch is full
	if len(do.batch) >= do.batchSize {
		return do.flushBatch()
	}

	return nil
}

// Flush flushes any pending output
func (do *databaseOutput) Flush(ctx context.Context) error {
	do.mu.Lock()
	defer do.mu.Unlock()

	return do.flushBatch()
}

// flushBatch flushes the current batch to database
func (do *databaseOutput) flushBatch() error {
	if len(do.batch) == 0 {
		return nil
	}

	// In a real implementation, this would:
	// 1. Prepare batch insert statement
	// 2. Execute batch insert
	// 3. Handle errors and retries
	// 4. Update metrics

	// For now, just clear the batch
	do.batch = do.batch[:0]

	return nil
}

// multiOutput implements the TransactionOutput interface for multiple outputs
type multiOutput struct {
	outputs []domain.TransactionOutput
	mu      sync.Mutex
}

// NewMultiOutput creates a new multi-output handler
func NewMultiOutput(outputs ...domain.TransactionOutput) domain.TransactionOutput {
	return &multiOutput{
		outputs: outputs,
	}
}

// OutputTransaction outputs a single transaction to all outputs
func (mo *multiOutput) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	mo.mu.Lock()
	defer mo.mu.Unlock()

	var lastErr error
	for _, output := range mo.outputs {
		if err := output.OutputTransaction(ctx, tx); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// OutputBatch outputs a batch of transactions to all outputs
func (mo *multiOutput) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	mo.mu.Lock()
	defer mo.mu.Unlock()

	var lastErr error
	for _, output := range mo.outputs {
		if err := output.OutputBatch(ctx, transactions); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

// Flush flushes all outputs
func (mo *multiOutput) Flush(ctx context.Context) error {
	mo.mu.Lock()
	defer mo.mu.Unlock()

	var lastErr error
	for _, output := range mo.outputs {
		if err := output.Flush(ctx); err != nil {
			lastErr = err
		}
	}

	return lastErr
}
