package circuitbreaker

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"
)

// Manager manages multiple circuit breakers
type Manager struct {
	mu       sync.RWMutex
	breakers map[string]*Breaker
	config   *GlobalConfig
}

// GlobalConfig holds global configuration for all circuit breakers
type GlobalConfig struct {
	Enabled             bool          `json:"enabled"`
	DefaultMaxFailures  int           `json:"default_max_failures"`
	DefaultTimeout      time.Duration `json:"default_timeout"`
	DefaultResetTimeout time.Duration `json:"default_reset_timeout"`
	EnableLogging       bool          `json:"enable_logging"`
}

// DefaultGlobalConfig returns default global configuration
func DefaultGlobalConfig() *GlobalConfig {
	return &GlobalConfig{
		Enabled:             true,
		DefaultMaxFailures:  5,
		DefaultTimeout:      10 * time.Second,
		DefaultResetTimeout: 30 * time.Second,
		EnableLogging:       true,
	}
}

// LoadGlobalConfigFromEnv loads configuration from environment variables
func LoadGlobalConfigFromEnv() *GlobalConfig {
	config := DefaultGlobalConfig()

	// CIRCUIT_BREAKER_ENABLED
	if enabled := os.Getenv("CIRCUIT_BREAKER_ENABLED"); enabled != "" {
		if val, err := strconv.ParseBool(enabled); err == nil {
			config.Enabled = val
		}
	}

	// CIRCUIT_BREAKER_MAX_FAILURES
	if maxFailures := os.Getenv("CIRCUIT_BREAKER_MAX_FAILURES"); maxFailures != "" {
		if val, err := strconv.Atoi(maxFailures); err == nil && val > 0 {
			config.DefaultMaxFailures = val
		}
	}

	// CIRCUIT_BREAKER_TIMEOUT
	if timeout := os.Getenv("CIRCUIT_BREAKER_TIMEOUT"); timeout != "" {
		if val, err := time.ParseDuration(timeout); err == nil {
			config.DefaultTimeout = val
		}
	}

	// CIRCUIT_BREAKER_RESET_TIMEOUT
	if resetTimeout := os.Getenv("CIRCUIT_BREAKER_RESET_TIMEOUT"); resetTimeout != "" {
		if val, err := time.ParseDuration(resetTimeout); err == nil {
			config.DefaultResetTimeout = val
		}
	}

	// CIRCUIT_BREAKER_LOGGING
	if logging := os.Getenv("CIRCUIT_BREAKER_LOGGING"); logging != "" {
		if val, err := strconv.ParseBool(logging); err == nil {
			config.EnableLogging = val
		}
	}

	return config
}

var (
	globalManager *Manager
	once          sync.Once
)

// GetManager returns the global circuit breaker manager
func GetManager() *Manager {
	once.Do(func() {
		globalManager = NewManager(LoadGlobalConfigFromEnv())
	})
	return globalManager
}

// NewManager creates a new circuit breaker manager
func NewManager(config *GlobalConfig) *Manager {
	if config == nil {
		config = DefaultGlobalConfig()
	}

	return &Manager{
		breakers: make(map[string]*Breaker),
		config:   config,
	}
}

// GetBreaker returns a circuit breaker for the given name, creating it if necessary
func (m *Manager) GetBreaker(name string) *Breaker {
	// If circuit breakers are disabled, return a no-op breaker
	if !m.config.Enabled {
		return newNoOpBreaker(name)
	}

	m.mu.RLock()
	if breaker, exists := m.breakers[name]; exists {
		m.mu.RUnlock()
		return breaker
	}
	m.mu.RUnlock()

	// Create new breaker
	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check after acquiring write lock
	if breaker, exists := m.breakers[name]; exists {
		return breaker
	}

	// Create configuration for this breaker
	config := &Config{
		Name:            name,
		MaxFailures:     m.config.DefaultMaxFailures,
		Timeout:         m.config.DefaultTimeout,
		ResetTimeout:    m.config.DefaultResetTimeout,
		MaxTestRequests: 3,
		OnStateChange:   m.createStateChangeCallback(),
	}

	breaker := New(config)
	m.breakers[name] = breaker
	return breaker
}

// GetBreakerWithConfig returns a circuit breaker with custom configuration
func (m *Manager) GetBreakerWithConfig(name string, config *Config) *Breaker {
	// If circuit breakers are disabled, return a no-op breaker
	if !m.config.Enabled {
		return newNoOpBreaker(name)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Always create with custom config (don't reuse existing)
	config.Name = name
	if config.OnStateChange == nil {
		config.OnStateChange = m.createStateChangeCallback()
	}

	breaker := New(config)
	m.breakers[name] = breaker
	return breaker
}

// GetAllMetrics returns metrics for all circuit breakers
func (m *Manager) GetAllMetrics() map[string]Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	metrics := make(map[string]Metrics)
	for name, breaker := range m.breakers {
		metrics[name] = breaker.GetMetrics()
	}
	return metrics
}

// createStateChangeCallback creates a callback for state changes
func (m *Manager) createStateChangeCallback() func(string, State, State) {
	if !m.config.EnableLogging {
		return nil
	}

	return func(name string, from, to State) {
		// Simple logging - in a real implementation you might want to use
		// a proper logger or metrics system
		fmt.Printf("Circuit breaker '%s' state changed: %s -> %s\n", name, from, to)
	}
}

// NoOpBreaker is a circuit breaker that does nothing (when disabled)
type NoOpBreaker struct {
	name string
}

// newNoOpBreaker creates a no-op circuit breaker
func newNoOpBreaker(name string) *Breaker {
	// Return a special breaker that always allows calls
	config := &Config{
		Name:            name,
		MaxFailures:     1000000,             // Very high threshold
		Timeout:         1 * time.Nanosecond, // Very short timeout
		ResetTimeout:    1 * time.Nanosecond,
		MaxTestRequests: 1,
		OnStateChange:   nil, // No callbacks
	}
	return New(config)
}

// Convenience functions for global manager

// Get returns a circuit breaker from the global manager
func Get(name string) *Breaker {
	return GetManager().GetBreaker(name)
}

// GetWithConfig returns a circuit breaker with custom configuration from the global manager
func GetWithConfig(name string, config *Config) *Breaker {
	return GetManager().GetBreakerWithConfig(name, config)
}

// GetAllMetrics returns all metrics from the global manager
func GetAllMetrics() map[string]Metrics {
	return GetManager().GetAllMetrics()
}

// IsEnabled returns whether circuit breakers are enabled globally
func IsEnabled() bool {
	return GetManager().config.Enabled
}
