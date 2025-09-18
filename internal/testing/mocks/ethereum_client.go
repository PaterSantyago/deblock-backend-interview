// Package mocks provides mock implementations for testing.
// This file contains Ethereum client mocks.
package mocks

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"deblock-backend-interview/internal/domain"
)

// EthereumClientMock provides a mock implementation of the Ethereum client interface.
type EthereumClientMock struct {
	// Configuration
	LatestBlockNumber uint64
	BlockDelay        time.Duration
	ErrorOnGetBlock   bool
	ErrorOnGetTx      bool

	// Call tracking
	GetBlockCalls  int
	GetTxCalls     int
	GetLatestCalls int
}

// NewEthereumClientMock creates a new Ethereum client mock with default values.
func NewEthereumClientMock() *EthereumClientMock {
	return &EthereumClientMock{
		LatestBlockNumber: 18000000,
		BlockDelay:        100 * time.Millisecond,
		ErrorOnGetBlock:   false,
		ErrorOnGetTx:      false,
	}
}

// GetLatestBlockNumber returns the latest block number.
func (m *EthereumClientMock) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	m.GetLatestCalls++
	time.Sleep(m.BlockDelay) // Simulate network delay
	return m.LatestBlockNumber, nil
}

// GetBlockByNumber returns a mock block by number.
func (m *EthereumClientMock) GetBlockByNumber(ctx context.Context, blockNumber uint64) (*domain.Block, error) {
	m.GetBlockCalls++
	time.Sleep(m.BlockDelay) // Simulate network delay

	if m.ErrorOnGetBlock {
		return nil, fmt.Errorf("invalid block number")
	}

	return &domain.Block{
		Number:           blockNumber,
		Hash:             "0x" + generateMockHash(blockNumber),
		ParentHash:       "0x" + generateMockHash(blockNumber-1),
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     m.generateMockTransactions(blockNumber),
		TransactionCount: len(m.generateMockTransactions(blockNumber)),
	}, nil
}

// GetBlockByHash returns a mock block by hash.
func (m *EthereumClientMock) GetBlockByHash(ctx context.Context, blockHash string) (*domain.Block, error) {
	// For simplicity, extract block number from hash
	blockNumber := uint64(18000000)
	return m.GetBlockByNumber(ctx, blockNumber)
}

// GetTransactionByHash returns a mock transaction by hash.
func (m *EthereumClientMock) GetTransactionByHash(ctx context.Context, txHash string) (*domain.Transaction, error) {
	m.GetTxCalls++
	time.Sleep(m.BlockDelay) // Simulate network delay

	if m.ErrorOnGetTx {
		return nil, fmt.Errorf("invalid transaction hash")
	}

	return &domain.Transaction{
		Hash:        txHash,
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          stringPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000), // 1 ETH
		BlockNumber: 18000000,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000), // 20 gwei
		Nonce:       42,
		Input:       "0x",
	}, nil
}

// SubscribeToNewBlocks returns a mock subscription channel.
func (m *EthereumClientMock) SubscribeToNewBlocks(ctx context.Context) (<-chan *domain.Block, error) {
	ch := make(chan *domain.Block, 1)
	go func() {
		defer close(ch)
		// Send a mock block after a delay
		time.Sleep(500 * time.Millisecond)
		block, _ := m.GetBlockByNumber(ctx, m.LatestBlockNumber+1)
		select {
		case ch <- block:
		case <-ctx.Done():
		}
	}()
	return ch, nil
}

// Close closes the mock client.
func (m *EthereumClientMock) Close() error {
	return nil
}

// SetLatestBlockNumber sets the latest block number for testing.
func (m *EthereumClientMock) SetLatestBlockNumber(blockNumber uint64) {
	m.LatestBlockNumber = blockNumber
}

// SetErrorOnGetBlock sets whether to return an error when getting blocks.
func (m *EthereumClientMock) SetErrorOnGetBlock(err bool) {
	m.ErrorOnGetBlock = err
}

// SetErrorOnGetTx sets whether to return an error when getting transactions.
func (m *EthereumClientMock) SetErrorOnGetTx(err bool) {
	m.ErrorOnGetTx = err
}

// GetCallCounts returns the number of calls made to each method.
func (m *EthereumClientMock) GetCallCounts() (getBlock, getTx, getLatest int) {
	return m.GetBlockCalls, m.GetTxCalls, m.GetLatestCalls
}

// ResetCallCounts resets all call counters.
func (m *EthereumClientMock) ResetCallCounts() {
	m.GetBlockCalls = 0
	m.GetTxCalls = 0
	m.GetLatestCalls = 0
}

// Helper functions

func generateMockHash(blockNumber uint64) string {
	// Simple hash generation for testing
	return "1234567890abcdef" + string(rune(blockNumber%256))
}

func (m *EthereumClientMock) generateMockTransactions(blockNumber uint64) []domain.Transaction {
	// Generate 0-3 mock transactions per block
	txCount := int(blockNumber % 4)
	transactions := make([]domain.Transaction, txCount)

	for i := 0; i < txCount; i++ {
		transactions[i] = domain.Transaction{
			Hash:        "0x" + generateMockHash(blockNumber) + string(rune(i)),
			From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
			To:          stringPtr("0x8ba1f109551bD432803012645Hac136c"),
			Value:       big.NewInt(1000000000000000000), // 1 ETH
			BlockNumber: blockNumber,
			BlockHash:   "0x" + generateMockHash(blockNumber),
			Gas:         21000,
			GasPrice:    big.NewInt(20000000000), // 20 gwei
			Nonce:       uint64(i),
			Input:       "0x",
		}
	}

	return transactions
}

func stringPtr(s string) *domain.EthereumAddress {
	addr := domain.EthereumAddress(s)
	return &addr
}
