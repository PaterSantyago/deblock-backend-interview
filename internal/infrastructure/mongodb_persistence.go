package infrastructure

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"deblock-backend-interview/internal/domain"
)

// MongoDBPersistence implements BlockStatePersistence using MongoDB
type MongoDBPersistence struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
	timeout    time.Duration
}

// MongoDBConfig holds configuration for MongoDB connection
type MongoDBConfig struct {
	URI            string
	Database       string
	Collection     string
	ConnectTimeout time.Duration
	QueryTimeout   time.Duration
}

// DefaultMongoDBConfig returns default MongoDB configuration
func DefaultMongoDBConfig() *MongoDBConfig {
	return &MongoDBConfig{
		URI:            "mongodb://localhost:27017",
		Database:       "ethereum_monitor",
		Collection:     "block_states",
		ConnectTimeout: 10 * time.Second,
		QueryTimeout:   5 * time.Second,
	}
}

// NewMongoDBPersistence creates a new MongoDB persistence instance
func NewMongoDBPersistence(config *MongoDBConfig) (*MongoDBPersistence, error) {
	if config == nil {
		config = DefaultMongoDBConfig()
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.ConnectTimeout)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(config.URI))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Test the connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(config.Database)
	collection := database.Collection(config.Collection)

	// Create index on service_id for efficient queries
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "service_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	ctx, cancel = context.WithTimeout(context.Background(), config.QueryTimeout)
	defer cancel()

	if _, err := collection.Indexes().CreateOne(ctx, indexModel); err != nil {
		return nil, fmt.Errorf("failed to create index: %w", err)
	}

	return &MongoDBPersistence{
		client:     client,
		database:   database,
		collection: collection,
		timeout:    config.QueryTimeout,
	}, nil
}

// MongoDBBlockState represents the block state document in MongoDB
type MongoDBBlockState struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty"`
	ServiceID          string             `bson:"service_id"`
	LastProcessedBlock uint64             `bson:"last_processed_block"`
	LastUpdateTime     time.Time          `bson:"last_update_time"`
	ServiceVersion     string             `bson:"service_version"`
	ConfigHash         string             `bson:"config_hash,omitempty"`
	CreatedAt          time.Time          `bson:"created_at"`
	UpdatedAt          time.Time          `bson:"updated_at"`
}

// SaveLastProcessedBlock saves the last processed block number
func (mdbp *MongoDBPersistence) SaveLastProcessedBlock(blockNumber uint64) error {
	ctx, cancel := context.WithTimeout(context.Background(), mdbp.timeout)
	defer cancel()

	now := time.Now()
	filter := bson.M{"service_id": "ethereum_monitor"}
	update := bson.M{
		"$set": bson.M{
			"last_processed_block": blockNumber,
			"last_update_time":     now,
			"updated_at":           now,
		},
		"$setOnInsert": bson.M{
			"service_id":      "ethereum_monitor",
			"service_version": "1.0.0",
			"created_at":      now,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := mdbp.collection.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return fmt.Errorf("failed to save block state: %w", err)
	}

	return nil
}

// LoadLastProcessedBlock loads the last processed block number
func (mdbp *MongoDBPersistence) LoadLastProcessedBlock() (uint64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mdbp.timeout)
	defer cancel()

	filter := bson.M{"service_id": "ethereum_monitor"}
	var state MongoDBBlockState

	err := mdbp.collection.FindOne(ctx, filter).Decode(&state)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return 0, fmt.Errorf("no block state found")
		}
		return 0, fmt.Errorf("failed to load block state: %w", err)
	}

	return state.LastProcessedBlock, nil
}

// SaveBlockState saves the complete block state
func (mdbp *MongoDBPersistence) SaveBlockState(state *BlockState) error {
	ctx, cancel := context.WithTimeout(context.Background(), mdbp.timeout)
	defer cancel()

	now := time.Now()
	mongoState := &MongoDBBlockState{
		ServiceID:          "ethereum_monitor",
		LastProcessedBlock: state.LastProcessedBlock,
		LastUpdateTime:     state.LastUpdateTime,
		ServiceVersion:     state.ServiceVersion,
		ConfigHash:         state.ConfigHash,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	filter := bson.M{"service_id": "ethereum_monitor"}
	update := bson.M{
		"$set": bson.M{
			"last_processed_block": mongoState.LastProcessedBlock,
			"last_update_time":     mongoState.LastUpdateTime,
			"service_version":      mongoState.ServiceVersion,
			"config_hash":          mongoState.ConfigHash,
			"updated_at":           mongoState.UpdatedAt,
		},
		"$setOnInsert": bson.M{
			"service_id": mongoState.ServiceID,
			"created_at": mongoState.CreatedAt,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := mdbp.collection.UpdateOne(ctx, filter, update, opts)
	if err != nil {
		return fmt.Errorf("failed to save block state: %w", err)
	}

	return nil
}

// LoadBlockState loads the complete block state
func (mdbp *MongoDBPersistence) LoadBlockState() (*BlockState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mdbp.timeout)
	defer cancel()

	filter := bson.M{"service_id": "ethereum_monitor"}
	var mongoState MongoDBBlockState

	err := mdbp.collection.FindOne(ctx, filter).Decode(&mongoState)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("no block state found")
		}
		return nil, fmt.Errorf("failed to load block state: %w", err)
	}

	state := &BlockState{
		LastProcessedBlock: mongoState.LastProcessedBlock,
		LastUpdateTime:     mongoState.LastUpdateTime,
		ServiceVersion:     mongoState.ServiceVersion,
		ConfigHash:         mongoState.ConfigHash,
	}

	return state, nil
}

// Reset resets the block state to start from the beginning
func (mdbp *MongoDBPersistence) Reset() error {
	ctx, cancel := context.WithTimeout(context.Background(), mdbp.timeout)
	defer cancel()

	filter := bson.M{"service_id": "ethereum_monitor"}
	_, err := mdbp.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to reset block state: %w", err)
	}

	return nil
}

// Close closes the MongoDB connection
func (mdbp *MongoDBPersistence) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return mdbp.client.Disconnect(ctx)
}

// HealthCheck checks if MongoDB is accessible
func (mdbp *MongoDBPersistence) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), mdbp.timeout)
	defer cancel()

	return mdbp.client.Ping(ctx, nil)
}

// GetStats returns collection statistics
func (mdbp *MongoDBPersistence) GetStats() (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mdbp.timeout)
	defer cancel()

	stats := mdbp.database.RunCommand(ctx, bson.D{{Key: "collStats", Value: mdbp.collection.Name()}})

	var result bson.M
	if err := stats.Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to get collection stats: %w", err)
	}

	return result, nil
}

// MongoDBBlockStateManager manages block state persistence with MongoDB
type MongoDBBlockStateManager struct {
	primary  BlockStatePersistence
	fallback BlockStatePersistence
	config   domain.EthereumConfig
	mongoDB  *MongoDBPersistence
}

// NewMongoDBBlockStateManager creates a new MongoDB-based block state manager
func NewMongoDBBlockStateManager(mongoConfig *MongoDBConfig, config domain.EthereumConfig) (*MongoDBBlockStateManager, error) {
	mongoDB, err := NewMongoDBPersistence(mongoConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create MongoDB persistence: %w", err)
	}

	return &MongoDBBlockStateManager{
		primary:  mongoDB,
		fallback: NewMemoryBlockStatePersistence(),
		config:   config,
		mongoDB:  mongoDB,
	}, nil
}

// GetStartBlock returns the appropriate start block (from MongoDB or config)
func (mbsm *MongoDBBlockStateManager) GetStartBlock() (uint64, error) {
	// Try to load from MongoDB first
	lastBlock, err := mbsm.primary.LoadLastProcessedBlock()
	if err == nil {
		// Return the next block to process
		return lastBlock + 1, nil
	}

	// Fallback to memory storage
	lastBlock, err = mbsm.fallback.LoadLastProcessedBlock()
	if err == nil {
		return lastBlock + 1, nil
	}

	// Fallback to config start block
	return mbsm.config.StartBlock, nil
}

// SaveLastProcessedBlock saves the last processed block
func (mbsm *MongoDBBlockStateManager) SaveLastProcessedBlock(blockNumber uint64) error {
	// Save to both MongoDB and fallback
	primaryErr := mbsm.primary.SaveLastProcessedBlock(blockNumber)
	fallbackErr := mbsm.fallback.SaveLastProcessedBlock(blockNumber)

	// Return primary error if it exists, otherwise fallback error
	if primaryErr != nil {
		return primaryErr
	}
	return fallbackErr
}

// Reset resets the block state
func (mbsm *MongoDBBlockStateManager) Reset() error {
	primaryErr := mbsm.primary.Reset()
	fallbackErr := mbsm.fallback.Reset()

	if primaryErr != nil {
		return primaryErr
	}
	return fallbackErr
}

// Close closes all connections
func (mbsm *MongoDBBlockStateManager) Close() error {
	if mbsm.mongoDB != nil {
		return mbsm.mongoDB.Close()
	}
	return nil
}

// HealthCheck checks the health of all persistence layers
func (mbsm *MongoDBBlockStateManager) HealthCheck() error {
	if mbsm.mongoDB != nil {
		return mbsm.mongoDB.HealthCheck()
	}
	return fmt.Errorf("MongoDB not initialized")
}
