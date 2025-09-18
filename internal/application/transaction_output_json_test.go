package application

import (
	"context"
	"math/big"
	"os"
	"testing"

	"deblock-backend-interview/internal/domain"
)

func TestJSONOutput_OutputTransaction(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_output.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	output, err := NewJSONOutput(tmpFile.Name(), 2)
	if err != nil {
		t.Fatalf("Failed to create JSON output: %v", err)
	}
	defer output.(*jsonOutput).Close()

	ctx := context.Background()

	tx := createTestTransaction("0x1234567890abcdef", "user_1")

	err = output.OutputTransaction(ctx, tx)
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

	fileInfo, err := os.Stat(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to stat output file: %v", err)
	}

	if fileInfo.Size() == 0 {
		t.Fatal("Output file should not be empty")
	}
}

func TestJSONOutput_OutputBatch(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_batch_output.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	output, err := NewJSONOutput(tmpFile.Name(), 5)
	if err != nil {
		t.Fatalf("Failed to create JSON output: %v", err)
	}
	defer output.(*jsonOutput).Close()

	ctx := context.Background()

	transactions := []*domain.Transaction{
		createTestTransaction("0x1234567890abcdef", "user_1"),
		createTestTransaction("0xabcdef1234567890", "user_2"),
	}

	err = output.OutputBatch(ctx, transactions)
	if err != nil {
		t.Fatalf("Failed to output batch: %v", err)
	}

	err = output.Flush(ctx)
	if err != nil {
		t.Fatalf("Failed to flush output: %v", err)
	}

	fileInfo, err := os.Stat(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to stat output file: %v", err)
	}

	if fileInfo.Size() == 0 {
		t.Fatal("Output file should not be empty")
	}
}

func TestJSONOutput_ConcurrentAccess(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_concurrent_output.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	output, err := NewJSONOutput(tmpFile.Name(), 10)
	if err != nil {
		t.Fatalf("Failed to create JSON output: %v", err)
	}
	defer output.(*jsonOutput).Close()

	ctx := context.Background()

	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(i int) {
			tx := &domain.Transaction{
				Hash:        "0x" + string(rune(i)) + "0000000000000000000000000000000000000000000000000000000000000000",
				From:        "0x742d35Cc6634C0532925a3b8D4C9db96C4b4d8b6",
				To:          ethereumAddressPtr("0x8ba1f109551bD432803012645Hac136c"),
				Value:       big.NewInt(int64(i) * 1000000000000000000),
				BlockNumber: uint64(18000000 + i),
				BlockHash:   "0x1234567890abcdef",
				Gas:         21000,
				GasPrice:    big.NewInt(20000000000),
				Nonce:       uint64(42 + i),
				Input:       "0x",
				UserID:      domain.UserID("user_" + string(rune(i))),
			}

			err := output.OutputTransaction(ctx, tx)
			if err != nil {
				t.Errorf("Failed to output transaction %d: %v", i, err)
			}

			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	err = output.Flush(ctx)
	if err != nil {
		t.Fatalf("Failed to flush output: %v", err)
	}

	fileInfo, err := os.Stat(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to stat output file: %v", err)
	}

	if fileInfo.Size() == 0 {
		t.Fatal("Output file should not be empty")
	}
}
