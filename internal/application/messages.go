package application

import (
	"deblock-backend-interview/internal/domain"
)

// Common message types used across actors

// GetStatusMessage is a generic status request message
type GetStatusMessage struct {
	ResponseChan chan interface{}
}

// AddAddressesMessage adds addresses to monitor
type AddAddressesMessage struct {
	Mappings []domain.AddressMapping
}

// RemoveAddressesMessage removes addresses from monitoring
type RemoveAddressesMessage struct {
	Addresses []domain.EthereumAddress
}

// StartMessage starts an actor
type StartMessage struct{}

// StopMessage stops an actor
type StopMessage struct{}
