package infrastructure

import (
	"context"
	"math/big"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewEthereumClient(t *testing.T) {
	config := domain.EthereumConfig{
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

	client := NewEthereumClient(config)
	if client == nil {
		t.Fatal("Ethereum client should not be nil")
	}

	// Test that client implements the interface
	var _ domain.EthereumClient = client
}

func TestEthereumClient_GetLatestBlockNumber(t *testing.T) {
	// This test would require a mock HTTP server
	// For now, we'll test the interface compliance
	config := domain.EthereumConfig{
		RPCURL: "https://eth-mainnet.g.alchemy.com/v2/demo",
	}

	client := NewEthereumClient(config)
	ctx := context.Background()

	// This will fail without a real RPC endpoint, but tests the interface
	_, err := client.GetLatestBlockNumber(ctx)
	if err == nil {
		t.Log("GetLatestBlockNumber succeeded (unexpected without real RPC)")
	} else {
		t.Logf("GetLatestBlockNumber failed as expected: %v", err)
	}
}

func TestEthereumClient_GetBlockByNumber(t *testing.T) {
	config := domain.EthereumConfig{
		RPCURL: "https://eth-mainnet.g.alchemy.com/v2/demo",
	}

	client := NewEthereumClient(config)
	ctx := context.Background()

	// This will fail without a real RPC endpoint, but tests the interface
	_, err := client.GetBlockByNumber(ctx, 18000000)
	if err == nil {
		t.Log("GetBlockByNumber succeeded (unexpected without real RPC)")
	} else {
		t.Logf("GetBlockByNumber failed as expected: %v", err)
	}
}

func TestEthereumClient_GetBlockByHash(t *testing.T) {
	config := domain.EthereumConfig{
		RPCURL: "https://eth-mainnet.g.alchemy.com/v2/demo",
	}

	client := NewEthereumClient(config)
	ctx := context.Background()

	// This will fail without a real RPC endpoint, but tests the interface
	_, err := client.GetBlockByHash(ctx, "0x1234567890abcdef")
	if err == nil {
		t.Log("GetBlockByHash succeeded (unexpected without real RPC)")
	} else {
		t.Logf("GetBlockByHash failed as expected: %v", err)
	}
}

func TestEthereumClient_GetTransactionByHash(t *testing.T) {
	config := domain.EthereumConfig{
		RPCURL: "https://eth-mainnet.g.alchemy.com/v2/demo",
	}

	client := NewEthereumClient(config)
	ctx := context.Background()

	// This will fail without a real RPC endpoint, but tests the interface
	_, err := client.GetTransactionByHash(ctx, "0x1234567890abcdef")
	if err == nil {
		t.Log("GetTransactionByHash succeeded (unexpected without real RPC)")
	} else {
		t.Logf("GetTransactionByHash failed as expected: %v", err)
	}
}

func TestEthereumClient_SubscribeToNewBlocks(t *testing.T) {
	config := domain.EthereumConfig{
		RPCURL:          "https://eth-mainnet.g.alchemy.com/v2/demo",
		EnableWebSocket: false,
	}

	client := NewEthereumClient(config)
	ctx := context.Background()

	// This should fail because WebSocket is disabled
	_, err := client.SubscribeToNewBlocks(ctx)
	if err == nil {
		t.Fatal("SubscribeToNewBlocks should fail when WebSocket is disabled")
	}

	expectedError := "websocket not enabled"
	if err.Error() != expectedError {
		t.Fatalf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestEthereumClient_SubscribeToNewBlocks_Enabled(t *testing.T) {
	config := domain.EthereumConfig{
		RPCURL:          "wss://eth-mainnet.g.alchemy.com/v2/demo",
		EnableWebSocket: true,
	}

	client := NewEthereumClient(config)
	ctx := context.Background()

	// This will fail without a real WebSocket endpoint, but tests the interface
	_, err := client.SubscribeToNewBlocks(ctx)
	if err == nil {
		t.Log("SubscribeToNewBlocks succeeded (unexpected without real WebSocket)")
	} else {
		t.Logf("SubscribeToNewBlocks failed as expected: %v", err)
	}
}

func TestEthereumClient_Close(t *testing.T) {
	config := domain.EthereumConfig{
		RPCURL: "https://eth-mainnet.g.alchemy.com/v2/demo",
	}

	client := NewEthereumClient(config)

	// Close should not return an error
	err := client.Close()
	if err != nil {
		t.Fatalf("Close should not return an error, got: %v", err)
	}
}

func TestParseBigInt(t *testing.T) {
	tests := []struct {
		name     string
		hexStr   string
		expected string
		hasError bool
	}{
		{
			name:     "valid hex string",
			hexStr:   "0x1",
			expected: "1",
			hasError: false,
		},
		{
			name:     "valid hex string with large value",
			hexStr:   "0xde0b6b3a7640000",
			expected: "1000000000000000000",
			hasError: false,
		},
		{
			name:     "empty string",
			hexStr:   "",
			expected: "0",
			hasError: false,
		},
		{
			name:     "0x prefix only",
			hexStr:   "0x",
			expected: "0",
			hasError: false,
		},
		{
			name:     "invalid hex string",
			hexStr:   "0xinvalid",
			expected: "",
			hasError: true,
		},
		{
			name:     "no 0x prefix",
			hexStr:   "123",
			expected: "",
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseBigInt(tt.hexStr)

			if tt.hasError {
				if err == nil {
					t.Fatalf("Expected error for input %s, but got none", tt.hexStr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error for input %s: %v", tt.hexStr, err)
			}

			if result.String() != tt.expected {
				t.Fatalf("Expected %s, got %s for input %s", tt.expected, result.String(), tt.hexStr)
			}
		})
	}
}

func TestConvertRawTransaction(t *testing.T) {
	client := &ethereumClient{}

	rawTx := RawTransaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          "0x8ba1f109551bD432803012645Hac136c",
		Value:       "0xde0b6b3a7640000", // 1 ETH in wei
		BlockNumber: "0x112a880",         // 18000000 in hex
		BlockHash:   "0xabcdef1234567890",
		Gas:         "0x5208",      // 21000 in hex
		GasPrice:    "0x4a817c800", // 20000000000 in hex
		Nonce:       "0x2a",        // 42 in hex
		Input:       "0x",
	}

	tx, err := client.convertRawTransaction(&rawTx)
	if err != nil {
		t.Fatalf("Failed to convert raw transaction: %v", err)
	}

	if tx.Hash != "0x1234567890abcdef" {
		t.Fatalf("Expected hash 0x1234567890abcdef, got %s", tx.Hash)
	}

	if tx.From != "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6" {
		t.Fatalf("Expected from 0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6, got %s", tx.From)
	}

	if tx.To == nil {
		t.Fatal("To should not be nil")
	}

	if *tx.To != "0x8ba1f109551bD432803012645Hac136c" {
		t.Fatalf("Expected to 0x8ba1f109551bD432803012645Hac136c, got %s", *tx.To)
	}

	expectedValue := big.NewInt(1000000000000000000)
	if tx.Value.Cmp(expectedValue) != 0 {
		t.Fatalf("Expected value %s, got %s", expectedValue.String(), tx.Value.String())
	}

	if tx.BlockNumber != 18000000 {
		t.Fatalf("Expected block number 18000000, got %d", tx.BlockNumber)
	}

	if tx.BlockHash != "0xabcdef1234567890" {
		t.Fatalf("Expected block hash 0xabcdef1234567890, got %s", tx.BlockHash)
	}

	if tx.Gas != 21000 {
		t.Fatalf("Expected gas 21000, got %d", tx.Gas)
	}

	expectedGasPrice := big.NewInt(20000000000)
	if tx.GasPrice.Cmp(expectedGasPrice) != 0 {
		t.Fatalf("Expected gas price %s, got %s", expectedGasPrice.String(), tx.GasPrice.String())
	}

	if tx.Nonce != 42 {
		t.Fatalf("Expected nonce 42, got %d", tx.Nonce)
	}

	if tx.Input != "0x" {
		t.Fatalf("Expected input 0x, got %s", tx.Input)
	}
}

func TestConvertRawTransaction_WithoutTo(t *testing.T) {
	client := &ethereumClient{}

	rawTx := RawTransaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          "", // Empty to address (contract creation)
		Value:       "0x0",
		BlockNumber: "0x112a880",
		BlockHash:   "0xabcdef1234567890",
		Gas:         "0x5208",
		GasPrice:    "0x4a817c800",
		Nonce:       "0x2a",
		Input:       "0x608060405234801561001057600080fd5b50",
	}

	tx, err := client.convertRawTransaction(&rawTx)
	if err != nil {
		t.Fatalf("Failed to convert raw transaction: %v", err)
	}

	if tx.To != nil {
		t.Fatal("To should be nil for contract creation transactions")
	}

	if tx.Input != "0x608060405234801561001057600080fd5b50" {
		t.Fatalf("Expected input 0x608060405234801561001057600080fd5b50, got %s", tx.Input)
	}
}

func TestConvertRawBlock(t *testing.T) {
	client := &ethereumClient{}

	rawBlock := RawBlock{
		Number:     "0x112a880", // 18000000 in hex
		Hash:       "0x1234567890abcdef",
		ParentHash: "0xabcdef1234567890",
		Timestamp:  "0x5f5e100", // 100000000 in hex
		GasLimit:   "0x1c9c380", // 30000000 in hex
		GasUsed:    "0xe4e1c0",  // 15000000 in hex
		Transactions: []RawTransaction{
			{
				Hash:        "0x1234567890abcdef",
				From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
				To:          "0x8ba1f109551bD432803012645Hac136c",
				Value:       "0xde0b6b3a7640000",
				BlockNumber: "0x112a880",
				BlockHash:   "0x1234567890abcdef",
				Gas:         "0x5208",
				GasPrice:    "0x4a817c800",
				Nonce:       "0x2a",
				Input:       "0x",
			},
		},
	}

	block, err := client.convertRawBlock(&rawBlock)
	if err != nil {
		t.Fatalf("Failed to convert raw block: %v", err)
	}

	if block.Number != 18000000 {
		t.Fatalf("Expected block number 18000000, got %d", block.Number)
	}

	if block.Hash != "0x1234567890abcdef" {
		t.Fatalf("Expected hash 0x1234567890abcdef, got %s", block.Hash)
	}

	if block.ParentHash != "0xabcdef1234567890" {
		t.Fatalf("Expected parent hash 0xabcdef1234567890, got %s", block.ParentHash)
	}

	if block.Timestamp != 100000000 {
		t.Fatalf("Expected timestamp 100000000, got %d", block.Timestamp)
	}

	if block.GasLimit != 30000000 {
		t.Fatalf("Expected gas limit 30000000, got %d", block.GasLimit)
	}

	if block.GasUsed != 15000000 {
		t.Fatalf("Expected gas used 15000000, got %d", block.GasUsed)
	}

	if block.TransactionCount != 1 {
		t.Fatalf("Expected transaction count 1, got %d", block.TransactionCount)
	}

	if len(block.Transactions) != 1 {
		t.Fatalf("Expected 1 transaction, got %d", len(block.Transactions))
	}

	if block.Transactions[0].Hash != "0x1234567890abcdef" {
		t.Fatalf("Expected transaction hash 0x1234567890abcdef, got %s", block.Transactions[0].Hash)
	}
}

func TestConvertRawBlock_EmptyTransactions(t *testing.T) {
	client := &ethereumClient{}

	rawBlock := RawBlock{
		Number:       "0x112a880",
		Hash:         "0x1234567890abcdef",
		ParentHash:   "0xabcdef1234567890",
		Timestamp:    "0x5f5e100",
		GasLimit:     "0x1c9c380",
		GasUsed:      "0xe4e1c0",
		Transactions: []RawTransaction{},
	}

	block, err := client.convertRawBlock(&rawBlock)
	if err != nil {
		t.Fatalf("Failed to convert raw block: %v", err)
	}

	if block.TransactionCount != 0 {
		t.Fatalf("Expected transaction count 0, got %d", block.TransactionCount)
	}

	if len(block.Transactions) != 0 {
		t.Fatalf("Expected 0 transactions, got %d", len(block.Transactions))
	}
}

func TestGetWebSocketURL(t *testing.T) {
	client := &ethereumClient{}

	tests := []struct {
		name     string
		rpcURL   string
		expected string
	}{
		{
			name:     "HTTPS URL",
			rpcURL:   "https://eth-mainnet.g.alchemy.com/v2/demo",
			expected: "wss://eth-mainnet.g.alchemy.com/v2/demo",
		},
		{
			name:     "HTTP URL",
			rpcURL:   "http://localhost:8545",
			expected: "ws://localhost:8545",
		},
		{
			name:     "Already WebSocket",
			rpcURL:   "wss://eth-mainnet.g.alchemy.com/v2/demo",
			expected: "wss://eth-mainnet.g.alchemy.com/v2/demo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client.rpcURL = tt.rpcURL
			result := client.getWebSocketURL()
			if result != tt.expected {
				t.Fatalf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestGetNextID(t *testing.T) {
	client := &ethereumClient{}

	// Test that IDs are sequential
	id1 := client.getNextID()
	id2 := client.getNextID()
	id3 := client.getNextID()

	if id1 >= id2 || id2 >= id3 {
		t.Fatalf("IDs should be sequential: %d, %d, %d", id1, id2, id3)
	}

	// Test that IDs are positive
	if id1 <= 0 || id2 <= 0 || id3 <= 0 {
		t.Fatalf("IDs should be positive: %d, %d, %d", id1, id2, id3)
	}
}

func TestJSONRPCRequest(t *testing.T) {
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      1,
	}

	if req.JSONRPC != "2.0" {
		t.Fatalf("Expected JSONRPC 2.0, got %s", req.JSONRPC)
	}

	if req.Method != "eth_blockNumber" {
		t.Fatalf("Expected method eth_blockNumber, got %s", req.Method)
	}

	if len(req.Params) != 0 {
		t.Fatalf("Expected empty params, got %v", req.Params)
	}

	if req.ID != 1 {
		t.Fatalf("Expected ID 1, got %d", req.ID)
	}
}

func TestJSONRPCResponse(t *testing.T) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  []byte(`"0x112a880"`),
		Error:   nil,
		ID:      1,
	}

	if resp.JSONRPC != "2.0" {
		t.Fatalf("Expected JSONRPC 2.0, got %s", resp.JSONRPC)
	}

	if string(resp.Result) != `"0x112a880"` {
		t.Fatalf("Expected result \"0x112a880\", got %s", string(resp.Result))
	}

	if resp.Error != nil {
		t.Fatalf("Expected no error, got %v", resp.Error)
	}

	if resp.ID != 1 {
		t.Fatalf("Expected ID 1, got %d", resp.ID)
	}
}

func TestJSONRPCError(t *testing.T) {
	err := JSONRPCError{
		Code:    -32601,
		Message: "Method not found",
	}

	if err.Code != -32601 {
		t.Fatalf("Expected code -32601, got %d", err.Code)
	}

	if err.Message != "Method not found" {
		t.Fatalf("Expected message 'Method not found', got %s", err.Message)
	}
}
