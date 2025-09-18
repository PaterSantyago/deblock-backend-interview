package infrastructure

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketClient handles WebSocket connections for real-time block updates
type WebSocketClient struct {
	conn        *websocket.Conn
	url         string
	subscribers map[string]string
	blockChan   chan *RawBlock
	mu          sync.RWMutex
	done        chan struct{}
}

// NewWebSocketClient creates a new WebSocket client
func NewWebSocketClient(wsURL string) (*WebSocketClient, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	client := &WebSocketClient{
		conn:        conn,
		url:         wsURL,
		subscribers: make(map[string]string),
		blockChan:   make(chan *RawBlock, 100),
		done:        make(chan struct{}),
	}

	go client.readMessages()

	return client, nil
}

// Subscribe subscribes to a specific method
func (ws *WebSocketClient) Subscribe(method string) (string, error) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.conn == nil {
		return "", fmt.Errorf("failed to send subscription request: websocket connection not established")
	}

	subscriptionID := fmt.Sprintf("sub_%d", time.Now().UnixNano())

	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "eth_subscribe",
		"params":  []string{method},
		"id":      subscriptionID,
	}

	if err := ws.conn.WriteJSON(request); err != nil {
		return "", fmt.Errorf("failed to send subscription request: %w", err)
	}

	ws.subscribers[subscriptionID] = method
	return subscriptionID, nil
}

// Unsubscribe unsubscribes from a subscription
func (ws *WebSocketClient) Unsubscribe(subscriptionID string) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.conn == nil {
		return fmt.Errorf("failed to send unsubscription request: websocket connection not established")
	}

	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "eth_unsubscribe",
		"params":  []string{subscriptionID},
		"id":      subscriptionID,
	}

	if err := ws.conn.WriteJSON(request); err != nil {
		return fmt.Errorf("failed to send unsubscription request: %w", err)
	}

	delete(ws.subscribers, subscriptionID)
	return nil
}

// GetBlockChannel returns the channel for receiving blocks
func (ws *WebSocketClient) GetBlockChannel() <-chan *RawBlock {
	return ws.blockChan
}

// Close closes the WebSocket connection
func (ws *WebSocketClient) Close() error {
	close(ws.done)
	if ws.conn != nil {
		return ws.conn.Close()
	}
	return nil
}

// readMessages reads messages from the WebSocket connection
func (ws *WebSocketClient) readMessages() {
	defer close(ws.blockChan)

	for {
		select {
		case <-ws.done:
			return
		default:
			_, message, err := ws.conn.ReadMessage()
			if err != nil {
				return
			}

			var response map[string]interface{}
			if err := json.Unmarshal(message, &response); err != nil {
				continue
			}

			// Check if this is a subscription notification
			if method, ok := response["method"].(string); ok && method == "eth_subscription" {
				if params, ok := response["params"].(map[string]interface{}); ok {
					if result, ok := params["result"].(map[string]interface{}); ok {
						// This is a new block notification
						block := ws.parseBlockNotification(result)
						if block != nil {
							select {
							case ws.blockChan <- block:
							case <-ws.done:
								return
							}
						}
					}
				}
			}
		}
	}
}

// parseBlockNotification parses a block notification from the WebSocket
func (ws *WebSocketClient) parseBlockNotification(data map[string]interface{}) *RawBlock {
	// Extract block data from the notification
	// The structure depends on the subscription method
	// For "newHeads", we get block header data

	number, ok := data["number"].(string)
	if !ok {
		return nil
	}

	hash, ok := data["hash"].(string)
	if !ok {
		return nil
	}

	parentHash, ok := data["parentHash"].(string)
	if !ok {
		return nil
	}

	timestamp, ok := data["timestamp"].(string)
	if !ok {
		return nil
	}

	gasLimit, ok := data["gasLimit"].(string)
	if !ok {
		return nil
	}

	gasUsed, ok := data["gasUsed"].(string)
	if !ok {
		return nil
	}

	return &RawBlock{
		Number:     number,
		Hash:       hash,
		ParentHash: parentHash,
		Timestamp:  timestamp,
		GasLimit:   gasLimit,
		GasUsed:    gasUsed,
		// Note: For newHeads subscription, we don't get full transaction data
		// We would need to fetch the full block separately
		Transactions: []RawTransaction{},
	}
}
