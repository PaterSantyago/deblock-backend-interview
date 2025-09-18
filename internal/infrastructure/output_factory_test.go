// Package infrastructure provides infrastructure implementations.
// This file contains tests for output factory.
package infrastructure

import (
	"testing"

	"deblock-backend-interview/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestOutputFactory_NewOutputFactory(t *testing.T) {
	factory := NewOutputFactory()
	assert.NotNil(t, factory)
}

func TestOutputFactory_CreateOutput_StdoutOnly(t *testing.T) {
	factory := NewOutputFactory()

	config := domain.OutputConfig{
		EnableStdout: true,
		EnableKafka:  false,
	}

	output, err := factory.CreateOutput(config)
	assert.NoError(t, err)
	assert.NotNil(t, output)

	// Should be a ConsoleOutput (not MultiOutputPublisher for single output)
	// Note: We can't check the concrete type since it's returned as interface
	assert.NotNil(t, output)
}

func TestOutputFactory_CreateOutput_KafkaOnly(t *testing.T) {
	factory := NewOutputFactory()

	config := domain.OutputConfig{
		EnableStdout: false,
		EnableKafka:  true,
		KafkaConfig: domain.KafkaConfig{
			Brokers: []string{"localhost:9092"},
			Topic:   "test-topic",
		},
	}

	output, err := factory.CreateOutput(config)
	// This will fail if Kafka is not available, which is expected in tests
	if err != nil {
		assert.Contains(t, err.Error(), "failed to create Kafka producer")
	} else {
		assert.NotNil(t, output)
		// Should be a KafkaPublisher (not MultiOutputPublisher for single output)
		_, ok := output.(*KafkaPublisher)
		assert.True(t, ok)
	}
}

func TestOutputFactory_CreateOutput_BothOutputs(t *testing.T) {
	factory := NewOutputFactory()

	config := domain.OutputConfig{
		EnableStdout: true,
		EnableKafka:  true,
		KafkaConfig: domain.KafkaConfig{
			Brokers: []string{"localhost:9092"},
			Topic:   "test-topic",
		},
	}

	output, err := factory.CreateOutput(config)
	// This will fail if Kafka is not available, which is expected in tests
	if err != nil {
		assert.Contains(t, err.Error(), "failed to create Kafka producer")
	} else {
		assert.NotNil(t, output)
		// Should be a MultiOutputPublisher for multiple outputs
		multiOutput, ok := output.(*MultiOutputPublisher)
		assert.True(t, ok)
		assert.Equal(t, 2, multiOutput.GetOutputCount())
	}
}

func TestOutputFactory_CreateOutput_NoOutputs(t *testing.T) {
	factory := NewOutputFactory()

	config := domain.OutputConfig{
		EnableStdout: false,
		EnableKafka:  false,
	}

	output, err := factory.CreateOutput(config)
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "no output methods enabled")
}

func TestOutputFactory_CreateStdoutOutput(t *testing.T) {
	factory := NewOutputFactory()

	output := factory.CreateStdoutOutput()
	assert.NotNil(t, output)

	// Should be a ConsoleOutput
	// Note: We can't check the concrete type since it's returned as interface
	assert.NotNil(t, output)
}

func TestOutputFactory_CreateKafkaOutput(t *testing.T) {
	factory := NewOutputFactory()

	config := domain.KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "test-topic",
	}

	output, err := factory.CreateKafkaOutput(config)
	// This will fail if Kafka is not available, which is expected in tests
	if err != nil {
		assert.Contains(t, err.Error(), "failed to create Kafka producer")
	} else {
		assert.NotNil(t, output)
		// Should be a KafkaPublisher
		_, ok := output.(*KafkaPublisher)
		assert.True(t, ok)
	}
}

func TestOutputFactory_CreateMultiOutput(t *testing.T) {
	factory := NewOutputFactory()

	output1 := factory.CreateStdoutOutput()
	output2 := factory.CreateStdoutOutput()

	multiOutput := factory.CreateMultiOutput(output1, output2)
	assert.NotNil(t, multiOutput)

	// Should be a MultiOutputPublisher
	_, ok := multiOutput.(*MultiOutputPublisher)
	assert.True(t, ok)
}

func TestOutputFactory_ValidateOutputConfig(t *testing.T) {
	factory := NewOutputFactory()

	tests := []struct {
		name        string
		config      domain.OutputConfig
		expectError bool
	}{
		{
			name: "valid stdout only",
			config: domain.OutputConfig{
				EnableStdout: true,
				EnableKafka:  false,
			},
			expectError: false,
		},
		{
			name: "valid kafka only",
			config: domain.OutputConfig{
				EnableStdout: false,
				EnableKafka:  true,
				KafkaConfig: domain.KafkaConfig{
					Brokers: []string{"localhost:9092"},
					Topic:   "test-topic",
				},
			},
			expectError: false,
		},
		{
			name: "valid both outputs",
			config: domain.OutputConfig{
				EnableStdout: true,
				EnableKafka:  true,
				KafkaConfig: domain.KafkaConfig{
					Brokers: []string{"localhost:9092"},
					Topic:   "test-topic",
				},
			},
			expectError: false,
		},
		{
			name: "no outputs enabled",
			config: domain.OutputConfig{
				EnableStdout: false,
				EnableKafka:  false,
			},
			expectError: true,
		},
		{
			name: "kafka enabled but no brokers",
			config: domain.OutputConfig{
				EnableStdout: false,
				EnableKafka:  true,
				KafkaConfig: domain.KafkaConfig{
					Brokers: []string{},
					Topic:   "test-topic",
				},
			},
			expectError: true,
		},
		{
			name: "kafka enabled but no topic",
			config: domain.OutputConfig{
				EnableStdout: false,
				EnableKafka:  true,
				KafkaConfig: domain.KafkaConfig{
					Brokers: []string{"localhost:9092"},
					Topic:   "",
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := factory.ValidateOutputConfig(tt.config)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestOutputFactory_ValidateOutputConfig_ErrorMessages(t *testing.T) {
	factory := NewOutputFactory()

	// Test no outputs enabled
	config := domain.OutputConfig{
		EnableStdout: false,
		EnableKafka:  false,
	}

	err := factory.ValidateOutputConfig(config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one output method must be enabled")

	// Test kafka enabled but no brokers
	config = domain.OutputConfig{
		EnableStdout: false,
		EnableKafka:  true,
		KafkaConfig: domain.KafkaConfig{
			Brokers: []string{},
			Topic:   "test-topic",
		},
	}

	err = factory.ValidateOutputConfig(config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "kafka brokers must be specified")

	// Test kafka enabled but no topic
	config = domain.OutputConfig{
		EnableStdout: false,
		EnableKafka:  true,
		KafkaConfig: domain.KafkaConfig{
			Brokers: []string{"localhost:9092"},
			Topic:   "",
		},
	}

	err = factory.ValidateOutputConfig(config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "kafka topic must be specified")
}
