package step_definitions

import (
	"context"
	"fmt"
	"time"
)

// Mock types for BDD testing

type MockActorSystem struct {
	isRunning bool
	actors    map[string]MockActorRef
}

func (m *MockActorSystem) Start(ctx context.Context) error {
	m.isRunning = true
	m.actors = make(map[string]MockActorRef)
	return nil
}

func (m *MockActorSystem) Stop(ctx context.Context) error {
	m.isRunning = false
	m.actors = nil
	return nil
}

func (m *MockActorSystem) Spawn(ctx context.Context, name string, actor interface{}) (MockActorRef, error) {
	ref := MockActorRef{name: name, isRunning: true}
	if m.actors == nil {
		m.actors = make(map[string]MockActorRef)
	}
	m.actors[name] = ref
	return ref, nil
}

type MockActorRef struct {
	name      string
	isRunning bool
}

func (m MockActorRef) Tell(ctx context.Context, msg interface{}) error {
	if !m.isRunning {
		return fmt.Errorf("actor %s is not running", m.name)
	}
	return nil
}

type MockEthereumService struct {
	isRunning          bool
	config             MockEthereumConfig
	monitoredAddresses int
	processedBlocks    uint64
	processedTxs       uint64
	filteredTxs        uint64
	errorCount         uint64
	startTime          time.Time
	actors             map[string]bool
}

func (m *MockEthereumService) Start(ctx context.Context) error {
	m.isRunning = true
	m.startTime = time.Now()
	m.actors = map[string]bool{
		"block-fetcher":         true,
		"transaction-processor": true,
		"output-handler":        true,
		"metrics-collector":     true,
		"coordinator":           true,
	}
	return nil
}

func (m *MockEthereumService) Stop(ctx context.Context) error {
	m.isRunning = false
	m.actors = nil
	return nil
}

func (m *MockEthereumService) AddAddresses(ctx context.Context, mappings []MockAddressMapping) error {
	m.monitoredAddresses += len(mappings)
	return nil
}

func (m *MockEthereumService) GetStatus(ctx context.Context) (*MockServiceStatus, error) {
	uptime := int64(0)
	if !m.startTime.IsZero() {
		uptime = int64(time.Since(m.startTime).Seconds())
	}

	return &MockServiceStatus{
		IsRunning:       m.isRunning,
		ProcessedBlocks: m.processedBlocks,
		ProcessedTxs:    m.processedTxs,
		FilteredTxs:     m.filteredTxs,
		ErrorCount:      m.errorCount,
		Uptime:          uptime,
	}, nil
}

func (m *MockEthereumService) IsActorActive(actorName string) bool {
	return m.actors != nil && m.actors[actorName]
}

type MockEthereumClient struct{}

type MockAddressMonitor struct{}

func (m *MockAddressMonitor) AddAddress(ctx context.Context, userID MockUserID, address MockEthereumAddress) error {
	return nil
}

func (m *MockAddressMonitor) RemoveAddress(ctx context.Context, address MockEthereumAddress) error {
	return nil
}

func (m *MockAddressMonitor) GetAddresses(ctx context.Context) (map[MockEthereumAddress]MockUserID, error) {
	return make(map[MockEthereumAddress]MockUserID), nil
}

func (m *MockAddressMonitor) IsMonitored(address MockEthereumAddress) bool {
	return false
}

type MockTransactionOutput struct{}

type MockEventBus struct{}

func (m *MockEventBus) PublishTransactionEvent(ctx context.Context, event *MockTransactionEvent) error {
	return nil
}

func (m *MockEventBus) PublishBlockEvent(ctx context.Context, event *MockBlockEvent) error {
	return nil
}

func (m *MockEventBus) PublishErrorEvent(ctx context.Context, event *MockErrorEvent) error {
	return nil
}

func (m *MockEventBus) SubscribeToTransactionEvents(handler func(context.Context, *MockTransactionEvent) error) {
}

func (m *MockEventBus) SubscribeToBlockEvents(handler func(context.Context, *MockBlockEvent) error) {
}

func (m *MockEventBus) SubscribeToErrorEvents(handler func(context.Context, *MockErrorEvent) error) {
}

// Mock data types
type MockEthereumConfig struct {
	RPCURL          string
	StartBlock      uint64
	BatchSize       int
	Concurrency     int
	RetryAttempts   int
	RetryDelay      int
	BlockDelay      int
	MaxBlockRange   int
	EnableWebSocket bool
}

type MockAddressMapping struct {
	UserID  MockUserID
	Address MockEthereumAddress
}

type (
	MockUserID          string
	MockEthereumAddress string
)

type MockServiceStatus struct {
	IsRunning       bool
	ProcessedBlocks uint64
	ProcessedTxs    uint64
	FilteredTxs     uint64
	ErrorCount      uint64
	Uptime          int64
}

type MockTransactionEvent struct {
	Type        string
	Transaction *MockTransaction
	Timestamp   int64
}

type MockBlockEvent struct {
	Type      string
	Block     *MockBlock
	Timestamp int64
}

type MockErrorEvent struct {
	Type      string
	Error     string
	Component string
	Timestamp int64
}

type MockTransaction struct {
	Hash  string
	From  string
	To    *string
	Value *MockBigInt
}

type MockBlock struct {
	Number       uint64
	Hash         string
	Transactions []MockTransaction
}

type MockBigInt struct {
	value string
}

func NewMockBigInt(s string) *MockBigInt {
	return &MockBigInt{value: s}
}

func (m *MockBigInt) String() string {
	return m.value
}
