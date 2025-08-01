package config

import (
	"fmt"
	"strconv"
	"time"
)

// ✅ ConfigLoader interface para extensibilidad
type ConfigLoader interface {
	LoadBase() (*BaseConfig, error)
	Validate(config interface{}) error
}

// ✅ DefaultConfigLoader implementación estándar
type DefaultConfigLoader struct{}

func NewDefaultConfigLoader() *DefaultConfigLoader {
	return &DefaultConfigLoader{}
}

// ✅ LoadBase carga la configuración base común
func (l *DefaultConfigLoader) LoadBase() (*BaseConfig, error) {
	cfg := &BaseConfig{
		Environment: getEnv("ENVIRONMENT", "development"),
		Port:        getEnv("PORT", "8080"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		ServiceName: getEnv("SERVICE_NAME", "generalService"),

		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 1433),
			Name:     getEnv("DB_NAME", "orchestrator_db"),
			User:     getEnv("DB_USER", "sa"),
			Password: getEnv("DB_PASSWORD", ""),
		},

		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Address:  getEnv("REDIS_HOST", "localhost") + ":" + strconv.Itoa(getEnvInt("REDIS_PORT", 6379)),
			Password: getEnv("REDIS_PASSWORD", ""),
			Database: getEnvInt("REDIS_DB", 0),
			PoolSize: getEnvInt("REDIS_POOL_SIZE", 1000),
		},

		Queue: QueueConfig{
			Host:     getEnv("QUEUE_HOST", "localhost"),
			Port:     getEnvInt("QUEUE_PORT", 5672),
			User:     getEnv("QUEUE_USER", "guest"),
			Password: getEnv("QUEUE_PASSWORD", "guest"),
		},

		Resolution: ResolutionConfig{
			FactoryInterval: time.Duration(getEnvInt("RESOLUTION_FACTORY_INTERVAL_SECONDS", 5)) * time.Second,
			BatchSize:       getEnvInt("RESOLUTION_BATCH_SIZE", 10),
			MaxRetries:      getEnvInt("RESOLUTION_MAX_RETRIES", 3),
			TimeoutSeconds:  getEnvInt("RESOLUTION_TIMEOUT_SECONDS", 30),
		},

		HTTPClient: HTTPClientConfig{
			RequestTimeout: time.Duration(GetEnvInt("HTTP_REQUEST_TIMEOUT_SECONDS", 30)) * time.Second,
			MaxRetries:     GetEnvInt("HTTP_MAX_RETRIES", 3),
			RetryWaitMin:   time.Duration(GetEnvInt("HTTP_RETRY_WAIT_MIN_SECONDS", 1)) * time.Second,
			RetryWaitMax:   time.Duration(GetEnvInt("HTTP_RETRY_WAIT_MAX_SECONDS", 5)) * time.Second,

			CircuitBreakerEnabled:     GetEnvBool("HTTP_CIRCUIT_BREAKER_ENABLED", true),
			CircuitBreakerMaxFailures: GetEnvInt("HTTP_CIRCUIT_BREAKER_MAX_FAILURES", 5),
			CircuitBreakerTimeout:     time.Duration(GetEnvInt("HTTP_CIRCUIT_BREAKER_TIMEOUT_SECONDS", 10)) * time.Second,

			MaxIdleConns:        GetEnvInt("HTTP_MAX_IDLE_CONNS", 20),
			MaxIdleConnsPerHost: GetEnvInt("HTTP_MAX_IDLE_CONNS_PER_HOST", 5),
			DialTimeout:         time.Duration(GetEnvInt("HTTP_DIAL_TIMEOUT_SECONDS", 5)) * time.Second,
			TLSHandshakeTimeout: time.Duration(GetEnvInt("HTTP_TLS_HANDSHAKE_TIMEOUT_SECONDS", 5)) * time.Second,
			IdleConnTimeout:     time.Duration(GetEnvInt("HTTP_IDLE_CONN_TIMEOUT_SECONDS", 60)) * time.Second,

			EnableRequestLogging:     GetEnvBool("HTTP_ENABLE_REQUEST_LOGGING", false),
			EnableSlowRequestLogging: GetEnvBool("HTTP_ENABLE_SLOW_REQUEST_LOGGING", true),
			SlowRequestThreshold:     time.Duration(GetEnvInt("HTTP_SLOW_REQUEST_THRESHOLD_MS", 2000)) * time.Millisecond,
		},
	}

	return cfg, nil
}

// ✅ Validate configuración base
func (l *DefaultConfigLoader) Validate(config interface{}) error {
	cfg, ok := config.(*BaseConfig)
	if !ok {
		return fmt.Errorf("config must be *BaseConfig")
	}

	if cfg.Database.Password == "" && cfg.Environment == "production" {
		return fmt.Errorf("DB_PASSWORD es requerido en producción")
	}

	if cfg.Port == "" {
		return fmt.Errorf("PORT es requerido")
	}

	if cfg.Database.Host == "" {
		return fmt.Errorf("DB_HOST es requerido")
	}

	// ✅ Validar timeouts razonables
	if cfg.HTTPClient.RequestTimeout < 1*time.Second {
		return fmt.Errorf("HTTP_REQUEST_TIMEOUT_SECONDS debe ser al menos 1 segundo")
	}

	if cfg.HTTPClient.RequestTimeout > 5*time.Minute {
		return fmt.Errorf("HTTP_REQUEST_TIMEOUT_SECONDS no debe exceder 5 minutos")
	}

	return nil
}
