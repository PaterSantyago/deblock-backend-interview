package application

import (
	"context"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestDatabaseOutput_OutputTransaction(t *testing.T) {
	output := NewDatabaseOutput(2)
	ctx := context.Background()

	tx := createTestTransaction("0x1234567890abcdef", "user_1")

	err := output.OutputTransaction(ctx, tx)
	if err != nil {
		t.Fatalf("Failed to output transaction: %v", err)
	}

	tx2 := createTestTransaction("0xabcdef1234567890", "user_2")
	tx2.BlockNumber = 18000002

	err = output.OutputTransaction(ctx, tx2)
	if err != nil {
		t.Fatalf("Failed to output second transaction: %v", err)
	}

	err = output.Flush(ctx)
	if err != nil {
		t.Fatalf("Failed to flush output: %v", err)
	}
}

func TestDatabaseOutput_OutputBatch(t *testing.T) {
	output := NewDatabaseOutput(5)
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
