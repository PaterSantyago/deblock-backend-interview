// Package infrastructure provides infrastructure implementations.
// This file contains tests for multi-output publisher.
package infrastructure

import (
	"context"
	"math/big"
	"testing"

	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/testing/mocks"

	"github.com/stretchr/testify/assert"
)

func TestMultiOutputPublisher_NewMultiOutputPublisher(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher := NewMultiOutputPublisher(output1, output2)

	assert.NotNil(t, publisher)
	assert.Equal(t, 2, publisher.GetOutputCount())
}

func TestMultiOutputPublisher_AddOutput(t *testing.T) {
	publisher := NewMultiOutputPublisher()

	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher.AddOutput(output1)
	assert.Equal(t, 1, publisher.GetOutputCount())

	publisher.AddOutput(output2)
	assert.Equal(t, 2, publisher.GetOutputCount())
}

func TestMultiOutputPublisher_RemoveOutput(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher := NewMultiOutputPublisher(output1, output2)
	assert.Equal(t, 2, publisher.GetOutputCount())

	publisher.RemoveOutput(output1)
	assert.Equal(t, 1, publisher.GetOutputCount())

	publisher.RemoveOutput(output2)
	assert.Equal(t, 0, publisher.GetOutputCount())
}

func TestMultiOutputPublisher_OutputTransaction(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher := NewMultiOutputPublisher(output1, output2)

	ctx := context.Background()
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          stringPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
		BlockHash:   "0xabcdef1234567890",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
	}

	err := publisher.OutputTransaction(ctx, tx)
	assert.NoError(t, err)

	// Check that both outputs received the transaction
	assert.Equal(t, 1, output1.GetTransactionCount())
	assert.Equal(t, 1, output2.GetTransactionCount())
}

func TestMultiOutputPublisher_OutputTransaction_WithError(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	// Make output2 return an error
	output2.SetErrorOnOutput(true)

	publisher := NewMultiOutputPublisher(output1, output2)

	ctx := context.Background()
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	err := publisher.OutputTransaction(ctx, tx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to output to 1 outputs")

	// Check that output1 still received the transaction
	assert.Equal(t, 1, output1.GetTransactionCount())
}

func TestMultiOutputPublisher_OutputBatch(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher := NewMultiOutputPublisher(output1, output2)

	ctx := context.Background()
	transactions := []*domain.Transaction{
		{
			Hash:        "0x1234567890abcdef",
			From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
			To:          stringPtr("0x8ba1f109551bD432803012645Hac136c"),
			Value:       big.NewInt(1000000000000000000),
			BlockNumber: 18000000,
		},
		{
			Hash:        "0xabcdef1234567890",
			From:        "0x8ba1f109551bD432803012645Hac136c",
			To:          stringPtr("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"),
			Value:       big.NewInt(500000000000000000),
			BlockNumber: 18000001,
		},
	}

	err := publisher.OutputBatch(ctx, transactions)
	assert.NoError(t, err)

	// Check that both outputs received the transactions
	assert.Equal(t, 2, output1.GetTransactionCount())
	assert.Equal(t, 2, output2.GetTransactionCount())
}

func TestMultiOutputPublisher_OutputBatch_WithError(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	// Make output2 return an error
	output2.SetErrorOnBatch(true)

	publisher := NewMultiOutputPublisher(output1, output2)

	ctx := context.Background()
	transactions := []*domain.Transaction{
		{
			Hash:        "0x1234567890abcdef",
			From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
			Value:       big.NewInt(1000000000000000000),
			BlockNumber: 18000000,
		},
	}

	err := publisher.OutputBatch(ctx, transactions)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to output batch to 1 outputs")

	// Check that output1 still received the transaction
	assert.Equal(t, 1, output1.GetTransactionCount())
}

func TestMultiOutputPublisher_Flush(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher := NewMultiOutputPublisher(output1, output2)

	ctx := context.Background()

	err := publisher.Flush(ctx)
	assert.NoError(t, err)

	// Check that both outputs were flushed
	_, _, output1Flush := output1.GetCallCounts()
	_, _, output2Flush := output2.GetCallCounts()
	assert.Equal(t, 1, output1Flush)
	assert.Equal(t, 1, output2Flush)
}

func TestMultiOutputPublisher_Flush_WithError(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	// Make output2 return an error
	output2.SetErrorOnFlush(true)

	publisher := NewMultiOutputPublisher(output1, output2)

	ctx := context.Background()

	err := publisher.Flush(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to flush 1 outputs")
}

func TestMultiOutputPublisher_Close(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher := NewMultiOutputPublisher(output1, output2)

	err := publisher.Close()
	assert.NoError(t, err)
}

func TestMultiOutputPublisher_EmptyOutputs(t *testing.T) {
	publisher := NewMultiOutputPublisher()

	ctx := context.Background()
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	// Should not error with empty outputs
	err := publisher.OutputTransaction(ctx, tx)
	assert.NoError(t, err)

	err = publisher.OutputBatch(ctx, []*domain.Transaction{tx})
	assert.NoError(t, err)

	err = publisher.Flush(ctx)
	assert.NoError(t, err)

	err = publisher.Close()
	assert.NoError(t, err)
}

func TestMultiOutputPublisher_GetOutputs(t *testing.T) {
	output1 := mocks.NewTransactionOutputMock()
	output2 := mocks.NewTransactionOutputMock()

	publisher := NewMultiOutputPublisher(output1, output2)

	outputs := publisher.GetOutputs()
	assert.Len(t, outputs, 2)
	assert.Contains(t, outputs, output1)
	assert.Contains(t, outputs, output2)
}
