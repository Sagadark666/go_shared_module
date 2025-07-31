package logging

import (
	"os"
	"testing"
)

// TestSmartFormatterEnvironmentDetection prueba la detección automática de entorno
func TestSmartFormatterEnvironmentDetection(t *testing.T) {
	tests := []struct {
		name     string
		envVars  map[string]string
		expected EnvironmentContext
	}{
		{
			name:     "Development by default",
			envVars:  map[string]string{},
			expected: EnvironmentDevelopment,
		},
		{
			name: "Production explicit",
			envVars: map[string]string{
				"ENV": "production",
			},
			expected: EnvironmentProduction,
		},
		{
			name: "Staging/Testing",
			envVars: map[string]string{
				"ENV": "staging",
			},
			expected: EnvironmentDebugging,
		},
		{
			name: "Kubernetes detected",
			envVars: map[string]string{
				"KUBERNETES_SERVICE_HOST": "10.0.0.1",
			},
			expected: EnvironmentProduction,
		},
		{
			name: "DataDog detected",
			envVars: map[string]string{
				"DD_API_KEY": "test-api-key",
			},
			expected: EnvironmentProduction,
		},
		{
			name: "GitHub Actions CI",
			envVars: map[string]string{
				"GITHUB_ACTIONS": "true",
			},
			expected: EnvironmentDebugging,
		},
		{
			name: "Docker container",
			envVars: map[string]string{
				"CONTAINER": "true",
			},
			expected: EnvironmentProduction,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Backup original environment
			originalEnv := make(map[string]string)
			for key := range tt.envVars {
				originalEnv[key] = os.Getenv(key)
			}

			// Set test environment
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			// Test detection
			result := getEnvironmentContext()

			// Restore original environment
			for key, originalValue := range originalEnv {
				if originalValue == "" {
					os.Unsetenv(key)
				} else {
					os.Setenv(key, originalValue)
				}
			}

			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// ExampleSmartFormatter_DevelopmentMode muestra el uso en modo desarrollo
func ExampleSmartFormatter_DevelopmentMode() {
	// Forzar modo desarrollo
	os.Setenv("ENV", "development")

	formatter := NewSmartFormatter()
	logger := New(Config{
		Level:     DEBUG,
		Output:    os.Stdout,
		Formatter: formatter,
	})

	logger.WithFields(map[string]interface{}{
		"operation": "SET",
		"key":       "user:123",
		"duration":  "2.5ms",
	}).Info("Redis operation completed")

	// Output será formato amigable con colores y emojis
}

// ExampleSmartFormatter_ProductionMode muestra el uso en modo producción
func ExampleSmartFormatter_ProductionMode() {
	// Forzar modo producción
	os.Setenv("ENV", "production")

	formatter := NewSmartFormatter()
	logger := New(Config{
		Level:     INFO,
		Output:    os.Stdout,
		Formatter: formatter,
	})

	logger.WithFields(map[string]interface{}{
		"operation": "SET",
		"key":       "user:123",
		"duration":  "2.5ms",
	}).Info("Redis operation completed")

	// Output será JSON compacto para herramientas
}

// ExampleSmartFormatter_DebuggingMode muestra el uso en modo debugging
func ExampleSmartFormatter_DebuggingMode() {
	// Forzar modo debugging
	os.Setenv("LOG_PRETTY", "true")

	formatter := NewSmartFormatter()
	logger := New(Config{
		Level:     DEBUG,
		Output:    os.Stdout,
		Formatter: formatter,
	})

	logger.WithFields(map[string]interface{}{
		"operation": "SET",
		"key":       "user:123",
		"duration":  "2.5ms",
		"error":     "connection timeout",
	}).Error("Redis operation failed")

	// Output será JSON legible con indentación
}
