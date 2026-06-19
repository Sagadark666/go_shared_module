package mssql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/microsoft/go-mssqldb"
)

// Connect establece la conexión a la base de datos
// Connect establece la conexión para un nombre de conexión específico
func (m *DBManager) Connect(ctx context.Context, connectionName string) error {
	// Get circuit breaker for this connection
	cb := m.getOrCreateCircuitBreaker(connectionName)

	// Execute connection with circuit breaker protection
	_, err := cb.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
		return nil, m.doConnect(ctx, connectionName)
	})

	return err
}

// doConnect performs the actual database connection
func (m *DBManager) doConnect(ctx context.Context, connectionName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.connections[connectionName]; exists {
		return nil
	}

	conf, exists := m.configs[connectionName]
	if !exists {
		return fmt.Errorf("no configuration found for '%s'", connectionName)
	}

	connStr := fmt.Sprintf("server=%s;database=%s;user id=%s;password=%s;port=%d",
		conf.Host, conf.Database, conf.User, conf.Password, conf.Port)

	db, err := sql.Open("sqlserver", connStr)
	if err != nil {
		return fmt.Errorf("error opening '%s': %w", connectionName, err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		return fmt.Errorf("ping failed for '%s': %w", connectionName, err)
	}

	m.connections[connectionName] = db
	log.Printf("✅ Database connection '%s' established", connectionName)
	return nil
}

// Close cierra todas las conexiones
func (m *DBManager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, db := range m.connections {
		if err := db.Close(); err != nil {
			log.Printf("⚠️ Error closing '%s': %v", name, err)
		} else {
			log.Printf("✅ Database connection '%s' closed", name)
		}
		delete(m.connections, name)
	}
}

// CloseConnection cierra una conexión específica
func (m *DBManager) CloseConnection(connectionName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	db, exists := m.connections[connectionName]
	if !exists {
		return fmt.Errorf("connection '%s' not found", connectionName)
	}

	if err := db.Close(); err != nil {
		return fmt.Errorf("error closing '%s': %w", connectionName, err)
	}

	delete(m.connections, connectionName)
	log.Printf("✅ Database connection '%s' closed", connectionName)
	return nil
}
