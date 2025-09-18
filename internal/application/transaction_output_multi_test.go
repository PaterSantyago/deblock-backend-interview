package application

import (
	"context"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestMultiOutput_OutputTransaction(t *testing.T) {
	consoleOutput := NewConsoleOutput(10)
	databaseOutput := NewDatabaseOutput(10)

	output := NewMultiOutput(consoleOutput, databaseOutput)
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

func TestMultiOutput_OutputBatch(t *testing.T) {
	consoleOutput := NewConsoleOutput(10)
	databaseOutput := NewDatabaseOutput(10)

	output := NewMultiOutput(consoleOutput, databaseOutput)
	ctx := context.Background()

	transactions := []*domain.Transaction{
		createTestTransaction("0x1234567890abcdef", "user_1"),
		createTestTransaction("0xabcdef1234567890", "user_2"),
	}

	err := output.OutputBatch(ctx, transactions)
	if err != nil {
		t.Fatalf("Failed to output batch: %v", err)
	}

	err = output.Flush(ctx)
	if err != nil {
		t.Fatalf("Failed to flush output: %v", err)
	}
}
