// Package mocks provides mock implementations for testing.
// This file contains address monitor mocks.
package mocks

import (
	"context"
	"fmt"
	"sync"

	"deblock-backend-interview/internal/domain"
)

// AddressMonitorMock provides a mock implementation of the address monitor interface.
type AddressMonitorMock struct {
	addresses map[domain.EthereumAddress]domain.UserID
	mu        sync.RWMutex

	// Call tracking
	AddAddressCalls    int
	RemoveAddressCalls int
	GetAddressesCalls  int
	IsMonitoredCalls   int
	GetUserIDCalls     int
	GetCountCalls      int

	// Error simulation
	ErrorOnAdd    bool
	ErrorOnRemove bool
	ErrorOnGet    bool
	ErrorOnCount  bool
}

// NewAddressMonitorMock creates a new address monitor mock.
func NewAddressMonitorMock() *AddressMonitorMock {
	return &AddressMonitorMock{
		addresses: make(map[domain.EthereumAddress]domain.UserID),
	}
}

// AddAddress adds an address to the monitor.
func (m *AddressMonitorMock) AddAddress(ctx context.Context, userID domain.UserID, address domain.EthereumAddress) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.AddAddressCalls++

	if m.ErrorOnAdd {
		return fmt.Errorf("failed to add address")
	}

	m.addresses[address] = userID
	return nil
}

// RemoveAddress removes an address from the monitor.
func (m *AddressMonitorMock) RemoveAddress(ctx context.Context, address domain.EthereumAddress) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.RemoveAddressCalls++

	if m.ErrorOnRemove {
		return fmt.Errorf("failed to remove address")
	}

	delete(m.addresses, address)
	return nil
}

// GetAddresses returns all monitored addresses.
func (m *AddressMonitorMock) GetAddresses(ctx context.Context) (map[domain.EthereumAddress]domain.UserID, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	m.GetAddressesCalls++

	if m.ErrorOnGet {
		return nil, fmt.Errorf("failed to get addresses")
	}

	// Return a copy to prevent external modification
	result := make(map[domain.EthereumAddress]domain.UserID)
	for addr, userID := range m.addresses {
		result[addr] = userID
	}

	return result, nil
}

// IsMonitored checks if an address is being monitored.
func (m *AddressMonitorMock) IsMonitored(address domain.EthereumAddress) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	m.IsMonitoredCalls++
	_, exists := m.addresses[address]
	return exists
}

// GetUserID returns the user ID for an address.
func (m *AddressMonitorMock) GetUserID(address domain.EthereumAddress) (domain.UserID, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	m.GetUserIDCalls++
	userID, exists := m.addresses[address]
	return userID, exists
}

// GetAddressCount returns the number of monitored addresses.
func (m *AddressMonitorMock) GetAddressCount(ctx context.Context) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	m.GetCountCalls++

	if m.ErrorOnCount {
		return 0, fmt.Errorf("failed to get address count")
	}

	return len(m.addresses), nil
}

// SetAddresses sets the initial addresses for testing.
func (m *AddressMonitorMock) SetAddresses(addresses map[domain.EthereumAddress]domain.UserID) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.addresses = make(map[domain.EthereumAddress]domain.UserID)
	for addr, userID := range addresses {
		m.addresses[addr] = userID
	}
}

// AddTestAddresses adds multiple test addresses at once.
func (m *AddressMonitorMock) AddTestAddresses(addresses []domain.AddressMapping) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, mapping := range addresses {
		m.addresses[mapping.Address] = mapping.UserID
	}

	return nil
}

// SetErrorOnAdd sets whether to return an error when adding addresses.
func (m *AddressMonitorMock) SetErrorOnAdd(err bool) {
	m.ErrorOnAdd = err
}

// SetErrorOnRemove sets whether to return an error when removing addresses.
func (m *AddressMonitorMock) SetErrorOnRemove(err bool) {
	m.ErrorOnRemove = err
}

// SetErrorOnGet sets whether to return an error when getting addresses.
func (m *AddressMonitorMock) SetErrorOnGet(err bool) {
	m.ErrorOnGet = err
}

// SetErrorOnCount sets whether to return an error when getting address count.
func (m *AddressMonitorMock) SetErrorOnCount(err bool) {
	m.ErrorOnCount = err
}

// GetCallCounts returns the number of calls made to each method.
func (m *AddressMonitorMock) GetCallCounts() (add, remove, get, monitored, userID, count int) {
	return m.AddAddressCalls, m.RemoveAddressCalls, m.GetAddressesCalls,
		m.IsMonitoredCalls, m.GetUserIDCalls, m.GetCountCalls
}

// ResetCallCounts resets all call counters.
func (m *AddressMonitorMock) ResetCallCounts() {
	m.AddAddressCalls = 0
	m.RemoveAddressCalls = 0
	m.GetAddressesCalls = 0
	m.IsMonitoredCalls = 0
	m.GetUserIDCalls = 0
	m.GetCountCalls = 0
}

// ClearAddresses removes all addresses.
func (m *AddressMonitorMock) ClearAddresses() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.addresses = make(map[domain.EthereumAddress]domain.UserID)
}

// GetAddressesCopy returns a copy of the current addresses.
func (m *AddressMonitorMock) GetAddressesCopy() map[domain.EthereumAddress]domain.UserID {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[domain.EthereumAddress]domain.UserID)
	for addr, userID := range m.addresses {
		result[addr] = userID
	}

	return result
}
