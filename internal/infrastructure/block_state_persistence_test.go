package infrastructure

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestFileBlockStatePersistence(t *testing.T) {
	// Create temporary directory
	tempDir := t.TempDir()
	persistence := NewFileBlockStatePersistence(tempDir)

	t.Run("SaveAndLoadLastProcessedBlock", func(t *testing.T) {
		blockNumber := uint64(12345)

		// Save block number
		err := persistence.SaveLastProcessedBlock(blockNumber)
		if err != nil {
			t.Fatalf("Failed to save block number: %v", err)
		}

		// Load block number
		loaded, err := persistence.LoadLastProcessedBlock()
		if err != nil {
			t.Fatalf("Failed to load block number: %v", err)
		}

		if loaded != blockNumber {
			t.Errorf("Expected block number %d, got %d", blockNumber, loaded)
		}
	})

	t.Run("SaveAndLoadBlockState", func(t *testing.T) {
		state := &BlockState{
			LastProcessedBlock: 54321,
			LastUpdateTime:     time.Now(),
			ServiceVersion:     "1.0.0",
			ConfigHash:         "abc123",
		}

		// Save state
		err := persistence.SaveBlockState(state)
		if err != nil {
			t.Fatalf("Failed to save state: %v", err)
		}

		// Load state
		loaded, err := persistence.LoadBlockState()
		if err != nil {
			t.Fatalf("Failed to load state: %v", err)
		}

		if loaded.LastProcessedBlock != state.LastProcessedBlock {
			t.Errorf("Expected block %d, got %d", state.LastProcessedBlock, loaded.LastProcessedBlock)
		}

		if loaded.ServiceVersion != state.ServiceVersion {
			t.Errorf("Expected version %s, got %s", state.ServiceVersion, loaded.ServiceVersion)
		}

		if loaded.ConfigHash != state.ConfigHash {
			t.Errorf("Expected config hash %s, got %s", state.ConfigHash, loaded.ConfigHash)
		}
	})

	t.Run("LoadNonExistentFile", func(t *testing.T) {
		// Create new persistence with non-existent file
		persistence := NewFileBlockStatePersistence("/non/existent/path")

		_, err := persistence.LoadLastProcessedBlock()
		if err == nil {
			t.Error("Expected error when loading non-existent file")
		}
	})

	t.Run("Reset", func(t *testing.T) {
		// Save some state
		err := persistence.SaveLastProcessedBlock(99999)
		if err != nil {
			t.Fatalf("Failed to save block number: %v", err)
		}

		// Reset
		err = persistence.Reset()
		if err != nil {
			t.Fatalf("Failed to reset: %v", err)
		}

		// Try to load - should fail
		_, err = persistence.LoadLastProcessedBlock()
		if err == nil {
			t.Error("Expected error when loading after reset")
		}
	})
}

func TestMemoryBlockStatePersistence(t *testing.T) {
	persistence := NewMemoryBlockStatePersistence()

	t.Run("SaveAndLoadLastProcessedBlock", func(t *testing.T) {
		blockNumber := uint64(67890)

		// Save block number
		err := persistence.SaveLastProcessedBlock(blockNumber)
		if err != nil {
			t.Fatalf("Failed to save block number: %v", err)
		}

		// Load block number
		loaded, err := persistence.LoadLastProcessedBlock()
		if err != nil {
			t.Fatalf("Failed to load block number: %v", err)
		}

		if loaded != blockNumber {
			t.Errorf("Expected block number %d, got %d", blockNumber, loaded)
		}
	})

	t.Run("SaveAndLoadBlockState", func(t *testing.T) {
		state := &BlockState{
			LastProcessedBlock: 11111,
			LastUpdateTime:     time.Now(),
			ServiceVersion:     "2.0.0",
			ConfigHash:         "def456",
		}

		// Save state
		err := persistence.SaveBlockState(state)
		if err != nil {
			t.Fatalf("Failed to save state: %v", err)
		}

		// Load state
		loaded, err := persistence.LoadBlockState()
		if err != nil {
			t.Fatalf("Failed to load state: %v", err)
		}

		if loaded.LastProcessedBlock != state.LastProcessedBlock {
			t.Errorf("Expected block %d, got %d", state.LastProcessedBlock, loaded.LastProcessedBlock)
		}

		if loaded.ServiceVersion != state.ServiceVersion {
			t.Errorf("Expected version %s, got %s", state.ServiceVersion, loaded.ServiceVersion)
		}
	})

	t.Run("Reset", func(t *testing.T) {
		// Save some state
		err := persistence.SaveLastProcessedBlock(22222)
		if err != nil {
			t.Fatalf("Failed to save block number: %v", err)
		}

		// Reset
		err = persistence.Reset()
		if err != nil {
			t.Fatalf("Failed to reset: %v", err)
		}

		// Load should return an error since no block has been processed
		_, loadErr := persistence.LoadLastProcessedBlock()
		if loadErr == nil {
			t.Error("Expected error when loading after reset, got nil")
		}
	})
}

func TestBlockStateManager(t *testing.T) {
	tempDir := t.TempDir()
	config := domain.EthereumConfig{
		StartBlock: 1000,
	}
	manager := NewBlockStateManager(tempDir, config)

	t.Run("GetStartBlockFromConfig", func(t *testing.T) {
		startBlock, err := manager.GetStartBlock()
		if err != nil {
			t.Fatalf("Failed to get start block: %v", err)
		}

		if startBlock != config.StartBlock {
			t.Errorf("Expected start block %d, got %d", config.StartBlock, startBlock)
		}
	})

	t.Run("GetStartBlockFromState", func(t *testing.T) {
		// Save a processed block
		err := manager.SaveLastProcessedBlock(5000)
		if err != nil {
			t.Fatalf("Failed to save block: %v", err)
		}

		// Get start block should be next block
		startBlock, err := manager.GetStartBlock()
		if err != nil {
			t.Fatalf("Failed to get start block: %v", err)
		}

		expected := uint64(5001)
		if startBlock != expected {
			t.Errorf("Expected start block %d, got %d", expected, startBlock)
		}
	})

	t.Run("SaveLastProcessedBlock", func(t *testing.T) {
		blockNumber := uint64(7777)

		err := manager.SaveLastProcessedBlock(blockNumber)
		if err != nil {
			t.Fatalf("Failed to save block: %v", err)
		}

		// Verify it was saved
		startBlock, err := manager.GetStartBlock()
		if err != nil {
			t.Fatalf("Failed to get start block: %v", err)
		}

		expected := blockNumber + 1
		if startBlock != expected {
			t.Errorf("Expected start block %d, got %d", expected, startBlock)
		}
	})

	t.Run("Reset", func(t *testing.T) {
		// Save some state
		err := manager.SaveLastProcessedBlock(8888)
		if err != nil {
			t.Fatalf("Failed to save block: %v", err)
		}

		// Reset
		err = manager.Reset()
		if err != nil {
			t.Fatalf("Failed to reset: %v", err)
		}

		// Should fallback to config
		startBlock, err := manager.GetStartBlock()
		if err != nil {
			t.Fatalf("Failed to get start block: %v", err)
		}

		if startBlock != config.StartBlock {
			t.Errorf("Expected start block %d, got %d", config.StartBlock, startBlock)
		}
	})
}

func TestBlockStatePersistenceConcurrency(t *testing.T) {
	tempDir := t.TempDir()
	persistence := NewFileBlockStatePersistence(tempDir)

	// Test concurrent access
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(blockNum uint64) {
			defer func() { done <- true }()

			err := persistence.SaveLastProcessedBlock(blockNum)
			if err != nil {
				t.Errorf("Failed to save block %d: %v", blockNum, err)
			}
		}(uint64(i * 1000))
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify final state
	block, err := persistence.LoadLastProcessedBlock()
	if err != nil {
		t.Fatalf("Failed to load final block: %v", err)
	}

	// Should be one of the saved blocks (last one wins due to concurrency)
	if block < 0 || block > 9000 {
		t.Errorf("Unexpected final block number: %d", block)
	}
}

func TestBlockStateFileOperations(t *testing.T) {
	tempDir := t.TempDir()
	persistence := NewFileBlockStatePersistence(tempDir)

	t.Run("AtomicWrite", func(t *testing.T) {
		// This test verifies that the atomic write operation works
		// by checking that the .tmp file is cleaned up
		err := persistence.SaveLastProcessedBlock(12345)
		if err != nil {
			t.Fatalf("Failed to save block: %v", err)
		}

		// Check that no .tmp file exists
		tmpFile := persistence.filePath + ".tmp"
		if _, err := os.Stat(tmpFile); err == nil {
			t.Error("Temporary file was not cleaned up")
		}
	})

	t.Run("DirectoryCreation", func(t *testing.T) {
		// Test with nested directory
		nestedDir := filepath.Join(tempDir, "nested", "path")
		persistence := NewFileBlockStatePersistence(nestedDir)

		err := persistence.SaveLastProcessedBlock(54321)
		if err != nil {
			t.Fatalf("Failed to save to nested directory: %v", err)
		}

		// Verify file was created
		if _, err := os.Stat(persistence.filePath); err != nil {
			t.Errorf("State file was not created: %v", err)
		}
	})
}
