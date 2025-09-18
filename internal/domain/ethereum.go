package domain

import "context"

// EthereumClient defines the interface for Ethereum blockchain interaction.
type EthereumClient interface {
	// GetLatestBlockNumber returns the latest block number.
	GetLatestBlockNumber(ctx context.Context) (uint64, error)

	// GetBlockByNumber retrieves a block by its number.
	GetBlockByNumber(ctx context.Context, blockNumber uint64) (*Block, error)

	// GetBlockByHash retrieves a block by its hash.
	GetBlockByHash(ctx context.Context, blockHash string) (*Block, error)

	// GetTransactionByHash retrieves a transaction by its hash.
	GetTransactionByHash(ctx context.Context, txHash string) (*Transaction, error)

	// SubscribeToNewBlocks subscribes to new block notifications.
	SubscribeToNewBlocks(ctx context.Context) (<-chan *Block, error)

	// Close closes the client connection.
	Close() error
}

// TransactionProcessor defines the interface for processing transactions.
type TransactionProcessor interface {
	// ProcessTransaction processes a single transaction.
	ProcessTransaction(ctx context.Context, tx *Transaction) error

	// ProcessBlock processes all transactions in a block.
	ProcessBlock(ctx context.Context, block *Block) error

	// FilterTransactions filters transactions based on criteria.
	FilterTransactions(ctx context.Context, block *Block, filter *TransactionFilter) ([]*Transaction, error)
}

// AddressMonitor defines the interface for monitoring addresses.
type AddressMonitor interface {
	// AddAddress adds an address to monitor.
	AddAddress(ctx context.Context, userID UserID, address EthereumAddress) error

	// RemoveAddress removes an address from monitoring.
	RemoveAddress(ctx context.Context, address EthereumAddress) error

	// GetAddresses returns all monitored addresses.
	GetAddresses(ctx context.Context) (map[EthereumAddress]UserID, error)

	// IsMonitored checks if an address is being monitored.
	IsMonitored(address EthereumAddress) bool

	// GetUserID returns the user ID for a given address.
	GetUserID(address EthereumAddress) (UserID, bool)

	// GetAddressCount returns the number of monitored addresses.
	GetAddressCount(ctx context.Context) (int, error)
}

// BlockProcessor defines the interface for processing blocks.
type BlockProcessor interface {
	// ProcessBlock processes a block and extracts relevant transactions.
	ProcessBlock(ctx context.Context, block *Block) error

	// Start starts the block processor.
	Start(ctx context.Context) error

	// Stop stops the block processor.
	Stop(ctx context.Context) error
}

// TransactionOutput defines the interface for outputting transaction data.
type TransactionOutput interface {
	// OutputTransaction outputs a transaction.
	OutputTransaction(ctx context.Context, tx *Transaction) error

	// OutputBatch outputs a batch of transactions.
	OutputBatch(ctx context.Context, transactions []*Transaction) error

	// Flush flushes any pending output.
	Flush(ctx context.Context) error
}

// EthereumService defines the main service interface.
type EthereumService interface {
	// Start starts the Ethereum monitoring service.
	Start(ctx context.Context) error

	// Stop stops the Ethereum monitoring service.
	Stop(ctx context.Context) error

	// AddAddresses adds addresses to monitor.
	AddAddresses(ctx context.Context, mappings []AddressMapping) error

	// RemoveAddresses removes addresses from monitoring.
	RemoveAddresses(ctx context.Context, addresses []EthereumAddress) error

	// GetStatus returns the current service status.
	GetStatus(ctx context.Context) (*ServiceStatus, error)
}
