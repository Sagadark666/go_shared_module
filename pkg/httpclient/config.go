package httpclient

import (
	"crypto/tls"
	"os"
	"github.com/Sagadark666/go_shared_module/pkg/logging"
	"strconv"
	"time"
)

// Config configuración del cliente HTTP
type Config struct {
	Timeout             time.Duration `json:"timeout" default:"30s"`
	DialTimeout         time.Duration `json:"dial_timeout" default:"5s"`
	TLSHandshakeTimeout time.Duration `json:"tls_handshake_timeout" default:"5s"`
	IdleConnTimeout     time.Duration `json:"idle_conn_timeout" default:"90s"`
	MaxIdleConns        int           `json:"max_idle_conns" default:"100"`
	MaxIdleConnsPerHost int           `json:"max_idle_conns_per_host" default:"10"`
	// RetryCount is the number of additional attempts; negative values disable retries.
	RetryCount       int           `json:"retry_count" default:"3"`
	RetryWaitMin     time.Duration `json:"retry_wait_min" default:"500ms"`
	RetryWaitMax     time.Duration `json:"retry_wait_max" default:"2s"`
	RetryMaxWaitTime time.Duration `json:"retry_max_wait_time" default:"0"` // 0 = no extra cap; RetryWaitMax still applies
	TLSConfig        *tls.Config   `json:"-"`

	// Circuit breaker configuration (optional)
	CircuitBreakerEnabled     bool          `json:"circuit_breaker_enabled" default:"true"`
	CircuitBreakerMaxFailures int           `json:"circuit_breaker_max_failures" default:"5"`
	CircuitBreakerTimeout     time.Duration `json:"circuit_breaker_timeout" default:"10s"`

	//  Logging configuration (opcional)
	Logger                      *logging.Logger `json:"-"`
	ServiceName                 string          `json:"service_name"`
	ComponentName               string          `json:"component_name"`
	EnableRequestLogging        bool            `json:"enable_request_logging"`      // Log de requests exitosos
	EnableErrorLogging          bool            `json:"enable_error_logging"`        // Log de errores (recomendado)
	EnableRetryLogging          bool            `json:"enable_retry_logging"`        // Log de reintentos
	EnableCircuitBreakerLogging bool            `json:"enable_cb_logging"`           // Log de circuit breaker
	EnableSlowRequestLogging    bool            `json:"enable_slow_request_logging"` // Log de requests lentos
	SlowRequestThreshold        time.Duration   `json:"slow_request_threshold"`      // Umbral para requests lentos
}

// DefaultConfig retorna una configuración por defecto segura
func DefaultConfig() *Config {
	return &Config{
		Timeout:             30 * time.Second,
		DialTimeout:         5 * time.Second,
		TLSHandshakeTimeout: 5 * time.Second,
		IdleConnTimeout:     90 * time.Second,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		RetryCount:          3,
		RetryWaitMin:        500 * time.Millisecond,
		RetryWaitMax:        2 * time.Second,
		RetryMaxWaitTime:    0,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},

		// Circuit breaker defaults
		CircuitBreakerEnabled:     true,
		CircuitBreakerMaxFailures: 5,
		CircuitBreakerTimeout:     10 * time.Second,

		//  Logging defaults por variables de entorno
		ServiceName:                 getEnv("SERVICE_NAME", "unknown"),
		ComponentName:               "http-client",
		EnableRequestLogging:        getEnv("HTTP_ENABLE_REQUEST_LOGGING", "false") == "true",
		EnableErrorLogging:          getEnv("HTTP_ENABLE_ERROR_LOGGING", "true") == "true",
		EnableRetryLogging:          getEnv("HTTP_ENABLE_RETRY_LOGGING", "true") == "true",
		EnableCircuitBreakerLogging: getEnv("HTTP_ENABLE_CB_LOGGING", "true") == "true",
		EnableSlowRequestLogging:    getEnv("HTTP_ENABLE_SLOW_REQUEST_LOGGING", "true") == "true",
		SlowRequestThreshold:        getDuration("HTTP_SLOW_REQUEST_THRESHOLD", 2*time.Second),
	}
}

//  Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
