package application

import (
	"context"
	"math/big"

	"deblock-backend-interview/internal/domain"
)

// Helper function for creating string pointers
func stringPtr(s string) *string {
	return &s
}

// Helper function for creating Ethereum address pointers
func ethereumAddressPtr(s string) *domain.EthereumAddress {
	addr := domain.EthereumAddress(s)
	return &addr
}

// Mock implementations for testing

type MockEthereumClient struct {
	blocks      map[uint64]*domain.Block
	latestBlock uint64
}

func (m *MockEthereumClient) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	if m.latestBlock != 0 {
		return m.latestBlock, nil
	}
	return 18000000, nil
}

func (m *MockEthereumClient) GetBlockByNumber(ctx context.Context, blockNumber uint64) (*domain.Block, error) {
	if m.blocks != nil {
		if block, exists := m.blocks[blockNumber]; exists {
			return block, nil
		}
	}
	return &domain.Block{
		Number:       blockNumber,
		Hash:         "0x1234567890abcdef",
		Transactions: []domain.Transaction{},
	}, nil
}

func (m *MockEthereumClient) GetBlockByHash(ctx context.Context, hash string) (*domain.Block, error) {
	return &domain.Block{
		Number:       18000000,
		Hash:         hash,
		Transactions: []domain.Transaction{},
	}, nil
}

func (m *MockEthereumClient) GetTransactionByHash(ctx context.Context, txHash string) (*domain.Transaction, error) {
	return &domain.Transaction{
		Hash:        txHash,
		From:        "0x1234567890123456789012345678901234567890",
		To:          ethereumAddressPtr("0x2345678901234567890123456789012345678901"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000000,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
	}, nil
}

func (m *MockEthereumClient) SubscribeToNewBlocks(ctx context.Context) (<-chan *domain.Block, error) {
	return nil, nil
}

func (m *MockEthereumClient) Close() error {
	return nil
}

type MockAddressMonitor struct {
	addresses map[domain.EthereumAddress]domain.UserID
}

func (m *MockAddressMonitor) AddAddress(ctx context.Context, userID domain.UserID, address domain.EthereumAddress) error {
	if m.addresses == nil {
		m.addresses = make(map[domain.EthereumAddress]domain.UserID)
	}
	m.addresses[address] = userID
	return nil
}

func (m *MockAddressMonitor) RemoveAddress(ctx context.Context, address domain.EthereumAddress) error {
	if m.addresses != nil {
		delete(m.addresses, address)
	}
	return nil
}

func (m *MockAddressMonitor) GetAddresses(ctx context.Context) (map[domain.EthereumAddress]domain.UserID, error) {
	if m.addresses == nil {
		return make(map[domain.EthereumAddress]domain.UserID), nil
	}
	return m.addresses, nil
}

func (m *MockAddressMonitor) IsMonitored(address domain.EthereumAddress) bool {
	if m.addresses == nil {
		return false
	}
	_, exists := m.addresses[address]
	return exists
}

func (m *MockAddressMonitor) GetUserID(address domain.EthereumAddress) (domain.UserID, bool) {
	if m.addresses == nil {
		return "", false
	}
	userID, exists := m.addresses[address]
	return userID, exists
}

func (m *MockAddressMonitor) GetAddressCount(ctx context.Context) (int, error) {
	if m.addresses == nil {
		return 0, nil
	}
	return len(m.addresses), nil
}

type MockTransactionOutput struct{}

func (m *MockTransactionOutput) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	return nil
}

func (m *MockTransactionOutput) OutputBatch(ctx context.Context, txs []*domain.Transaction) error {
	return nil
}

func (m *MockTransactionOutput) Close() error {
	return nil
}

func (m *MockTransactionOutput) Flush(ctx context.Context) error {
	return nil
}

type MockBlockProcessor struct{}

func (m *MockBlockProcessor) ProcessBlock(ctx context.Context, block *domain.Block) error {
	return nil
}

func (m *MockBlockProcessor) Start(ctx context.Context) error {
	return nil
}

func (m *MockBlockProcessor) Stop(ctx context.Context) error {
	return nil
}

// TestMessage for testing
type TestMessage struct {
	Content string
}

func (tm *TestMessage) Type() string {
	return "test"
}

// mockActorRef is a mock implementation of ActorRef for testing
type mockActorRef struct {
	path  string
	state domain.ActorState
}

func (mar *mockActorRef) Tell(ctx context.Context, msg domain.Message) error {
	return nil
}

func (mar *mockActorRef) Ask(ctx context.Context, msg domain.Message) (domain.Message, error) {
	return nil, nil
}

func (mar *mockActorRef) Path() string {
	return mar.path
}

func (mar *mockActorRef) Stop(ctx context.Context) error {
	return nil
}

func (mar *mockActorRef) Receive(ctx context.Context, msg domain.Message) error {
	return nil
}

func (mar *mockActorRef) PreStart(ctx context.Context) error {
	return nil
}

func (mar *mockActorRef) PostStop(ctx context.Context) error {
	return nil
}

func (mar *mockActorRef) IsRunning() bool {
	return mar.state == domain.ActorStateRunning
}

func (mar *mockActorRef) GetState() domain.ActorState {
	return mar.state
}

func (mar *mockActorRef) SetState(state domain.ActorState) {
	mar.state = state
}

// MockEventBus for testing
type MockEventBus struct{}

func (m *MockEventBus) PublishTransactionEvent(ctx context.Context, event *domain.TransactionEvent) error {
	return nil
}

func (m *MockEventBus) PublishBlockEvent(ctx context.Context, event *domain.BlockEvent) error {
	return nil
}

func (m *MockEventBus) PublishErrorEvent(ctx context.Context, event *domain.ErrorEvent) error {
	return nil
}

func (m *MockEventBus) SubscribeToTransactionEvents(handler func(context.Context, *domain.TransactionEvent) error) {
}

func (m *MockEventBus) SubscribeToBlockEvents(handler func(context.Context, *domain.BlockEvent) error) {
}

func (m *MockEventBus) SubscribeToErrorEvents(handler func(context.Context, *domain.ErrorEvent) error) {
}

// MockActorRef for testing
type MockActorRef struct {
	PathValue string
}

func (mar *MockActorRef) Tell(ctx context.Context, msg domain.Message) error {
	return nil
}

func (mar *MockActorRef) Ask(ctx context.Context, msg domain.Message) (domain.Message, error) {
	return nil, nil
}

func (mar *MockActorRef) Path() string {
	return mar.PathValue
}

func (mar *MockActorRef) Stop(ctx context.Context) error {
	return nil
}
