package domain

import "math/big"

// EthereumAddress represents an Ethereum address.
type EthereumAddress string

// UserID represents a user identifier.
type UserID string

// AddressMapping represents the mapping between user ID and Ethereum address.
type AddressMapping struct {
	UserID  UserID          `json:"user_id"`
	Address EthereumAddress `json:"address"`
}

// Transaction represents an Ethereum transaction.
type Transaction struct {
	Hash        string           `json:"hash"`
	From        EthereumAddress  `json:"from"`
	To          *EthereumAddress `json:"to,omitempty"`
	Value       *big.Int         `json:"value"`
	BlockNumber uint64           `json:"block_number"`
	BlockHash   string           `json:"block_hash"`
	Gas         uint64           `json:"gas"`
	GasPrice    *big.Int         `json:"gas_price"`
	Nonce       uint64           `json:"nonce"`
	Input       string           `json:"input"`
	UserID      UserID           `json:"user_id,omitempty"`
}

// Block represents an Ethereum block.
type Block struct {
	Number           uint64        `json:"number"`
	Hash             string        `json:"hash"`
	ParentHash       string        `json:"parent_hash"`
	Timestamp        uint64        `json:"timestamp"`
	GasLimit         uint64        `json:"gas_limit"`
	GasUsed          uint64        `json:"gas_used"`
	Transactions     []Transaction `json:"transactions"`
	TransactionCount int           `json:"transaction_count"`
}

// TransactionFilter represents criteria for filtering transactions.
type TransactionFilter struct {
	Addresses map[EthereumAddress]UserID `json:"addresses"`
	MinValue  *big.Int                   `json:"min_value,omitempty"`
	MaxValue  *big.Int                   `json:"max_value,omitempty"`
}

// ServiceStatus represents the current status of the service.
type ServiceStatus struct {
	IsRunning          bool   `json:"is_running"`
	MonitoredAddresses int    `json:"monitored_addresses"`
	LastProcessedBlock uint64 `json:"last_processed_block"`
	ProcessedBlocks    uint64 `json:"processed_blocks"`
	ProcessedTxs       uint64 `json:"processed_transactions"`
	FilteredTxs        uint64 `json:"filtered_transactions"`
	ErrorCount         uint64 `json:"error_count"`
	StartTime          int64  `json:"start_time"`
	Uptime             int64  `json:"uptime_seconds"`
}
