package main

import (
	"context"
	"log"
	"os"
	"time"

	"shared-module/pkg/db/redis"
)

func main() {
	log.Println("🚀 Starting Redis demo...")

	// Configurar variables de entorno si no existen
	setEnvDefault("REDIS_ADDRESS", "localhost:6379")
	setEnvDefault("REDIS_PASSWORD", "")
	setEnvDefault("REDIS_DB", "0")

	ctx := context.Background()

	// Inicializar conexión a Redis
	if err := redis.Init(); err != nil {
		log.Fatalf("❌ Redis connection failed: %v", err)
	}
	defer redis.Close()
	log.Println("✅ Redis connection OK")

	// Probar escritura de un objeto JSON
	testKey := "demo:test"
	testValue := map[string]any{
		"timestamp": time.Now().Format(time.RFC3339),
		"message":   "Hello from demo-redis!",
		"number":    42,
	}

	if err := redis.SetJSON(ctx, testKey, testValue, 10*time.Minute); err != nil {
		log.Fatalf("❌ Error writing to Redis: %v", err)
	}
	log.Printf("✅ Value written to Redis with key '%s'", testKey)

	// Probar lectura de un objeto JSON
	var readValue map[string]any
	if err := redis.GetJSON(ctx, testKey, &readValue); err != nil {
		log.Fatalf("❌ Error reading from Redis: %v", err)
	}
	log.Printf("✅ Value read from Redis: %+v", readValue)

	// Mantener abierto para pruebas manuales
	if os.Getenv("DEMO_INTERACTIVE") == "true" {
		log.Println("⏳ Demo running in interactive mode. Press Ctrl+C to exit.")
		select {}
	}

	log.Println("✅ Redis demo completed successfully")
}

// setEnvDefault asigna un valor por defecto si la variable no existe
func setEnvDefault(key, defaultValue string) {
	if os.Getenv(key) == "" {
		os.Setenv(key, defaultValue)
	}
}
