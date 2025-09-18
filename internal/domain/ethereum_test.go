package domain

import (
	"math/big"
	"testing"
	"time"
)

func TestEthereumAddress(t *testing.T) {
	addr := EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")

	if addr == "" {
		t.Fatal("EthereumAddress should not be empty")
	}

	if string(addr) != "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6" {
		t.Fatalf("Expected %s, got %s", "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6", string(addr))
	}
}

func TestUserID(t *testing.T) {
	userID := UserID("user_123")

	if userID == "" {
		t.Fatal("UserID should not be empty")
	}

	if string(userID) != "user_123" {
		t.Fatalf("Expected %s, got %s", "user_123", string(userID))
	}
}

func TestAddressMapping(t *testing.T) {
	mapping := AddressMapping{
		UserID:  "user_1",
		Address: "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
	}

	if mapping.UserID != "user_1" {
		t.Fatalf("Expected UserID user_1, got %s", mapping.UserID)
	}

	if mapping.Address != "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6" {
		t.Fatalf("Expected Address 0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6, got %s", mapping.Address)
	}
}

func TestTransaction(t *testing.T) {
	from := EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")
	to := EthereumAddress("0x8ba1f109551bD432803012645Hac136c")

	tx := Transaction{
		Hash:        "0x1234567890abcdef",
		From:        from,
		To:          &to,
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0xabcdef1234567890",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	if tx.Hash != "0x1234567890abcdef" {
		t.Fatalf("Expected hash 0x1234567890abcdef, got %s", tx.Hash)
	}

	if tx.From != from {
		t.Fatalf("Expected from %s, got %s", from, tx.From)
	}

	if tx.To == nil || *tx.To != to {
		t.Fatalf("Expected to %s, got %v", to, tx.To)
	}

	if tx.Value.Cmp(big.NewInt(1000000000000000000)) != 0 {
		t.Fatalf("Expected value 1000000000000000000, got %s", tx.Value.String())
	}

	if tx.BlockNumber != 18000001 {
		t.Fatalf("Expected block number 18000001, got %d", tx.BlockNumber)
	}

	if tx.UserID != "user_1" {
		t.Fatalf("Expected user ID user_1, got %s", tx.UserID)
	}
}

func TestTransaction_WithoutTo(t *testing.T) {
	from := EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")

	tx := Transaction{
		Hash:        "0x1234567890abcdef",
		From:        from,
		To:          nil,
		Value:       big.NewInt(0),
		BlockNumber: 18000001,
		BlockHash:   "0xabcdef1234567890",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	if tx.To != nil {
		t.Fatal("To should be nil for contract creation transactions")
	}
}

func TestBlock(t *testing.T) {
	block := Block{
		Number:           18000001,
		Hash:             "0x1234567890abcdef",
		ParentHash:       "0xabcdef1234567890",
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     []Transaction{},
		TransactionCount: 0,
	}

	if block.Number != 18000001 {
		t.Fatalf("Expected block number 18000001, got %d", block.Number)
	}

	if block.Hash != "0x1234567890abcdef" {
		t.Fatalf("Expected hash 0x1234567890abcdef, got %s", block.Hash)
	}

	if block.TransactionCount != 0 {
		t.Fatalf("Expected transaction count 0, got %d", block.TransactionCount)
	}
}

func TestBlock_WithTransactions(t *testing.T) {
	from := EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")
	to := EthereumAddress("0x8ba1f109551bD432803012645Hac136c")

	tx := Transaction{
		Hash:        "0x1234567890abcdef",
		From:        from,
		To:          &to,
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	block := Block{
		Number:           18000001,
		Hash:             "0x1234567890abcdef",
		ParentHash:       "0xabcdef1234567890",
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     []Transaction{tx},
		TransactionCount: 1,
	}

	if block.TransactionCount != 1 {
		t.Fatalf("Expected transaction count 1, got %d", block.TransactionCount)
	}

	if len(block.Transactions) != 1 {
		t.Fatalf("Expected 1 transaction, got %d", len(block.Transactions))
	}

	if block.Transactions[0].Hash != tx.Hash {
		t.Fatalf("Expected transaction hash %s, got %s", tx.Hash, block.Transactions[0].Hash)
	}
}

func TestTransactionFilter(t *testing.T) {
	addresses := map[EthereumAddress]UserID{
		"0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6": "user_1",
		"0x8ba1f109551bD432803012645Hac136c":         "user_2",
	}

	filter := TransactionFilter{
		Addresses: addresses,
		MinValue:  big.NewInt(1000000000000000000),                                                             // 1 ETH
		MaxValue:  func() *big.Int { v, _ := big.NewInt(0).SetString("10000000000000000000", 10); return v }(), // 10 ETH
	}

	if len(filter.Addresses) != 2 {
		t.Fatalf("Expected 2 addresses, got %d", len(filter.Addresses))
	}

	if filter.MinValue.Cmp(big.NewInt(1000000000000000000)) != 0 {
		t.Fatalf("Expected min value 1000000000000000000, got %s", filter.MinValue.String())
	}

	expectedMaxValue, _ := big.NewInt(0).SetString("10000000000000000000", 10)
	if filter.MaxValue.Cmp(expectedMaxValue) != 0 {
		t.Fatalf("Expected max value 10000000000000000000, got %s", filter.MaxValue.String())
	}
}

func TestTransactionFilter_WithoutValueLimits(t *testing.T) {
	addresses := map[EthereumAddress]UserID{
		"0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6": "user_1",
	}

	filter := TransactionFilter{
		Addresses: addresses,
		MinValue:  nil,
		MaxValue:  nil,
	}

	if filter.MinValue != nil {
		t.Fatal("MinValue should be nil")
	}

	if filter.MaxValue != nil {
		t.Fatal("MaxValue should be nil")
	}
}

func TestServiceStatus(t *testing.T) {
	status := ServiceStatus{
		IsRunning:          true,
		MonitoredAddresses: 500000,
		LastProcessedBlock: 18000001,
		ProcessedBlocks:    1000,
		ProcessedTxs:       50000,
		FilteredTxs:        1500,
		ErrorCount:         5,
		StartTime:          time.Now().Unix(),
		Uptime:             3600, // 1 hour
	}

	if !status.IsRunning {
		t.Fatal("Service should be running")
	}

	if status.MonitoredAddresses != 500000 {
		t.Fatalf("Expected 500000 monitored addresses, got %d", status.MonitoredAddresses)
	}

	if status.LastProcessedBlock != 18000001 {
		t.Fatalf("Expected last processed block 18000001, got %d", status.LastProcessedBlock)
	}

	if status.ProcessedBlocks != 1000 {
		t.Fatalf("Expected 1000 processed blocks, got %d", status.ProcessedBlocks)
	}

	if status.ProcessedTxs != 50000 {
		t.Fatalf("Expected 50000 processed transactions, got %d", status.ProcessedTxs)
	}

	if status.FilteredTxs != 1500 {
		t.Fatalf("Expected 1500 filtered transactions, got %d", status.FilteredTxs)
	}

	if status.ErrorCount != 5 {
		t.Fatalf("Expected 5 errors, got %d", status.ErrorCount)
	}
}

func TestEthereumConfig(t *testing.T) {
	config := EthereumConfig{
		RPCURL:          "https://eth-mainnet.g.alchemy.com/v2/demo",
		RPCKey:          "demo-key",
		StartBlock:      18000000,
		BatchSize:       100,
		Concurrency:     10,
		RetryAttempts:   3,
		RetryDelay:      1000,
		BlockDelay:      1000,
		MaxBlockRange:   1000,
		EnableWebSocket: false,
	}

	if config.RPCURL != "https://eth-mainnet.g.alchemy.com/v2/demo" {
		t.Fatalf("Expected RPC URL https://eth-mainnet.g.alchemy.com/v2/demo, got %s", config.RPCURL)
	}

	if config.RPCKey != "demo-key" {
		t.Fatalf("Expected RPC key demo-key, got %s", config.RPCKey)
	}

	if config.StartBlock != 18000000 {
		t.Fatalf("Expected start block 18000000, got %d", config.StartBlock)
	}

	if config.BatchSize != 100 {
		t.Fatalf("Expected batch size 100, got %d", config.BatchSize)
	}

	if config.Concurrency != 10 {
		t.Fatalf("Expected concurrency 10, got %d", config.Concurrency)
	}

	if config.EnableWebSocket {
		t.Fatal("WebSocket should be disabled by default")
	}
}

func TestTransactionEvent(t *testing.T) {
	from := EthereumAddress("0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6")
	to := EthereumAddress("0x8ba1f109551bD432803012645Hac136c")

	tx := &Transaction{
		Hash:        "0x1234567890abcdef",
		From:        from,
		To:          &to,
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      "user_1",
	}

	event := TransactionEvent{
		Type:        "transaction_detected",
		Transaction: tx,
		Timestamp:   time.Now().Unix(),
	}

	if event.Type != "transaction_detected" {
		t.Fatalf("Expected type transaction_detected, got %s", event.Type)
	}

	if event.Transaction == nil {
		t.Fatal("Transaction should not be nil")
	}

	if event.Transaction.Hash != tx.Hash {
		t.Fatalf("Expected transaction hash %s, got %s", tx.Hash, event.Transaction.Hash)
	}

	if event.Timestamp <= 0 {
		t.Fatal("Timestamp should be positive")
	}
}

func TestBlockEvent(t *testing.T) {
	block := &Block{
		Number:           18000001,
		Hash:             "0x1234567890abcdef",
		ParentHash:       "0xabcdef1234567890",
		Timestamp:        uint64(time.Now().Unix()),
		GasLimit:         30000000,
		GasUsed:          15000000,
		Transactions:     []Transaction{},
		TransactionCount: 0,
	}

	event := BlockEvent{
		Type:      "block_processed",
		Block:     block,
		Timestamp: time.Now().Unix(),
	}

	if event.Type != "block_processed" {
		t.Fatalf("Expected type block_processed, got %s", event.Type)
	}

	if event.Block == nil {
		t.Fatal("Block should not be nil")
	}

	if event.Block.Number != block.Number {
		t.Fatalf("Expected block number %d, got %d", block.Number, event.Block.Number)
	}

	if event.Timestamp <= 0 {
		t.Fatal("Timestamp should be positive")
	}
}

func TestErrorEvent(t *testing.T) {
	event := ErrorEvent{
		Type:      "block_fetch_error",
		Error:     "connection timeout",
		Component: "ethereum_client",
		Timestamp: time.Now().Unix(),
	}

	if event.Type != "block_fetch_error" {
		t.Fatalf("Expected type block_fetch_error, got %s", event.Type)
	}

	if event.Error != "connection timeout" {
		t.Fatalf("Expected error connection timeout, got %s", event.Error)
	}

	if event.Component != "ethereum_client" {
		t.Fatalf("Expected component ethereum_client, got %s", event.Component)
	}

	if event.Timestamp <= 0 {
		t.Fatal("Timestamp should be positive")
	}
}
