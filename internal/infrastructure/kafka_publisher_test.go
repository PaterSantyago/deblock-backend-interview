// Package infrastructure provides infrastructure implementations.
// This file contains tests for Kafka publisher.
package infrastructure

import (
	"context"
	"math/big"
	"testing"

	"deblock-backend-interview/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKafkaPublisher_NewKafkaPublisher(t *testing.T) {
	tests := []struct {
		name        string
		config      domain.KafkaConfig
		expectError bool
	}{
		{
			name: "valid config",
			config: domain.KafkaConfig{
				Brokers: []string{"localhost:9092"},
				Topic:   "test-topic",
			},
			expectError: false,
		},
		{
			name: "missing brokers",
			config: domain.KafkaConfig{
				Brokers: []string{},
				Topic:   "test-topic",
			},
			expectError: true,
		},
		{
			name: "missing topic",
			config: domain.KafkaConfig{
				Brokers: []string{"localhost:9092"},
				Topic:   "",
			},
			expectError: true,
		},
		{
			name: "config with defaults",
			config: domain.KafkaConfig{
				Brokers: []string{"localhost:9092"},
				Topic:   "test-topic",
				// Other fields will use defaults
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This test will fail if Kafka is not running
			// In a real test environment, you would use a mock or test container
			publisher, err := NewKafkaPublisher(tt.config)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, publisher)
			} else {
				// Only check if no error when Kafka is available
				if err == nil {
					assert.NotNil(t, publisher)
					assert.Equal(t, tt.config.Topic, publisher.GetTopic())
					assert.True(t, publisher.IsConnected())

					// Test close
					err = publisher.Close()
					assert.NoError(t, err)
				}
			}
		})
	}
}

func TestKafkaPublisher_OutputTransaction(t *testing.T) {
	// Skip if Kafka is not available
	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}
	defer publisher.Close()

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

	err = publisher.OutputTransaction(ctx, tx)
	assert.NoError(t, err)
}

func TestKafkaPublisher_OutputBatch(t *testing.T) {
	// Skip if Kafka is not available
	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}
	defer publisher.Close()

	ctx := context.Background()

	transactions := []*domain.Transaction{
		{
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
		},
		{
			Hash:        "0xabcdef1234567890",
			From:        "0x8ba1f109551bD432803012645Hac136c",
			To:          stringPtr("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"),
			Value:       big.NewInt(500000000000000000),
			BlockNumber: 18000001,
			BlockHash:   "0x1234567890abcdef",
			Gas:         21000,
			GasPrice:    big.NewInt(25000000000),
			Nonce:       43,
			Input:       "0x",
		},
	}

	err = publisher.OutputBatch(ctx, transactions)
	assert.NoError(t, err)
}

func TestKafkaPublisher_Flush(t *testing.T) {
	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}
	defer publisher.Close()

	ctx := context.Background()

	err = publisher.Flush(ctx)
	assert.NoError(t, err)
}

func TestKafkaPublisher_Close(t *testing.T) {
	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}

	// Test close
	err = publisher.Close()
	assert.NoError(t, err)

	// Test close again (should not error)
	err = publisher.Close()
	assert.NoError(t, err)
}

func TestKafkaPublisher_ClosedState(t *testing.T) {
	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}

	// Close the publisher
	err = publisher.Close()
	require.NoError(t, err)

	// Test operations on closed publisher
	ctx := context.Background()
	tx := &domain.Transaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
	}

	err = publisher.OutputTransaction(ctx, tx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")

	err = publisher.OutputBatch(ctx, []*domain.Transaction{tx})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "closed")
}

func TestKafkaPublisher_GetConfig(t *testing.T) {
	config := domain.KafkaConfig{
		Brokers:      []string{"localhost:9092"},
		Topic:        "test-topic",
		ClientID:     "test-client",
		Compression:  "gzip",
		RetryMax:     5,
		RetryBackoff: 200,
		RequiredAcks: 1,
		Timeout:      5000,
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}
	defer publisher.Close()

	retrievedConfig := publisher.GetConfig()
	assert.Equal(t, config, retrievedConfig)
}

func TestKafkaPublisher_GetTopic(t *testing.T) {
	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}
	defer publisher.Close()

	topic := publisher.GetTopic()
	assert.Equal(t, "test-topic", topic)
}

func TestKafkaPublisher_IsConnected(t *testing.T) {
	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	publisher, err := NewKafkaPublisher(config)
	if err != nil {
		t.Skip("Kafka not available, skipping test")
	}

	// Should be connected initially
	assert.True(t, publisher.IsConnected())

	// Close and check again
	err = publisher.Close()
	require.NoError(t, err)
	assert.False(t, publisher.IsConnected())
}

// Helper function for creating Ethereum address pointers
func stringPtr(s string) *domain.EthereumAddress {
	addr := domain.EthereumAddress(s)
	return &addr
}
