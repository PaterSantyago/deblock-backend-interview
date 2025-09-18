package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"deblock-backend-interview/internal/application"
	"deblock-backend-interview/internal/domain"
	"deblock-backend-interview/internal/infrastructure"
)

func main() {
	// Parse command line flags
	configFile := flag.String("config", "config.json", "Path to configuration file")
	addressesFile := flag.String("addresses", "addresses.json", "Path to addresses file")
	flag.Parse()

	// Load configuration
	config, err := loadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Load addresses
	addresses, err := loadAddresses(*addressesFile)
	if err != nil {
		log.Fatalf("Failed to load addresses: %v", err)
	}

	// Create actor system
	actorSystem := application.NewActorSystem("ethereum-monitor")
	ctx := context.Background()

	err = actorSystem.Start(ctx)
	if err != nil {
		log.Fatalf("Failed to start actor system: %v", err)
	}
	defer func() {
		log.Println("Stopping actor system...")
		actorSystem.Stop(ctx)
		log.Println("Actor system stopped")
	}()

	// Create Ethereum client
	ethereumClient := infrastructure.NewEthereumClient(config)

	// Create address monitor actor
	addressMonitorActor := application.NewAddressMonitorActor()
	addressMonitorRef, err := actorSystem.Spawn(ctx, "address-monitor", addressMonitorActor)
	if err != nil {
		log.Fatalf("Failed to spawn address monitor actor: %v", err)
	}

	// Create address monitor
	addressMonitor := application.NewAddressMonitor(addressMonitorRef)

	// Create event bus
	eventBus := application.NewEventBus()

	// Create data directory for persistence
	dataDir := "data"
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	// Try to create MongoDB configuration
	var mongoConfig *infrastructure.MongoDBConfig
	if os.Getenv("MONGODB_URI") != "" {
		mongoConfig = &infrastructure.MongoDBConfig{
			URI:            os.Getenv("MONGODB_URI"),
			Database:       os.Getenv("MONGODB_DATABASE"),
			Collection:     os.Getenv("MONGODB_COLLECTION"),
			ConnectTimeout: 10 * time.Second,
			QueryTimeout:   5 * time.Second,
		}

		// Set defaults if not provided
		if mongoConfig.Database == "" {
			mongoConfig.Database = "ethereum_monitor"
		}
		if mongoConfig.Collection == "" {
			mongoConfig.Collection = "block_states"
		}

		log.Println("Using MongoDB for persistence")
	} else {
		log.Println("Using file-based persistence (set MONGODB_URI to use MongoDB)")
	}

	// Create Ethereum service with output factory
	ethereumService, err := application.NewEthereumServiceWithOutputFactory(
		actorSystem,
		ethereumClient,
		addressMonitor,
		eventBus,
		config,
		dataDir,
		mongoConfig,
	)
	if err != nil {
		log.Fatalf("Failed to create Ethereum service: %v", err)
	}

	// Start the service
	log.Println("Starting Ethereum monitoring service...")
	err = ethereumService.Start(ctx)
	if err != nil {
		log.Fatalf("Failed to start Ethereum service: %v", err)
	}

	// Add addresses to monitor
	err = ethereumService.AddAddresses(ctx, addresses)
	if err != nil {
		log.Fatalf("Failed to add addresses: %v", err)
	}

	log.Printf("Added %d addresses to monitor", len(addresses))

	// Set up graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start status monitoring
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				status, err := ethereumService.GetStatus(ctx)
				if err != nil {
					log.Printf("Failed to get service status: %v", err)
					continue
				}

				log.Printf("Service Status: Running=%v, Blocks=%d, Txs=%d, Filtered=%d, Errors=%d, Uptime=%ds",
					status.IsRunning,
					status.ProcessedBlocks,
					status.ProcessedTxs,
					status.FilteredTxs,
					status.ErrorCount,
					status.Uptime,
				)

				// Get detailed metrics
				metrics, err := ethereumService.GetMetrics(ctx)
				if err == nil {
					log.Printf("Detailed Metrics: Fetcher=%v, Processor=%v, Output=%v",
						metrics.FetcherStatus != nil,
						metrics.ProcessorStatus != nil,
						metrics.OutputStatus != nil,
					)
				}
			case <-sigChan:
				return
			}
		}
	}()

	// Wait for shutdown signal
	<-sigChan
	log.Println("Shutdown signal received")

	// Stop the service
	log.Println("Stopping Ethereum service...")
	err = ethereumService.Stop(ctx)
	if err != nil {
		log.Printf("Failed to stop Ethereum service: %v", err)
	} else {
		log.Println("Ethereum service stopped")
	}

	// Get final status
	status, err := ethereumService.GetStatus(ctx)
	if err == nil {
		log.Printf("Final Status: Blocks=%d, Txs=%d, Filtered=%d, Errors=%d, Uptime=%ds",
			status.ProcessedBlocks,
			status.ProcessedTxs,
			status.FilteredTxs,
			status.ErrorCount,
			status.Uptime,
		)
	}
}

// loadConfig loads configuration from file
func loadConfig(filename string) (domain.EthereumConfig, error) {
	var config domain.EthereumConfig

	file, err := os.Open(filename)
	if err != nil {
		return config, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&config)
	if err != nil {
		return config, err
	}

	return config, nil
}

// loadAddresses loads addresses from file
func loadAddresses(filename string) ([]domain.AddressMapping, error) {
	var addresses []domain.AddressMapping

	file, err := os.Open(filename)
	if err != nil {
		return addresses, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&addresses)
	if err != nil {
		return addresses, err
	}

	return addresses, nil
}
