// Package infrastructure provides infrastructure implementations.
// This file contains Kafka publisher implementation.
package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"

	"github.com/IBM/sarama"
)

// KafkaPublisher implements the TransactionOutput interface for Kafka
type KafkaPublisher struct {
	producer sarama.SyncProducer
	config   domain.KafkaConfig
	topic    string
	mu       sync.RWMutex
	closed   bool
}

// NewKafkaPublisher creates a new Kafka publisher
func NewKafkaPublisher(config domain.KafkaConfig) (*KafkaPublisher, error) {
	if len(config.Brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers not specified")
	}

	if config.Topic == "" {
		return nil, fmt.Errorf("kafka topic not specified")
	}

	// Set defaults
	if config.ClientID == "" {
		config.ClientID = "ethereum-monitor"
	}
	if config.Compression == "" {
		config.Compression = "gzip"
	}
	if config.RetryMax == 0 {
		config.RetryMax = 3
	}
	if config.RetryBackoff == 0 {
		config.RetryBackoff = 100
	}
	if config.RequiredAcks == 0 {
		config.RequiredAcks = 1
	}
	if config.Timeout == 0 {
		config.Timeout = 10000
	}

	// Create Sarama configuration
	saramaConfig := sarama.NewConfig()
	saramaConfig.ClientID = config.ClientID
	saramaConfig.Producer.Return.Successes = true
	saramaConfig.Producer.Return.Errors = true
	saramaConfig.Producer.Retry.Max = config.RetryMax
	saramaConfig.Producer.Retry.Backoff = time.Duration(config.RetryBackoff) * time.Millisecond
	saramaConfig.Producer.RequiredAcks = sarama.RequiredAcks(config.RequiredAcks)
	saramaConfig.Producer.Timeout = time.Duration(config.Timeout) * time.Millisecond

	// Set compression
	switch config.Compression {
	case "gzip":
		saramaConfig.Producer.Compression = sarama.CompressionGZIP
	case "snappy":
		saramaConfig.Producer.Compression = sarama.CompressionSnappy
	case "lz4":
		saramaConfig.Producer.Compression = sarama.CompressionLZ4
	case "zstd":
		saramaConfig.Producer.Compression = sarama.CompressionZSTD
	default:
		saramaConfig.Producer.Compression = sarama.CompressionNone
	}

	// Create producer
	producer, err := sarama.NewSyncProducer(config.Brokers, saramaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	return &KafkaPublisher{
		producer: producer,
		config:   config,
		topic:    config.Topic,
		closed:   false,
	}, nil
}

// OutputTransaction outputs a single transaction to Kafka
func (kp *KafkaPublisher) OutputTransaction(ctx context.Context, tx *domain.Transaction) error {
	kp.mu.RLock()
	if kp.closed {
		kp.mu.RUnlock()
		return fmt.Errorf("kafka publisher is closed")
	}
	kp.mu.RUnlock()

	// Serialize transaction to JSON
	data, err := json.Marshal(tx)
	if err != nil {
		return fmt.Errorf("failed to marshal transaction: %w", err)
	}

	// Create Kafka message
	message := &sarama.ProducerMessage{
		Topic: kp.topic,
		Key:   sarama.StringEncoder(tx.Hash),
		Value: sarama.ByteEncoder(data),
		Headers: []sarama.RecordHeader{
			{
				Key:   []byte("transaction_hash"),
				Value: []byte(tx.Hash),
			},
			{
				Key:   []byte("block_number"),
				Value: []byte(fmt.Sprintf("%d", tx.BlockNumber)),
			},
			{
				Key:   []byte("timestamp"),
				Value: []byte(fmt.Sprintf("%d", time.Now().Unix())),
			},
		},
	}

	// Send message
	partition, offset, err := kp.producer.SendMessage(message)
	if err != nil {
		return fmt.Errorf("failed to send message to Kafka: %w", err)
	}

	// Log success (optional)
	// fmt.Printf("Message sent to partition %d at offset %d\n", partition, offset)
	_ = partition
	_ = offset

	return nil
}

// OutputBatch outputs a batch of transactions to Kafka
func (kp *KafkaPublisher) OutputBatch(ctx context.Context, transactions []*domain.Transaction) error {
	kp.mu.RLock()
	if kp.closed {
		kp.mu.RUnlock()
		return fmt.Errorf("kafka publisher is closed")
	}
	kp.mu.RUnlock()

	if len(transactions) == 0 {
		return nil
	}

	// Create batch of messages
	messages := make([]*sarama.ProducerMessage, len(transactions))
	for i, tx := range transactions {
		// Serialize transaction to JSON
		data, err := json.Marshal(tx)
		if err != nil {
			return fmt.Errorf("failed to marshal transaction %d: %w", i, err)
		}

		// Create Kafka message
		messages[i] = &sarama.ProducerMessage{
			Topic: kp.topic,
			Key:   sarama.StringEncoder(tx.Hash),
			Value: sarama.ByteEncoder(data),
			Headers: []sarama.RecordHeader{
				{
					Key:   []byte("transaction_hash"),
					Value: []byte(tx.Hash),
				},
				{
					Key:   []byte("block_number"),
					Value: []byte(fmt.Sprintf("%d", tx.BlockNumber)),
				},
				{
					Key:   []byte("timestamp"),
					Value: []byte(fmt.Sprintf("%d", time.Now().Unix())),
				},
			},
		}
	}

	// Send batch
	err := kp.producer.SendMessages(messages)
	if err != nil {
		return fmt.Errorf("failed to send batch to Kafka: %w", err)
	}

	return nil
}

// Flush flushes any pending output (no-op for Kafka as it's synchronous)
func (kp *KafkaPublisher) Flush(ctx context.Context) error {
	// Kafka producer is synchronous, so no flush needed
	return nil
}

// Close closes the Kafka publisher
func (kp *KafkaPublisher) Close() error {
	kp.mu.Lock()
	defer kp.mu.Unlock()

	if kp.closed {
		return nil
	}

	kp.closed = true
	return kp.producer.Close()
}

// IsConnected checks if the publisher is connected to Kafka
func (kp *KafkaPublisher) IsConnected() bool {
	kp.mu.RLock()
	defer kp.mu.RUnlock()

	return !kp.closed
}

// GetConfig returns the Kafka configuration
func (kp *KafkaPublisher) GetConfig() domain.KafkaConfig {
	return kp.config
}

// GetTopic returns the Kafka topic
func (kp *KafkaPublisher) GetTopic() string {
	return kp.topic
}
