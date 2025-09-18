// Package infrastructure provides infrastructure implementations.
// This file contains output factory for creating transaction output publishers.
package infrastructure

import (
	"fmt"

	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/output"
)

// OutputFactory creates transaction output publishers based on configuration
type OutputFactory struct{}

// NewOutputFactory creates a new output factory
func NewOutputFactory() *OutputFactory {
	return &OutputFactory{}
}

// CreateOutput creates a transaction output based on configuration
func (of *OutputFactory) CreateOutput(config domain.OutputConfig) (domain.TransactionOutput, error) {
	var outputs []domain.TransactionOutput

	// Create stdout output if enabled
	if config.EnableStdout {
		stdoutOutput := output.NewConsoleOutput(10) // Default batch size
		outputs = append(outputs, stdoutOutput)
	}

	// Create Kafka output if enabled
	if config.EnableKafka {
		kafkaOutput, err := NewKafkaPublisher(config.KafkaConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create Kafka publisher: %w", err)
		}
		outputs = append(outputs, kafkaOutput)
	}

	// If no outputs are enabled, return an error
	if len(outputs) == 0 {
		return nil, fmt.Errorf("no output methods enabled")
	}

	// If only one output, return it directly
	if len(outputs) == 1 {
		return outputs[0], nil
	}

	// If multiple outputs, wrap in multi-output publisher
	return NewMultiOutputPublisher(outputs...), nil
}

// CreateStdoutOutput creates a stdout-only output
func (of *OutputFactory) CreateStdoutOutput() domain.TransactionOutput {
	return output.NewConsoleOutput(10)
}

// CreateKafkaOutput creates a Kafka-only output
func (of *OutputFactory) CreateKafkaOutput(config domain.KafkaConfig) (domain.TransactionOutput, error) {
	return NewKafkaPublisher(config)
}

// CreateMultiOutput creates a multi-output publisher with the specified outputs
func (of *OutputFactory) CreateMultiOutput(outputs ...domain.TransactionOutput) domain.TransactionOutput {
	return NewMultiOutputPublisher(outputs...)
}

// ValidateOutputConfig validates the output configuration
func (of *OutputFactory) ValidateOutputConfig(config domain.OutputConfig) error {
	if !config.EnableStdout && !config.EnableKafka {
		return fmt.Errorf("at least one output method must be enabled")
	}

	if config.EnableKafka {
		if len(config.KafkaConfig.Brokers) == 0 {
			return fmt.Errorf("kafka brokers must be specified when Kafka is enabled")
		}

		if config.KafkaConfig.Topic == "" {
			return fmt.Errorf("kafka topic must be specified when Kafka is enabled")
		}
	}

	return nil
}
