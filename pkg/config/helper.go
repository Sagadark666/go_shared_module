package config

import (
	"os"
	"strconv"
	"strings"
)

// ✅ Helpers para variables de entorno
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func GetEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func GetEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func GetEnvFloat64(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

// GetEnvList obtiene una lista de valores separados por comas desde una variable de entorno
func GetEnvList(key string, defaultValue []string) []string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	// Dividir por comas y limpiar espacios
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	// Si después de limpiar no queda nada, retornar default
	if len(result) == 0 {
		return defaultValue
	}

	return result
}

// ✅ Helpers para validación de entorno
func IsProduction() bool {
	return GetEnv("ENVIRONMENT", "development") == "production"
}

func IsDevelopment() bool {
	return GetEnv("ENVIRONMENT", "development") == "development"
}

func IsStaging() bool {
	return GetEnv("ENVIRONMENT", "development") == "staging"
}
