package config

import (
	"os"
	"strconv"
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
