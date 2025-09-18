package infrastructure

import (
	"testing"
	"time"

	"deblock-backend-interview/internal/domain"
)

func TestMongoDBPersistence(t *testing.T) {
	// Skip if MongoDB is not available
	config := DefaultMongoDBConfig()
	config.URI = "mongodb://localhost:27017"

	persistence, err := NewMongoDBPersistence(config)
	if err != nil {
		t.Skipf("MongoDB not available: %v", err)
	}
	defer persistence.Close()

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

	t.Run("LoadNonExistentState", func(t *testing.T) {
		// Reset to clear any existing state
		err := persistence.Reset()
		if err != nil {
			t.Fatalf("Failed to reset: %v", err)
		}

		_, err = persistence.LoadLastProcessedBlock()
		if err == nil {
			t.Error("Expected error when loading non-existent state")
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

	t.Run("HealthCheck", func(t *testing.T) {
		err := persistence.HealthCheck()
		if err != nil {
			t.Errorf("Health check failed: %v", err)
		}
	})

	t.Run("GetStats", func(t *testing.T) {
		stats, err := persistence.GetStats()
		if err != nil {
			t.Errorf("Failed to get stats: %v", err)
		}

		if stats == nil {
			t.Error("Expected stats to be non-nil")
		}
	})
}

func TestMongoDBBlockStateManager(t *testing.T) {
	// Skip if MongoDB is not available
	config := DefaultMongoDBConfig()
	config.URI = "mongodb://localhost:27017"

	ethereumConfig := domain.EthereumConfig{
		StartBlock: 1000,
	}

	manager, err := NewMongoDBBlockStateManager(config, ethereumConfig)
	if err != nil {
		t.Skipf("MongoDB not available: %v", err)
	}
	defer manager.Close()

	t.Run("GetStartBlockFromConfig", func(t *testing.T) {
		// Reset to ensure clean state
		manager.Reset()

		startBlock, err := manager.GetStartBlock()
		if err != nil {
			t.Fatalf("Failed to get start block: %v", err)
		}

		if startBlock != ethereumConfig.StartBlock {
			t.Errorf("Expected start block %d, got %d", ethereumConfig.StartBlock, startBlock)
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

		if startBlock != ethereumConfig.StartBlock {
			t.Errorf("Expected start block %d, got %d", ethereumConfig.StartBlock, startBlock)
		}
	})

	t.Run("HealthCheck", func(t *testing.T) {
		err := manager.HealthCheck()
		if err != nil {
			t.Errorf("Health check failed: %v", err)
		}
	})
}

func TestMongoDBPersistenceConcurrency(t *testing.T) {
	// Skip if MongoDB is not available
	config := DefaultMongoDBConfig()
	config.URI = "mongodb://localhost:27017"

	persistence, err := NewMongoDBPersistence(config)
	if err != nil {
		t.Skipf("MongoDB not available: %v", err)
	}
	defer persistence.Close()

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

func TestMongoDBConfig(t *testing.T) {
	t.Run("DefaultConfig", func(t *testing.T) {
		config := DefaultMongoDBConfig()

		if config.URI != "mongodb://localhost:27017" {
			t.Errorf("Expected default URI mongodb://localhost:27017, got %s", config.URI)
		}

		if config.Database != "ethereum_monitor" {
			t.Errorf("Expected default database ethereum_monitor, got %s", config.Database)
		}

		if config.Collection != "block_states" {
			t.Errorf("Expected default collection block_states, got %s", config.Collection)
		}

		if config.ConnectTimeout != 10*time.Second {
			t.Errorf("Expected default connect timeout 10s, got %v", config.ConnectTimeout)
		}

		if config.QueryTimeout != 5*time.Second {
			t.Errorf("Expected default query timeout 5s, got %v", config.QueryTimeout)
		}
	})
}

func TestMongoDBPersistenceErrorHandling(t *testing.T) {
	t.Run("InvalidURI", func(t *testing.T) {
		config := &MongoDBConfig{
			URI:            "mongodb://invalid:27017",
			Database:       "test",
			Collection:     "test",
			ConnectTimeout: 1 * time.Second,
			QueryTimeout:   1 * time.Second,
		}

		_, err := NewMongoDBPersistence(config)
		if err == nil {
			t.Error("Expected error for invalid URI")
		}
	})

	t.Run("ContextTimeout", func(t *testing.T) {
		// This test requires a running MongoDB but with very short timeout
		config := &MongoDBConfig{
			URI:            "mongodb://localhost:27017",
			Database:       "test",
			Collection:     "test",
			ConnectTimeout: 1 * time.Nanosecond, // Very short timeout
			QueryTimeout:   1 * time.Second,
		}

		_, err := NewMongoDBPersistence(config)
		if err == nil {
			t.Error("Expected timeout error")
		}
	})
}
