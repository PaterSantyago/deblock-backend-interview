package infrastructure

import (
	"strings"
	"testing"
	"time"
)

func TestNewWebSocketClient(t *testing.T) {
	// This test would require a mock WebSocket server
	// For now, we'll test the interface compliance and error handling

	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name:    "invalid URL",
			url:     "invalid-url",
			wantErr: true,
		},
		{
			name:    "malformed URL",
			url:     "://invalid",
			wantErr: true,
		},
		{
			name:    "valid WebSocket URL",
			url:     "wss://eth-mainnet.g.alchemy.com/v2/demo",
			wantErr: true, // Will fail without real server
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewWebSocketClient(tt.url)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Expected error for URL %s, but got none", tt.url)
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error for URL %s: %v", tt.url, err)
			}

			if client == nil {
				t.Fatal("Client should not be nil")
			}
		})
	}
}

func TestWebSocketClient_Subscribe(t *testing.T) {
	// This test would require a mock WebSocket server
	// For now, we'll test the interface compliance

	client := &WebSocketClient{
		subscribers: make(map[string]string),
	}

	// Test subscription - this should fail because there's no connection
	_, err := client.Subscribe("newHeads")
	if err == nil {
		t.Fatal("Subscribe should fail without a connection")
	}

	// Verify error message
	expectedError := "websocket connection not established"
	if !strings.Contains(err.Error(), expectedError) {
		t.Fatalf("Expected error to contain '%s', got: %v", expectedError, err)
	}
}

func TestWebSocketClient_Unsubscribe(t *testing.T) {
	client := &WebSocketClient{
		subscribers: make(map[string]string),
	}

	// Add a subscription first
	subscriptionID := "sub_123"
	client.subscribers[subscriptionID] = "newHeads"

	// Test unsubscription - this should fail because there's no connection
	err := client.Unsubscribe(subscriptionID)
	if err == nil {
		t.Fatal("Unsubscribe should fail without a connection")
	}

	// Verify error message
	expectedError := "websocket connection not established"
	if !strings.Contains(err.Error(), expectedError) {
		t.Fatalf("Expected error to contain '%s', got: %v", expectedError, err)
	}
}

func TestWebSocketClient_GetBlockChannel(t *testing.T) {
	client := &WebSocketClient{
		blockChan: make(chan *RawBlock, 100),
	}

	channel := client.GetBlockChannel()
	if channel == nil {
		t.Fatal("Block channel should not be nil")
	}

	// Test that we can receive from the channel (it's receive-only)
	// This test just verifies the channel is created, actual sending would be done by the WebSocket client
	select {
	case <-channel:
		// Success - received something
	case <-time.After(1 * time.Second):
		// This is expected since no actual WebSocket connection is made in the test
		t.Log("No data received from channel (expected in test environment)")
	}
}

func TestWebSocketClient_Close(t *testing.T) {
	client := &WebSocketClient{
		done: make(chan struct{}),
	}

	// Close should not return an error
	err := client.Close()
	if err != nil {
		t.Fatalf("Close should not return an error, got: %v", err)
	}

	// Test that done channel is closed
	select {
	case <-client.done:
		// Success
	case <-time.After(1 * time.Second):
		t.Fatal("Done channel should be closed after Close()")
	}
}

func TestWebSocketClient_ParseBlockNotification(t *testing.T) {
	client := &WebSocketClient{}

	tests := []struct {
		name     string
		data     map[string]interface{}
		expected *RawBlock
	}{
		{
			name: "valid block notification",
			data: map[string]interface{}{
				"number":     "0x112a880",
				"hash":       "0x1234567890abcdef",
				"parentHash": "0xabcdef1234567890",
				"timestamp":  "0x5f5e100",
				"gasLimit":   "0x1c9c380",
				"gasUsed":    "0xe4e1c0",
			},
			expected: &RawBlock{
				Number:       "0x112a880",
				Hash:         "0x1234567890abcdef",
				ParentHash:   "0xabcdef1234567890",
				Timestamp:    "0x5f5e100",
				GasLimit:     "0x1c9c380",
				GasUsed:      "0xe4e1c0",
				Transactions: []RawTransaction{},
			},
		},
		{
			name: "missing number field",
			data: map[string]interface{}{
				"hash":       "0x1234567890abcdef",
				"parentHash": "0xabcdef1234567890",
				"timestamp":  "0x5f5e100",
				"gasLimit":   "0x1c9c380",
				"gasUsed":    "0xe4e1c0",
			},
			expected: nil,
		},
		{
			name: "missing hash field",
			data: map[string]interface{}{
				"number":     "0x112a880",
				"parentHash": "0xabcdef1234567890",
				"timestamp":  "0x5f5e100",
				"gasLimit":   "0x1c9c380",
				"gasUsed":    "0xe4e1c0",
			},
			expected: nil,
		},
		{
			name: "missing parentHash field",
			data: map[string]interface{}{
				"number":    "0x112a880",
				"hash":      "0x1234567890abcdef",
				"timestamp": "0x5f5e100",
				"gasLimit":  "0x1c9c380",
				"gasUsed":   "0xe4e1c0",
			},
			expected: nil,
		},
		{
			name: "missing timestamp field",
			data: map[string]interface{}{
				"number":     "0x112a880",
				"hash":       "0x1234567890abcdef",
				"parentHash": "0xabcdef1234567890",
				"gasLimit":   "0x1c9c380",
				"gasUsed":    "0xe4e1c0",
			},
			expected: nil,
		},
		{
			name: "missing gasLimit field",
			data: map[string]interface{}{
				"number":     "0x112a880",
				"hash":       "0x1234567890abcdef",
				"parentHash": "0xabcdef1234567890",
				"timestamp":  "0x5f5e100",
				"gasUsed":    "0xe4e1c0",
			},
			expected: nil,
		},
		{
			name: "missing gasUsed field",
			data: map[string]interface{}{
				"number":     "0x112a880",
				"hash":       "0x1234567890abcdef",
				"parentHash": "0xabcdef1234567890",
				"timestamp":  "0x5f5e100",
				"gasLimit":   "0x1c9c380",
			},
			expected: nil,
		},
		{
			name:     "empty data",
			data:     map[string]interface{}{},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.parseBlockNotification(tt.data)

			if tt.expected == nil {
				if result != nil {
					t.Fatalf("Expected nil result, got %v", result)
				}
				return
			}

			if result == nil {
				t.Fatal("Expected non-nil result")
			}

			if result.Number != tt.expected.Number {
				t.Fatalf("Expected number %s, got %s", tt.expected.Number, result.Number)
			}

			if result.Hash != tt.expected.Hash {
				t.Fatalf("Expected hash %s, got %s", tt.expected.Hash, result.Hash)
			}

			if result.ParentHash != tt.expected.ParentHash {
				t.Fatalf("Expected parent hash %s, got %s", tt.expected.ParentHash, result.ParentHash)
			}

			if result.Timestamp != tt.expected.Timestamp {
				t.Fatalf("Expected timestamp %s, got %s", tt.expected.Timestamp, result.Timestamp)
			}

			if result.GasLimit != tt.expected.GasLimit {
				t.Fatalf("Expected gas limit %s, got %s", tt.expected.GasLimit, result.GasLimit)
			}

			if result.GasUsed != tt.expected.GasUsed {
				t.Fatalf("Expected gas used %s, got %s", tt.expected.GasUsed, result.GasUsed)
			}

			if len(result.Transactions) != len(tt.expected.Transactions) {
				t.Fatalf("Expected %d transactions, got %d", len(tt.expected.Transactions), len(result.Transactions))
			}
		})
	}
}

func TestWebSocketClient_ReadMessages(t *testing.T) {
	// This test would require a mock WebSocket connection
	// For now, we'll test the structure and error handling

	client := &WebSocketClient{
		blockChan: make(chan *RawBlock, 100),
		done:      make(chan struct{}),
	}

	// Close the done channel to simulate shutdown
	close(client.done)

	// This should return immediately due to closed done channel
	// In a real test, we would mock the WebSocket connection
	t.Log("ReadMessages test requires mock WebSocket connection")
}

func TestRawBlock(t *testing.T) {
	block := RawBlock{
		Number:       "0x112a880",
		Hash:         "0x1234567890abcdef",
		ParentHash:   "0xabcdef1234567890",
		Timestamp:    "0x5f5e100",
		GasLimit:     "0x1c9c380",
		GasUsed:      "0xe4e1c0",
		Transactions: []RawTransaction{},
	}

	if block.Number != "0x112a880" {
		t.Fatalf("Expected number 0x112a880, got %s", block.Number)
	}

	if block.Hash != "0x1234567890abcdef" {
		t.Fatalf("Expected hash 0x1234567890abcdef, got %s", block.Hash)
	}

	if block.ParentHash != "0xabcdef1234567890" {
		t.Fatalf("Expected parent hash 0xabcdef1234567890, got %s", block.ParentHash)
	}

	if block.Timestamp != "0x5f5e100" {
		t.Fatalf("Expected timestamp 0x5f5e100, got %s", block.Timestamp)
	}

	if block.GasLimit != "0x1c9c380" {
		t.Fatalf("Expected gas limit 0x1c9c380, got %s", block.GasLimit)
	}

	if block.GasUsed != "0xe4e1c0" {
		t.Fatalf("Expected gas used 0xe4e1c0, got %s", block.GasUsed)
	}

	if len(block.Transactions) != 0 {
		t.Fatalf("Expected 0 transactions, got %d", len(block.Transactions))
	}
}

func TestRawTransaction(t *testing.T) {
	tx := RawTransaction{
		Hash:        "0x1234567890abcdef",
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          "0x8ba1f109551bD432803012645Hac136c",
		Value:       "0xde0b6b3a7640000",
		BlockNumber: "0x112a880",
		BlockHash:   "0xabcdef1234567890",
		Gas:         "0x5208",
		GasPrice:    "0x4a817c800",
		Nonce:       "0x2a",
		Input:       "0x",
	}

	if tx.Hash != "0x1234567890abcdef" {
		t.Fatalf("Expected hash 0x1234567890abcdef, got %s", tx.Hash)
	}

	if tx.From != "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6" {
		t.Fatalf("Expected from 0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6, got %s", tx.From)
	}

	if tx.To != "0x8ba1f109551bD432803012645Hac136c" {
		t.Fatalf("Expected to 0x8ba1f109551bD432803012645Hac136c, got %s", tx.To)
	}

	if tx.Value != "0xde0b6b3a7640000" {
		t.Fatalf("Expected value 0xde0b6b3a7640000, got %s", tx.Value)
	}

	if tx.BlockNumber != "0x112a880" {
		t.Fatalf("Expected block number 0x112a880, got %s", tx.BlockNumber)
	}

	if tx.BlockHash != "0xabcdef1234567890" {
		t.Fatalf("Expected block hash 0xabcdef1234567890, got %s", tx.BlockHash)
	}

	if tx.Gas != "0x5208" {
		t.Fatalf("Expected gas 0x5208, got %s", tx.Gas)
	}

	if tx.GasPrice != "0x4a817c800" {
		t.Fatalf("Expected gas price 0x4a817c800, got %s", tx.GasPrice)
	}

	if tx.Nonce != "0x2a" {
		t.Fatalf("Expected nonce 0x2a, got %s", tx.Nonce)
	}

	if tx.Input != "0x" {
		t.Fatalf("Expected input 0x, got %s", tx.Input)
	}
}
