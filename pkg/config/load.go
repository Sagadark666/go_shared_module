package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ConfigLoader interface para extensibilidad
type ConfigLoader interface {
	LoadBase() (*BaseConfig, error)
	Validate(config interface{}) error
	LoadEnvFile(filename string) error
}

// DefaultConfigLoader implementación estándar
type DefaultConfigLoader struct {
	envLoaded bool
	envFile   string
}

func NewDefaultConfigLoader() *DefaultConfigLoader {
	return &DefaultConfigLoader{
		envLoaded: false,
		envFile:   ".env",
	}
}

// LoadEnvFile carga variables desde archivo .env
func (l *DefaultConfigLoader) LoadEnvFile(filename string) error {
	if l.envLoaded {
		return nil // Ya cargado
	}

	//  Buscar archivo en múltiples ubicaciones
	possiblePaths := []string{
		filename,                          // Directorio actual
		filepath.Join(".", filename),      // Explícitamente directorio actual
		filepath.Join("..", filename),     // Directorio padre
		filepath.Join("../..", filename),  // Dos niveles arriba
		filepath.Join("config", filename), // Subdirectorio config
	}

	var envPath string
	var found bool

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			envPath = path
			found = true
			break
		}
	}

	if !found {
		//  No es error si no existe .env (Kubernetes usa secrets)
		fmt.Printf("ℹ️  Archivo %s no encontrado, usando solo variables de entorno\n", filename)
		l.envLoaded = true
		return nil
	}

	file, err := os.Open(envPath)
	if err != nil {
		return fmt.Errorf("error abriendo archivo %s: %w", envPath, err)
	}
	defer file.Close()

	fmt.Printf("✅ Cargando configuración desde: %s\n", envPath)

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		//  Saltar líneas vacías y comentarios
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		//  Parsear KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			fmt.Printf("⚠️  Línea %d inválida en %s: %s\n", lineNumber, envPath, line)
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		//  Remover comillas si existen
		value = strings.Trim(value, `"'`)

		//  Solo establecer si NO existe como variable de entorno
		// Esto da prioridad a variables de entorno (Kubernetes)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
			fmt.Printf("📝 Cargada: %s\n", key)
		} else {
			fmt.Printf("♻️  Sobrescrita por env: %s\n", key)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error leyendo archivo %s: %w", envPath, err)
	}

	l.envLoaded = true
	fmt.Printf("✅ Configuración cargada exitosamente desde %s\n", envPath)
	return nil
}

// logLoadedConfig muestra la configuración cargada (sin credentials)
func (l *DefaultConfigLoader) logLoadedConfig(cfg *BaseConfig) {
	fmt.Printf("\n📋 === CONFIGURACIÓN CARGADA ===\n")
	fmt.Printf("🌍 Entorno: %s\n", cfg.Environment)
}

// Helper para enmascarar passwords en logs
func maskPassword(password string) string {
	if password == "" {
		return "[NO SET]"
	}
	if len(password) <= 3 {
		return "[SET]"
	}
	return password[:2] + strings.Repeat("*", len(password)-2)
}

// LoadBase carga la configuración con prioridad: ENV > .env > defaults
func (l *DefaultConfigLoader) LoadBase() (*BaseConfig, error) {
	//  1. Cargar archivo .env primero (si existe)
	if err := l.LoadEnvFile(l.envFile); err != nil {
		return nil, fmt.Errorf("error cargando archivo .env: %w", err)
	}

	//  2. Detectar entorno de ejecución
	environment := GetEnv("ENVIRONMENT", "development")
	fmt.Printf("🌍 Entorno detectado: %s\n", environment)

	//  3. Cargar configuración específica por entorno
	if environment == "development" {
		if err := l.LoadEnvFile(".env.development"); err == nil {
			fmt.Printf("✅ Configuración de desarrollo cargada\n")
		}
	} else if environment == "production" {
		if err := l.LoadEnvFile(".env.production"); err == nil {
			fmt.Printf("✅ Configuración de producción cargada\n")
		}
	}

	//  4. Construir configuración final
	cfg := &BaseConfig{
		Environment: environment,
		Port:        GetEnv("PORT", "8080"),
		LogLevel:    GetEnv("LOG_LEVEL", "info"),
		ServiceName: GetEnv("SERVICE_NAME", "orchestrator-resolution"),

		Database: DatabaseConfig{
			Host:     GetEnv("DB_HOST", "localhost"),
			Port:     GetEnvInt("DB_PORT", 1433),
			Name:     GetEnv("DB_NAME", "no_db"),
			User:     GetEnv("DB_USER", "sa"),
			Password: GetEnv("DB_PASSWORD", "1234"),
		},

		Security: Security{
			PrivateSecurity: PrivateSecurity{
				PrivateKey:    GetEnv("SECURITY_PRIVATE_KEY", ""),
				SigningMethod: GetEnv("SECURITY_PRIVATE_SIGNING_METHOD", ""),
			},
		},

		API: APIConfig{
			Port:     GetEnvInt("PORT", 8080),
			Versions: GetEnvList("API_VERSIONS", []string{"v1"}),
			CORS: &CORSConfig{
				Enabled:        GetEnvBool("API_CORS_ENABLED", true),
				AllowAll:       GetEnvBool("API_CORS_ALLOW_ALL", false),
				AllowedOrigins: GetEnvList("API_CORS_ALLOWED_ORIGINS", []string{"*"}),
				AllowedMethods: GetEnv("API_CORS_ALLOWED_METHODS", "GET, POST, PUT, DELETE, OPTIONS"),
				AllowedHeaders: GetEnv("API_CORS_ALLOWED_HEADERS", "Content-Type, Authorization"),
				MaxAge:         GetEnv("API_CORS_MAX_AGE", "86400"),
			},
		},

		Redis: RedisConfig{
			Host:     GetEnv("REDIS_HOST", "localhost"),
			Port:     GetEnvInt("REDIS_PORT", 6379),
			Address:  GetEnv("REDIS_HOST", "localhost") + ":" + strconv.Itoa(GetEnvInt("REDIS_PORT", 6379)),
			Password: GetEnv("REDIS_PASSWORD", ""),
			Database: GetEnvInt("REDIS_DB", 0),
			PoolSize: GetEnvInt("REDIS_POOL_SIZE", 1000),

			// TODO: The values below are completely made-up. please replace with sane defaults
			CircuitBreaker: CircuitBreaker{
				MaxRequests:     GetEnvInt("BREAKER_MAX_REQUESTS", 10),
				IntervalSeconds: GetEnvInt("BREAKER_INTERVAL_SECONDS", 30),
				TimeoutSeconds:  GetEnvInt("BREAKER_TIMEOUT_SECONDS", 30),
			},
			LoggingEnable:            GetEnvBool("REDIS_DO_LOG", false),
			LoggingSlowOpEnable:      GetEnvBool("REDIS_DO_LOGGING_SLOW_OP", false),
			LoggingSlowOpThresholdMs: GetEnvInt("REDIS_LOGGING_SLOW_OP_THRESHOLD_MS", 1000), // TODO: <= Super made up. I don't even know what that means, plz fix
		},

		Queue: QueueRedisConfig{
			Name:                  GetEnv("QUEUE_NAME", "DefaultQueue"),
			DetailedLogging:       GetEnv("QUEUE_ENABLE_DETAILED_LOGGING", "false"),
			ErrorLogging:          GetEnv("QUEUE_ENABLE_ERROR_LOGGING", "true"),
			CircuitBreakerLogging: GetEnv("QUEUE_ENABLE_CB_LOGGING", "true"),
		},

		Resolution: ResolutionConfig{
			FactoryInterval: time.Duration(GetEnvInt("RESOLUTION_FACTORY_INTERVAL_SECONDS", 5)) * time.Second,
			BatchSize:       GetEnvInt("RESOLUTION_BATCH_SIZE", 10),
			MaxRetries:      GetEnvInt("RESOLUTION_MAX_RETRIES", 3),
			TimeoutSeconds:  GetEnvInt("RESOLUTION_TIMEOUT_SECONDS", 30),
		},

		HTTPClient: HTTPClientConfig{
			RequestTimeout: time.Duration(GetEnvInt("HTTP_REQUEST_TIMEOUT_SECONDS", 30)) * time.Second,
			MaxRetries:     GetEnvInt("HTTP_MAX_RETRIES", 3),
			RetryWaitMin:   time.Duration(GetEnvInt("HTTP_RETRY_WAIT_MIN_SECONDS", 1)) * time.Second,
			RetryWaitMax:   time.Duration(GetEnvInt("HTTP_RETRY_WAIT_MAX_SECONDS", 5)) * time.Second,

			CircuitBreakerEnabled:     GetEnvBool("HTTP_CIRCUIT_BREAKER_ENABLED", true),
			CircuitBreakerMaxFailures: GetEnvInt("HTTP_CIRCUIT_BREAKER_MAX_FAILURES", 5),
			CircuitBreakerTimeout:     time.Duration(GetEnvInt("HTTP_CIRCUIT_BREAKER_TIMEOUT_SECONDS", 10)) * time.Second,

			MaxIdleConns:        GetEnvInt("HTTP_MAX_IDLE_CONNS", 20),
			MaxIdleConnsPerHost: GetEnvInt("HTTP_MAX_IDLE_CONNS_PER_HOST", 5),
			DialTimeout:         time.Duration(GetEnvInt("HTTP_DIAL_TIMEOUT_SECONDS", 5)) * time.Second,
			TLSHandshakeTimeout: time.Duration(GetEnvInt("HTTP_TLS_HANDSHAKE_TIMEOUT_SECONDS", 5)) * time.Second,
			IdleConnTimeout:     time.Duration(GetEnvInt("HTTP_IDLE_CONN_TIMEOUT_SECONDS", 60)) * time.Second,

			EnableRequestLogging:     GetEnvBool("HTTP_ENABLE_REQUEST_LOGGING", false),
			EnableSlowRequestLogging: GetEnvBool("HTTP_ENABLE_SLOW_REQUEST_LOGGING", true),
			SlowRequestThreshold:     time.Duration(GetEnvInt("HTTP_SLOW_REQUEST_THRESHOLD_MS", 2000)) * time.Millisecond,
		},

		ExternalAPIs: ExternalAPIs{
			OrchestratorAPI: OrchestratorAPI{
				URL:  GetEnv("ORCH_URL", "http://172.10.95.4"),
				Port: GetEnv("ORCH_PORT", ":3000"),
				API:  GetEnv("ORCH_API", "/api/orchestrator"),
			},
			CatalogAPI: CatalogAPI{
				URL: GetEnv("CATALOG_URL", "http://172.10.95.4"),
				Documentos: CatalogService{
					URI:  GetEnv("DOCUMENT_URI", "/api/documents"),
					Port: GetEnv("DOCUMENT_PORT", ":3001"),
				},
				Registraduria: CatalogService{
					URI:  GetEnv("REGISTRADURIA_URI", "/api/registraduria"),
					Port: GetEnv("REGISTRADURIA_PORT", ":3006"),
				},
				Sit: CatalogService{
					URI:  GetEnv("SIT_API", "/api/sit"),
					Port: GetEnv("SIT_PORT", ":3008"),
				},
			},
		},

		MongoDB: MongoDBConfig{
			Host:           GetEnv("MONGODB_HOST", "localhost"),
			Port:           GetEnvInt("MONGODB_PORT", 27017),
			User:           GetEnv("MONGODB_USER", ""),
			Password:       GetEnv("MONGODB_PASSWORD", ""),
			Database:       GetEnv("MONGODB_DATABASE", "default"),
			PoolSize:       uint64(GetEnvInt("MONGODB_POOL_SIZE", 10)),
			ConnectTimeout: GetEnvInt("MONGODB_CONNECT_TIMEOUT", 5),
			MaxRetries:     GetEnvInt("MONGODB_MAX_RETRIES", 3),
			LoggingEnable:  GetEnvBool("MONGODB_LOGGING_ENABLE", false),
		},
	}

	//  5. Log de configuración cargada (sin passwords)
	l.logLoadedConfig(cfg)

	return cfg, nil
}

// Validate configuración base
func (l *DefaultConfigLoader) Validate(config interface{}) error {
	cfg, ok := config.(*BaseConfig)
	if !ok {
		return fmt.Errorf("config must be *BaseConfig")
	}

	//  Validaciones críticas por entorno
	if cfg.Environment == "production" {
		if cfg.Database.Password == "" {
			return fmt.Errorf("DB_PASSWORD es requerido en producción")
		}
		if cfg.Redis.Password == "" && cfg.Redis.Host != "localhost" {
			fmt.Printf("⚠️  REDIS_PASSWORD no configurado en producción\n")
		}
	}

	if cfg.Port == "" {
		return fmt.Errorf("PORT es requerido")
	}

	if cfg.Database.Host == "" {
		return fmt.Errorf("DB_HOST es requerido")
	}

	//  Validar timeouts razonables
	if cfg.HTTPClient.RequestTimeout < 1*time.Second {
		return fmt.Errorf("HTTP_REQUEST_TIMEOUT_SECONDS debe ser al menos 1 segundo")
	}

	if cfg.HTTPClient.RequestTimeout > 5*time.Minute {
		return fmt.Errorf("HTTP_REQUEST_TIMEOUT_SECONDS no debe exceder 5 minutos")
	}

	if cfg.Resolution.FactoryInterval < 1*time.Second {
		return fmt.Errorf("RESOLUTION_FACTORY_INTERVAL_SECONDS debe ser al menos 1 segundo")
	}

	fmt.Printf("✅ Configuración validada exitosamente\n")
	return nil
}
