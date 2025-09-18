package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// BlockStatePersistence handles persistence of block scanning state
type BlockStatePersistence interface {
	// SaveLastProcessedBlock saves the last processed block number
	SaveLastProcessedBlock(blockNumber uint64) error

	// LoadLastProcessedBlock loads the last processed block number
	LoadLastProcessedBlock() (uint64, error)

	// SaveBlockState saves the complete block state
	SaveBlockState(state *BlockState) error

	// LoadBlockState loads the complete block state
	LoadBlockState() (*BlockState, error)

	// Reset resets the block state to start from the beginning
	Reset() error
}

// BlockState represents the current state of block processing
type BlockState struct {
	LastProcessedBlock uint64    `json:"last_processed_block"`
	LastUpdateTime     time.Time `json:"last_update_time"`
	ServiceVersion     string    `json:"service_version"`
	ConfigHash         string    `json:"config_hash,omitempty"`
}

// FileBlockStatePersistence implements BlockStatePersistence using file system
type FileBlockStatePersistence struct {
	filePath string
	mu       sync.RWMutex
}

// NewFileBlockStatePersistence creates a new file-based block state persistence
func NewFileBlockStatePersistence(dataDir string) *FileBlockStatePersistence {
	return &FileBlockStatePersistence{
		filePath: filepath.Join(dataDir, "block_state.json"),
	}
}

// SaveLastProcessedBlock saves the last processed block number
func (fbsp *FileBlockStatePersistence) SaveLastProcessedBlock(blockNumber uint64) error {
	fbsp.mu.Lock()
	defer fbsp.mu.Unlock()

	// Load existing state or create new one
	state, err := fbsp.loadState()
	if err != nil {
		state = &BlockState{
			ServiceVersion: "1.0.0",
		}
	}

	// Update the block number and timestamp
	state.LastProcessedBlock = blockNumber
	state.LastUpdateTime = time.Now()

	return fbsp.saveState(state)
}

// LoadLastProcessedBlock loads the last processed block number
func (fbsp *FileBlockStatePersistence) LoadLastProcessedBlock() (uint64, error) {
	fbsp.mu.RLock()
	defer fbsp.mu.RUnlock()

	state, err := fbsp.loadState()
	if err != nil {
		return 0, err
	}

	return state.LastProcessedBlock, nil
}

// SaveBlockState saves the complete block state
func (fbsp *FileBlockStatePersistence) SaveBlockState(state *BlockState) error {
	fbsp.mu.Lock()
	defer fbsp.mu.Unlock()

	return fbsp.saveState(state)
}

// LoadBlockState loads the complete block state
func (fbsp *FileBlockStatePersistence) LoadBlockState() (*BlockState, error) {
	fbsp.mu.RLock()
	defer fbsp.mu.RUnlock()

	return fbsp.loadState()
}

// Reset resets the block state to start from the beginning
func (fbsp *FileBlockStatePersistence) Reset() error {
	fbsp.mu.Lock()
	defer fbsp.mu.Unlock()

	// Remove the state file
	if err := os.Remove(fbsp.filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove state file: %w", err)
	}

	return nil
}

// loadState loads the state from file
func (fbsp *FileBlockStatePersistence) loadState() (*BlockState, error) {
	data, err := os.ReadFile(fbsp.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("state file does not exist")
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var state BlockState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal state: %w", err)
	}

	return &state, nil
}

// saveState saves the state to file
func (fbsp *FileBlockStatePersistence) saveState(state *BlockState) error {
	// Ensure directory exists
	dir := filepath.Dir(fbsp.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Marshal state to JSON
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	// Write to temporary file first, then rename (atomic operation)
	tempFile := fbsp.filePath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0o644); err != nil {
		return fmt.Errorf("failed to write temporary file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempFile, fbsp.filePath); err != nil {
		os.Remove(tempFile) // Clean up temp file
		return fmt.Errorf("failed to rename temporary file: %w", err)
	}

	return nil
}

// MemoryBlockStatePersistence implements BlockStatePersistence using in-memory storage
type MemoryBlockStatePersistence struct {
	state *BlockState
	mu    sync.RWMutex
}

// NewMemoryBlockStatePersistence creates a new memory-based block state persistence
func NewMemoryBlockStatePersistence() *MemoryBlockStatePersistence {
	return &MemoryBlockStatePersistence{
		state: &BlockState{
			ServiceVersion: "1.0.0",
		},
	}
}

// SaveLastProcessedBlock saves the last processed block number
func (mbsp *MemoryBlockStatePersistence) SaveLastProcessedBlock(blockNumber uint64) error {
	mbsp.mu.Lock()
	defer mbsp.mu.Unlock()

	mbsp.state.LastProcessedBlock = blockNumber
	mbsp.state.LastUpdateTime = time.Now()

	return nil
}

// LoadLastProcessedBlock loads the last processed block number
func (mbsp *MemoryBlockStatePersistence) LoadLastProcessedBlock() (uint64, error) {
	mbsp.mu.RLock()
	defer mbsp.mu.RUnlock()

	// If no block has been processed yet, return an error to trigger fallback
	if mbsp.state.LastProcessedBlock == 0 {
		return 0, fmt.Errorf("no block processed yet")
	}

	return mbsp.state.LastProcessedBlock, nil
}

// SaveBlockState saves the complete block state
func (mbsp *MemoryBlockStatePersistence) SaveBlockState(state *BlockState) error {
	mbsp.mu.Lock()
	defer mbsp.mu.Unlock()

	mbsp.state = state
	return nil
}

// LoadBlockState loads the complete block state
func (mbsp *MemoryBlockStatePersistence) LoadBlockState() (*BlockState, error) {
	mbsp.mu.RLock()
	defer mbsp.mu.RUnlock()

	// Return a copy to avoid race conditions
	stateCopy := *mbsp.state
	return &stateCopy, nil
}

// Reset resets the block state to start from the beginning
func (mbsp *MemoryBlockStatePersistence) Reset() error {
	mbsp.mu.Lock()
	defer mbsp.mu.Unlock()

	mbsp.state = &BlockState{
		ServiceVersion: "1.0.0",
	}

	return nil
}

// BlockStateManager manages block state persistence with fallback
type BlockStateManager struct {
	primary  BlockStatePersistence
	fallback BlockStatePersistence
	config   domain.EthereumConfig
}

// NewBlockStateManager creates a new block state manager
func NewBlockStateManager(dataDir string, config domain.EthereumConfig) *BlockStateManager {
	return &BlockStateManager{
		primary:  NewFileBlockStatePersistence(dataDir),
		fallback: NewMemoryBlockStatePersistence(),
		config:   config,
	}
}

// GetStartBlock returns the appropriate start block (from state or config)
func (bsm *BlockStateManager) GetStartBlock() (uint64, error) {
	// Try to load from persistent storage first
	lastBlock, err := bsm.primary.LoadLastProcessedBlock()
	if err == nil {
		// Return the next block to process
		return lastBlock + 1, nil
	}

	// Fallback to memory storage
	lastBlock, err = bsm.fallback.LoadLastProcessedBlock()
	if err == nil {
		return lastBlock + 1, nil
	}

	// Fallback to config start block
	return bsm.config.StartBlock, nil
}

// SaveLastProcessedBlock saves the last processed block
func (bsm *BlockStateManager) SaveLastProcessedBlock(blockNumber uint64) error {
	// Save to both primary and fallback
	primaryErr := bsm.primary.SaveLastProcessedBlock(blockNumber)
	fallbackErr := bsm.fallback.SaveLastProcessedBlock(blockNumber)

	// Return primary error if it exists, otherwise fallback error
	if primaryErr != nil {
		return primaryErr
	}
	return fallbackErr
}

// Reset resets the block state
func (bsm *BlockStateManager) Reset() error {
	primaryErr := bsm.primary.Reset()
	fallbackErr := bsm.fallback.Reset()

	if primaryErr != nil {
		return primaryErr
	}
	return fallbackErr
}
