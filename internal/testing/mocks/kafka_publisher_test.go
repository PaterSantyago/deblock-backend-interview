// Package mocks provides mock implementations for testing.
// This file contains tests for Kafka publisher mock.
package mocks

import (
	"context"
	"math/big"
	"testing"

	"deblock-backend-interview/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestKafkaPublisherMock_NewKafkaPublisherMock(t *testing.T) {
	mock := NewKafkaPublisherMock()

	assert.NotNil(t, mock)
	assert.True(t, mock.IsConnected())
	assert.Equal(t, "test-topic", mock.GetTopic())
	assert.Equal(t, 0, mock.GetTransactionCount())
}

func TestKafkaPublisherMock_OutputTransaction(t *testing.T) {
	mock := NewKafkaPublisherMock()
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

	err := mock.OutputTransaction(ctx, tx)
	assert.NoError(t, err)
	assert.Equal(t, 1, mock.GetTransactionCount())
	assert.True(t, mock.HasTransaction(tx.Hash))
}

func TestKafkaPublisherMock_OutputTransaction_WithError(t *testing.T) {
	mock := NewKafkaPublisherMock()
	mock.SetErrorOnOutput(true)
	ctx := context.Background()

	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	err := mock.OutputTransaction(ctx, tx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Failed to output transaction")
	assert.Equal(t, 0, mock.GetTransactionCount())
}

func TestKafkaPublisherMock_OutputTransaction_WhenClosed(t *testing.T) {
	mock := NewKafkaPublisherMock()
	mock.Close() // Close the mock
	ctx := context.Background()

	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	err := mock.OutputTransaction(ctx, tx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Kafka publisher is closed")
	assert.Equal(t, 0, mock.GetTransactionCount())
}

func TestKafkaPublisherMock_OutputBatch(t *testing.T) {
	mock := NewKafkaPublisherMock()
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

	err := mock.OutputBatch(ctx, transactions)
	assert.NoError(t, err)
	assert.Equal(t, 2, mock.GetTransactionCount())
	assert.True(t, mock.HasTransaction(transactions[0].Hash))
	assert.True(t, mock.HasTransaction(transactions[1].Hash))
}

func TestKafkaPublisherMock_OutputBatch_WithError(t *testing.T) {
	mock := NewKafkaPublisherMock()
	mock.SetErrorOnBatch(true)
	ctx := context.Background()

	transactions := []*domain.Transaction{
		{
			Hash:        "0x1234567890abcdef",
			From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
			Value:       big.NewInt(1000000000000000000),
			BlockNumber: 18000000,
		},
	}

	err := mock.OutputBatch(ctx, transactions)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Failed to output batch")
	assert.Equal(t, 0, mock.GetTransactionCount())
}

func TestKafkaPublisherMock_Flush(t *testing.T) {
	mock := NewKafkaPublisherMock()
	ctx := context.Background()

	// Add some transactions
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}
	mock.OutputTransaction(ctx, tx)

	assert.Equal(t, 1, mock.GetTransactionCount())

	// Flush
	err := mock.Flush(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 0, mock.GetTransactionCount())
}

func TestKafkaPublisherMock_Flush_WithError(t *testing.T) {
	mock := NewKafkaPublisherMock()
	mock.SetErrorOnFlush(true)
	ctx := context.Background()

	err := mock.Flush(ctx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Failed to flush")
}

func TestKafkaPublisherMock_Close(t *testing.T) {
	mock := NewKafkaPublisherMock()

	assert.True(t, mock.IsConnected())

	err := mock.Close()
	assert.NoError(t, err)
	assert.False(t, mock.IsConnected())
}

func TestKafkaPublisherMock_Close_WithError(t *testing.T) {
	mock := NewKafkaPublisherMock()
	mock.SetErrorOnClose(true)

	err := mock.Close()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Failed to close")
}

func TestKafkaPublisherMock_IsConnected(t *testing.T) {
	mock := NewKafkaPublisherMock()

	// Should be connected initially
	assert.True(t, mock.IsConnected())

	// Close and check again
	mock.Close()
	assert.False(t, mock.IsConnected())

	// Set connected to false
	mock.SetConnected(false)
	assert.False(t, mock.IsConnected())
}

func TestKafkaPublisherMock_GetConfig(t *testing.T) {
	mock := NewKafkaPublisherMock()

	config := mock.GetConfig()
	assert.Equal(t, "localhost:9092", config.Brokers[0])
	assert.Equal(t, "test-topic", config.Topic)
	assert.Equal(t, "test-client", config.ClientID)
	assert.Equal(t, "gzip", config.Compression)
}

func TestKafkaPublisherMock_GetTopic(t *testing.T) {
	mock := NewKafkaPublisherMock()

	topic := mock.GetTopic()
	assert.Equal(t, "test-topic", topic)

	// Change topic
	mock.SetTopic("new-topic")
	assert.Equal(t, "new-topic", mock.GetTopic())
}

func TestKafkaPublisherMock_GetTransactions(t *testing.T) {
	mock := NewKafkaPublisherMock()
	ctx := context.Background()

	// Add transactions
	tx1 := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}
	tx2 := &domain.Transaction{
		Hash:        "0xabcdef1234567890",
		From:        "0x8ba1f109551bD432803012645Hac136c",
		Value:       big.NewInt(500000000000000000),
		BlockNumber: 18000001,
	}

	mock.OutputTransaction(ctx, tx1)
	mock.OutputTransaction(ctx, tx2)

	transactions := mock.GetTransactions()
	assert.Len(t, transactions, 2)
	assert.Equal(t, tx1.Hash, transactions[0].Hash)
	assert.Equal(t, tx2.Hash, transactions[1].Hash)
}

func TestKafkaPublisherMock_ClearTransactions(t *testing.T) {
	mock := NewKafkaPublisherMock()
	ctx := context.Background()

	// Add transactions
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}
	mock.OutputTransaction(ctx, tx)

	assert.Equal(t, 1, mock.GetTransactionCount())

	// Clear transactions
	mock.ClearTransactions()
	assert.Equal(t, 0, mock.GetTransactionCount())
}

func TestKafkaPublisherMock_GetCallCounts(t *testing.T) {
	mock := NewKafkaPublisherMock()
	ctx := context.Background()

	// Make some calls
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	mock.OutputTransaction(ctx, tx)
	mock.OutputBatch(ctx, []*domain.Transaction{tx})
	mock.Flush(ctx)
	mock.Close()

	output, batch, flush, close := mock.GetCallCounts()
	assert.Equal(t, 1, output)
	assert.Equal(t, 1, batch)
	assert.Equal(t, 1, flush)
	assert.Equal(t, 1, close)
}

func TestKafkaPublisherMock_ResetCallCounts(t *testing.T) {
	mock := NewKafkaPublisherMock()
	ctx := context.Background()

	// Make some calls
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	mock.OutputTransaction(ctx, tx)
	mock.OutputBatch(ctx, []*domain.Transaction{tx})
	mock.Flush(ctx)

	// Reset call counts
	mock.ResetCallCounts()

	output, batch, flush, close := mock.GetCallCounts()
	assert.Equal(t, 0, output)
	assert.Equal(t, 0, batch)
	assert.Equal(t, 0, flush)
	assert.Equal(t, 0, close)
}

func TestKafkaPublisherMock_Reset(t *testing.T) {
	mock := NewKafkaPublisherMock()
	ctx := context.Background()

	// Make some calls and set errors
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	mock.SetErrorOnOutput(true)
	mock.OutputTransaction(ctx, tx)
	mock.Close()

	// Reset
	mock.Reset()

	// Should be back to initial state
	assert.True(t, mock.IsConnected())
	assert.Equal(t, 0, mock.GetTransactionCount())

	// Should not have errors
	err := mock.OutputTransaction(ctx, tx)
	assert.NoError(t, err)
}

func TestKafkaPublisherMock_GetTransactionsByUser(t *testing.T) {
	mock := NewKafkaPublisherMock()
	ctx := context.Background()

	// Add transactions for different users
	tx1 := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          stringPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}
	tx2 := &domain.Transaction{
		Hash:        "0xabcdef1234567890",
		From:        "0x8ba1f109551bD432803012645Hac136c",
		To:          stringPtr("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"),
		Value:       big.NewInt(500000000000000000),
		BlockNumber: 18000001,
	}

	mock.OutputTransaction(ctx, tx1)
	mock.OutputTransaction(ctx, tx2)

	// Get transactions for user 1
	user1Txs := mock.GetTransactionsByUser("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")
	assert.Len(t, user1Txs, 2) // Both transactions involve this user

	// Get transactions for user 2
	user2Txs := mock.GetTransactionsByUser("0x8ba1f109551bD432803012645Hac136c")
	assert.Len(t, user2Txs, 2) // Both transactions involve this user
}
