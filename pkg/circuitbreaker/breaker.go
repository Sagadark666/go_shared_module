package circuitbreaker

import (
	"context"
	"errors"
	"sync"
	"time"
)

// State representa el estado del circuit breaker
type State int

const (
	// StateClosed - Normal operation, calls are allowed
	StateClosed State = iota
	// StateOpen - Circuit is open, calls fail fast
	StateOpen
	// StateHalfOpen - Testing if service recovered
	StateHalfOpen
)

// String returns the string representation of the state
func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// Config holds the configuration for circuit breaker
type Config struct {
	// Name for logging and metrics
	Name string
	// MaxFailures before opening the circuit
	MaxFailures int
	// Timeout before moving from Open to Half-Open
	Timeout time.Duration
	// ResetTimeout before resetting failure count in Closed state
	ResetTimeout time.Duration
	// MaxTestRequests in Half-Open state before closing
	MaxTestRequests int
	// OnStateChange callback when state changes
	OnStateChange func(name string, from State, to State)
}

// DefaultConfig returns a sensible default configuration
func DefaultConfig(name string) *Config {
	return &Config{
		Name:            name,
		MaxFailures:     5,
		Timeout:         10 * time.Second,
		ResetTimeout:    30 * time.Second,
		MaxTestRequests: 3,
		OnStateChange:   nil,
	}
}

// Breaker implements the circuit breaker pattern
type Breaker struct {
	mu              sync.RWMutex
	config          *Config
	state           State
	failureCount    int
	successCount    int
	lastFailureTime time.Time
	lastSuccessTime time.Time
	nextRetryTime   time.Time
}

// New creates a new circuit breaker with the given configuration
func New(config *Config) *Breaker {
	if config == nil {
		config = DefaultConfig("default")
	}

	// Set defaults for zero values
	if config.MaxFailures <= 0 {
		config.MaxFailures = 5
	}
	if config.Timeout <= 0 {
		config.Timeout = 10 * time.Second
	}
	if config.ResetTimeout <= 0 {
		config.ResetTimeout = 30 * time.Second
	}
	if config.MaxTestRequests <= 0 {
		config.MaxTestRequests = 3
	}

	return &Breaker{
		config: config,
		state:  StateClosed,
	}
}

// Execute executes the given function with circuit breaker protection
func (b *Breaker) Execute(fn func() (interface{}, error)) (interface{}, error) {
	// Check if we can execute
	if err := b.beforeRequest(); err != nil {
		return nil, err
	}

	// Execute the function
	result, err := fn()

	// Record the result
	b.afterRequest(err == nil)

	return result, err
}

// ExecuteContext executes the given function with context and circuit breaker protection
func (b *Breaker) ExecuteContext(ctx context.Context, fn func(ctx context.Context) (interface{}, error)) (interface{}, error) {
	// Check if context is already cancelled
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Check if we can execute
	if err := b.beforeRequest(); err != nil {
		return nil, err
	}

	// Execute the function
	result, err := fn(ctx)

	// Record the result
	b.afterRequest(err == nil)

	return result, err
}

// beforeRequest checks if the request can proceed
func (b *Breaker) beforeRequest() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()

	switch b.state {
	case StateClosed:
		// Reset failure count if reset timeout has passed
		if b.lastFailureTime.Add(b.config.ResetTimeout).Before(now) {
			b.failureCount = 0
		}
		return nil

	case StateOpen:
		// Check if we should move to half-open
		if b.nextRetryTime.Before(now) {
			b.setState(StateHalfOpen)
			return nil
		}
		return ErrCircuitOpen

	case StateHalfOpen:
		// Allow limited requests in half-open state
		return nil

	default:
		return ErrUnknownState
	}
}

// afterRequest records the result of the request
func (b *Breaker) afterRequest(success bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()

	if success {
		b.successCount++
		b.lastSuccessTime = now

		switch b.state {
		case StateClosed:
			// Reset failure count on success
			b.failureCount = 0

		case StateHalfOpen:
			// If we have enough successful test requests, close the circuit
			if b.successCount >= b.config.MaxTestRequests {
				b.setState(StateClosed)
				b.reset()
			}
		}
	} else {
		b.failureCount++
		b.lastFailureTime = now

		switch b.state {
		case StateClosed:
			// Open circuit if failure threshold reached
			if b.failureCount >= b.config.MaxFailures {
				b.setState(StateOpen)
				b.nextRetryTime = now.Add(b.config.Timeout)
			}

		case StateHalfOpen:
			// Go back to open on any failure in half-open state
			b.setState(StateOpen)
			b.nextRetryTime = now.Add(b.config.Timeout)
		}
	}
}

// setState changes the circuit breaker state and calls the callback
func (b *Breaker) setState(newState State) {
	if b.state == newState {
		return
	}

	oldState := b.state
	b.state = newState

	// Call state change callback if provided
	if b.config.OnStateChange != nil {
		// Call callback without holding the lock to avoid deadlocks
		go b.config.OnStateChange(b.config.Name, oldState, newState)
	}
}

// reset resets counters
func (b *Breaker) reset() {
	b.failureCount = 0
	b.successCount = 0
}

// GetState returns the current state of the circuit breaker
func (b *Breaker) GetState() State {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.state
}

// GetMetrics returns the current metrics of the circuit breaker
func (b *Breaker) GetMetrics() Metrics {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return Metrics{
		Name:            b.config.Name,
		State:           b.state,
		FailureCount:    b.failureCount,
		SuccessCount:    b.successCount,
		LastFailureTime: b.lastFailureTime,
		LastSuccessTime: b.lastSuccessTime,
		NextRetryTime:   b.nextRetryTime,
	}
}

// Metrics holds the circuit breaker metrics
type Metrics struct {
	Name            string    `json:"name"`
	State           State     `json:"state"`
	FailureCount    int       `json:"failure_count"`
	SuccessCount    int       `json:"success_count"`
	LastFailureTime time.Time `json:"last_failure_time"`
	LastSuccessTime time.Time `json:"last_success_time"`
	NextRetryTime   time.Time `json:"next_retry_time"`
}

// Errors
var (
	ErrCircuitOpen  = errors.New("circuit breaker is open")
	ErrUnknownState = errors.New("circuit breaker is in unknown state")
)

// IsCircuitOpenError checks if an error is due to circuit breaker being open
func IsCircuitOpenError(err error) bool {
	return errors.Is(err, ErrCircuitOpen)
}
