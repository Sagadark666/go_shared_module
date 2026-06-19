package config

import (
	"time"
)

type BaseConfig struct {
	Environment  string           `json:"environment"`
	Port         string           `json:"port"`
	LogLevel     string           `json:"log_level"`
	Database     DatabaseConfig   `json:"database"`
	Security     Security         `json:"security"`
	Redis        RedisConfig      `json:"redis"`
	Queue        QueueRedisConfig `json:"queue"`
	MongoDB      MongoDBConfig    `json:"mongodb"`
	Resolution   ResolutionConfig `json:"resolution"`
	ServiceName  string           `json:"service_name"`
	HTTPClient   HTTPClientConfig `json:"http_client"`
	API          APIConfig        `json:"api"`
	ExternalAPIs ExternalAPIs     `json:"external_apis"`
}

type APIConfig struct {
	Port     int         `json:"port"`
	Versions []string    `json:"versions"`
	CORS     *CORSConfig `json:"cors"` // Nuevo
}

type CORSConfig struct {
	Enabled        bool     `json:"enabled"`
	AllowAll       bool     `json:"allow_all"`
	AllowedOrigins []string `json:"allowed_origins"`
	AllowedMethods string   `json:"allowed_methods"` // Ej: "GET, POST, PUT, DELETE, OPTIONS"
	AllowedHeaders string   `json:"allowed_headers"` // Ej: "Content-Type, Authorization"
	MaxAge         string   `json:"max_age"`         // Ej: "86400"
}

type AuthConfig struct {
	Enabled bool   `json:"enabled"`
	Secret  string `json:"secret"`
}

type DatabaseConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Name     string `json:"name"`
	User     string `json:"user"`
	Password string `json:"password"`
}

type Security struct {
	PrivateSecurity PrivateSecurity `json:"private_security"`
	PublicSecurity  PublicSecurity  `json:"public_security"`
}

type PrivateSecurity struct {
	PrivateKey    string `json:"private_key"`
	SigningMethod string `json:"signing_method"`
}

type PublicSecurity struct{}

type RedisConfig struct {
	Host     string `json:"host"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	Database int    `json:"database"`
	PoolSize int    `json:"pool_size"`

	CircuitBreaker           CircuitBreaker `json:"circuit_breaker"`
	LoggingEnable            bool           `json:"logging_enable"`
	LoggingSlowOpEnable      bool           `json:"logging_slow_op_enable"`
	LoggingSlowOpThresholdMs int            `json:"logging_slow_op_threshold_ms"`
}

type CircuitBreaker struct {
	MaxRequests     int `json:"max_requests"`
	IntervalSeconds int `json:"interval_seconds"`
	TimeoutSeconds  int `json:"timeout_seconds"`
}
type QueueRedisConfig struct {
	Name                  string `json:"name"`
	DetailedLogging       string `json:"detailed_logging"`
	ErrorLogging          string `json:"error_logging"`
	CircuitBreakerLogging string `json:"circuit_breaker_logging"`
}

type ResolutionConfig struct {
	FactoryInterval time.Duration `json:"factory_interval"`
	BatchSize       int           `json:"batch_size"`
	MaxRetries      int           `json:"max_retries"`
	TimeoutSeconds  int           `json:"timeout_seconds"`
}

type HTTPClientConfig struct {
	RequestTimeout time.Duration `json:"request_timeout"`
	MaxRetries     int           `json:"max_retries"`
	RetryWaitMin   time.Duration `json:"retry_wait_min"`
	RetryWaitMax   time.Duration `json:"retry_wait_max"`

	//  Circuit Breaker
	CircuitBreakerEnabled     bool          `json:"circuit_breaker_enabled"`
	CircuitBreakerMaxFailures int           `json:"circuit_breaker_max_failures"`
	CircuitBreakerTimeout     time.Duration `json:"circuit_breaker_timeout"`

	//  Connection pooling
	MaxIdleConns        int           `json:"max_idle_conns"`
	MaxIdleConnsPerHost int           `json:"max_idle_conns_per_host"`
	DialTimeout         time.Duration `json:"dial_timeout"`
	TLSHandshakeTimeout time.Duration `json:"tls_handshake_timeout"`
	IdleConnTimeout     time.Duration `json:"idle_conn_timeout"`

	//  Observabilidad
	EnableRequestLogging     bool          `json:"enable_request_logging"`
	EnableSlowRequestLogging bool          `json:"enable_slow_request_logging"`
	SlowRequestThreshold     time.Duration `json:"slow_request_threshold"`
}

type MongoDBConfig struct {
	URI            string // Opcional: si prefieres URI completa
	Host           string
	Port           int
	User           string
	Password       string
	Database       string
	PoolSize       uint64
	ConnectTimeout int // segundos
	MaxRetries     int
	LoggingEnable  bool
}

type ExternalAPIs struct {
	OrchestratorAPI OrchestratorAPI
	CatalogAPI      CatalogAPI
}

type OrchestratorAPI struct {
	URL  string
	Port string
	API  string
}

type CatalogAPI struct {
	URL           string
	Registraduria CatalogService
	Documentos    CatalogService
	Sit           CatalogService
}
type CatalogService struct {
	URI  string
	Port string
}
