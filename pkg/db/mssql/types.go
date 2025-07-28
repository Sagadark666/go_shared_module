package mssql

import (
	"database/sql"
	"sync"
)

// DBConfig contiene la configuración de conexión
type DBConfig struct {
	Host     string
	Database string
	User     string
	Password string
	Port     int
}

// DBManager maneja la conexión a la base de datos
type DBManager struct {
	connections map[string]*sql.DB
	configs     map[string]*DBConfig
	mu          sync.RWMutex
}
