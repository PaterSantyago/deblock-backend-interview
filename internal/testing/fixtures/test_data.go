// Package fixtures provides test data and fixtures for testing.
// This file contains common test data used across tests.
package fixtures

import (
	"math/big"
	"time"

	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
)

// TestAddresses provides a set of test Ethereum addresses.
var TestAddresses = []domain.AddressMapping{
	{UserID: "Alice", Address: "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6"},
	{UserID: "Bob", Address: "0x38548b04b2fbc4f81056b338e31c377c6c88c00e"},
	{UserID: "Charlie", Address: "0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984"},
	{UserID: "Diana", Address: "0xA0b86a33E6441b8c4C8C0e4b8b8c8c8c8c8c8c8c"},
	{UserID: "Eve", Address: "0x6B175474E89094C44Da98b954EedeAC495271d0F"},
	{UserID: "Frank", Address: "0xdAC17F958D2ee523a2206206994597C13D831ec7"},
	{UserID: "Grace", Address: "0x2260FAC5E5542a773Aa44fBCfeDf7C193bc2C599"},
	{UserID: "Henry", Address: "0x514910771AF9Ca656af840dff83E8264EcF986CA"},
	{UserID: "Ivy", Address: "0x7D1AfA7B718fb893dB30A3aBc0Cfc608AaCfeBB0"},
	{UserID: "Jack", Address: "0x9f8F72aA9304c8B593d555F12eF6589cC3A579A2"},
}

// TestTransactions provides a set of test transactions.
var TestTransactions = []*domain.Transaction{
	{
		Hash:        "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          stringPtr("0x38548b04b2fbc4f81056b338e31c377c6c88c00e"),
		Value:       big.NewInt(1000000000000000000), // 1 ETH
		BlockNumber: 18000000,
		BlockHash:   "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000), // 20 gwei
		Nonce:       42,
		Input:       "0x",
	},
	{
		Hash:        "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
		From:        "0x38548b04b2fbc4f81056b338e31c377c6c88c00e",
		To:          stringPtr("0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984"),
		Value:       big.NewInt(500000000000000000), // 0.5 ETH
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(25000000000), // 25 gwei
		Nonce:       43,
		Input:       "0x",
	},
	{
		Hash:        "0x9876543210fedcba9876543210fedcba9876543210fedcba9876543210fedcba",
		From:        "0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984",
		To:          stringPtr("0xA0b86a33E6441b8c4C8C0e4b8b8c8c8c8c8c8c8c"),
		Value:       big.NewInt(2000000000000000000), // 2 ETH
		BlockNumber: 18000002,
		BlockHash:   "0xfedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210",
		Gas:         21000,
		GasPrice:    big.NewInt(30000000000), // 30 gwei
		Nonce:       44,
		Input:       "0x",
	},
}

// TestBlocks provides a set of test blocks.
var TestBlocks = []*domain.Block{
	{
		Number:           18000000,
		Hash:             "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
		ParentHash:       "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     []domain.Transaction{*TestTransactions[0]},
		TransactionCount: 1,
	},
	{
		Number:           18000001,
		Hash:             "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		ParentHash:       "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
		Timestamp:        uint64(time.Now().Unix() + 12),
		GasLimit:         30000000,
		GasUsed:          20000000,
		Transactions:     []domain.Transaction{*TestTransactions[1]},
		TransactionCount: 1,
	},
	{
		Number:           18000002,
		Hash:             "0xfedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210",
		ParentHash:       "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		Timestamp:        uint64(time.Now().Unix() + 24),
		GasLimit:         30000000,
		GasUsed:          25000000,
		Transactions:     []domain.Transaction{*TestTransactions[2]},
		TransactionCount: 1,
	},
}

// TestConfig provides a test Ethereum configuration.
var TestConfig = domain.EthereumConfig{
	RPCURL:          "https://eth-mainnet.g.alchemy.com/v2/demo",
	StartBlock:      18000000,
	BatchSize:       10,
	Concurrency:     2,
	RetryAttempts:   3,
	RetryDelay:      1000,
	BlockDelay:      1000,
	MaxBlockRange:   100,
	EnableWebSocket: false,
}

// TestConfigLocal provides a test configuration for local testing.
var TestConfigLocal = domain.EthereumConfig{
	RPCURL:          "http://localhost:8545",
	StartBlock:      0,
	BatchSize:       5,
	Concurrency:     2,
	RetryAttempts:   2,
	RetryDelay:      500,
	BlockDelay:      1000,
	MaxBlockRange:   10,
	EnableWebSocket: false,
}

// TestBlockState provides a test block state.
var TestBlockState = &infrastructure.BlockState{
	LastProcessedBlock: 18000000,
	LastUpdateTime:     time.Now(),
	ServiceVersion:     "v1.0.0-test",
	ConfigHash:         "test-config-hash",
}

// GetTestAddresses returns a subset of test addresses.
func GetTestAddresses(count int) []domain.AddressMapping {
	if count > len(TestAddresses) {
		count = len(TestAddresses)
	}
	return TestAddresses[:count]
}

// GetTestTransactions returns a subset of test transactions.
func GetTestTransactions(count int) []*domain.Transaction {
	if count > len(TestTransactions) {
		count = len(TestTransactions)
	}
	return TestTransactions[:count]
}

// GetTestBlocks returns a subset of test blocks.
func GetTestBlocks(count int) []*domain.Block {
	if count > len(TestBlocks) {
		count = len(TestBlocks)
	}
	return TestBlocks[:count]
}

// CreateTestAddressMapping creates a test address mapping.
func CreateTestAddressMapping(userID, address string) domain.AddressMapping {
	return domain.AddressMapping{
		UserID:  domain.UserID(userID),
		Address: domain.EthereumAddress(address),
	}
}

// CreateTestTransaction creates a test transaction.
func CreateTestTransaction(hash, from, to string, value *big.Int, blockNumber uint64) *domain.Transaction {
	tx := &domain.Transaction{
		Hash:        hash,
		From:        domain.EthereumAddress(from),
		Value:       value,
		BlockNumber: blockNumber,
		BlockHash:   "0x" + hash[2:], // Use hash as block hash for simplicity
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000), // 20 gwei
		Nonce:       42,
		Input:       "0x",
	}

	if to != "" {
		tx.To = stringPtr(to)
	}

	return tx
}

// CreateTestBlock creates a test block.
func CreateTestBlock(number uint64, hash string, transactions []*domain.Transaction) *domain.Block {
	txSlice := make([]domain.Transaction, len(transactions))
	for i, tx := range transactions {
		txSlice[i] = *tx
	}

	return &domain.Block{
		Number:           number,
		Hash:             hash,
		ParentHash:       "0x" + hash[2:], // Use hash as parent hash for simplicity
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     txSlice,
		TransactionCount: len(transactions),
	}
}

// Helper function for creating Ethereum address pointers
func stringPtr(s string) *domain.EthereumAddress {
	addr := domain.EthereumAddress(s)
	return &addr
}
