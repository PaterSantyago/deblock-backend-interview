package application

import (
	"context"
	"math/big"
	"os"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestNewJSONOutput(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_output.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	output, err := NewJSONOutput(tmpFile.Name(), 10)
	if err != nil {
		t.Fatalf("Failed to create JSON output: %v", err)
	}

	var _ domain.TransactionOutput = output

	if closer, ok := output.(*jsonOutput); ok {
		err = closer.Close()
		if err != nil {
			t.Fatalf("Failed to close JSON output: %v", err)
		}
	}
}

func TestNewConsoleOutput(t *testing.T) {
	output := NewConsoleOutput(10)
	if output == nil {
		t.Fatal("Console output should not be nil")
	}

	var _ domain.TransactionOutput = output
}

func TestNewDatabaseOutput(t *testing.T) {
	output := NewDatabaseOutput(10)
	if output == nil {
		t.Fatal("Database output should not be nil")
	}

	var _ domain.TransactionOutput = output
}

func TestNewMultiOutput(t *testing.T) {
	consoleOutput := NewConsoleOutput(10)
	databaseOutput := NewDatabaseOutput(10)

	output := NewMultiOutput(consoleOutput, databaseOutput)
	if output == nil {
		t.Fatal("Multi output should not be nil")
	}

	var _ domain.TransactionOutput = output
}

func TestMultiOutput_EmptyOutputs(t *testing.T) {
	output := NewMultiOutput()
	if output == nil {
		t.Fatal("Multi output should not be nil")
	}

	ctx := context.Background()
	tx := createTestTransaction("0x1234567890abcdef", "user_1")

	err := output.OutputTransaction(ctx, tx)
	if err != nil {
		t.Fatalf("Failed to output transaction: %v", err)
	}

	err = output.Flush(ctx)
	if err != nil {
		t.Fatalf("Failed to flush output: %v", err)
	}
}

// Helper function to create test transactions
func createTestTransaction(hash, userID string) *domain.Transaction {
	return &domain.Transaction{
		Hash:        hash,
		From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
		To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
		Value:       big.NewInt(1000000000000000000),
		BlockNumber: 18000001,
		BlockHash:   "0x1234567890abcdef",
		Gas:         21000,
		GasPrice:    big.NewInt(20000000000),
		Nonce:       42,
		Input:       "0x",
		UserID:      domain.UserID(userID),
	}
}
