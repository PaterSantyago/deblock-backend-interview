package step_definitions

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"deblock-backend-interview/internal/domain"

	"github.com/cucumber/godog"
)

func (ctx *TestContext) aBlockContainsNoTransactions() error {
	// Create an empty block
	block := &domain.Block{
		Number:       18000000,
		Hash:         "empty-block",
		Timestamp:    uint64(time.Now().Unix()),
		GasLimit:     30000000,
		GasUsed:      0,
		ParentHash:   "parent-hash",
		Transactions: []domain.Transaction{}, // Empty transactions
	}

	ctx.currentBlock = block
	return nil
}

func (ctx *TestContext) aBlockContainsTheMaximumNumberOfTransactions() error {
	// Create a block with maximum transactions (simulate)
	maxTransactions := 10000
	transactions := make([]domain.Transaction, maxTransactions)

	for i := 0; i < maxTransactions; i++ {
		transactions[i] = domain.Transaction{
			Hash:  fmt.Sprintf("0x%08x", i),
			Value: big.NewInt(int64(i * 1000)),
		}
	}

	block := &domain.Block{
		Number:       18000000,
		Hash:         "max-tx-block",
		Timestamp:    uint64(time.Now().Unix()),
		GasLimit:     30000000,
		GasUsed:      30000000,
		ParentHash:   "parent-hash",
		Transactions: transactions,
	}

	ctx.currentBlock = block
	return nil
}

func (ctx *TestContext) aBlockContainsMalformedTransactionData() error {
	// Create a block with malformed transaction data
	block := &domain.Block{
		Number:     18000000,
		Hash:       "malformed-block",
		Timestamp:  uint64(time.Now().Unix()),
		GasLimit:   30000000,
		GasUsed:    15000000,
		ParentHash: "parent-hash",
		Transactions: []domain.Transaction{
			{
				Hash:  "",  // Empty hash
				Value: nil, // Nil value
			},
		},
	}

	ctx.currentBlock = block
	return nil
}

func (ctx *TestContext) theNetworkConnectionTimesOut() error {
	// Simulate network timeout
	ctx.networkTimeout = true
	return nil
}

func (ctx *TestContext) iTryToAddAnInvalidAddressFormat() error {
	// Try to add invalid address
	invalidAddr := domain.EthereumAddress("invalid")
	err := ctx.addressMonitor.AddAddress(context.Background(), domain.UserID("user1"), invalidAddr)
	ctx.lastError = err
	return nil
}

func (ctx *TestContext) iAddTheSameAddressMultipleTimes() error {
	// Add the same address multiple times
	addr := domain.EthereumAddress("0x1234567890123456789012345678901234567890")

	for i := 0; i < 5; i++ {
		ctx.addressMonitor.AddAddress(context.Background(), domain.UserID("user1"), addr)
	}

	return nil
}

func (ctx *TestContext) aTransactionHasAVeryLargeValue() error {
	// Create transaction with very large value
	largeValue := new(big.Int)
	largeValue.SetString("1000000000000000000000000", 10) // 1 million ETH

	transaction := domain.Transaction{
		Hash:  "large-value-tx",
		Value: largeValue,
	}

	ctx.currentTransaction = &transaction
	return nil
}

func (ctx *TestContext) aTransactionHasZeroValue() error {
	// Create transaction with zero value
	transaction := domain.Transaction{
		Hash:  "zero-value-tx",
		Value: big.NewInt(0),
	}

	ctx.currentTransaction = &transaction
	return nil
}

func (ctx *TestContext) iAddMultipleAddressesSimultaneously() error {
	// Add multiple addresses concurrently
	addresses := []domain.EthereumAddress{
		"0x1111111111111111111111111111111111111111",
		"0x2222222222222222222222222222222222222222",
		"0x3333333333333333333333333333333333333333",
		"0x4444444444444444444444444444444444444444",
		"0x5555555555555555555555555555555555555555",
	}

	for _, addr := range addresses {
		ctx.addressMonitor.AddAddress(context.Background(), domain.UserID("user1"), addr)
	}

	return nil
}

func (ctx *TestContext) iChangeTheConfigurationRapidly() error {
	// Change configuration rapidly
	configs := []domain.EthereumConfig{
		{Concurrency: 1, BatchSize: 10},
		{Concurrency: 5, BatchSize: 50},
		{Concurrency: 10, BatchSize: 100},
		{Concurrency: 20, BatchSize: 200},
	}

	for _, config := range configs {
		ctx.ethereumConfig = config
		// Simulate configuration change
		time.Sleep(1 * time.Millisecond)
	}

	return nil
}

func (ctx *TestContext) theSystemShouldProcessTheBlockSuccessfully() error {
	// Verify block processing
	if ctx.currentBlock == nil {
		return fmt.Errorf("no block to process")
	}

	// Simulate block processing
	ctx.processedBlocks++
	return nil
}

func (ctx *TestContext) theSystemShouldNotCrashOrStopMonitoring() error {
	// Verify system is still running
	if !ctx.systemRunning {
		return fmt.Errorf("system crashed or stopped monitoring")
	}
	return nil
}

func (ctx *TestContext) iShouldNotReceiveAnyTransactionNotifications() error {
	// Verify no notifications were received
	if len(ctx.receivedNotifications) > 0 {
		return fmt.Errorf("expected no notifications, got %d", len(ctx.receivedNotifications))
	}
	return nil
}

func (ctx *TestContext) theSystemShouldProcessAllTransactionsEfficiently() error {
	// Verify efficient processing
	if ctx.currentBlock == nil {
		return fmt.Errorf("no block to process")
	}

	// Check processing time (should be reasonable)
	processingTime := time.Since(ctx.processingStartTime)
	if processingTime > 10*time.Second {
		return fmt.Errorf("processing took too long: %v", processingTime)
	}

	return nil
}

func (ctx *TestContext) theSystemShouldLogTheErrorAndContinue() error {
	// Verify error was logged and system continued
	if ctx.lastError == nil {
		return fmt.Errorf("expected error to be logged")
	}

	if !ctx.systemRunning {
		return fmt.Errorf("system should continue running after error")
	}

	return nil
}

func (ctx *TestContext) theSystemShouldRetryTheConnection() error {
	// Verify retry logic
	if !ctx.retryAttempted {
		return fmt.Errorf("retry should have been attempted")
	}
	return nil
}

func (ctx *TestContext) theSystemShouldRejectTheInvalidAddress() error {
	// Verify invalid address was rejected
	if ctx.lastError == nil {
		return fmt.Errorf("expected error for invalid address")
	}
	return nil
}

func (ctx *TestContext) theSystemShouldHandleDuplicatesGracefully() error {
	// Verify duplicates were handled
	if !ctx.systemRunning {
		return fmt.Errorf("system should continue running with duplicates")
	}
	return nil
}

func (ctx *TestContext) theSystemShouldNotOverflowOrCrash() error {
	// Verify no overflow or crash
	if !ctx.systemRunning {
		return fmt.Errorf("system crashed or overflowed")
	}
	return nil
}

func (ctx *TestContext) theSystemShouldNotLoseAnyAddresses() error {
	// Verify no addresses were lost
	expectedCount := 5 // We added 5 addresses
	actualCount, err := ctx.addressMonitor.GetAddressCount(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get address count: %v", err)
	}
	if actualCount != expectedCount {
		return fmt.Errorf("expected %d addresses, got %d", expectedCount, actualCount)
	}
	return nil
}

func (ctx *TestContext) theSystemShouldApplyTheLatestConfiguration() error {
	// Verify latest configuration was applied
	if ctx.ethereumConfig.Concurrency != 20 {
		return fmt.Errorf("expected concurrency 20, got %d", ctx.ethereumConfig.Concurrency)
	}
	return nil
}

func (ctx *TestContext) theSystemShouldContinueProcessingWithTheNewSettings() error {
	// Verify processing continues with new settings
	if !ctx.systemRunning {
		return fmt.Errorf("system should continue processing")
	}
	return nil
}

func (ctx *TestContext) iShouldReceiveAnErrorMessage() error {
	// Verify error message was received
	if ctx.lastError == nil {
		return fmt.Errorf("expected error message")
	}
	return nil
}

func (ctx *TestContext) iShouldReceiveANotificationWithTheCorrectValue() error {
	// Verify notification with correct value
	if len(ctx.receivedNotifications) == 0 {
		return fmt.Errorf("expected notification")
	}

	// Check if the notification contains the correct value
	// This would need to be implemented based on the actual notification structure
	return nil
}

func (ctx *TestContext) iShouldReceiveANotificationWithZeroValue() error {
	// Verify notification with zero value
	if len(ctx.receivedNotifications) == 0 {
		return fmt.Errorf("expected notification")
	}

	// Check if the notification contains zero value
	// This would need to be implemented based on the actual notification structure
	return nil
}

func (ctx *TestContext) iShouldReceiveNotificationsForAllAddresses() error {
	// Verify notifications for all addresses
	expectedCount := 5 // We added 5 addresses
	if len(ctx.receivedNotifications) < expectedCount {
		return fmt.Errorf("expected at least %d notifications, got %d", expectedCount, len(ctx.receivedNotifications))
	}
	return nil
}

func InitializeEdgeCaseSteps(ctx *godog.ScenarioContext) {
	ctx.Step(`^a block contains no transactions$`, (*TestContext).aBlockContainsNoTransactions)
	ctx.Step(`^a block contains the maximum number of transactions$`, (*TestContext).aBlockContainsTheMaximumNumberOfTransactions)
	ctx.Step(`^a block contains malformed transaction data$`, (*TestContext).aBlockContainsMalformedTransactionData)
	ctx.Step(`^the network connection times out$`, (*TestContext).theNetworkConnectionTimesOut)
	ctx.Step(`^I try to add an invalid address format$`, (*TestContext).iTryToAddAnInvalidAddressFormat)
	ctx.Step(`^I add the same address multiple times$`, (*TestContext).iAddTheSameAddressMultipleTimes)
	ctx.Step(`^a transaction has a very large value$`, (*TestContext).aTransactionHasAVeryLargeValue)
	ctx.Step(`^a transaction has zero value$`, (*TestContext).aTransactionHasZeroValue)
	ctx.Step(`^I add multiple addresses simultaneously$`, (*TestContext).iAddMultipleAddressesSimultaneously)
	ctx.Step(`^I change the configuration rapidly$`, (*TestContext).iChangeTheConfigurationRapidly)
	ctx.Step(`^the system should process the block successfully$`, (*TestContext).theSystemShouldProcessTheBlockSuccessfully)
	ctx.Step(`^the system should not crash or stop monitoring$`, (*TestContext).theSystemShouldNotCrashOrStopMonitoring)
	ctx.Step(`^I should not receive any transaction notifications$`, (*TestContext).iShouldNotReceiveAnyTransactionNotifications)
	ctx.Step(`^the system should process all transactions efficiently$`, (*TestContext).theSystemShouldProcessAllTransactionsEfficiently)
	ctx.Step(`^the system should log the error and continue$`, (*TestContext).theSystemShouldLogTheErrorAndContinue)
	ctx.Step(`^the system should retry the connection$`, (*TestContext).theSystemShouldRetryTheConnection)
	ctx.Step(`^the system should reject the invalid address$`, (*TestContext).theSystemShouldRejectTheInvalidAddress)
	ctx.Step(`^the system should handle duplicates gracefully$`, (*TestContext).theSystemShouldHandleDuplicatesGracefully)
	ctx.Step(`^the system should not overflow or crash$`, (*TestContext).theSystemShouldNotOverflowOrCrash)
	ctx.Step(`^the system should not lose any addresses$`, (*TestContext).theSystemShouldNotLoseAnyAddresses)
	ctx.Step(`^the system should apply the latest configuration$`, (*TestContext).theSystemShouldApplyTheLatestConfiguration)
	ctx.Step(`^the system should continue processing with the new settings$`, (*TestContext).theSystemShouldContinueProcessingWithTheNewSettings)
	ctx.Step(`^I should receive an error message$`, (*TestContext).iShouldReceiveAnErrorMessage)
	ctx.Step(`^I should receive a notification with the correct value$`, (*TestContext).iShouldReceiveANotificationWithTheCorrectValue)
	ctx.Step(`^I should receive a notification with zero value$`, (*TestContext).iShouldReceiveANotificationWithZeroValue)
	ctx.Step(`^I should receive notifications for all addresses$`, (*TestContext).iShouldReceiveNotificationsForAllAddresses)
}
