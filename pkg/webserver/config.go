package webserver

import (
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
	"time"
)

// Config configuración del servidor
type Config struct {
	Port            string        `json:"port" env:"SERVER_PORT" default:"8080"`
	ReadTimeout     time.Duration `json:"read_timeout" env:"SERVER_READ_TIMEOUT" default:"10s"`
	WriteTimeout    time.Duration `json:"write_timeout" env:"SERVER_WRITE_TIMEOUT" default:"10s"`
	IdleTimeout     time.Duration `json:"idle_timeout" env:"SERVER_IDLE_TIMEOUT" default:"60s"`
	ShutdownTimeout time.Duration `json:"shutdown_timeout" env:"SERVER_SHUTDOWN_TIMEOUT" default:"10s"`
	EnableCORS      bool          `json:"enable_cors" env:"SERVER_ENABLE_CORS" default:"true"`
	CORSOrigins     []string      `json:"cors_origins" env:"SERVER_CORS_ORIGINS" default:"*"`
	TrustedProxies  []string      `json:"trusted_proxies" env:"SERVER_TRUSTED_PROXIES"`
	LogRequests     bool          `json:"log_requests" env:"SERVER_LOG_REQUESTS" default:"true"`
	Logger          *logging.Logger
}
