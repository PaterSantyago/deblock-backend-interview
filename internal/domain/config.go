package domain

// EthereumConfig represents configuration for Ethereum service.
type EthereumConfig struct {
	RPCURL          string       `json:"rpc_url"`
	RPCKey          string       `json:"rpc_key,omitempty"`
	StartBlock      uint64       `json:"start_block,omitempty"`
	BatchSize       int          `json:"batch_size"`
	Concurrency     int          `json:"concurrency"`
	RetryAttempts   int          `json:"retry_attempts"`
	RetryDelay      int          `json:"retry_delay_ms"`
	BlockDelay      int          `json:"block_delay_ms"`
	MaxBlockRange   uint64       `json:"max_block_range"`
	EnableWebSocket bool         `json:"enable_websocket"`
	OutputConfig    OutputConfig `json:"output_config"`
}

// OutputConfig represents configuration for transaction output.
type OutputConfig struct {
	EnableStdout bool        `json:"enable_stdout"`
	EnableKafka  bool        `json:"enable_kafka"`
	KafkaConfig  KafkaConfig `json:"kafka_config"`
}

// KafkaConfig represents configuration for Kafka.
type KafkaConfig struct {
	Brokers      []string `json:"brokers"`
	Topic        string   `json:"topic"`
	ClientID     string   `json:"client_id"`
	Compression  string   `json:"compression"`
	RetryMax     int      `json:"retry_max"`
	RetryBackoff int      `json:"retry_backoff_ms"`
	RequiredAcks int      `json:"required_acks"`
	Timeout      int      `json:"timeout_ms"`
}
