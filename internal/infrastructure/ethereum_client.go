package infrastructure

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// JSONRPCRequest represents a JSON-RPC request
type JSONRPCRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

// JSONRPCResponse represents a JSON-RPC response
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  json.RawMessage `json:"result"`
	Error   *JSONRPCError   `json:"error,omitempty"`
	ID      int             `json:"id"`
}

// JSONRPCError represents a JSON-RPC error
type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// RawTransaction represents a raw transaction from the RPC
type RawTransaction struct {
	Hash        string `json:"hash"`
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	BlockNumber string `json:"blockNumber"`
	BlockHash   string `json:"blockHash"`
	Gas         string `json:"gas"`
	GasPrice    string `json:"gasPrice"`
	Nonce       string `json:"nonce"`
	Input       string `json:"input"`
}

// RawBlock represents a raw block from the RPC
type RawBlock struct {
	Number       string           `json:"number"`
	Hash         string           `json:"hash"`
	ParentHash   string           `json:"parent_hash"`
	Timestamp    string           `json:"timestamp"`
	GasLimit     string           `json:"gasLimit"`
	GasUsed      string           `json:"gasUsed"`
	Transactions []RawTransaction `json:"transactions"`
}

// ethereumClient implements the EthereumClient interface
type ethereumClient struct {
	httpClient *http.Client
	rpcURL     string
	rpcKey     string
	requestID  int64
	mu         sync.Mutex
	wsClient   *WebSocketClient
	enableWS   bool
}

// NewEthereumClient creates a new Ethereum client
func NewEthereumClient(config domain.EthereumConfig) domain.EthereumClient {
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	return &ethereumClient{
		httpClient: httpClient,
		rpcURL:     config.RPCURL,
		rpcKey:     config.RPCKey,
		enableWS:   config.EnableWebSocket,
	}
}

// GetLatestBlockNumber returns the latest block number
func (ec *ethereumClient) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      ec.getNextID(),
	}

	var result string
	err := ec.callRPC(ctx, req, &result)
	if err != nil {
		return 0, fmt.Errorf("failed to get latest block number: %w", err)
	}

	// Convert hex string to uint64
	blockNumber, err := strconv.ParseUint(result[2:], 16, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse block number: %w", err)
	}

	return blockNumber, nil
}

// GetBlockByNumber retrieves a block by its number
func (ec *ethereumClient) GetBlockByNumber(ctx context.Context, blockNumber uint64) (*domain.Block, error) {
	hexBlockNumber := fmt.Sprintf("0x%x", blockNumber)
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "eth_getBlockByNumber",
		Params:  []interface{}{hexBlockNumber, true},
		ID:      ec.getNextID(),
	}

	var rawBlock RawBlock
	err := ec.callRPC(ctx, req, &rawBlock)
	if err != nil {
		return nil, fmt.Errorf("failed to get block %d: %w", blockNumber, err)
	}

	return ec.convertRawBlock(&rawBlock)
}

// GetBlockByHash retrieves a block by its hash
func (ec *ethereumClient) GetBlockByHash(ctx context.Context, blockHash string) (*domain.Block, error) {
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "eth_getBlockByHash",
		Params:  []interface{}{blockHash, true},
		ID:      ec.getNextID(),
	}

	var rawBlock RawBlock
	err := ec.callRPC(ctx, req, &rawBlock)
	if err != nil {
		return nil, fmt.Errorf("failed to get block %s: %w", blockHash, err)
	}

	return ec.convertRawBlock(&rawBlock)
}

// GetTransactionByHash retrieves a transaction by its hash
func (ec *ethereumClient) GetTransactionByHash(ctx context.Context, txHash string) (*domain.Transaction, error) {
	req := JSONRPCRequest{
		JSONRPC: "2.0",
		Method:  "eth_getTransactionByHash",
		Params:  []interface{}{txHash},
		ID:      ec.getNextID(),
	}

	var rawTx RawTransaction
	err := ec.callRPC(ctx, req, &rawTx)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction %s: %w", txHash, err)
	}

	return ec.convertRawTransaction(&rawTx)
}

// SubscribeToNewBlocks subscribes to new block notifications
func (ec *ethereumClient) SubscribeToNewBlocks(ctx context.Context) (<-chan *domain.Block, error) {
	if !ec.enableWS {
		return nil, fmt.Errorf("websocket not enabled")
	}

	if ec.wsClient == nil {
		wsURL := ec.getWebSocketURL()
		wsClient, err := NewWebSocketClient(wsURL)
		if err != nil {
			return nil, fmt.Errorf("failed to create websocket client: %w", err)
		}
		ec.wsClient = wsClient
	}

	blockChan := make(chan *domain.Block, 100)

	go func() {
		defer close(blockChan)

		// Subscribe to new blocks
		subscriptionID, err := ec.wsClient.Subscribe("newHeads")
		if err != nil {
			return
		}

		for {
			select {
			case <-ctx.Done():
				ec.wsClient.Unsubscribe(subscriptionID)
				return
			case rawBlock := <-ec.wsClient.GetBlockChannel():
				block, err := ec.convertRawBlock(rawBlock)
				if err != nil {
					continue
				}
				select {
				case blockChan <- block:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return blockChan, nil
}

// Close closes the client connection
func (ec *ethereumClient) Close() error {
	if ec.wsClient != nil {
		return ec.wsClient.Close()
	}
	return nil
}

// callRPC makes a JSON-RPC call
func (ec *ethereumClient) callRPC(ctx context.Context, req JSONRPCRequest, result interface{}) error {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", ec.rpcURL, bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if ec.rpcKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+ec.rpcKey)
	}

	resp, err := ec.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	var jsonResp JSONRPCResponse
	if err := json.NewDecoder(resp.Body).Decode(&jsonResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if jsonResp.Error != nil {
		return fmt.Errorf("RPC error: %s", jsonResp.Error.Message)
	}

	if err := json.Unmarshal(jsonResp.Result, result); err != nil {
		return fmt.Errorf("failed to unmarshal result: %w", err)
	}

	return nil
}

// getNextID returns the next request ID
func (ec *ethereumClient) getNextID() int {
	ec.mu.Lock()
	defer ec.mu.Unlock()
	ec.requestID++
	return int(ec.requestID)
}

// getWebSocketURL returns the WebSocket URL
func (ec *ethereumClient) getWebSocketURL() string {
	if strings.HasPrefix(ec.rpcURL, "https://") {
		return "wss" + ec.rpcURL[5:]
	}
	if strings.HasPrefix(ec.rpcURL, "http://") {
		return "ws" + ec.rpcURL[4:]
	}
	return ec.rpcURL
}

// convertRawBlock converts a raw block to domain block
func (ec *ethereumClient) convertRawBlock(rawBlock *RawBlock) (*domain.Block, error) {
	blockNumber, err := strconv.ParseUint(rawBlock.Number[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse block number: %w", err)
	}

	timestamp, err := strconv.ParseUint(rawBlock.Timestamp[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	gasLimit, err := strconv.ParseUint(rawBlock.GasLimit[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse gas limit: %w", err)
	}

	gasUsed, err := strconv.ParseUint(rawBlock.GasUsed[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse gas used: %w", err)
	}

	transactions := make([]domain.Transaction, len(rawBlock.Transactions))
	for i, rawTx := range rawBlock.Transactions {
		tx, err := ec.convertRawTransaction(&rawTx)
		if err != nil {
			return nil, fmt.Errorf("failed to convert transaction %d: %w", i, err)
		}
		transactions[i] = *tx
	}

	return &domain.Block{
		Number:           blockNumber,
		Hash:             rawBlock.Hash,
		ParentHash:       rawBlock.ParentHash,
		Timestamp:        timestamp,
		GasLimit:         gasLimit,
		GasUsed:          gasUsed,
		Transactions:     transactions,
		TransactionCount: len(transactions),
	}, nil
}

// convertRawTransaction converts a raw transaction to domain transaction
func (ec *ethereumClient) convertRawTransaction(rawTx *RawTransaction) (*domain.Transaction, error) {
	value, err := parseBigInt(rawTx.Value)
	if err != nil {
		return nil, fmt.Errorf("failed to parse value: %w", err)
	}

	blockNumber, err := strconv.ParseUint(rawTx.BlockNumber[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse block number: %w", err)
	}

	gas, err := strconv.ParseUint(rawTx.Gas[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse gas: %w", err)
	}

	gasPrice, err := parseBigInt(rawTx.GasPrice)
	if err != nil {
		return nil, fmt.Errorf("failed to parse gas price: %w", err)
	}

	nonce, err := strconv.ParseUint(rawTx.Nonce[2:], 16, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse nonce: %w", err)
	}

	tx := &domain.Transaction{
		Hash:        rawTx.Hash,
		From:        domain.EthereumAddress(rawTx.From),
		Value:       value,
		BlockNumber: blockNumber,
		BlockHash:   rawTx.BlockHash,
		Gas:         gas,
		GasPrice:    gasPrice,
		Nonce:       nonce,
		Input:       rawTx.Input,
	}

	if rawTx.To != "" {
		to := domain.EthereumAddress(rawTx.To)
		tx.To = &to
	}

	return tx, nil
}

// parseBigInt parses a hex string to big.Int
func parseBigInt(hexStr string) (*big.Int, error) {
	if hexStr == "" || hexStr == "0x" {
		return big.NewInt(0), nil
	}

	// Check if string starts with 0x
	if !strings.HasPrefix(hexStr, "0x") {
		return nil, fmt.Errorf("hex string must start with 0x: %s", hexStr)
	}

	value := new(big.Int)
	value, ok := value.SetString(hexStr[2:], 16)
	if !ok {
		return nil, fmt.Errorf("invalid hex string: %s", hexStr)
	}

	return value, nil
}
