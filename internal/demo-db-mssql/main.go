package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strconv"
	"time"

	"shared-module/pkg/db/mssql"
)

func main() {
	log.Println("🚀 Starting DBManager demo...")

	// Crear administrador de bases de datos
	dbManager := mssql.NewDBManager()

	// Configurar conexión principal
	primaryConfig := &mssql.DBConfig{
		Host:     getEnv("DB_HOST_PRIMARY", "localhost"),
		Database: getEnv("DB_DATABASE_PRIMARY", "master"),
		User:     getEnv("DB_USER_PRIMARY", "sa"),
		Password: getEnv("DB_PASSWORD_PRIMARY", "yourStrongPassword"),
		Port:     getEnvInt("DB_PORT_PRIMARY", 1433),
	}
	dbManager.AddConfig("primary", primaryConfig)

	// Configurar conexión secundaria (opcional)
	if secondaryHost := os.Getenv("DB_HOST_SECONDARY"); secondaryHost != "" {
		secondaryConfig := &mssql.DBConfig{
			Host:     secondaryHost,
			Database: getEnv("DB_DATABASE_SECONDARY", "secondary_db"),
			User:     getEnv("DB_USER_SECONDARY", "sa"),
			Password: getEnv("DB_PASSWORD_SECONDARY", "yourStrongPassword"),
			Port:     getEnvInt("DB_PORT_SECONDARY", 1433),
		}
		dbManager.AddConfig("secondary", secondaryConfig)
		log.Println("ℹ️ Secondary database configuration added")
	}

	// Conectar a las bases de datos
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Println("🔗 Connecting to primary database...")
	if err := dbManager.Connect(ctx, "primary"); err != nil {
		log.Fatalf("❌ Primary DB connection failed: %v", err)
	}

	if _, noDb := dbManager.GetDB("secondary"); noDb == nil {
		log.Println("🔗 Connecting to secondary database...")
		if err := dbManager.Connect(ctx, "secondary"); err != nil {
			log.Printf("⚠️ Secondary DB connection failed: %v (continuing with primary)", err)
		}
	}

	// Obtener conexiones
	primaryDB, _ := dbManager.GetDB("primary")
	secondaryDB, _ := dbManager.GetDB("secondary")

	// Realizar operaciones de demostración
	demoOperations(primaryDB, "Primary")

	if secondaryDB != nil {
		demoOperations(secondaryDB, "Secondary")
	}

	// Mantener abierto para pruebas manuales
	if os.Getenv("DEMO_INTERACTIVE") == "true" {
		log.Println("⏳ Demo running in interactive mode. Press Ctrl+C to exit.")
		select {}
	}

	log.Println("✅ Demo completed successfully")
}

func demoOperations(db *sql.DB, dbName string) {
	log.Printf("🔍 Testing %s database...", dbName)

	// Consulta simple
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var result int
	err := db.QueryRowContext(ctx, "SELECT 1 + 1").Scan(&result)
	if err != nil {
		log.Printf("❌ %s DB query failed: %v", dbName, err)
		return
	}

	log.Printf("✅ %s DB query result: 1 + 1 = %d", dbName, result)

	// Obtener versión de SQL Server
	var version string
	err = db.QueryRowContext(ctx, "SELECT @@VERSION").Scan(&version)
	if err != nil {
		log.Printf("⚠️ %s DB version query failed: %v", dbName, err)
	} else {
		log.Printf("ℹ️ %s DB version:\n%s", dbName, version)
	}
}

// Funciones auxiliares para obtener variables de entorno
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
