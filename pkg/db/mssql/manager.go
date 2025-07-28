package mssql

import (
	"database/sql"
	"fmt"
	"os"
	"sync"
)

var (
	instance *DBManager
	once     sync.Once
)

// GetConfigFromEnv obtiene la configuración de variables de entorno
func GetConfigFromEnv() *DBConfig {
	return &DBConfig{
		Host:     os.Getenv("DB_HOST"),
		Database: os.Getenv("DB_DATABASE"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Port:     1433, // Valor por defecto
	}
}

// NewDBManager crea una nueva instancia de DBManager
func NewDBManager() *DBManager {
	once.Do(func() {
		instance = &DBManager{
			connections: make(map[string]*sql.DB),
			configs:     make(map[string]*DBConfig),
		}
	})
	return instance
}

// AddConfig añade una configuración para una conexión específica
func (m *DBManager) AddConfig(connectionName string, conf *DBConfig) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.configs[connectionName] = conf
}

// GetDB devuelve la conexión para un nombre específico
func (m *DBManager) GetDB(connectionName string) (*sql.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	db, exists := m.connections[connectionName]
	if !exists {
		return nil, fmt.Errorf("connection '%s' not found", connectionName)
	}
	return db, nil
}
