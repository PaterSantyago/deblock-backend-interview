package application

import (
	"context"
	"fmt"
	"sync"
	"time"

	"deblock-backend-interview/internal/domain"
)

// TransactionLoadBalancer distributes transaction processing across multiple processors
type TransactionLoadBalancer struct {
	actorSystem domain.ActorSystem
	eventBus    domain.EventBus
	config      domain.EthereumConfig

	// Processor management
	processors     []domain.ActorRef
	processorCount int
	currentIndex   int

	// State
	isRunning bool
	startTime time.Time

	// Concurrency control
	mu     sync.RWMutex
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	// Communication channels
	blockChan <-chan *domain.Block
	errorChan chan *domain.ErrorEvent
}

// NewTransactionLoadBalancer creates a new transaction load balancer
func NewTransactionLoadBalancer(
	actorSystem domain.ActorSystem,
	eventBus domain.EventBus,
	config domain.EthereumConfig,
	blockChan <-chan *domain.Block,
) *TransactionLoadBalancer {
	return &TransactionLoadBalancer{
		actorSystem:    actorSystem,
		eventBus:       eventBus,
		config:         config,
		blockChan:      blockChan,
		processorCount: config.Concurrency,
		processors:     make([]domain.ActorRef, 0),
		errorChan:      make(chan *domain.ErrorEvent, 100),
	}
}

// Receive handles incoming messages
func (tlb *TransactionLoadBalancer) Receive(ctx context.Context, msg domain.Message) error {
	switch m := msg.(type) {
	case *StartLoadBalancerMessage:
		return tlb.handleStartLoadBalancer(ctx, m)
	case *StopLoadBalancerMessage:
		return tlb.handleStopLoadBalancer(ctx, m)
	case *ScaleProcessorsMessage:
		return tlb.handleScaleProcessors(ctx, m)
	case *GetLoadBalancerStatusMessage:
		return tlb.handleGetLoadBalancerStatus(ctx, m)
	default:
		return nil
	}
}

// PreStart is called before the actor starts
func (tlb *TransactionLoadBalancer) PreStart(ctx context.Context) error {
	return nil
}

// PostStop is called after the actor stops
func (tlb *TransactionLoadBalancer) PostStop(ctx context.Context) error {
	tlb.mu.Lock()
	defer tlb.mu.Unlock()

	tlb.isRunning = false
	if tlb.cancel != nil {
		tlb.cancel()
	}

	// Wait for goroutines to finish
	tlb.wg.Wait()

	// Close channels
	close(tlb.errorChan)

	return nil
}

// GetErrorChannel returns the channel for receiving errors
func (tlb *TransactionLoadBalancer) GetErrorChannel() <-chan *domain.ErrorEvent {
	return tlb.errorChan
}

// handleStartLoadBalancer starts the load balancer
func (tlb *TransactionLoadBalancer) handleStartLoadBalancer(ctx context.Context, msg *StartLoadBalancerMessage) error {
	tlb.mu.Lock()
	defer tlb.mu.Unlock()

	if tlb.isRunning {
		return fmt.Errorf("load balancer is already running")
	}

	tlb.isRunning = true
	tlb.startTime = time.Now()
	tlb.ctx, tlb.cancel = context.WithCancel(ctx)

	// Create transaction processors
	if err := tlb.createProcessors(); err != nil {
		tlb.isRunning = false
		return fmt.Errorf("failed to create processors: %w", err)
	}

	// Debug: check if processors were created
	if len(tlb.processors) == 0 {
		return fmt.Errorf("no processors were created")
	}

	// Start load balancing
	tlb.wg.Add(1)
	go tlb.balanceLoad()

	return nil
}

// handleStopLoadBalancer stops the load balancer
func (tlb *TransactionLoadBalancer) handleStopLoadBalancer(ctx context.Context, msg *StopLoadBalancerMessage) error {
	tlb.mu.Lock()
	defer tlb.mu.Unlock()

	if !tlb.isRunning {
		return nil
	}

	tlb.isRunning = false
	if tlb.cancel != nil {
		tlb.cancel()
	}

	// Stop all processors
	tlb.stopProcessors()

	return nil
}

// handleScaleProcessors scales the number of processors
func (tlb *TransactionLoadBalancer) handleScaleProcessors(ctx context.Context, msg *ScaleProcessorsMessage) error {
	tlb.mu.Lock()
	defer tlb.mu.Unlock()

	if msg.Count <= 0 {
		return fmt.Errorf("invalid processor count: %d", msg.Count)
	}

	// Stop existing processors
	tlb.stopProcessors()

	// Update processor count
	tlb.processorCount = msg.Count

	// Create new processors
	if err := tlb.createProcessors(); err != nil {
		return fmt.Errorf("failed to create processors: %w", err)
	}

	return nil
}

// handleGetLoadBalancerStatus returns the load balancer status
func (tlb *TransactionLoadBalancer) handleGetLoadBalancerStatus(ctx context.Context, msg *GetLoadBalancerStatusMessage) error {
	tlb.mu.RLock()
	defer tlb.mu.RUnlock()

	status := &LoadBalancerStatus{
		IsRunning:      tlb.isRunning,
		ProcessorCount: tlb.processorCount,
		CurrentIndex:   tlb.currentIndex,
		StartTime:      tlb.startTime,
		Uptime:         time.Since(tlb.startTime).Seconds(),
	}

	msg.ResponseChan <- status
	return nil
}

// createProcessors creates the required number of transaction processors
func (tlb *TransactionLoadBalancer) createProcessors() error {
	tlb.processors = make([]domain.ActorRef, 0, tlb.processorCount)

	for i := 0; i < tlb.processorCount; i++ {
		// Create a mock address monitor for each processor
		// In a real implementation, this would be shared or properly managed
		addressMonitor := &MockAddressMonitor{}

		// Create transaction processor actor
		processorActor := NewTransactionProcessorActor(
			addressMonitor,
			nil, // Transaction output will be handled by output handler
			tlb.eventBus,
			tlb.blockChan,
		)

		// Spawn processor actor
		processorRef, err := tlb.actorSystem.Spawn(tlb.ctx, fmt.Sprintf("transaction-processor-%d", i), processorActor)
		if err != nil {
			return fmt.Errorf("failed to spawn processor %d: %w", i, err)
		}

		tlb.processors = append(tlb.processors, processorRef)
	}

	return nil
}

// stopProcessors stops all processors
func (tlb *TransactionLoadBalancer) stopProcessors() {
	if tlb.processors == nil {
		return
	}

	ctx := tlb.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	for _, processor := range tlb.processors {
		processor.Tell(ctx, &StopProcessingMessage{})
	}
	tlb.processors = nil
}

// balanceLoad distributes blocks across processors using round-robin
func (tlb *TransactionLoadBalancer) balanceLoad() {
	defer tlb.wg.Done()

	for {
		select {
		case <-tlb.ctx.Done():
			return
		case block, ok := <-tlb.blockChan:
			if !ok {
				return
			}

			// Select next processor using round-robin
			tlb.mu.Lock()
			processor := tlb.processors[tlb.currentIndex]
			tlb.currentIndex = (tlb.currentIndex + 1) % len(tlb.processors)
			tlb.mu.Unlock()

			// Send block to selected processor
			if err := processor.Tell(tlb.ctx, &ProcessBlockMessage{Block: block}); err != nil {
				tlb.handleError(fmt.Errorf("failed to send block to processor: %w", err))
			}
		}
	}
}

// handleError handles load balancer errors
func (tlb *TransactionLoadBalancer) handleError(err error) {
	errorEvent := &domain.ErrorEvent{
		Type:      "load_balancer_error",
		Error:     err.Error(),
		Component: "transaction_load_balancer",
		Timestamp: time.Now().Unix(),
	}

	select {
	case tlb.errorChan <- errorEvent:
	case <-tlb.ctx.Done():
		return
	default:
		// Error channel is full, skip
	}
}

// Message types for load balancer
type StartLoadBalancerMessage struct{}

type StopLoadBalancerMessage struct{}

type ScaleProcessorsMessage struct {
	Count int
}

type GetLoadBalancerStatusMessage struct {
	ResponseChan chan *LoadBalancerStatus
}

// LoadBalancerStatus represents the status of the load balancer
type LoadBalancerStatus struct {
	IsRunning      bool      `json:"is_running"`
	ProcessorCount int       `json:"processor_count"`
	CurrentIndex   int       `json:"current_index"`
	StartTime      time.Time `json:"start_time"`
	Uptime         float64   `json:"uptime_seconds"`
}

// MockAddressMonitor is a mock implementation for testing
