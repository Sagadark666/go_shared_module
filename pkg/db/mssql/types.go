package mssql

import (
	"database/sql"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/circuitbreaker"
	"dev.azure.com/agenciatierras/innovation_team/_git/go_shared_module.git/pkg/logging"
	"sync"
	"time"
)

// DBConfig contiene la configuración de conexión
type DBConfig struct {
	Host     string
	Database string
	User     string
	Password string
	Port     int

	// ✅ NUEVO: Configuración de logging (opcional)
	Logger                 *logging.Logger `optional:"true"`
	ServiceName            string          `default:"unknown"`
	ComponentName          string          `default:"database"`
	EnableQueryLogging     bool            `default:"false"`
	EnableSlowQueryLogging bool            `default:"true"`
	SlowQueryThreshold     time.Duration   `default:"1s"`
}

// ManagerConfig contiene la configuración para el manager global
type ManagerConfig struct {
	Logger        *logging.Logger `optional:"true"`
	ServiceName   string          `default:"unknown"`
	ComponentName string          `default:"db-manager"`
}

// DBManager maneja la conexión a la base de datos
type DBManager struct {
	connections     map[string]*sql.DB
	configs         map[string]*DBConfig
	circuitBreakers map[string]*circuitbreaker.Breaker
	loggers         map[string]*logging.Logger // ✅ NUEVO: Logger por conexión
	mu              sync.RWMutex

	// ✅ NUEVO: Logger global del manager
	logger *logging.Logger
}
