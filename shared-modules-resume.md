# 📋 Shared Modules - Resumen del Proyecto

> **Historical background, not the current API contract.** This original Spanish
> survey is retained intact below to preserve its detailed type descriptions,
> examples, and architectural history. Some default, lifecycle, and behavior
> claims are outdated. Current, source-checked English references are linked from
> the [component catalog](README.md#documentation); use those for implementation.
> In particular, consult the current references for transaction commit errors,
> context propagation, hook dispatch, configuration reload, breaker scope, and
> delivery/recovery limitations. Historical snippets are not executable validation.

## 🎯 Introducción General

El proyecto **Shared Modules** es una biblioteca reutilizable de Go que proporciona componentes comunes para aplicaciones empresariales. Está diseñado para facilitar el desarrollo de microservicios mediante la provisión de funcionalidades core como:

- **🔄 Circuit Breaker**: Implementación del patrón Circuit Breaker para resiliencia
- **📊 Logging**: Sistema de logging avanzado con SmartFormatter
- **💾 Base de Datos**: Manager de conexiones MSSQL con soporte multi-conexión
- **🌐 Cliente HTTP**: Cliente HTTP configurable con timeout y retry
- **🔧 Configuración**: Utilidades de configuración centralizada
- **🚀 Servidor Web**: Servidor web con middleware y manejo de rutas

Este módulo está construido con las mejores prácticas de Go y está optimizado para entornos de producción con alta concurrencia y disponibilidad.

---

## 📦 Módulo: pkg/db/mssql

### 🏗️ Structs y Tipos

#### **DBConfig**
```go
type DBConfig struct {
    Host                   string
    Database               string
    User                   string
    Password               string
    Port                   int
    Logger                 *logging.Logger
    ServiceName            string
    ComponentName          string
    EnableQueryLogging     bool
    EnableSlowQueryLogging bool
    SlowQueryThreshold     time.Duration
}
```

**Descripción**: Configuración para una conexión específica a base de datos SQL Server.

**Campos**:
- `Host`: Dirección del servidor de base de datos
- `Database`: Nombre de la base de datos
- `User`: Usuario para la conexión
- `Password`: Contraseña del usuario
- `Port`: Puerto de conexión (por defecto 1433)
- `Logger`: Logger específico para esta conexión (opcional)
- `ServiceName`: Nombre del servicio que usa esta conexión (por defecto "unknown")
- `ComponentName`: Nombre del componente (por defecto "database")
- `EnableQueryLogging`: Habilita logging de queries (por defecto false)
- `EnableSlowQueryLogging`: Habilita logging de queries lentas (por defecto true)
- `SlowQueryThreshold`: Umbral para considerar una query lenta (por defecto 1s)

---

#### **ManagerConfig**
```go
type ManagerConfig struct {
    Logger        *logging.Logger
    ServiceName   string
    ComponentName string
}
```

**Descripción**: Configuración global para el DBManager.

**Campos**:
- `Logger`: Logger global del manager (opcional)
- `ServiceName`: Nombre del servicio (por defecto "unknown")
- `ComponentName`: Nombre del componente (por defecto "db-manager")

---

#### **DBManager**
```go
type DBManager struct {
    connections     map[string]*sql.DB
    configs         map[string]*DBConfig
    circuitBreakers map[string]*circuitbreaker.Breaker
    loggers         map[string]*logging.Logger
    mu              sync.RWMutex
    logger          *logging.Logger
}
```

**Descripción**: Manager principal que maneja múltiples conexiones de base de datos con circuit breakers y logging por conexión.

**Campos**:
- `connections`: Mapa de conexiones activas por nombre
- `configs`: Mapa de configuraciones por nombre de conexión
- `circuitBreakers`: Mapa de circuit breakers por conexión
- `loggers`: Mapa de loggers específicos por conexión
- `mu`: Mutex para acceso concurrente seguro
- `logger`: Logger global del manager

---

### 🏗️ Constructores

#### **GetConfigFromEnv()**
```go
func GetConfigFromEnv() *DBConfig
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*DBConfig`
**Descripción**: Obtiene la configuración de base de datos desde variables de entorno (DB_HOST, DB_DATABASE, DB_USER, DB_PASSWORD, etc.)

---

#### **NewDBManager()**
```go
func NewDBManager() *DBManager
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*DBManager`
**Descripción**: Crea una nueva instancia singleton de DBManager con configuración por defecto usando logging.DefaultLogger.

---

#### **NewDBManagerWithConfig()**
```go
func NewDBManagerWithConfig(config *ManagerConfig) *DBManager
```

**Parámetros de entrada**: 
- `config *ManagerConfig`: Configuración del manager

**Parámetros de salida**: `*DBManager`
**Descripción**: Crea una nueva instancia singleton de DBManager con configuración personalizada.

---

### 🔧 Métodos de Configuración

#### **AddConfig()**
```go
func (m *DBManager) AddConfig(connectionName string, conf *DBConfig)
```

**Parámetros de entrada**: 
- `connectionName string`: Nombre único para la conexión
- `conf *DBConfig`: Configuración de la conexión

**Parámetros de salida**: Ninguno
**Descripción**: Añade una configuración para una conexión específica y resuelve el logger apropiado para esa conexión.

---

#### **resolveLogger()**
```go
func (m *DBManager) resolveLogger(config *DBConfig) *logging.Logger
```

**Parámetros de entrada**: 
- `config *DBConfig`: Configuración de la conexión

**Parámetros de salida**: `*logging.Logger`
**Descripción**: Método privado que resuelve qué logger usar para una configuración específica. Prioridad: logger de config > logger del manager > DefaultLogger.

---

### 🔌 Métodos de Conexión

#### **Connect()**
```go
func (m *DBManager) Connect(ctx context.Context, connectionName string) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `connectionName string`: Nombre de la conexión a establecer

**Parámetros de salida**: `error`
**Descripción**: Establece la conexión a la base de datos para un nombre específico con protección de circuit breaker.

---

#### **doConnect()**
```go
func (m *DBManager) doConnect(ctx context.Context, connectionName string) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `connectionName string`: Nombre de la conexión

**Parámetros de salida**: `error`
**Descripción**: Método privado que realiza la conexión real a la base de datos, configura parámetros de conexión y realiza ping de verificación.

---

#### **Close()**
```go
func (m *DBManager) Close()
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: Ninguno
**Descripción**: Cierra todas las conexiones activas y limpia los mapas internos.

---

#### **CloseConnection()**
```go
func (m *DBManager) CloseConnection(connectionName string) error
```

**Parámetros de entrada**: 
- `connectionName string`: Nombre de la conexión a cerrar

**Parámetros de salida**: `error`
**Descripción**: Cierra una conexión específica por nombre.

---

### 🔍 Métodos de Acceso

#### **GetDB()**
```go
func (m *DBManager) GetDB(connectionName string) (*sql.DB, error)
```

**Parámetros de entrada**: 
- `connectionName string`: Nombre de la conexión

**Parámetros de salida**: 
- `*sql.DB`: Conexión de base de datos
- `error`: Error si la conexión no existe

**Descripción**: Retorna la conexión de base de datos para un nombre específico.

---

#### **GetLogger()**
```go
func (m *DBManager) GetLogger() *logging.Logger
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*logging.Logger`
**Descripción**: Retorna el logger global del DBManager.

---

#### **GetConnectionLogger()**
```go
func (m *DBManager) GetConnectionLogger(connectionName string) *logging.Logger
```

**Parámetros de entrada**: 
- `connectionName string`: Nombre de la conexión

**Parámetros de salida**: `*logging.Logger`
**Descripción**: Retorna el logger específico para una conexión. Retorna nil si no existe logger específico para esa conexión.

---

#### **getLogger()**
```go
func (m *DBManager) getLogger(connectionName string) *logging.Logger
```

**Parámetros de entrada**: 
- `connectionName string`: Nombre de la conexión

**Parámetros de salida**: `*logging.Logger`
**Descripción**: Método privado que obtiene el logger para una conexión específica con fallback jerárquico: logger de conexión > logger del manager > DefaultLogger.

---

### ⚡ Métodos de Ejecución

#### **QueryContext()**
```go
func (m *DBManager) QueryContext(ctx context.Context, connectionName, query string, args ...interface{}) (*sql.Rows, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `connectionName string`: Nombre de la conexión a usar
- `query string`: Query SQL a ejecutar
- `args ...interface{}`: Argumentos para la query

**Parámetros de salida**: 
- `*sql.Rows`: Resultados de la query
- `error`: Error de ejecución

**Descripción**: Ejecuta una query SELECT con protección de circuit breaker y logging automático de rendimiento.

---

#### **ExecContext()**
```go
func (m *DBManager) ExecContext(ctx context.Context, connectionName, query string, args ...interface{}) (sql.Result, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `connectionName string`: Nombre de la conexión a usar
- `query string`: Statement SQL a ejecutar (INSERT, UPDATE, DELETE)
- `args ...interface{}`: Argumentos para el statement

**Parámetros de salida**: 
- `sql.Result`: Resultado de la ejecución
- `error`: Error de ejecución

**Descripción**: Ejecuta un statement SQL con protección de circuit breaker y logging automático de rendimiento.

---

#### **PrepareContext()**
```go
func (m *DBManager) PrepareContext(ctx context.Context, connectionName, query string) (*sql.Stmt, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `connectionName string`: Nombre de la conexión a usar
- `query string`: Query SQL a preparar

**Parámetros de salida**: 
- `*sql.Stmt`: Statement preparado
- `error`: Error de preparación

**Descripción**: Prepara un statement SQL con protección de circuit breaker y logging de operaciones.

---

#### **WithTx()**
```go
func (m *DBManager) WithTx(ctx context.Context, connectionName string, fn func(*sql.Tx) error) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `connectionName string`: Nombre de la conexión a usar
- `fn func(*sql.Tx) error`: Función a ejecutar dentro de la transacción

**Parámetros de salida**: `error`
**Descripción**: Ejecuta una función dentro de una transacción con manejo automático de commit/rollback y recuperación de panics.

---

### 🛡️ Métodos de Circuit Breaker

#### **getOrCreateCircuitBreaker()**
```go
func (m *DBManager) getOrCreateCircuitBreaker(connectionName string) *circuitbreaker.Breaker
```

**Parámetros de entrada**: 
- `connectionName string`: Nombre de la conexión

**Parámetros de salida**: `*circuitbreaker.Breaker`
**Descripción**: Método privado que obtiene o crea un circuit breaker para una conexión específica con configuración optimizada para base de datos.

---

## 📈 Características Principales

### ✅ **Multi-Conexión**
- Soporte para múltiples bases de datos simultáneas
- Configuración independiente por conexión
- Logging específico por conexión

### ✅ **Resiliencia**
- Circuit breaker por conexión
- Timeout configurables
- Retry automático en fallos

### ✅ **Observabilidad**
- Logging detallado de operaciones
- Métricas de rendimiento
- Detección de queries lentas

### ✅ **Seguridad**
- Pool de conexiones configurado
- Manejo seguro de transacciones
- Protección contra SQL injection

### ✅ **Concurrencia**
- Thread-safe con sync.RWMutex
- Singleton pattern para manager global
- Pool de conexiones optimizado

---

## 🚀 Ejemplo de Uso

```go
// Crear manager
dbManager := mssql.NewDBManagerWithConfig(&mssql.ManagerConfig{
    Logger: myLogger,
    ServiceName: "my-service",
})

// Configurar conexión principal
dbManager.AddConfig("main", &mssql.DBConfig{
    Host: "localhost",
    Database: "MyDB",
    User: "user",
    Password: "pass",
    EnableQueryLogging: true,
})

// Conectar
err := dbManager.Connect(ctx, "main")
if err != nil {
    log.Fatal(err)
}

// Ejecutar query
rows, err := dbManager.QueryContext(ctx, "main", 
    "SELECT * FROM users WHERE id = ?", userID)

// Usar transacción
err = dbManager.WithTx(ctx, "main", func(tx *sql.Tx) error {
    // Operaciones dentro de la transacción
    return nil
})
```

---

## 📦 Módulo: pkg/db/redis

### 🏗️ Structs y Tipos

#### **Config**
```go
type Config struct {
    Address                    string
    Password                   string
    DB                         int
    Logger                     *logging.Logger
    ServiceName                string
    ComponentName              string
    EnableOperationLogging     bool
    EnableSlowOperationLogging bool
    SlowOperationThreshold     time.Duration
}
```

**Descripción**: Configuración para conexión Redis global (backward compatibility).

**Campos**:
- `Address`: Dirección del servidor Redis (por defecto "localhost:6379")
- `Password`: Contraseña de Redis (por defecto vacío)
- `DB`: Número de base de datos Redis (por defecto 0)
- `Logger`: Logger específico para Redis (opcional)
- `ServiceName`: Nombre del servicio (por defecto "unknown")
- `ComponentName`: Nombre del componente (por defecto "redis")
- `EnableOperationLogging`: Habilita logging de operaciones (por defecto false)
- `EnableSlowOperationLogging`: Habilita logging de operaciones lentas (por defecto true)
- `SlowOperationThreshold`: Umbral para operaciones lentas (por defecto 100ms)

---

#### **CacheConfig**
```go
type CacheConfig struct {
    RedisAddr                  string
    RedisPassword              string
    RedisDB                    int
    PoolSize                   int
    CircuitBreakerMaxFailures  int
    CircuitBreakerTimeout      time.Duration
    CircuitBreakerResetTimeout time.Duration
    MaxRequests                uint32
    Interval                   time.Duration
    Timeout                    time.Duration
    Logger                     *logging.Logger
    ServiceName                string
    ComponentName              string
    EnableOperationLogging     bool
    EnableSlowOperationLogging bool
    SlowOperationThreshold     time.Duration
}
```

**Descripción**: Configuración completa para CacheService con dependency injection.

**Campos**:
- `RedisAddr`: Dirección del servidor Redis (por defecto "localhost:6379")
- `RedisPassword`: Contraseña de Redis (opcional)
- `RedisDB`: Número de base de datos Redis (por defecto 0)
- `PoolSize`: Tamaño del pool de conexiones (por defecto 10)
- `CircuitBreakerMaxFailures`: Número máximo de fallos para circuit breaker (por defecto 5)
- `CircuitBreakerTimeout`: Timeout del circuit breaker (por defecto 30s)
- `CircuitBreakerResetTimeout`: Tiempo de reset del circuit breaker (por defecto 1m)
- `MaxRequests`: Número máximo de requests (por defecto 10)
- `Interval`: Intervalo de medición (por defecto 10s)
- `Timeout`: Timeout de operaciones (por defecto 5s)
- `Logger`: Logger específico para el cache service (opcional)
- `ServiceName`: Nombre del servicio (por defecto "unknown")
- `ComponentName`: Nombre del componente (por defecto "redis-cache")
- `EnableOperationLogging`: Habilita logging de operaciones (por defecto false)
- `EnableSlowOperationLogging`: Habilita logging de operaciones lentas (por defecto true)
- `SlowOperationThreshold`: Umbral para operaciones lentas (por defecto 100ms)

---

#### **CacheService**
```go
type CacheService struct {
    client         *redis.Client
    circuitBreaker *circuitbreaker.Breaker
    logger         *logging.Logger
    config         *CacheConfig
}
```

**Descripción**: Servicio de cache sin variables globales para dependency injection.

**Campos**:
- `client`: Cliente Redis específico por instancia
- `circuitBreaker`: Circuit breaker específico por instancia
- `logger`: Logger inyectado
- `config`: Configuración específica

---

### 🏗️ Variables Globales

#### **Client**
```go
var Client *redis.Client
```
**Descripción**: Cliente Redis global (para backward compatibility).

#### **circuitBreaker**
```go
var circuitBreaker *circuitbreaker.Breaker
```
**Descripción**: Circuit breaker global para operaciones Redis.

#### **logger**
```go
var logger *logging.Logger
```
**Descripción**: Logger global para operaciones Redis.

#### **config**
```go
var config *Config
```
**Descripción**: Configuración global activa.

#### **ctx**
```go
var ctx = context.Background()
```
**Descripción**: Contexto de background global.

---

### 🏗️ Constructores

#### **NewCacheService()**
```go
func NewCacheService(cfg *CacheConfig) *CacheService
```

**Parámetros de entrada**: 
- `cfg *CacheConfig`: Configuración del cache service

**Parámetros de salida**: `*CacheService`
**Descripción**: Crea una nueva instancia de CacheService con dependency injection. Si cfg es nil, usa configuración por defecto.

---

### 🔧 Funciones de Inicialización

#### **Init()**
```go
func Init() error
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `error`
**Descripción**: Inicializa Redis con configuración desde variables de entorno (backward compatibility).

---

#### **InitWithConfig()**
```go
func InitWithConfig(cfg *Config) error
```

**Parámetros de entrada**: 
- `cfg *Config`: Configuración personalizada para Redis

**Parámetros de salida**: `error`
**Descripción**: Inicializa Redis con configuración personalizada, establece conexión y circuit breaker.

---

#### **resolveLogger()**
```go
func resolveLogger(cfg *Config) *logging.Logger
```

**Parámetros de entrada**: 
- `cfg *Config`: Configuración de Redis

**Parámetros de salida**: `*logging.Logger`
**Descripción**: Función privada que resuelve qué logger usar con fallback inteligente.

---

#### **resolveServiceLogger()**
```go
func resolveServiceLogger(cfg *CacheConfig) *logging.Logger
```

**Parámetros de entrada**: 
- `cfg *CacheConfig`: Configuración del cache service

**Parámetros de salida**: `*logging.Logger`
**Descripción**: Función privada que resuelve el logger para CacheService.

---

#### **initCircuitBreaker()**
```go
func initCircuitBreaker()
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: Ninguno
**Descripción**: Función privada que inicializa el circuit breaker global con logging.

---

### 🔌 Métodos de Conexión

#### **Close()**
```go
func Close()
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: Ninguno
**Descripción**: Cierra la conexión Redis global con logging detallado.

---

### 🔍 Métodos de Acceso

#### **GetConfig()**
```go
func GetConfig() *Config
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*Config`
**Descripción**: Retorna la configuración actual (útil para testing).

---

#### **GetLogger()**
```go
func GetLogger() *logging.Logger
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*logging.Logger`
**Descripción**: Retorna el logger actual (útil para testing).

---

### ⚡ Funciones Globales de Operaciones

#### **Set()**
```go
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a almacenar
- `value interface{}`: Valor a almacenar
- `expiration time.Duration`: Tiempo de expiración

**Parámetros de salida**: `error`
**Descripción**: Guarda cualquier valor con expiración automática usando el cliente global.

---

#### **Get()**
```go
func Get(ctx context.Context, key string) (string, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a obtener

**Parámetros de salida**: 
- `string`: Valor almacenado
- `error`: Error de operación

**Descripción**: Obtiene un valor como string usando el cliente global.

---

#### **SetJSON()**
```go
func SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a almacenar
- `value interface{}`: Estructura a serializar como JSON
- `expiration time.Duration`: Tiempo de expiración

**Parámetros de salida**: `error`
**Descripción**: Guarda cualquier estructura como JSON usando el cliente global.

---

#### **GetJSON()**
```go
func GetJSON(ctx context.Context, key string, dest interface{}) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a obtener
- `dest interface{}`: Estructura destino para deserializar

**Parámetros de salida**: `error`
**Descripción**: Obtiene y decodifica JSON a una estructura usando el cliente global.

---

#### **Delete()**
```go
func Delete(ctx context.Context, keys ...string) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `keys ...string`: Claves a eliminar

**Parámetros de salida**: `error`
**Descripción**: Elimina una o más claves usando el cliente global.

---

### 🎯 Operaciones Específicas

#### **GetValidationCache()**
```go
func GetValidationCache(ctx context.Context, service string, jobID int, dest interface{}) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `service string`: Nombre del servicio
- `jobID int`: ID del trabajo
- `dest interface{}`: Estructura destino

**Parámetros de salida**: `error`
**Descripción**: Operación específica para obtener cache de validaciones con formato `{service}_cache_id_{jobID}`.

---

#### **SetValidationCache()**
```go
func SetValidationCache(ctx context.Context, service string, jobID int, value interface{}, expiration time.Duration) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `service string`: Nombre del servicio
- `jobID int`: ID del trabajo
- `value interface{}`: Valor a almacenar
- `expiration time.Duration`: Tiempo de expiración

**Parámetros de salida**: `error`
**Descripción**: Operación específica para guardar cache de validaciones con formato `{service}_cache_id_{jobID}`.

---

#### **DeleteValidationCache()**
```go
func DeleteValidationCache(ctx context.Context, service string, jobID int) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `service string`: Nombre del servicio
- `jobID int`: ID del trabajo

**Parámetros de salida**: `error`
**Descripción**: Operación específica para eliminar cache de validaciones con formato `{service}_cache_id_{jobID}`.

---

### ⚡ Métodos del CacheService

#### **Set() (CacheService)**
```go
func (c *CacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a almacenar
- `value interface{}`: Valor a almacenar
- `expiration time.Duration`: Tiempo de expiración

**Parámetros de salida**: `error`
**Descripción**: Guarda cualquier valor con expiración usando la instancia específica del CacheService.

---

#### **Get() (CacheService)**
```go
func (c *CacheService) Get(ctx context.Context, key string) (string, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a obtener

**Parámetros de salida**: 
- `string`: Valor almacenado
- `error`: Error de operación

**Descripción**: Obtiene un valor como string usando la instancia específica del CacheService.

---

#### **SetJSON() (CacheService)**
```go
func (c *CacheService) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a almacenar
- `value interface{}`: Estructura a serializar como JSON
- `expiration time.Duration`: Tiempo de expiración

**Parámetros de salida**: `error`
**Descripción**: Guarda cualquier estructura como JSON usando la instancia específica del CacheService.

---

#### **GetJSON() (CacheService)**
```go
func (c *CacheService) GetJSON(ctx context.Context, key string, dest interface{}) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `key string`: Clave a obtener
- `dest interface{}`: Estructura destino para deserializar

**Parámetros de salida**: `error`
**Descripción**: Obtiene y decodifica JSON a una estructura usando la instancia específica del CacheService.

---

#### **Delete() (CacheService)**
```go
func (c *CacheService) Delete(ctx context.Context, keys ...string) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `keys ...string`: Claves a eliminar

**Parámetros de salida**: `error`
**Descripción**: Elimina una o más claves usando la instancia específica del CacheService.

---

### 🛡️ Funciones Helper

#### **executeRedisOperation()**
```go
func executeRedisOperation(ctx context.Context, operation, key string, fn func() error) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `operation string`: Nombre de la operación para logging
- `key string`: Clave de la operación para logging
- `fn func() error`: Función a ejecutar

**Parámetros de salida**: `error`
**Descripción**: Función privada que ejecuta una operación Redis con logging para funciones globales.

---

#### **executeServiceOperation() (CacheService)**
```go
func (c *CacheService) executeServiceOperation(ctx context.Context, operation, key string, fn func() error) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `operation string`: Nombre de la operación para logging
- `key string`: Clave de la operación para logging
- `fn func() error`: Función a ejecutar

**Parámetros de salida**: `error`
**Descripción**: Método privado que ejecuta una operación Redis con logging para CacheService.

---

#### **getEnv()**
```go
func getEnv(key, defaultValue string) string
```

**Parámetros de entrada**: 
- `key string`: Nombre de la variable de entorno
- `defaultValue string`: Valor por defecto

**Parámetros de salida**: `string`
**Descripción**: Función helper privada que obtiene una variable de entorno con valor por defecto.

---

#### **getDuration()**
```go
func getDuration(key string, defaultValue time.Duration) time.Duration
```

**Parámetros de entrada**: 
- `key string`: Nombre de la variable de entorno
- `defaultValue time.Duration`: Valor por defecto

**Parámetros de salida**: `time.Duration`
**Descripción**: Función helper privada que obtiene una duración desde variable de entorno con valor por defecto.

---

## 📈 Características Principales Redis

### ✅ **Dual Interface**
- **Global Functions**: Para backward compatibility
- **CacheService**: Para dependency injection y nuevos desarrollos

### ✅ **Resiliencia**
- Circuit breaker integrado por instancia o global
- Timeout configurables
- Detección automática de circuit breaker abierto

### ✅ **Observabilidad**
- Logging detallado de operaciones
- Métricas de rendimiento
- Detección de operaciones lentas

### ✅ **Operaciones**
- **Básicas**: Set, Get, Delete
- **JSON**: SetJSON, GetJSON con serialización automática
- **Específicas**: Cache de validaciones con formato estándar

### ✅ **Configuración**
- Variables de entorno automáticas
- Configuración personalizada
- Pool de conexiones configurable

---

## 🚀 Ejemplo de Uso Redis

### **Uso Global (Backward Compatibility)**
```go
// Inicializar
err := redis.Init()
if err != nil {
    log.Fatal(err)
}

// Operaciones básicas
err = redis.Set(ctx, "key", "value", 5*time.Minute)
value, err := redis.Get(ctx, "key")

// Operaciones JSON
err = redis.SetJSON(ctx, "user:123", user, time.Hour)
err = redis.GetJSON(ctx, "user:123", &user)

// Cache específico
err = redis.SetValidationCache(ctx, "service", 123, data, time.Hour)
err = redis.GetValidationCache(ctx, "service", 123, &data)
```

### **Uso con CacheService (Recomendado)**
```go
// Crear servicio
cacheService := redis.NewCacheService(&redis.CacheConfig{
    RedisAddr: "localhost:6379",
    Logger: myLogger,
    EnableOperationLogging: true,
})

// Operaciones con instancia específica
err = cacheService.Set(ctx, "key", "value", 5*time.Minute)
value, err := cacheService.Get(ctx, "key")
err = cacheService.SetJSON(ctx, "user:123", user, time.Hour)
```

---

## � Módulo: pkg/db/queue

### 🏗️ Structs y Tipos

#### **Queue**
```go
type Queue struct {
    Name           string
    client         *redis.Client
    circuitBreaker *circuitbreaker.Breaker
    logger         *logging.Logger
    config         *QueueRedisConfig
}
```

**Descripción**: Representa una cola FIFO usando Redis con circuit breaker integrado y logging.

**Campos**:
- `Name`: Nombre de la cola (con prefijo "queue:" automático)
- `client`: Cliente Redis para operaciones
- `circuitBreaker`: Circuit breaker para resiliencia (opcional)
- `logger`: Logger integrado para operaciones
- `config`: Configuración de la cola

---

#### **QueueRedisConfig**
```go
type QueueRedisConfig struct {
    RedisClient                 *redis.Client
    Logger                      *logging.Logger
    ServiceName                 string
    ComponentName               string
    EnableDetailedLogging       bool
    EnableErrorLogging          bool
    EnableCircuitBreakerLogging bool
    CircuitBreakerEnabled       bool
    CircuitBreakerMaxFailures   int
    CircuitBreakerTimeout       time.Duration
    CircuitBreakerResetTimeout  time.Duration
}
```

**Descripción**: Configuración completa para el comportamiento de la cola.

**Campos**:
- `RedisClient`: Cliente Redis a usar
- `Logger`: Logger personalizado (opcional)
- `ServiceName`: Nombre del servicio
- `ComponentName`: Nombre del componente
- `EnableDetailedLogging`: Log de operaciones exitosas
- `EnableErrorLogging`: Log de errores (recomendado: true)
- `EnableCircuitBreakerLogging`: Log de eventos del circuit breaker
- `CircuitBreakerEnabled`: Habilita circuit breaker (por defecto true)
- `CircuitBreakerMaxFailures`: Número máximo de fallos (por defecto 3)
- `CircuitBreakerTimeout`: Timeout del circuit breaker (por defecto 5s)
- `CircuitBreakerResetTimeout`: Tiempo de reset (por defecto 15s)

---

#### **Processor**
```go
type Processor func(item interface{}) error
```

**Descripción**: Tipo de función que define cómo procesar elementos de la cola.

---

#### **WorkerCallbacks**
```go
type WorkerCallbacks struct {
    OnSuccess func(item interface{})
    OnError   func(item interface{}, err error)
}
```

**Descripción**: Permite definir acciones en éxito y error del procesamiento.

**Campos**:
- `OnSuccess`: Se llama cuando el procesamiento es exitoso (opcional)
- `OnError`: Se llama cuando se agotan los reintentos (opcional)

---

#### **WorkerOptions**
```go
type WorkerOptions struct {
    PollInterval        time.Duration
    RetryCount          int
    RetryDelay          time.Duration
    PanicHandler        func(error)
    Callbacks           WorkerCallbacks
    Logger              *logging.Logger
    ServiceName         string
    EnableWorkerLogging bool
    EnableJobLogging    bool
}
```

**Descripción**: Configura el comportamiento del worker.

**Campos**:
- `PollInterval`: Intervalo entre intentos
- `RetryCount`: Intentos antes de descartar
- `RetryDelay`: Tiempo entre reintentos
- `PanicHandler`: Manejo de pánicos
- `Callbacks`: Callbacks de éxito y error
- `Logger`: Logger personalizado (opcional)
- `ServiceName`: Nombre del servicio
- `EnableWorkerLogging`: Log de eventos del worker
- `EnableJobLogging`: Log de jobs individuales

---

#### **Retryable**
```go
type Retryable interface {
    GetAttempts() int
    SetAttempts(int)
}
```

**Descripción**: Interfaz para elementos que pueden rastrear intentos de procesamiento.

---

### 🏗️ Constructores

#### **New()**
```go
func New(name string, client *redis.Client) *Queue
```

**Parámetros de entrada**: 
- `name string`: Nombre de la cola
- `client *redis.Client`: Cliente Redis a usar

**Parámetros de salida**: `*Queue`
**Descripción**: Crea una nueva instancia de cola (mantiene compatibilidad con worker.go). Usa configuración por defecto desde variables de entorno.

---

#### **NewQueue()**
```go
func NewQueue(name string, config *QueueRedisConfig) *Queue
```

**Parámetros de entrada**: 
- `name string`: Nombre de la cola
- `config *QueueRedisConfig`: Configuración personalizada

**Parámetros de salida**: `*Queue`
**Descripción**: Crea una nueva instancia de cola con circuit breaker transparente y configuración completa.

---

#### **DefaultWorkerOptions()**
```go
func DefaultWorkerOptions() *WorkerOptions
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*WorkerOptions`
**Descripción**: Retorna opciones de worker por defecto con configuración desde variables de entorno.

---

#### **WorkerOptionsWithCallbacks()**
```go
func WorkerOptionsWithCallbacks(onSuccess func(item interface{}), onError func(item interface{}, err error)) *WorkerOptions
```

**Parámetros de entrada**: 
- `onSuccess func(item interface{})`: Callback de éxito
- `onError func(item interface{}, err error)`: Callback de error

**Parámetros de salida**: `*WorkerOptions`
**Descripción**: Retorna WorkerOptions con opciones por defecto y los callbacks especificados.

---

### 🔧 Funciones Helper

#### **resolveLogger()**
```go
func resolveLogger(config *QueueRedisConfig) *logging.Logger
```

**Parámetros de entrada**: 
- `config *QueueRedisConfig`: Configuración de la cola

**Parámetros de salida**: `*logging.Logger`
**Descripción**: Función privada que resuelve qué logger usar con fallback inteligente.

---

#### **getEnv()**
```go
func getEnv(key, defaultValue string) string
```

**Parámetros de entrada**: 
- `key string`: Nombre de la variable de entorno
- `defaultValue string`: Valor por defecto

**Parámetros de salida**: `string`
**Descripción**: Función helper privada para obtener variables de entorno con valor por defecto.

---

#### **getEnvInt()**
```go
func getEnvInt(key string, defaultValue int) int
```

**Parámetros de entrada**: 
- `key string`: Nombre de la variable de entorno
- `defaultValue int`: Valor por defecto

**Parámetros de salida**: `int`
**Descripción**: Función helper privada para obtener variables de entorno enteras con valor por defecto.

---

### ⚡ Métodos de la Cola

#### **Enqueue()**
```go
func (q *Queue) Enqueue(ctx context.Context, item interface{}) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `item interface{}`: Elemento a agregar a la cola

**Parámetros de salida**: `error`
**Descripción**: Agrega un elemento al final de la cola con serialización JSON automática y circuit breaker.

---

#### **Dequeue()**
```go
func (q *Queue) Dequeue(ctx context.Context, timeout time.Duration, dest interface{}) (bool, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `timeout time.Duration`: Timeout para operación bloqueante (si > 0 usa BRPOP, sino RPOP)
- `dest interface{}`: Estructura destino para deserializar

**Parámetros de salida**: 
- `bool`: True si se obtuvo un elemento, false si la cola está vacía
- `error`: Error de operación

**Descripción**: Extrae y devuelve el primer elemento de la cola con deserialización JSON automática.

---

#### **Requeue()**
```go
func (q *Queue) Requeue(ctx context.Context) func(item interface{}, err error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación

**Parámetros de salida**: `func(item interface{}, err error)`
**Descripción**: Retorna una función que vuelve a poner el item fallido al final de la cola para reintentos futuros.

---

#### **RequeueWithLimit()**
```go
func (q *Queue) RequeueWithLimit(ctx context.Context, maxAttempts int) func(item interface{}, err error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `maxAttempts int`: Número máximo de intentos

**Parámetros de salida**: `func(item interface{}, err error)`
**Descripción**: Retorna una función que vuelve a poner el item en la cola solo si no ha excedido el límite de intentos.

---

#### **Length()**
```go
func (q *Queue) Length(ctx context.Context) (int64, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación

**Parámetros de salida**: 
- `int64`: Número de elementos en la cola
- `error`: Error de operación

**Descripción**: Retorna el número de elementos en la cola con circuit breaker.

---

#### **IsEmpty()**
```go
func (q *Queue) IsEmpty(ctx context.Context) (bool, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación

**Parámetros de salida**: 
- `bool`: True si la cola está vacía
- `error`: Error de operación

**Descripción**: Verifica si la cola está vacía.

---

#### **Purge()**
```go
func (q *Queue) Purge(ctx context.Context) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación

**Parámetros de salida**: `error`
**Descripción**: Elimina todos los elementos de la cola con circuit breaker.

---

#### **Peek()**
```go
func (q *Queue) Peek(ctx context.Context, n int64, dest interface{}) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `n int64`: Número máximo de elementos a obtener
- `dest interface{}`: Debe ser *[]interface{} para recibir los elementos

**Parámetros de salida**: `error`
**Descripción**: Obtiene hasta n elementos del frente de la cola sin eliminarlos.

---

#### **Remove()**
```go
func (q *Queue) Remove(ctx context.Context, item interface{}) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `item interface{}`: Elemento a eliminar

**Parámetros de salida**: `error`
**Descripción**: Elimina la primera ocurrencia de un elemento igual al dado con circuit breaker.

---

#### **GetCircuitBreakerState()**
```go
func (q *Queue) GetCircuitBreakerState() circuitbreaker.State
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `circuitbreaker.State`
**Descripción**: Retorna el estado actual del circuit breaker (para observabilidad).

---

#### **IsCircuitBreakerEnabled()**
```go
func (q *Queue) IsCircuitBreakerEnabled() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Verifica si el circuit breaker está habilitado.

---

#### **Health()**
```go
func (q *Queue) Health(ctx context.Context) error
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación

**Parámetros de salida**: `error`
**Descripción**: Verifica la salud de la conexión Redis con circuit breaker.

---

### 🔄 Métodos del Worker

#### **StartWorker()**
```go
func (q *Queue) StartWorker(ctx context.Context, processor Processor, itemType interface{}, options *WorkerOptions)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto para controlar el ciclo de vida del worker
- `processor Processor`: Función que procesa cada elemento
- `itemType interface{}`: Tipo de elemento a procesar (ej: &MyJob{})
- `options *WorkerOptions`: Opciones de configuración del worker

**Parámetros de salida**: Ninguno
**Descripción**: Inicia un worker para procesar la cola automáticamente en una goroutine separada.

---

#### **processNextItem()**
```go
func (q *Queue) processNextItem(ctx context.Context, processor Processor, itemType interface{}, options *WorkerOptions, workerLogger *logging.Logger, workerID string)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `processor Processor`: Función procesadora
- `itemType interface{}`: Tipo de elemento
- `options *WorkerOptions`: Opciones del worker
- `workerLogger *logging.Logger`: Logger específico del worker
- `workerID string`: ID único del worker

**Parámetros de salida**: Ninguno
**Descripción**: Método privado que procesa el siguiente elemento de la cola con manejo de reintentos y circuit breaker.

---

## 📈 Características Principales Queue

### ✅ **Cola FIFO Resiliente**
- Implementación FIFO usando Redis LPUSH/RPOP
- Circuit breaker integrado por cola
- Operaciones bloqueantes y no bloqueantes

### ✅ **Worker Automático**
- Procesamiento automático en background
- Reintentos configurables con delay
- Manejo de pánicos y errores

### ✅ **Observabilidad Completa**
- Logging detallado de operaciones
- Métricas de procesamiento
- Estados de circuit breaker
- Health checks

### ✅ **Serialización Automática**
- JSON automático para cualquier tipo
- Deserialización type-safe
- Manejo de errores de serialización

### ✅ **Requeue Inteligente**
- Requeue simple para reintentos
- Requeue con límite de intentos
- Interfaz Retryable para tracking

---

## 🚀 Ejemplo de Uso Queue

### **Uso Básico de Cola**
```go
// Crear cola
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
queue := queue.New("my-queue", client)

// Agregar elementos
job := MyJob{ID: 1, Task: "process"}
err := queue.Enqueue(ctx, job)

// Procesar elementos
var result MyJob
hasItem, err := queue.Dequeue(ctx, 5*time.Second, &result)
if hasItem {
    // Procesar result
}

// Operaciones de cola
length, _ := queue.Length(ctx)
isEmpty, _ := queue.IsEmpty(ctx)
```

### **Worker Automático**
```go
// Definir procesador
processor := func(item interface{}) error {
    job := item.(*MyJob)
    return processJob(job)
}

// Configurar worker
options := queue.DefaultWorkerOptions()
options.RetryCount = 5
options.Callbacks.OnError = func(item interface{}, err error) {
    log.Printf("Job failed: %v", err)
}

// Iniciar worker
queue.StartWorker(ctx, processor, &MyJob{}, options)
```

### **Cola con Configuración Avanzada**
```go
// Configuración personalizada
config := &queue.QueueRedisConfig{
    RedisClient:                 client,
    Logger:                      myLogger,
    EnableDetailedLogging:       true,
    EnableCircuitBreakerLogging: true,
    CircuitBreakerMaxFailures:   5,
}

// Crear cola configurada
queue := queue.NewQueue("advanced-queue", config)
```

---

## 📦 Módulo: pkg/httpclient

### 🏗️ Structs y Tipos

#### **Client**
```go
type Client struct {
    httpClient     *http.Client
    config         *Config
    circuitBreaker *circuitbreaker.Breaker
    logger         *logging.Logger
}
```

**Descripción**: Cliente HTTP mejorado con circuit breaker, reintentos y logging integrado.

**Campos**:
- `httpClient`: Cliente HTTP estándar de Go
- `config`: Configuración del cliente
- `circuitBreaker`: Circuit breaker para resiliencia (opcional)
- `logger`: Logger integrado para operaciones

---

#### **Config**
```go
type Config struct {
    Timeout                     time.Duration
    DialTimeout                 time.Duration
    TLSHandshakeTimeout         time.Duration
    IdleConnTimeout             time.Duration
    MaxIdleConns                int
    MaxIdleConnsPerHost         int
    RetryCount                  int
    RetryWaitMin                time.Duration
    RetryWaitMax                time.Duration
    RetryMaxWaitTime            time.Duration
    TLSConfig                   *tls.Config
    CircuitBreakerEnabled       bool
    CircuitBreakerMaxFailures   int
    CircuitBreakerTimeout       time.Duration
    Logger                      *logging.Logger
    ServiceName                 string
    ComponentName               string
    EnableRequestLogging        bool
    EnableErrorLogging          bool
    EnableRetryLogging          bool
    EnableCircuitBreakerLogging bool
    EnableSlowRequestLogging    bool
    SlowRequestThreshold        time.Duration
}
```

**Descripción**: Configuración completa del cliente HTTP.

**Campos**:
- `Timeout`: Timeout total de la request (por defecto 30s)
- `DialTimeout`: Timeout para establecer conexión (por defecto 5s)
- `TLSHandshakeTimeout`: Timeout para handshake TLS (por defecto 5s)
- `IdleConnTimeout`: Timeout para conexiones idle (por defecto 90s)
- `MaxIdleConns`: Máximo número de conexiones idle (por defecto 100)
- `MaxIdleConnsPerHost`: Máximo conexiones idle por host (por defecto 10)
- `RetryCount`: Número de reintentos (por defecto 3)
- `RetryWaitMin`: Tiempo mínimo entre reintentos (por defecto 500ms)
- `RetryWaitMax`: Tiempo máximo entre reintentos (por defecto 2s)
- `RetryMaxWaitTime`: Límite total de tiempo de reintentos (por defecto 0 = sin límite)
- `TLSConfig`: Configuración TLS personalizada
- `CircuitBreakerEnabled`: Habilita circuit breaker (por defecto true)
- `CircuitBreakerMaxFailures`: Máximo fallos para abrir circuit breaker (por defecto 5)
- `CircuitBreakerTimeout`: Timeout del circuit breaker (por defecto 10s)
- `Logger`: Logger personalizado (opcional)
- `ServiceName`: Nombre del servicio
- `ComponentName`: Nombre del componente
- `EnableRequestLogging`: Log de requests exitosos
- `EnableErrorLogging`: Log de errores (recomendado)
- `EnableRetryLogging`: Log de reintentos
- `EnableCircuitBreakerLogging`: Log de eventos del circuit breaker
- `EnableSlowRequestLogging`: Log de requests lentos
- `SlowRequestThreshold`: Umbral para requests lentos

---

#### **Request**
```go
type Request struct {
    Method  string
    URL     string
    Headers map[string]string
    Query   map[string]string
    Body    interface{}
}
```

**Descripción**: Estructura para construir solicitudes HTTP.

**Campos**:
- `Method`: Método HTTP (GET, POST, PUT, DELETE, etc.)
- `URL`: URL de la solicitud
- `Headers`: Headers HTTP personalizados
- `Query`: Parámetros de query
- `Body`: Cuerpo de la request (puede ser []byte, io.Reader, o struct para JSON)

---

#### **Response**
```go
type Response struct {
    StatusCode int
    Headers    http.Header
    Body       []byte
}
```

**Descripción**: Representa la respuesta HTTP.

**Campos**:
- `StatusCode`: Código de estado HTTP
- `Headers`: Headers de la respuesta
- `Body`: Cuerpo de la respuesta como bytes

---

#### **HTTPError**
```go
type HTTPError struct {
    StatusCode int
    Status     string
    Body       []byte
}
```

**Descripción**: Representa un error HTTP con código de estado.

**Campos**:
- `StatusCode`: Código de estado HTTP del error
- `Status`: Mensaje de estado HTTP
- `Body`: Cuerpo de la respuesta de error

---

### 🏗️ Variables de Error

#### **Errores Predefinidos**
```go
var (
    ErrRequestTimeout      = errors.New("request timeout")
    ErrTooManyRedirects    = errors.New("too many redirects")
    ErrCircuitOpen         = errors.New("circuit breaker is open")
    ErrMaxRetriesExceeded  = errors.New("max retries exceeded")
    ErrInvalidHTTPResponse = errors.New("invalid HTTP response")
)
```

**Descripción**: Errores comunes predefinidos para el cliente HTTP.

---

### 🏗️ Constructores

#### **New()**
```go
func New(config *Config) *Client
```

**Parámetros de entrada**: 
- `config *Config`: Configuración del cliente (si es nil, usa DefaultConfig())

**Parámetros de salida**: `*Client`
**Descripción**: Crea un nuevo cliente HTTP con configuración personalizada, circuit breaker y logging.

---

#### **DefaultConfig()**
```go
func DefaultConfig() *Config
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*Config`
**Descripción**: Retorna una configuración por defecto segura con valores desde variables de entorno.

---

#### **NewHTTPError()**
```go
func NewHTTPError(resp *http.Response, body []byte) error
```

**Parámetros de entrada**: 
- `resp *http.Response`: Respuesta HTTP con error
- `body []byte`: Cuerpo de la respuesta

**Parámetros de salida**: `error`
**Descripción**: Crea un nuevo error HTTP con información detallada.

---

### 🔧 Funciones Helper

#### **resolveLogger()**
```go
func resolveLogger(config *Config) *logging.Logger
```

**Parámetros de entrada**: 
- `config *Config`: Configuración del cliente

**Parámetros de salida**: `*logging.Logger`
**Descripción**: Función privada que resuelve qué logger usar con fallback inteligente.

---

#### **getEnv()**
```go
func getEnv(key, defaultValue string) string
```

**Parámetros de entrada**: 
- `key string`: Nombre de la variable de entorno
- `defaultValue string`: Valor por defecto

**Parámetros de salida**: `string`
**Descripción**: Función helper para obtener variables de entorno con valor por defecto.

---

#### **getDuration()**
```go
func getDuration(key string, defaultValue time.Duration) time.Duration
```

**Parámetros de entrada**: 
- `key string`: Nombre de la variable de entorno
- `defaultValue time.Duration`: Valor por defecto

**Parámetros de salida**: `time.Duration`
**Descripción**: Función helper para obtener duraciones desde variables de entorno.

---

#### **getEnvInt()**
```go
func getEnvInt(key string, defaultValue int) int
```

**Parámetros de entrada**: 
- `key string`: Nombre de la variable de entorno
- `defaultValue int`: Valor por defecto

**Parámetros de salida**: `int`
**Descripción**: Función helper para obtener enteros desde variables de entorno.

---

### ⚡ Métodos del Cliente

#### **Do()**
```go
func (c *Client) Do(ctx context.Context, req *Request) (*Response, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `req *Request`: Request a ejecutar

**Parámetros de salida**: 
- `*Response`: Respuesta HTTP
- `error`: Error de ejecución

**Descripción**: Ejecuta una solicitud HTTP con manejo de reintentos, circuit breaker y logging automático.

---

#### **Get()**
```go
func (c *Client) Get(ctx context.Context, url string, headers map[string]string) (*Response, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `url string`: URL de la solicitud
- `headers map[string]string`: Headers personalizados (opcional)

**Parámetros de salida**: 
- `*Response`: Respuesta HTTP
- `error`: Error de ejecución

**Descripción**: Realiza una solicitud GET simplificada.

---

#### **Post()**
```go
func (c *Client) Post(ctx context.Context, url string, body interface{}, headers map[string]string) (*Response, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `url string`: URL de la solicitud
- `body interface{}`: Cuerpo de la request
- `headers map[string]string`: Headers personalizados (opcional)

**Parámetros de salida**: 
- `*Response`: Respuesta HTTP
- `error`: Error de ejecución

**Descripción**: Realiza una solicitud POST con cuerpo.

---

#### **Put()**
```go
func (c *Client) Put(ctx context.Context, url string, body interface{}, headers map[string]string) (*Response, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `url string`: URL de la solicitud
- `body interface{}`: Cuerpo de la request
- `headers map[string]string`: Headers personalizados (opcional)

**Parámetros de salida**: 
- `*Response`: Respuesta HTTP
- `error`: Error de ejecución

**Descripción**: Realiza una solicitud PUT con cuerpo.

---

#### **Delete()**
```go
func (c *Client) Delete(ctx context.Context, url string, headers map[string]string) (*Response, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `url string`: URL de la solicitud
- `headers map[string]string`: Headers personalizados (opcional)

**Parámetros de salida**: 
- `*Response`: Respuesta HTTP
- `error`: Error de ejecución

**Descripción**: Realiza una solicitud DELETE.

---

#### **doRequestWithLogging()**
```go
func (c *Client) doRequestWithLogging(ctx context.Context, req *Request, baseFields map[string]interface{}, _ time.Time) (*Response, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación
- `req *Request`: Request a ejecutar
- `baseFields map[string]interface{}`: Campos base para logging
- `_ time.Time`: Tiempo de inicio (no usado)

**Parámetros de salida**: 
- `*Response`: Respuesta HTTP
- `error`: Error de ejecución

**Descripción**: Método privado que realiza la request HTTP real con reintentos y logging detallado.

---

#### **logFinalResult()**
```go
func (c *Client) logFinalResult(_ *Request, response *Response, err error, totalDuration time.Duration, baseFields map[string]interface{}, _ int)
```

**Parámetros de entrada**: 
- `_ *Request`: Request original (no usado)
- `response *Response`: Respuesta HTTP (opcional)
- `err error`: Error de ejecución (opcional)
- `totalDuration time.Duration`: Duración total de la operación
- `baseFields map[string]interface{}`: Campos base para logging
- `_ int`: Número de intentos (no usado)

**Parámetros de salida**: Ninguno
**Descripción**: Método privado que registra el resultado final de una request HTTP.

---

### ⚡ Métodos de Response

#### **ParseJSON()**
```go
func (r *Response) ParseJSON(dest interface{}) error
```

**Parámetros de entrada**: 
- `dest interface{}`: Estructura destino para deserializar

**Parámetros de salida**: `error`
**Descripción**: Decodifica el cuerpo de la respuesta JSON en la estructura destino.

---

#### **GetHeader()**
```go
func (r *Response) GetHeader(key string) string
```

**Parámetros de entrada**: 
- `key string`: Nombre del header

**Parámetros de salida**: `string`
**Descripción**: Obtiene el valor de un header de la respuesta.

---

#### **IsSuccess()**
```go
func (r *Response) IsSuccess() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Verifica si la respuesta fue exitosa (código 2xx).

---

#### **WriteBody()**
```go
func (r *Response) WriteBody(w io.Writer) error
```

**Parámetros de entrada**: 
- `w io.Writer`: Escritor destino

**Parámetros de salida**: `error`
**Descripción**: Escribe el cuerpo de la respuesta a un escritor.

---

### 🔄 Funciones de Reintentos

#### **shouldRetry()**
```go
func shouldRetry(err error) bool
```

**Parámetros de entrada**: 
- `err error`: Error a evaluar

**Parámetros de salida**: `bool`
**Descripción**: Función privada que determina si se debe reintentar una solicitud basada en el error.

---

#### **shouldRetryStatus()**
```go
func shouldRetryStatus(statusCode int) bool
```

**Parámetros de entrada**: 
- `statusCode int`: Código de estado HTTP

**Parámetros de salida**: `bool`
**Descripción**: Función privada que determina si un código de estado es retryable.

---

#### **calculateBackoff()**
```go
func calculateBackoff(config *Config, attempt int) time.Duration
```

**Parámetros de entrada**: 
- `config *Config`: Configuración del cliente
- `attempt int`: Número de intento actual

**Parámetros de salida**: `time.Duration`
**Descripción**: Función privada que calcula el tiempo de espera entre reintentos con backoff exponencial y jitter.

---

### 🛡️ Métodos de HTTPError

#### **Error()**
```go
func (e *HTTPError) Error() string
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `string`
**Descripción**: Implementa la interfaz error para HTTPError.

---

### 🔍 Funciones de Validación

#### **IsTimeoutError()**
```go
func IsTimeoutError(err error) bool
```

**Parámetros de entrada**: 
- `err error`: Error a verificar

**Parámetros de salida**: `bool`
**Descripción**: Verifica si el error es por timeout de red.

---

## 📈 Características Principales HTTPClient

### ✅ **Cliente Resiliente**
- Circuit breaker integrado para evitar cascading failures
- Reintentos automáticos con backoff exponencial y jitter
- Timeouts configurables por operación

### ✅ **Observabilidad Completa**
- Logging detallado de requests, responses y errores
- Métricas de duración y reintentos
- Estados de circuit breaker observables
- Detección de requests lentos

### ✅ **Configuración Flexible**
- Pool de conexiones configurables
- TLS personalizable
- Variables de entorno para configuración
- Logging granular por tipo de evento

### ✅ **API Simplificada**
- Métodos convenientes (Get, Post, Put, Delete)
- Serialización JSON automática
- Manejo transparente de query parameters
- Headers automáticos (Content-Type)

### ✅ **Manejo de Errores**
- Errores tipados para diferentes escenarios
- HTTPError con información detallada
- Validación de timeouts de red
- Códigos de estado retryables

---

## 🚀 Ejemplo de Uso HTTPClient

### **Uso Básico**
```go
// Crear cliente con configuración por defecto
client := httpclient.New(nil)

// GET simple
response, err := client.Get(ctx, "https://api.example.com/users", nil)
if err != nil {
    log.Fatal(err)
}

if response.IsSuccess() {
    var users []User
    err = response.ParseJSON(&users)
}
```

### **POST con JSON**
```go
// POST con datos JSON
user := User{Name: "John", Email: "john@example.com"}
response, err := client.Post(ctx, "https://api.example.com/users", user, map[string]string{
    "Authorization": "Bearer token123",
})

if err != nil {
    log.Printf("Request failed: %v", err)
}
```

### **Configuración Avanzada**
```go
// Cliente con configuración personalizada
config := &httpclient.Config{
    Timeout:                     10 * time.Second,
    RetryCount:                  5,
    CircuitBreakerMaxFailures:   3,
    EnableRequestLogging:        true,
    EnableRetryLogging:          true,
    SlowRequestThreshold:        2 * time.Second,
    Logger:                      myLogger,
}

client := httpclient.New(config)
```

### **Request Completa**
```go
// Request con todos los parámetros
request := &httpclient.Request{
    Method: "POST",
    URL:    "https://api.example.com/search",
    Headers: map[string]string{
        "Authorization": "Bearer token",
        "User-Agent":    "MyApp/1.0",
    },
    Query: map[string]string{
        "q":     "golang",
        "limit": "10",
    },
    Body: SearchRequest{
        Term:    "microservices",
        Filters: []string{"recent", "popular"},
    },
}

response, err := client.Do(ctx, request)
```

### **Manejo de Errores**
```go
response, err := client.Get(ctx, url, headers)
if err != nil {
    // Verificar tipo de error
    if httpclient.IsTimeoutError(err) {
        log.Println("Request timeout")
    }
    
    if errors.Is(err, httpclient.ErrCircuitOpen) {
        log.Println("Circuit breaker is open")
    }
    
    // Error HTTP con código de estado
    var httpErr *httpclient.HTTPError
    if errors.As(err, &httpErr) {
        log.Printf("HTTP error %d: %s", httpErr.StatusCode, string(httpErr.Body))
    }
}
```

---

## 📦 Módulo: pkg/logging

### 🏗️ Structs y Tipos

#### **Logger**
```go
type Logger struct {
    mu          sync.Mutex
    level       Level
    out         io.Writer
    formatter   Formatter
    fields      map[string]interface{}
    callerDepth int
}
```

**Descripción**: Estructura principal del logger con soporte para múltiples formateadores, campos contextuales y logging concurrente.

**Campos**:
- `mu`: Mutex para operaciones thread-safe
- `level`: Nivel mínimo de logging
- `out`: Writer de salida (stdout, archivo, etc.)
- `formatter`: Formateador de logs
- `fields`: Campos contextuales persistentes
- `callerDepth`: Profundidad para obtener información del llamador

---

#### **Config**
```go
type Config struct {
    Level       Level
    Output      io.Writer
    Formatter   Formatter
    CallerDepth int
}
```

**Descripción**: Configuración para crear un nuevo logger.

**Campos**:
- `Level`: Nivel mínimo de logging
- `Output`: Writer de salida (por defecto os.Stdout)
- `Formatter`: Formateador (por defecto TextFormatter)
- `CallerDepth`: Profundidad del caller (por defecto 3)

---

#### **LogEntry**
```go
type LogEntry struct {
    Time    time.Time
    Level   Level
    Message string
    File    string
    Line    int
    Fields  map[string]interface{}
}
```

**Descripción**: Representa una entrada de log individual.

**Campos**:
- `Time`: Timestamp del log
- `Level`: Nivel del log
- `Message`: Mensaje del log
- `File`: Archivo fuente
- `Line`: Línea del archivo fuente
- `Fields`: Campos adicionales contextuales

---

#### **Level**
```go
type Level int

const (
    DEBUG Level = iota
    INFO
    WARN
    ERROR
    FATAL
)
```

**Descripción**: Niveles de logging disponibles.

**Valores**:
- `DEBUG`: Información detallada para debugging
- `INFO`: Información general de operaciones
- `WARN`: Advertencias que no detienen la ejecución
- `ERROR`: Errores que pueden ser manejados
- `FATAL`: Errores críticos que terminan el programa

---

### 🏗️ Interfaces

#### **Formatter**
```go
type Formatter interface {
    Format(LogEntry) ([]byte, error)
}
```

**Descripción**: Interfaz para formatear entradas de log.

**Métodos**:
- `Format`: Convierte una entrada de log en bytes formateados

---

#### **Hook**
```go
type Hook interface {
    Process(entry *LogEntry)
}
```

**Descripción**: Interfaz para procesar entradas de log (webhooks, métricas, etc.)

**Métodos**:
- `Process`: Procesa una entrada de log

---

### 🏗️ Formateadores

#### **TextFormatter**
```go
type TextFormatter struct{}
```

**Descripción**: Formateador de texto plano legible.

---

#### **JSONFormatter**
```go
type JSONFormatter struct{}
```

**Descripción**: Formateador JSON compacto para herramientas de log.

---

#### **PrettyJSONFormatter**
```go
type PrettyJSONFormatter struct {
    Indent bool
}
```

**Descripción**: Formateador JSON con indentación opcional para debugging.

**Campos**:
- `Indent`: Si debe usar indentación para legibilidad

---

#### **DevelopmentFormatter**
```go
type DevelopmentFormatter struct {
    EnableColors bool
    CompactMode  bool
}
```

**Descripción**: Formateador amigable para desarrollo con colores y emojis.

**Campos**:
- `EnableColors`: Habilita colores ANSI
- `CompactMode`: Modo compacto para campos

---

#### **SmartFormatter**
```go
type SmartFormatter struct {
    ProductionFormatter  Formatter
    DevelopmentFormatter Formatter
    DebuggingFormatter   Formatter
}
```

**Descripción**: Formateador inteligente que selecciona automáticamente el formato según el entorno.

**Campos**:
- `ProductionFormatter`: Formateador para producción (JSONFormatter)
- `DevelopmentFormatter`: Formateador para desarrollo (DevelopmentFormatter)
- `DebuggingFormatter`: Formateador para debugging (PrettyJSONFormatter)

---

### 🏗️ Writers

#### **MultiWriter**
```go
type MultiWriter struct {
    writers []io.Writer
}
```

**Descripción**: Writer que escribe en múltiples destinos simultáneamente.

**Campos**:
- `writers`: Lista de writers destino

---

#### **FileWriter**
```go
type FileWriter struct {
    mu        sync.Mutex
    directory string
    filename  string
    file      *os.File
    current   string
}
```

**Descripción**: Writer que escribe en archivos con rotación diaria automática.

**Campos**:
- `mu`: Mutex para operaciones thread-safe
- `directory`: Directorio de archivos de log
- `filename`: Prefijo del nombre de archivo
- `file`: Archivo actual abierto
- `current`: Fecha actual del archivo

---

#### **HookedLogger**
```go
type HookedLogger struct {
    *Logger
    hooks []Hook
}
```

**Descripción**: Logger extendido con soporte para hooks.

**Campos**:
- `Logger`: Logger base embebido
- `hooks`: Lista de hooks para procesar logs

---

### 🏗️ Tipos de Entorno

#### **EnvironmentContext**
```go
type EnvironmentContext int

const (
    EnvironmentDevelopment EnvironmentContext = iota
    EnvironmentProduction
    EnvironmentDebugging
)
```

**Descripción**: Contextos de entorno para selección automática de formateo.

**Valores**:
- `EnvironmentDevelopment`: Entorno de desarrollo
- `EnvironmentProduction`: Entorno de producción
- `EnvironmentDebugging`: Entorno de debugging

---

### 🏗️ Tipos Funcionales

#### **HookFunc**
```go
type HookFunc func(entry *LogEntry)
```

**Descripción**: Tipo funcional que implementa la interfaz Hook.

---

#### **contextKey**
```go
type contextKey struct{}
```

**Descripción**: Tipo para keys de contexto (privado).

---

### 🏗️ Variables Globales

#### **levelNames**
```go
var levelNames = []string{
    "DEBUG",
    "INFO", 
    "WARN",
    "ERROR",
    "FATAL",
}
```

**Descripción**: Array de nombres de niveles para formateo.

---

#### **DefaultLogger**
```go
var DefaultLogger = New(Config{
    Level:       DEBUG,
    Output:      os.Stdout,
    Formatter:   NewSmartFormatter(),
    CallerDepth: 3,
})
```

**Descripción**: Logger global por defecto con SmartFormatter.

---

### 🏗️ Constructores

#### **New()**
```go
func New(config Config) *Logger
```

**Parámetros de entrada**: 
- `config Config`: Configuración del logger

**Parámetros de salida**: `*Logger`
**Descripción**: Crea un nuevo logger con la configuración especificada.

---

#### **NewSmartFormatter()**
```go
func NewSmartFormatter() *SmartFormatter
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*SmartFormatter`
**Descripción**: Crea un SmartFormatter con configuración por defecto.

---

#### **NewMultiWriter()**
```go
func NewMultiWriter(writers ...io.Writer) io.Writer
```

**Parámetros de entrada**: 
- `writers ...io.Writer`: Writers destino

**Parámetros de salida**: `io.Writer`
**Descripción**: Crea un MultiWriter que escribe en múltiples destinos.

---

#### **NewFileWriter()**
```go
func NewFileWriter(directory, filename string) (*FileWriter, error)
```

**Parámetros de entrada**: 
- `directory string`: Directorio para archivos de log
- `filename string`: Prefijo del nombre de archivo

**Parámetros de salida**: 
- `*FileWriter`: FileWriter creado
- `error`: Error de creación

**Descripción**: Crea un FileWriter con rotación diaria automática.

---

#### **NewHookedLogger()**
```go
func NewHookedLogger(logger *Logger) *HookedLogger
```

**Parámetros de entrada**: 
- `logger *Logger`: Logger base

**Parámetros de salida**: `*HookedLogger`
**Descripción**: Crea un HookedLogger basado en un logger existente.

---

### ⚡ Métodos del Logger

#### **WithFields()**
```go
func (l *Logger) WithFields(fields map[string]interface{}) *Logger
```

**Parámetros de entrada**: 
- `fields map[string]interface{}`: Campos contextuales

**Parámetros de salida**: `*Logger`
**Descripción**: Crea un nuevo logger con campos adicionales.

---

#### **SetLevel()**
```go
func (l *Logger) SetLevel(level Level)
```

**Parámetros de entrada**: 
- `level Level`: Nuevo nivel mínimo

**Parámetros de salida**: Ninguno
**Descripción**: Cambia el nivel mínimo de logging de forma thread-safe.

---

#### **Debug()**
```go
func (l *Logger) Debug(msg string, args ...interface{})
```

**Parámetros de entrada**: 
- `msg string`: Mensaje de log
- `args ...interface{}`: Argumentos para formateo

**Parámetros de salida**: Ninguno
**Descripción**: Registra un mensaje de nivel DEBUG.

---

#### **Info()**
```go
func (l *Logger) Info(msg string, args ...interface{})
```

**Parámetros de entrada**: 
- `msg string`: Mensaje de log
- `args ...interface{}`: Argumentos para formateo

**Parámetros de salida**: Ninguno
**Descripción**: Registra un mensaje de nivel INFO.

---

#### **Warn()**
```go
func (l *Logger) Warn(msg string, args ...interface{})
```

**Parámetros de entrada**: 
- `msg string`: Mensaje de log
- `args ...interface{}`: Argumentos para formateo

**Parámetros de salida**: Ninguno
**Descripción**: Registra un mensaje de nivel WARN.

---

#### **Error()**
```go
func (l *Logger) Error(msg string, args ...interface{})
```

**Parámetros de entrada**: 
- `msg string`: Mensaje de log
- `args ...interface{}`: Argumentos para formateo

**Parámetros de salida**: Ninguno
**Descripción**: Registra un mensaje de nivel ERROR.

---

#### **Fatal()**
```go
func (l *Logger) Fatal(msg string, args ...interface{})
```

**Parámetros de entrada**: 
- `msg string`: Mensaje de log
- `args ...interface{}`: Argumentos para formateo

**Parámetros de salida**: Ninguno
**Descripción**: Registra un mensaje de nivel FATAL y termina el programa con os.Exit(1).

---

#### **log()**
```go
func (l *Logger) log(level Level, msg string, args ...interface{})
```

**Parámetros de entrada**: 
- `level Level`: Nivel del mensaje
- `msg string`: Mensaje de log
- `args ...interface{}`: Argumentos para formateo

**Parámetros de salida**: Ninguno
**Descripción**: Método privado que realiza el logging real.

---

### ⚡ Métodos de Formateadores

#### **TextFormatter.Format()**
```go
func (f *TextFormatter) Format(entry LogEntry) ([]byte, error)
```

**Parámetros de entrada**: 
- `entry LogEntry`: Entrada de log a formatear

**Parámetros de salida**: 
- `[]byte`: Bytes formateados
- `error`: Error de formateo

**Descripción**: Formatea una entrada de log como texto plano.

---

#### **JSONFormatter.Format()**
```go
func (f *JSONFormatter) Format(entry LogEntry) ([]byte, error)
```

**Parámetros de entrada**: 
- `entry LogEntry`: Entrada de log a formatear

**Parámetros de salida**: 
- `[]byte`: Bytes formateados
- `error`: Error de formateo

**Descripción**: Formatea una entrada de log como JSON compacto.

---

#### **PrettyJSONFormatter.Format()**
```go
func (f *PrettyJSONFormatter) Format(entry LogEntry) ([]byte, error)
```

**Parámetros de entrada**: 
- `entry LogEntry`: Entrada de log a formatear

**Parámetros de salida**: 
- `[]byte`: Bytes formateados
- `error`: Error de formateo

**Descripción**: Formatea una entrada de log como JSON con indentación opcional.

---

#### **DevelopmentFormatter.Format()**
```go
func (f *DevelopmentFormatter) Format(entry LogEntry) ([]byte, error)
```

**Parámetros de entrada**: 
- `entry LogEntry`: Entrada de log a formatear

**Parámetros de salida**: 
- `[]byte`: Bytes formateados
- `error`: Error de formateo

**Descripción**: Formatea una entrada de log con formato amigable para desarrollo.

---

#### **SmartFormatter.Format()**
```go
func (f *SmartFormatter) Format(entry LogEntry) ([]byte, error)
```

**Parámetros de entrada**: 
- `entry LogEntry`: Entrada de log a formatear

**Parámetros de salida**: 
- `[]byte`: Bytes formateados
- `error`: Error de formateo

**Descripción**: Selecciona automáticamente el formateador según el entorno detectado.

---

### 🔧 Métodos Helper del DevelopmentFormatter

#### **formatLevel()**
```go
func (f *DevelopmentFormatter) formatLevel(level Level) string
```

**Parámetros de entrada**: 
- `level Level`: Nivel a formatear

**Parámetros de salida**: `string`
**Descripción**: Formatea un nivel con colores y emojis.

---

#### **getLevelEmoji()**
```go
func (f *DevelopmentFormatter) getLevelEmoji(level Level) string
```

**Parámetros de entrada**: 
- `level Level`: Nivel del log

**Parámetros de salida**: `string`
**Descripción**: Obtiene el emoji correspondiente a un nivel.

---

#### **formatFileInfo()**
```go
func (f *DevelopmentFormatter) formatFileInfo(file string, line int) string
```

**Parámetros de entrada**: 
- `file string`: Nombre del archivo
- `line int`: Número de línea

**Parámetros de salida**: `string`
**Descripción**: Formatea información de archivo y línea.

---

#### **formatFieldsCompact()**
```go
func (f *DevelopmentFormatter) formatFieldsCompact(fields map[string]interface{}) string
```

**Parámetros de entrada**: 
- `fields map[string]interface{}`: Campos a formatear

**Parámetros de salida**: `string`
**Descripción**: Formatea campos en modo compacto.

---

#### **formatFieldsExpanded()**
```go
func (f *DevelopmentFormatter) formatFieldsExpanded(fields map[string]interface{}) string
```

**Parámetros de entrada**: 
- `fields map[string]interface{}`: Campos a formatear

**Parámetros de salida**: `string`
**Descripción**: Formatea campos en modo expandido con emojis.

---

#### **getFieldEmoji()**
```go
func (f *DevelopmentFormatter) getFieldEmoji(fieldName string) string
```

**Parámetros de entrada**: 
- `fieldName string`: Nombre del campo

**Parámetros de salida**: `string`
**Descripción**: Obtiene el emoji correspondiente a un campo específico.

---

### ⚡ Métodos de Writers

#### **MultiWriter.Write()**
```go
func (mw *MultiWriter) Write(p []byte) (n int, err error)
```

**Parámetros de entrada**: 
- `p []byte`: Datos a escribir

**Parámetros de salida**: 
- `n int`: Bytes escritos
- `err error`: Error de escritura

**Descripción**: Escribe datos en todos los writers configurados.

---

#### **FileWriter.Write()**
```go
func (w *FileWriter) Write(p []byte) (n int, err error)
```

**Parámetros de entrada**: 
- `p []byte`: Datos a escribir

**Parámetros de salida**: 
- `n int`: Bytes escritos
- `err error`: Error de escritura

**Descripción**: Escribe datos con rotación automática diaria.

---

#### **FileWriter.rotate()**
```go
func (w *FileWriter) rotate() error
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `error`
**Descripción**: Método privado que rota el archivo de log.

---

#### **FileWriter.Close()**
```go
func (w *FileWriter) Close() error
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `error`
**Descripción**: Cierra el archivo de log actual.

---

### ⚡ Métodos de HookedLogger

#### **AddHook()**
```go
func (l *HookedLogger) AddHook(hook Hook)
```

**Parámetros de entrada**: 
- `hook Hook`: Hook a agregar

**Parámetros de salida**: Ninguno
**Descripción**: Agrega un hook al logger.

---

#### **HookedLogger.log()**
```go
func (l *HookedLogger) log(level Level, msg string, args ...interface{})
```

**Parámetros de entrada**: 
- `level Level`: Nivel del mensaje
- `msg string`: Mensaje de log
- `args ...interface{}`: Argumentos para formateo

**Parámetros de salida**: Ninguno
**Descripción**: Registra un mensaje procesando todos los hooks.

---

### 🌍 Funciones de Contexto

#### **FromContext()**
```go
func FromContext(ctx context.Context) *Logger
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de la operación

**Parámetros de salida**: `*Logger`
**Descripción**: Obtiene el logger del contexto o retorna DefaultLogger.

---

#### **WithContext()**
```go
func WithContext(ctx context.Context, logger *Logger) context.Context
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto base
- `logger *Logger`: Logger a agregar

**Parámetros de salida**: `context.Context`
**Descripción**: Agrega un logger al contexto.

---

#### **WithFieldsContext()**
```go
func WithFieldsContext(ctx context.Context, fields map[string]interface{}) context.Context
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto base
- `fields map[string]interface{}`: Campos adicionales

**Parámetros de salida**: `context.Context`
**Descripción**: Crea un nuevo contexto con campos adicionales en el logger.

---

### 🔍 Funciones de Detección de Entorno

#### **getEnvironmentContext()**
```go
func getEnvironmentContext() EnvironmentContext
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `EnvironmentContext`
**Descripción**: Detecta automáticamente el contexto de entorno actual.

---

#### **hasObservabilityTools()**
```go
func hasObservabilityTools() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Detecta si hay herramientas de observabilidad configuradas.

---

#### **isInContainer()**
```go
func isInContainer() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Detecta si la aplicación está ejecutándose en un contenedor.

---

#### **isInCI()**
```go
func isInCI() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Detecta si la aplicación está ejecutándose en un entorno CI/CD.

---

#### **isTerminal()**
```go
func isTerminal() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Detecta si la salida está conectada a una terminal.

---

#### **isDevelopmentEnvironment()**
```go
func isDevelopmentEnvironment() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: **DEPRECATED** - Usar getEnvironmentContext() en su lugar.

---

### ⚡ Métodos de HookFunc

#### **Process()**
```go
func (f HookFunc) Process(entry *LogEntry)
```

**Parámetros de entrada**: 
- `entry *LogEntry`: Entrada de log a procesar

**Parámetros de salida**: Ninguno
**Descripción**: Implementa la interfaz Hook para funciones.

---

## 📈 Características Principales Logging

### ✅ **SmartFormatter Inteligente**
- Detección automática de entorno (desarrollo, producción, debugging)
- Formatos optimizados por contexto (colores en terminal, JSON en producción)
- Variables de entorno para override manual
- Detección de herramientas de observabilidad

### ✅ **Múltiples Formateadores**
- TextFormatter: Texto plano legible
- JSONFormatter: JSON compacto para herramientas
- PrettyJSONFormatter: JSON indentado para debugging
- DevelopmentFormatter: Formato amigable con colores y emojis

### ✅ **Writers Avanzados**
- MultiWriter: Escritura simultánea a múltiples destinos
- FileWriter: Rotación automática diaria de archivos
- Integración con cualquier io.Writer

### ✅ **Sistema de Hooks**
- Procesamiento personalizado de logs
- Soporte para webhooks, métricas, alertas
- HookFunc para hooks funcionales simples

### ✅ **Contexto y Thread Safety**
- Logger contextual con Context API
- Campos persistentes y contextuales
- Operaciones thread-safe con mutex

### ✅ **Detección de Entorno**
- Kubernetes, Docker, CI/CD automático
- Herramientas de observabilidad (DataDog, Splunk, etc.)
- Variables de entorno estándar

---

## 🚀 Ejemplo de Uso Logging

### **Uso Básico**
```go
// Logger por defecto con SmartFormatter
logger := logging.DefaultLogger

logger.Info("Aplicación iniciada")
logger.WithFields(map[string]interface{}{
    "component": "database",
    "operation": "connect",
}).Info("Conectando a base de datos")
```

### **Logger Personalizado**
```go
// Logger con configuración específica
config := logging.Config{
    Level:     logging.INFO,
    Output:    os.Stdout,
    Formatter: logging.NewSmartFormatter(),
}

logger := logging.New(config)
```

### **Logger con Contexto**
```go
// Agregar logger al contexto
ctx := logging.WithContext(context.Background(), logger)

// Usar logger desde contexto
logger := logging.FromContext(ctx)
logger.Info("Operación completada")

// Agregar campos al contexto
ctx = logging.WithFieldsContext(ctx, map[string]interface{}{
    "user_id": "12345",
    "session": "abc-def",
})
```

### **FileWriter con Rotación**
```go
// Logger que escribe a archivo con rotación diaria
fileWriter, err := logging.NewFileWriter("./logs", "myapp")
if err != nil {
    panic(err)
}

logger := logging.New(logging.Config{
    Level:     logging.DEBUG,
    Output:    fileWriter,
    Formatter: logging.NewSmartFormatter(),
})
```

### **MultiWriter**
```go
// Logger que escribe a múltiples destinos
multiWriter := logging.NewMultiWriter(
    os.Stdout,                    // Console
    fileWriter,                   // Archivo
    &CustomWebhookWriter{},       // Webhook personalizado
)

logger := logging.New(logging.Config{
    Output: multiWriter,
    Formatter: logging.NewSmartFormatter(),
})
```

### **Logger con Hooks**
```go
// Logger con hooks personalizados
hookedLogger := logging.NewHookedLogger(logger)

// Hook funcional
hookedLogger.AddHook(logging.HookFunc(func(entry *logging.LogEntry) {
    if entry.Level >= logging.ERROR {
        // Enviar alerta por error
        sendAlert(entry)
    }
}))

// Hook personalizado
hookedLogger.AddHook(&MetricsHook{})
```

### **Formateo Manual**
```go
// Forzar formato específico con variables de entorno
os.Setenv("LOG_FORMAT", "json")        // JSON compacto
os.Setenv("LOG_FORMAT", "pretty")      // Formato desarrollo
os.Setenv("LOG_PRETTY", "true")        // JSON legible

// DevelopmentFormatter personalizado
devFormatter := &logging.DevelopmentFormatter{
    EnableColors: true,
    CompactMode:  false,
}

logger := logging.New(logging.Config{
    Formatter: devFormatter,
})
```

---

## 📦 Módulo: pkg/webserver

### 🏗️ Structs y Tipos

#### **Config**
```go
type Config struct {
    Port            string        `json:"port" env:"SERVER_PORT" default:"8080"`
    ReadTimeout     time.Duration `json:"read_timeout" env:"SERVER_READ_TIMEOUT" default:"10s"`
    WriteTimeout    time.Duration `json:"write_timeout" env:"SERVER_WRITE_TIMEOUT" default:"10s"`
    IdleTimeout     time.Duration `json:"idle_timeout" env:"SERVER_IDLE_TIMEOUT" default:"60s"`
    ShutdownTimeout time.Duration `json:"shutdown_timeout" env:"SERVER_SHUTDOWN_TIMEOUT" default:"10s"`
    EnableCORS      bool          `json:"enable_cors" env:"SERVER_ENABLE_CORS" default:"true"`
    CORSOrigins     []string      `json:"cors_origins" env:"SERVER_CORS_ORIGINS" default:"*"`
    TrustedProxies  []string      `json:"trusted_proxies" env:"SERVER_TRUSTED_PROXIES"`
    LogRequests     bool          `json:"log_requests" env:"SERVER_LOG_REQUESTS" default:"true"`
    Logger          *logging.Logger
}
```

**Descripción**: Configuración completa del servidor web con soporte para variables de entorno.

**Campos**:
- `Port`: Puerto del servidor (por defecto "8080")
- `ReadTimeout`: Timeout de lectura (por defecto 10s)
- `WriteTimeout`: Timeout de escritura (por defecto 10s)
- `IdleTimeout`: Timeout de conexiones idle (por defecto 60s)
- `ShutdownTimeout`: Timeout para graceful shutdown (por defecto 10s)
- `EnableCORS`: Habilita CORS (por defecto true)
- `CORSOrigins`: Orígenes permitidos para CORS (por defecto "*")
- `TrustedProxies`: Proxies de confianza
- `LogRequests`: Habilita logging de requests (por defecto true)
- `Logger`: Logger personalizado (opcional)

---

#### **Server**
```go
type Server struct {
    config        *Config
    logger        *logging.Logger
    router        *Router
    httpServer    *http.Server
    shutdownHooks []func()
}
```

**Descripción**: Servidor HTTP principal con router, middleware y shutdown hooks.

**Campos**:
- `config`: Configuración del servidor
- `logger`: Logger con contexto del módulo webserver
- `router`: Router para manejo de rutas
- `httpServer`: Servidor HTTP estándar de Go
- `shutdownHooks`: Funciones a ejecutar en shutdown

---

#### **Context**
```go
type Context struct {
    Request  *http.Request
    Response http.ResponseWriter
    values   map[interface{}]interface{}
}
```

**Descripción**: Contexto HTTP personalizado que encapsula request, response y valores contextuales.

**Campos**:
- `Request`: Petición HTTP
- `Response`: ResponseWriter para la respuesta
- `values`: Mapa de valores contextuales

---

#### **Router**
```go
type Router struct {
    mux         *http.ServeMux
    middlewares []MiddlewareFunc
    routes      []RouteInfo
}
```

**Descripción**: Router HTTP con soporte para middleware y grupos de rutas.

**Campos**:
- `mux`: ServeMux estándar de Go
- `middlewares`: Lista de middlewares globales
- `routes`: Información de rutas registradas

---

#### **RouteGroup**
```go
type RouteGroup struct {
    router     *Router
    prefix     string
    middleware []MiddlewareFunc
}
```

**Descripción**: Grupo de rutas con prefijo común y middleware específico.

**Campos**:
- `router`: Router padre
- `prefix`: Prefijo común para todas las rutas del grupo
- `middleware`: Middlewares específicos del grupo

---

#### **RouteInfo**
```go
type RouteInfo struct {
    Method  string
    Path    string
    Handler string
}
```

**Descripción**: Información sobre rutas registradas para documentación.

**Campos**:
- `Method`: Método HTTP (GET, POST, etc.)
- `Path`: Ruta o patrón
- `Handler`: Nombre del handler function

---

#### **responseWriterWrapper**
```go
type responseWriterWrapper struct {
    http.ResponseWriter
    status int
}
```

**Descripción**: Wrapper de ResponseWriter para capturar el código de estado HTTP.

**Campos**:
- `ResponseWriter`: ResponseWriter embebido
- `status`: Código de estado HTTP capturado

---

### 🏗️ Tipos Funcionales

#### **HandlerFunc**
```go
type HandlerFunc func(ctx *Context)
```

**Descripción**: Tipo para manejadores HTTP que reciben un Context personalizado.

---

#### **MiddlewareFunc**
```go
type MiddlewareFunc func(next http.Handler) http.Handler
```

**Descripción**: Tipo para funciones middleware que envuelven handlers HTTP.

---

### 🏗️ Constructores

#### **New()**
```go
func New(config *Config) *Server
```

**Parámetros de entrada**: 
- `config *Config`: Configuración del servidor

**Parámetros de salida**: `*Server`
**Descripción**: Crea una nueva instancia del servidor con la configuración especificada.

---

#### **NewRouter()**
```go
func NewRouter() *Router
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*Router`
**Descripción**: Crea un nuevo enrutador HTTP.

---

#### **NewContext()**
```go
func NewContext(w http.ResponseWriter, r *http.Request) *Context
```

**Parámetros de entrada**: 
- `w http.ResponseWriter`: ResponseWriter de la respuesta
- `r *http.Request`: Request HTTP

**Parámetros de salida**: `*Context`
**Descripción**: Crea un nuevo contexto HTTP personalizado.

---

### ⚡ Métodos del Server

#### **Start()**
```go
func (s *Server) Start()
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: Ninguno
**Descripción**: Inicia el servidor HTTP con graceful shutdown automático mediante señales.

---

#### **AddShutdownHook()**
```go
func (s *Server) AddShutdownHook(fn func())
```

**Parámetros de entrada**: 
- `fn func()`: Función a ejecutar durante el shutdown

**Parámetros de salida**: Ninguno
**Descripción**: Añade una función a ejecutar al apagar el servidor.

---

#### **Router()**
```go
func (s *Server) Router() *Router
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*Router`
**Descripción**: Devuelve el enrutador del servidor para configuración de rutas.

---

#### **loggingMiddleware()**
```go
func (s *Server) loggingMiddleware() MiddlewareFunc
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `MiddlewareFunc`
**Descripción**: Método privado que crea middleware para logging de peticiones HTTP.

---

#### **corsMiddleware()**
```go
func (s *Server) corsMiddleware() MiddlewareFunc
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `MiddlewareFunc`
**Descripción**: Método privado que crea middleware para manejo de CORS.

---

#### **recoveryMiddleware()**
```go
func (s *Server) recoveryMiddleware() MiddlewareFunc
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `MiddlewareFunc`
**Descripción**: Método privado que crea middleware para recuperación de pánicos.

---

### ⚡ Métodos del Context

#### **Set()**
```go
func (c *Context) Set(key, value interface{})
```

**Parámetros de entrada**: 
- `key interface{}`: Clave del valor
- `value interface{}`: Valor a almacenar

**Parámetros de salida**: Ninguno
**Descripción**: Establece un valor en el contexto.

---

#### **Get()**
```go
func (c *Context) Get(key interface{}) (interface{}, bool)
```

**Parámetros de entrada**: 
- `key interface{}`: Clave del valor a obtener

**Parámetros de salida**: 
- `interface{}`: Valor almacenado
- `bool`: true si existe la clave

**Descripción**: Obtiene un valor del contexto.

---

#### **Context()**
```go
func (c *Context) Context() context.Context
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `context.Context`
**Descripción**: Devuelve el contexto de la petición HTTP.

---

#### **WithContext()**
```go
func (c *Context) WithContext(ctx context.Context) *Context
```

**Parámetros de entrada**: 
- `ctx context.Context`: Nuevo contexto

**Parámetros de salida**: `*Context`
**Descripción**: Devuelve una nueva instancia con el contexto actualizado.

---

#### **JSON()**
```go
func (c *Context) JSON(status int, data interface{})
```

**Parámetros de entrada**: 
- `status int`: Código de estado HTTP
- `data interface{}`: Datos a serializar en JSON

**Parámetros de salida**: Ninguno
**Descripción**: Envía una respuesta JSON.

---

#### **Text()**
```go
func (c *Context) Text(status int, text string)
```

**Parámetros de entrada**: 
- `status int`: Código de estado HTTP
- `text string`: Texto a enviar

**Parámetros de salida**: Ninguno
**Descripción**: Envía una respuesta de texto plano.

---

#### **Error()**
```go
func (c *Context) Error(status int, message string)
```

**Parámetros de entrada**: 
- `status int`: Código de estado HTTP
- `message string`: Mensaje de error

**Parámetros de salida**: Ninguno
**Descripción**: Envía una respuesta de error en formato JSON.

---

#### **Redirect()**
```go
func (c *Context) Redirect(status int, url string)
```

**Parámetros de entrada**: 
- `status int`: Código de estado HTTP de redirección
- `url string`: URL de destino

**Parámetros de salida**: Ninguno
**Descripción**: Redirige a otra URL.

---

#### **NoContent()**
```go
func (c *Context) NoContent(status int)
```

**Parámetros de entrada**: 
- `status int`: Código de estado HTTP

**Parámetros de salida**: Ninguno
**Descripción**: Envía una respuesta sin contenido.

---

#### **File()**
```go
func (c *Context) File(filepath string)
```

**Parámetros de entrada**: 
- `filepath string`: Ruta del archivo a servir

**Parámetros de salida**: Ninguno
**Descripción**: Envía un archivo como respuesta.

---

### ⚡ Métodos del Router

#### **Use()**
```go
func (r *Router) Use(middleware MiddlewareFunc)
```

**Parámetros de entrada**: 
- `middleware MiddlewareFunc`: Middleware a añadir globalmente

**Parámetros de salida**: Ninguno
**Descripción**: Añade un middleware global al router.

---

#### **Handle()**
```go
func (r *Router) Handle(method, path string, handler HandlerFunc)
```

**Parámetros de entrada**: 
- `method string`: Método HTTP (GET, POST, etc.)
- `path string`: Ruta o patrón
- `handler HandlerFunc`: Handler para la ruta

**Parámetros de salida**: Ninguno
**Descripción**: Registra una ruta con su handler.

---

#### **ServeHTTP()**
```go
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request)
```

**Parámetros de entrada**: 
- `w http.ResponseWriter`: ResponseWriter
- `req *http.Request`: Request HTTP

**Parámetros de salida**: Ninguno
**Descripción**: Implementa http.Handler para manejar peticiones HTTP.

---

#### **Group()**
```go
func (r *Router) Group(prefix string, fn func(*RouteGroup))
```

**Parámetros de entrada**: 
- `prefix string`: Prefijo común para las rutas del grupo
- `fn func(*RouteGroup)`: Función que configura las rutas del grupo

**Parámetros de salida**: Ninguno
**Descripción**: Crea un grupo de rutas con un prefijo común.

---

#### **wrapHandler()**
```go
func (r *Router) wrapHandler(h HandlerFunc) http.HandlerFunc
```

**Parámetros de entrada**: 
- `h HandlerFunc`: Handler personalizado

**Parámetros de salida**: `http.HandlerFunc`
**Descripción**: Método privado que envuelve HandlerFunc en http.HandlerFunc.

---

#### **applyMiddlewares()**
```go
func (r *Router) applyMiddlewares(handler http.Handler) http.Handler
```

**Parámetros de entrada**: 
- `handler http.Handler`: Handler base

**Parámetros de salida**: `http.Handler`
**Descripción**: Método privado que aplica los middlewares al handler.

---

### ⚡ Métodos del RouteGroup

#### **RouteGroup.Use()**
```go
func (g *RouteGroup) Use(middleware MiddlewareFunc)
```

**Parámetros de entrada**: 
- `middleware MiddlewareFunc`: Middleware específico del grupo

**Parámetros de salida**: Ninguno
**Descripción**: Añade middleware específico al grupo de rutas.

---

#### **RouteGroup.Handle()**
```go
func (g *RouteGroup) Handle(method, path string, handler HandlerFunc)
```

**Parámetros de entrada**: 
- `method string`: Método HTTP
- `path string`: Ruta relativa al prefijo del grupo
- `handler HandlerFunc`: Handler para la ruta

**Parámetros de salida**: Ninguno
**Descripción**: Registra una ruta en el grupo con el prefijo aplicado.

---

#### **applyGroupMiddlewares()**
```go
func (g *RouteGroup) applyGroupMiddlewares(h HandlerFunc) HandlerFunc
```

**Parámetros de entrada**: 
- `h HandlerFunc`: Handler base

**Parámetros de salida**: `HandlerFunc`
**Descripción**: Método privado que aplica los middlewares del grupo.

---

### 🔧 Middlewares Disponibles

#### **AuthMiddleware()**
```go
func AuthMiddleware(validator func(token string) bool) MiddlewareFunc
```

**Parámetros de entrada**: 
- `validator func(token string) bool`: Función validadora de tokens

**Parámetros de salida**: `MiddlewareFunc`
**Descripción**: Middleware de autenticación básica basado en header Authorization.

---

### ⚡ Métodos de responseWriterWrapper

#### **WriteHeader()**
```go
func (w *responseWriterWrapper) WriteHeader(status int)
```

**Parámetros de entrada**: 
- `status int`: Código de estado HTTP

**Parámetros de salida**: Ninguno
**Descripción**: Captura el código de estado antes de escribir la respuesta.

---

### 🔧 Funciones Helper

#### **contains()**
```go
func contains(slice []string, item string) bool
```

**Parámetros de entrada**: 
- `slice []string`: Slice de strings
- `item string`: Item a buscar

**Parámetros de salida**: `bool`
**Descripción**: Función privada que verifica si un string está en un slice.

---

## 📈 Características Principales WebServer

### ✅ **Servidor HTTP Completo**
- Configuración mediante struct con tags para JSON y variables de entorno
- Graceful shutdown automático con hooks personalizables
- Timeouts configurables (read, write, idle, shutdown)
- Logging integrado con contexto de módulo

### ✅ **Router Avanzado**
- Enrutamiento basado en método HTTP y path
- Middleware global y por grupo de rutas
- Grupos de rutas con prefijos comunes
- Información de rutas registradas para documentación

### ✅ **Context Personalizado**
- Contexto HTTP extendido con valores contextuales
- Métodos convenientes para respuestas (JSON, Text, Error, etc.)
- Integración con context.Context de Go
- Manejo de archivos y redirecciones

### ✅ **Middleware Integrado**
- Logging automático de peticiones HTTP
- CORS configurable con orígenes específicos
- Recovery automático de pánicos
- Middleware de autenticación básica
- Soporte para middleware personalizado

### ✅ **Respuestas Tipadas**
- Métodos convenientes para diferentes tipos de respuesta
- Serialización JSON automática
- Manejo de errores estructurado
- Soporte para servir archivos estáticos

### ✅ **Configuración Flexible**
- Variables de entorno con valores por defecto
- CORS configurable por origen
- Proxies de confianza configurables
- Logging de requests opcional

---

## 🚀 Ejemplo de Uso WebServer

### **Servidor Básico**
```go
// Configuración básica
config := &webserver.Config{
    Port:        "8080",
    EnableCORS:  true,
    LogRequests: true,
}

// Crear servidor
server := webserver.New(config)

// Configurar rutas
router := server.Router()
router.Handle("GET", "/health", func(ctx *webserver.Context) {
    ctx.JSON(200, map[string]string{"status": "ok"})
})

// Iniciar servidor (bloquea hasta shutdown)
server.Start()
```

### **Configuración Avanzada**
```go
// Configuración completa
config := &webserver.Config{
    Port:            "3000",
    ReadTimeout:     15 * time.Second,
    WriteTimeout:    15 * time.Second,
    ShutdownTimeout: 5 * time.Second,
    EnableCORS:      true,
    CORSOrigins:     []string{"https://example.com", "https://app.example.com"},
    TrustedProxies:  []string{"10.0.0.0/8", "172.16.0.0/12"},
    LogRequests:     true,
    Logger:          customLogger,
}

server := webserver.New(config)
```

### **Middleware Personalizado**
```go
// Middleware de timing
timingMiddleware := func(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        log.Printf("Request took %v", time.Since(start))
    })
}

router := server.Router()
router.Use(timingMiddleware)

// Middleware de autenticación
authValidator := func(token string) bool {
    return token == "Bearer valid-token"
}
router.Use(webserver.AuthMiddleware(authValidator))
```

### **Grupos de Rutas**
```go
router := server.Router()

// Grupo API v1
router.Group("/api/v1", func(g *webserver.RouteGroup) {
    // Middleware específico del grupo
    g.Use(rateLimitMiddleware)
    
    // Rutas del grupo
    g.Handle("GET", "/users", getUsersHandler)
    g.Handle("POST", "/users", createUserHandler)
    g.Handle("GET", "/users/:id", getUserHandler)
})

// Grupo para archivos estáticos
router.Group("/static", func(g *webserver.RouteGroup) {
    g.Handle("GET", "/*filepath", func(ctx *webserver.Context) {
        ctx.File("./static" + ctx.Request.URL.Path)
    })
})
```

### **Handlers con Context**
```go
// Handler que usa el contexto personalizado
func userHandler(ctx *webserver.Context) {
    // Obtener parámetros
    userID := ctx.Request.URL.Query().Get("id")
    
    // Establecer valores en el contexto
    ctx.Set("user_id", userID)
    
    // Diferentes tipos de respuesta
    if userID == "" {
        ctx.Error(400, "User ID is required")
        return
    }
    
    user := getUserByID(userID)
    if user == nil {
        ctx.Error(404, "User not found")
        return
    }
    
    // Respuesta JSON
    ctx.JSON(200, user)
}

// Handler para archivos
func downloadHandler(ctx *webserver.Context) {
    filename := ctx.Request.URL.Query().Get("file")
    ctx.File("./uploads/" + filename)
}

// Handler de redirección
func redirectHandler(ctx *webserver.Context) {
    ctx.Redirect(302, "https://example.com")
}
```

### **Shutdown Hooks**
```go
server := webserver.New(config)

// Agregar hooks de shutdown
server.AddShutdownHook(func() {
    log.Println("Cerrando conexiones de base de datos...")
    db.Close()
})

server.AddShutdownHook(func() {
    log.Println("Limpiando recursos...")
    cleanup()
})

// El servidor se apagará gracefully con Ctrl+C
server.Start()
```

### **Manejo de Errores y Recovery**
```go
// El servidor incluye recovery automático
router := server.Router()

router.Handle("GET", "/panic", func(ctx *webserver.Context) {
    panic("Something went wrong!") // Será capturado automáticamente
})

// Respuestas de error estructuradas
router.Handle("POST", "/validate", func(ctx *webserver.Context) {
    if err := validateRequest(ctx.Request); err != nil {
        ctx.Error(400, err.Error())
        return
    }
    
    ctx.JSON(200, map[string]string{"message": "Valid request"})
})
```

---

## 📦 Módulo: pkg/circuitbreaker

### 🏗️ Structs y Tipos

#### **State**
```go
type State int

const (
    StateClosed State = iota
    StateOpen
    StateHalfOpen
)
```

**Descripción**: Enumeración que representa los estados del circuit breaker.

**Estados**:
- `StateClosed`: Operación normal, las llamadas son permitidas
- `StateOpen`: Circuito abierto, las llamadas fallan rápidamente
- `StateHalfOpen`: Probando si el servicio se ha recuperado

---

#### **Config**
```go
type Config struct {
    Name            string
    MaxFailures     int
    Timeout         time.Duration
    ResetTimeout    time.Duration
    MaxTestRequests int
    OnStateChange   func(name string, from State, to State)
}
```

**Descripción**: Configuración del circuit breaker.

**Campos**:
- `Name`: Nombre para logging y métricas
- `MaxFailures`: Número máximo de fallos antes de abrir el circuito
- `Timeout`: Tiempo antes de pasar de Open a Half-Open
- `ResetTimeout`: Tiempo antes de resetear el contador de fallos en estado Closed
- `MaxTestRequests`: Máximo número de requests de prueba en estado Half-Open
- `OnStateChange`: Callback cuando cambia el estado

---

#### **Breaker**
```go
type Breaker struct {
    mu              sync.RWMutex
    config          *Config
    state           State
    failureCount    int
    successCount    int
    lastFailureTime time.Time
    lastSuccessTime time.Time
    nextRetryTime   time.Time
}
```

**Descripción**: Implementación del patrón circuit breaker con protección thread-safe.

**Campos**:
- `mu`: Mutex para acceso concurrente
- `config`: Configuración del breaker
- `state`: Estado actual del circuit breaker
- `failureCount`: Contador de fallos
- `successCount`: Contador de éxitos
- `lastFailureTime`: Timestamp del último fallo
- `lastSuccessTime`: Timestamp del último éxito
- `nextRetryTime`: Tiempo del próximo intento en estado Open

---

#### **Metrics**
```go
type Metrics struct {
    Name            string    `json:"name"`
    State           State     `json:"state"`
    FailureCount    int       `json:"failure_count"`
    SuccessCount    int       `json:"success_count"`
    LastFailureTime time.Time `json:"last_failure_time"`
    LastSuccessTime time.Time `json:"last_success_time"`
    NextRetryTime   time.Time `json:"next_retry_time"`
}
```

**Descripción**: Métricas del circuit breaker con tags JSON para serialización.

**Campos**:
- `Name`: Nombre del circuit breaker
- `State`: Estado actual
- `FailureCount`: Número de fallos
- `SuccessCount`: Número de éxitos
- `LastFailureTime`: Último tiempo de fallo
- `LastSuccessTime`: Último tiempo de éxito
- `NextRetryTime`: Próximo tiempo de reintento

---

#### **Manager**
```go
type Manager struct {
    mu       sync.RWMutex
    breakers map[string]*Breaker
    config   *GlobalConfig
}
```

**Descripción**: Administrador de múltiples circuit breakers con configuración global.

**Campos**:
- `mu`: Mutex para acceso concurrente
- `breakers`: Mapa de circuit breakers por nombre
- `config`: Configuración global

---

#### **GlobalConfig**
```go
type GlobalConfig struct {
    Enabled             bool          `json:"enabled"`
    DefaultMaxFailures  int           `json:"default_max_failures"`
    DefaultTimeout      time.Duration `json:"default_timeout"`
    DefaultResetTimeout time.Duration `json:"default_reset_timeout"`
    EnableLogging       bool          `json:"enable_logging"`
}
```

**Descripción**: Configuración global para todos los circuit breakers.

**Campos**:
- `Enabled`: Habilita/deshabilita circuit breakers globalmente
- `DefaultMaxFailures`: Fallos máximos por defecto
- `DefaultTimeout`: Timeout por defecto
- `DefaultResetTimeout`: Reset timeout por defecto
- `EnableLogging`: Habilita logging de cambios de estado

---

#### **NoOpBreaker**
```go
type NoOpBreaker struct {
    name string
}
```

**Descripción**: Circuit breaker que no hace nada (cuando están deshabilitados).

**Campos**:
- `name`: Nombre del breaker

---

### 🏗️ Constructores

#### **New()**
```go
func New(config *Config) *Breaker
```

**Parámetros de entrada**: 
- `config *Config`: Configuración del circuit breaker

**Parámetros de salida**: `*Breaker`
**Descripción**: Crea un nuevo circuit breaker con la configuración especificada.

---

#### **DefaultConfig()**
```go
func DefaultConfig(name string) *Config
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Config`
**Descripción**: Devuelve una configuración por defecto sensible.

---

#### **NewManager()**
```go
func NewManager(config *GlobalConfig) *Manager
```

**Parámetros de entrada**: 
- `config *GlobalConfig`: Configuración global

**Parámetros de salida**: `*Manager`
**Descripción**: Crea un nuevo administrador de circuit breakers.

---

#### **DefaultGlobalConfig()**
```go
func DefaultGlobalConfig() *GlobalConfig
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*GlobalConfig`
**Descripción**: Devuelve la configuración global por defecto.

---

#### **LoadGlobalConfigFromEnv()**
```go
func LoadGlobalConfigFromEnv() *GlobalConfig
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*GlobalConfig`
**Descripción**: Carga configuración desde variables de entorno.

---

### ⚡ Métodos del State

#### **String()**
```go
func (s State) String() string
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `string`
**Descripción**: Devuelve la representación en string del estado.

---

### ⚡ Métodos del Breaker

#### **Execute()**
```go
func (b *Breaker) Execute(fn func() (interface{}, error)) (interface{}, error)
```

**Parámetros de entrada**: 
- `fn func() (interface{}, error)`: Función a ejecutar con protección

**Parámetros de salida**: 
- `interface{}`: Resultado de la función
- `error`: Error si ocurre

**Descripción**: Ejecuta la función dada con protección del circuit breaker.

---

#### **ExecuteContext()**
```go
func (b *Breaker) ExecuteContext(ctx context.Context, fn func(ctx context.Context) (interface{}, error)) (interface{}, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto de cancelación
- `fn func(ctx context.Context) (interface{}, error)`: Función a ejecutar

**Parámetros de salida**: 
- `interface{}`: Resultado de la función
- `error`: Error si ocurre

**Descripción**: Ejecuta la función dada con contexto y protección del circuit breaker.

---

#### **GetState()**
```go
func (b *Breaker) GetState() State
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `State`
**Descripción**: Devuelve el estado actual del circuit breaker.

---

#### **GetMetrics()**
```go
func (b *Breaker) GetMetrics() Metrics
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `Metrics`
**Descripción**: Devuelve las métricas actuales del circuit breaker.

---

#### **beforeRequest()**
```go
func (b *Breaker) beforeRequest() error
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `error`
**Descripción**: Método privado que verifica si la petición puede proceder.

---

#### **afterRequest()**
```go
func (b *Breaker) afterRequest(success bool)
```

**Parámetros de entrada**: 
- `success bool`: Si la petición fue exitosa

**Parámetros de salida**: Ninguno
**Descripción**: Método privado que registra el resultado de la petición.

---

#### **setState()**
```go
func (b *Breaker) setState(newState State)
```

**Parámetros de entrada**: 
- `newState State`: Nuevo estado

**Parámetros de salida**: Ninguno
**Descripción**: Método privado que cambia el estado y llama el callback.

---

#### **reset()**
```go
func (b *Breaker) reset()
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: Ninguno
**Descripción**: Método privado que resetea los contadores.

---

### ⚡ Métodos del Manager

#### **GetBreaker()**
```go
func (m *Manager) GetBreaker(name string) *Breaker
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Breaker`
**Descripción**: Devuelve un circuit breaker por nombre, creándolo si es necesario.

---

#### **GetBreakerWithConfig()**
```go
func (m *Manager) GetBreakerWithConfig(name string, config *Config) *Breaker
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker
- `config *Config`: Configuración personalizada

**Parámetros de salida**: `*Breaker`
**Descripción**: Devuelve un circuit breaker con configuración personalizada.

---

#### **GetAllMetrics()**
```go
func (m *Manager) GetAllMetrics() map[string]Metrics
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `map[string]Metrics`
**Descripción**: Devuelve métricas de todos los circuit breakers.

---

#### **createStateChangeCallback()**
```go
func (m *Manager) createStateChangeCallback() func(string, State, State)
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `func(string, State, State)`
**Descripción**: Método privado que crea callback para cambios de estado.

---

### 🔧 Funciones Helper de Nombres

#### **ForHTTP()**
```go
func ForHTTP(method, urlStr string) string
```

**Parámetros de entrada**: 
- `method string`: Método HTTP
- `urlStr string`: URL del servicio

**Parámetros de salida**: `string`
**Descripción**: Crea un nombre de circuit breaker para llamadas HTTP.

---

#### **ForDatabase()**
```go
func ForDatabase(dbType, connectionName string) string
```

**Parámetros de entrada**: 
- `dbType string`: Tipo de base de datos
- `connectionName string`: Nombre de la conexión

**Parámetros de salida**: `string`
**Descripción**: Crea un nombre de circuit breaker para operaciones de base de datos.

---

#### **ForRedis()**
```go
func ForRedis(operation string) string
```

**Parámetros de entrada**: 
- `operation string`: Operación de Redis

**Parámetros de salida**: `string`
**Descripción**: Crea un nombre de circuit breaker para operaciones Redis.

---

#### **ForQueue()**
```go
func ForQueue(queueName, operation string) string
```

**Parámetros de entrada**: 
- `queueName string`: Nombre de la cola
- `operation string`: Operación

**Parámetros de salida**: `string`
**Descripción**: Crea un nombre de circuit breaker para operaciones de cola.

---

#### **ForService()**
```go
func ForService(serviceName, operation string) string
```

**Parámetros de entrada**: 
- `serviceName string`: Nombre del servicio
- `operation string`: Operación

**Parámetros de salida**: `string`
**Descripción**: Crea un nombre de circuit breaker para llamadas de servicio.

---

### 🔧 Funciones Helper de Ejecución

#### **ExecuteHTTP()**
```go
func ExecuteHTTP(ctx context.Context, method, url string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto
- `method string`: Método HTTP
- `url string`: URL
- `fn func(ctx context.Context) (interface{}, error)`: Función a ejecutar

**Parámetros de salida**: 
- `interface{}`: Resultado
- `error`: Error si ocurre

**Descripción**: Ejecuta una llamada HTTP con protección de circuit breaker.

---

#### **ExecuteDatabase()**
```go
func ExecuteDatabase(ctx context.Context, dbType, connectionName string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto
- `dbType string`: Tipo de base de datos
- `connectionName string`: Nombre de conexión
- `fn func(ctx context.Context) (interface{}, error)`: Función a ejecutar

**Parámetros de salida**: 
- `interface{}`: Resultado
- `error`: Error si ocurre

**Descripción**: Ejecuta una operación de base de datos con protección de circuit breaker.

---

#### **ExecuteRedis()**
```go
func ExecuteRedis(ctx context.Context, operation string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto
- `operation string`: Operación Redis
- `fn func(ctx context.Context) (interface{}, error)`: Función a ejecutar

**Parámetros de salida**: 
- `interface{}`: Resultado
- `error`: Error si ocurre

**Descripción**: Ejecuta una operación Redis con protección de circuit breaker.

---

#### **ExecuteQueue()**
```go
func ExecuteQueue(ctx context.Context, queueName, operation string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto
- `queueName string`: Nombre de la cola
- `operation string`: Operación
- `fn func(ctx context.Context) (interface{}, error)`: Función a ejecutar

**Parámetros de salida**: 
- `interface{}`: Resultado
- `error`: Error si ocurre

**Descripción**: Ejecuta una operación de cola con protección de circuit breaker.

---

#### **ExecuteService()**
```go
func ExecuteService(ctx context.Context, serviceName, operation string, fn func(ctx context.Context) (interface{}, error)) (interface{}, error)
```

**Parámetros de entrada**: 
- `ctx context.Context`: Contexto
- `serviceName string`: Nombre del servicio
- `operation string`: Operación
- `fn func(ctx context.Context) (interface{}, error)`: Función a ejecutar

**Parámetros de salida**: 
- `interface{}`: Resultado
- `error`: Error si ocurre

**Descripción**: Ejecuta una llamada de servicio con protección de circuit breaker.

---

### 🔧 Funciones Helper de Configuración

#### **HTTPConfig()**
```go
func HTTPConfig(name string) *Config
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Config`
**Descripción**: Crea una configuración adecuada para clientes HTTP.

---

#### **DatabaseConfig()**
```go
func DatabaseConfig(name string) *Config
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Config`
**Descripción**: Crea una configuración adecuada para operaciones de base de datos.

---

#### **RedisConfig()**
```go
func RedisConfig(name string) *Config
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Config`
**Descripción**: Crea una configuración adecuada para operaciones Redis.

---

#### **QueueRedisConfig()**
```go
func QueueRedisConfig(name string) *Config
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Config`
**Descripción**: Crea una configuración adecuada para operaciones de cola.

---

### 🔧 Funciones Globales del Manager

#### **GetManager()**
```go
func GetManager() *Manager
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*Manager`
**Descripción**: Devuelve el administrador global de circuit breakers (singleton).

---

#### **Get()**
```go
func Get(name string) *Breaker
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Breaker`
**Descripción**: Devuelve un circuit breaker del administrador global.

---

#### **GetWithConfig()**
```go
func GetWithConfig(name string, config *Config) *Breaker
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker
- `config *Config`: Configuración personalizada

**Parámetros de salida**: `*Breaker`
**Descripción**: Devuelve un circuit breaker con configuración personalizada del administrador global.

---

#### **GetAllMetrics()**
```go
func GetAllMetrics() map[string]Metrics
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `map[string]Metrics`
**Descripción**: Devuelve todas las métricas del administrador global.

---

#### **IsEnabled()**
```go
func IsEnabled() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Devuelve si los circuit breakers están habilitados globalmente.

---

#### **newNoOpBreaker()**
```go
func newNoOpBreaker(name string) *Breaker
```

**Parámetros de entrada**: 
- `name string`: Nombre del circuit breaker

**Parámetros de salida**: `*Breaker`
**Descripción**: Función privada que crea un circuit breaker no-op.

---

### 🔧 Variables de Error

#### **ErrCircuitOpen**
```go
var ErrCircuitOpen = errors.New("circuit breaker is open")
```

**Descripción**: Error devuelto cuando el circuit breaker está abierto.

---

#### **ErrUnknownState**
```go
var ErrUnknownState = errors.New("circuit breaker is in unknown state")
```

**Descripción**: Error devuelto cuando el circuit breaker está en un estado desconocido.

---

### 🔧 Funciones de Error

#### **IsCircuitOpenError()**
```go
func IsCircuitOpenError(err error) bool
```

**Parámetros de entrada**: 
- `err error`: Error a verificar

**Parámetros de salida**: `bool`
**Descripción**: Verifica si un error es debido a que el circuit breaker está abierto.

---

## 📈 Características Principales Circuit Breaker

### ✅ **Patrón Circuit Breaker Completo**
- Estados: Closed, Open, Half-Open con transiciones automáticas
- Contadores de fallos y éxitos con timestamps
- Timeouts configurables para recovery y reset
- Callbacks personalizables para cambios de estado

### ✅ **Manager Global Thread-Safe**
- Administración centralizada de múltiples circuit breakers
- Configuración global con variables de entorno
- Creación lazy de circuit breakers por nombre
- Métricas agregadas de todos los breakers

### ✅ **Helpers Especializados**
- Funciones para nombrado automático por tipo de servicio
- Configuraciones preconfiguradas para HTTP, DB, Redis, Queue
- Funciones de ejecución convenientes con contexto
- Soporte para no-op cuando están deshabilitados

### ✅ **Configuración Flexible**
- Variables de entorno para configuración global
- Configuraciones específicas por tipo de servicio
- Callbacks personalizables para logging/métricas
- Habilitación/deshabilitación global

### ✅ **Thread Safety y Performance**
- RWMutex para acceso concurrente optimizado
- Manager singleton con lazy initialization
- Métricas en tiempo real sin bloqueos
- Callbacks asíncronos para evitar deadlocks

### ✅ **Integración con Context**
- Soporte completo para context.Context
- Cancelación automática de operaciones
- Timeouts a nivel de request
- Propagación de valores de contexto

---

## 🚀 Ejemplo de Uso Circuit Breaker

### **Uso Básico**
```go
// Crear circuit breaker con configuración por defecto
breaker := circuitbreaker.Get("my-service")

// Ejecutar función con protección
result, err := breaker.Execute(func() (interface{}, error) {
    // Tu lógica de negocio aquí
    return callExternalService()
})

if circuitbreaker.IsCircuitOpenError(err) {
    log.Println("Circuit breaker is open - service unavailable")
    return handleServiceUnavailable()
}
```

### **Configuración Personalizada**
```go
// Configuración específica para base de datos
config := &circuitbreaker.Config{
    Name:            "database-orders",
    MaxFailures:     3,
    Timeout:         15 * time.Second,
    ResetTimeout:    60 * time.Second,
    MaxTestRequests: 2,
    OnStateChange: func(name string, from, to circuitbreaker.State) {
        log.Printf("Circuit breaker %s: %s -> %s", name, from, to)
    },
}

breaker := circuitbreaker.GetWithConfig("database-orders", config)
```

### **Uso con Context**
```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// Ejecutar con contexto
result, err := breaker.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
    return database.QueryContext(ctx, "SELECT * FROM orders")
})

if err != nil {
    if circuitbreaker.IsCircuitOpenError(err) {
        log.Println("Database circuit breaker is open")
    } else if errors.Is(err, context.DeadlineExceeded) {
        log.Println("Database query timeout")
    }
}
```

### **Helpers para Servicios Específicos**
```go
// HTTP calls
result, err := circuitbreaker.ExecuteHTTP(ctx, "GET", "https://api.example.com/users", 
    func(ctx context.Context) (interface{}, error) {
        return httpClient.Get("https://api.example.com/users")
    })

// Database operations
users, err := circuitbreaker.ExecuteDatabase(ctx, "postgres", "main", 
    func(ctx context.Context) (interface{}, error) {
        return db.GetUsers(ctx)
    })

// Redis operations
value, err := circuitbreaker.ExecuteRedis(ctx, "get", 
    func(ctx context.Context) (interface{}, error) {
        return redisClient.Get(ctx, "user:123").Result()
    })
```

### **Configuraciones Preestablecidas**
```go
// Configuración para HTTP (5 fallos, 10s timeout, 30s reset)
httpBreaker := circuitbreaker.GetWithConfig("api-client", 
    circuitbreaker.HTTPConfig("api-client"))

// Configuración para DB (3 fallos, 15s timeout, 60s reset)
dbBreaker := circuitbreaker.GetWithConfig("database", 
    circuitbreaker.DatabaseConfig("database"))

// Configuración para Redis (3 fallos, 5s timeout, 20s reset)
redisBreaker := circuitbreaker.GetWithConfig("cache", 
    circuitbreaker.RedisConfig("cache"))
```

### **Monitoreo de Métricas**
```go
// Obtener métricas de un breaker específico
breaker := circuitbreaker.Get("my-service")
metrics := breaker.GetMetrics()

log.Printf("Circuit breaker %s:", metrics.Name)
log.Printf("  State: %s", metrics.State)
log.Printf("  Failures: %d", metrics.FailureCount)
log.Printf("  Successes: %d", metrics.SuccessCount)
log.Printf("  Last failure: %v", metrics.LastFailureTime)

// Obtener métricas de todos los breakers
allMetrics := circuitbreaker.GetAllMetrics()
for name, metrics := range allMetrics {
    log.Printf("Breaker %s is in state: %s", name, metrics.State)
}
```

### **Configuración con Variables de Entorno**
```bash
# Variables de entorno
export CIRCUIT_BREAKER_ENABLED=true
export CIRCUIT_BREAKER_MAX_FAILURES=5
export CIRCUIT_BREAKER_TIMEOUT=10s
export CIRCUIT_BREAKER_RESET_TIMEOUT=30s
export CIRCUIT_BREAKER_LOGGING=true
```

```go
// El manager usará automáticamente las variables de entorno
manager := circuitbreaker.GetManager()
breaker := manager.GetBreaker("auto-configured")

// Verificar si están habilitados
if circuitbreaker.IsEnabled() {
    log.Println("Circuit breakers are enabled")
}
```

### **Gestión de Estados**
```go
breaker := circuitbreaker.Get("service")

// Verificar estado actual
switch breaker.GetState() {
case circuitbreaker.StateClosed:
    log.Println("Service is healthy")
case circuitbreaker.StateOpen:
    log.Println("Service is down")
case circuitbreaker.StateHalfOpen:
    log.Println("Service is being tested")
}

// Configurar callback para cambios de estado
config := circuitbreaker.DefaultConfig("monitored-service")
config.OnStateChange = func(name string, from, to circuitbreaker.State) {
    // Enviar alerta, métrica, log, etc.
    if to == circuitbreaker.StateOpen {
        sendAlert(fmt.Sprintf("Service %s is down", name))
    } else if to == circuitbreaker.StateClosed {
        sendRecoveryNotification(fmt.Sprintf("Service %s recovered", name))
    }
}
```

---

## 📦 Módulo: pkg/config

### 🏗️ Structs y Tipos

#### **BaseConfig**
```go
type BaseConfig struct {
    Environment string           `json:"environment"`
    Port        string           `json:"port"`
    LogLevel    string           `json:"log_level"`
    Database    DatabaseConfig   `json:"database"`
    Redis       RedisConfig      `json:"redis"`
    Queue       QueueRedisConfig      `json:"queue"`
    Resolution  ResolutionConfig `json:"resolution"`
    ServiceName string           `json:"service_name"`
    HTTPClient  HTTPClientConfig `json:"http_client"`
}
```

**Descripción**: Configuración base completa del sistema con todos los módulos integrados.

**Campos**:
- `Environment`: Entorno de ejecución (development, staging, production)
- `Port`: Puerto del servidor HTTP
- `LogLevel`: Nivel de logging (debug, info, warn, error)
- `Database`: Configuración de base de datos
- `Redis`: Configuración de Redis
- `Queue`: Configuración de cola de mensajes
- `Resolution`: Configuración del módulo de resolución
- `ServiceName`: Nombre del servicio
- `HTTPClient`: Configuración del cliente HTTP

---

#### **DatabaseConfig**
```go
type DatabaseConfig struct {
    Host     string `json:"host"`
    Port     int    `json:"port"`
    Name     string `json:"name"`
    User     string `json:"user"`
    Password string `json:"password"`
}
```

**Descripción**: Configuración de conexión a base de datos.

**Campos**:
- `Host`: Host de la base de datos
- `Port`: Puerto de conexión
- `Name`: Nombre de la base de datos
- `User`: Usuario de conexión
- `Password`: Contraseña de conexión

---

#### **RedisConfig**
```go
type RedisConfig struct {
    Host     string `json:"host"`
    Address  string `json:"address"`
    Port     int    `json:"port"`
    Password string `json:"password"`
    Database int    `json:"database"`
    PoolSize int    `json:"pool_size"`
}
```

**Descripción**: Configuración de conexión a Redis.

**Campos**:
- `Host`: Host de Redis
- `Address`: Dirección completa (host:port)
- `Port`: Puerto de Redis
- `Password`: Contraseña de Redis
- `Database`: Número de base de datos Redis
- `PoolSize`: Tamaño del pool de conexiones

---

#### **QueueRedisConfig**
```go
type QueueRedisConfig struct {
    Host     string `json:"host"`
    Port     int    `json:"port"`
    User     string `json:"user"`
    Password string `json:"password"`
}
```

**Descripción**: Configuración de cola de mensajes (RabbitMQ).

**Campos**:
- `Host`: Host del broker de mensajes
- `Port`: Puerto de conexión
- `User`: Usuario de conexión
- `Password`: Contraseña de conexión

---

#### **ResolutionConfig**
```go
type ResolutionConfig struct {
    FactoryInterval time.Duration `json:"factory_interval"`
    BatchSize       int           `json:"batch_size"`
    MaxRetries      int           `json:"max_retries"`
    TimeoutSeconds  int           `json:"timeout_seconds"`
}
```

**Descripción**: Configuración del módulo de resolución.

**Campos**:
- `FactoryInterval`: Intervalo entre ejecuciones del factory
- `BatchSize`: Tamaño del lote de procesamiento
- `MaxRetries`: Número máximo de reintentos
- `TimeoutSeconds`: Timeout en segundos para operaciones

---

#### **HTTPClientConfig**
```go
type HTTPClientConfig struct {
    RequestTimeout time.Duration `json:"request_timeout"`
    MaxRetries     int           `json:"max_retries"`
    RetryWaitMin   time.Duration `json:"retry_wait_min"`
    RetryWaitMax   time.Duration `json:"retry_wait_max"`

    CircuitBreakerEnabled     bool          `json:"circuit_breaker_enabled"`
    CircuitBreakerMaxFailures int           `json:"circuit_breaker_max_failures"`
    CircuitBreakerTimeout     time.Duration `json:"circuit_breaker_timeout"`

    MaxIdleConns        int           `json:"max_idle_conns"`
    MaxIdleConnsPerHost int           `json:"max_idle_conns_per_host"`
    DialTimeout         time.Duration `json:"dial_timeout"`
    TLSHandshakeTimeout time.Duration `json:"tls_handshake_timeout"`
    IdleConnTimeout     time.Duration `json:"idle_conn_timeout"`

    EnableRequestLogging     bool          `json:"enable_request_logging"`
    EnableSlowRequestLogging bool          `json:"enable_slow_request_logging"`
    SlowRequestThreshold     time.Duration `json:"slow_request_threshold"`
}
```

**Descripción**: Configuración completa del cliente HTTP con circuit breaker, timeouts y observabilidad.

**Campos**:
- `RequestTimeout`: Timeout para requests HTTP
- `MaxRetries`: Número máximo de reintentos
- `RetryWaitMin`: Tiempo mínimo entre reintentos
- `RetryWaitMax`: Tiempo máximo entre reintentos
- `CircuitBreakerEnabled`: Habilita circuit breaker
- `CircuitBreakerMaxFailures`: Fallos máximos antes de abrir circuito
- `CircuitBreakerTimeout`: Timeout del circuit breaker
- `MaxIdleConns`: Máximo de conexiones idle
- `MaxIdleConnsPerHost`: Máximo de conexiones idle por host
- `DialTimeout`: Timeout para establecer conexión
- `TLSHandshakeTimeout`: Timeout para handshake TLS
- `IdleConnTimeout`: Timeout para conexiones idle
- `EnableRequestLogging`: Habilita logging de requests
- `EnableSlowRequestLogging`: Habilita logging de requests lentos
- `SlowRequestThreshold`: Umbral para considerar request lento

---

#### **ConfigLoader**
```go
type ConfigLoader interface {
    LoadBase() (*BaseConfig, error)
    Validate(config interface{}) error
}
```

**Descripción**: Interface para cargadores de configuración extensibles.

**Métodos**:
- `LoadBase()`: Carga la configuración base
- `Validate()`: Valida la configuración

---

#### **DefaultConfigLoader**
```go
type DefaultConfigLoader struct{}
```

**Descripción**: Implementación estándar del ConfigLoader.

---

### 🏗️ Constructores

#### **NewDefaultConfigLoader()**
```go
func NewDefaultConfigLoader() *DefaultConfigLoader
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `*DefaultConfigLoader`
**Descripción**: Crea una nueva instancia del cargador de configuración por defecto.

---

### ⚡ Métodos del DefaultConfigLoader

#### **LoadBase()**
```go
func (l *DefaultConfigLoader) LoadBase() (*BaseConfig, error)
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: 
- `*BaseConfig`: Configuración base cargada
- `error`: Error si ocurre

**Descripción**: Carga la configuración base común desde variables de entorno.

---

#### **Validate()**
```go
func (l *DefaultConfigLoader) Validate(config interface{}) error
```

**Parámetros de entrada**: 
- `config interface{}`: Configuración a validar

**Parámetros de salida**: `error`
**Descripción**: Valida la configuración base verificando campos requeridos y valores razonables.

---

### 🔧 Funciones Helper de Variables de Entorno

#### **GetEnv()**
```go
func GetEnv(key, defaultValue string) string
```

**Parámetros de entrada**: 
- `key string`: Clave de la variable de entorno
- `defaultValue string`: Valor por defecto

**Parámetros de salida**: `string`
**Descripción**: Obtiene una variable de entorno como string con valor por defecto.

---

#### **GetEnvInt()**
```go
func GetEnvInt(key string, defaultValue int) int
```

**Parámetros de entrada**: 
- `key string`: Clave de la variable de entorno
- `defaultValue int`: Valor por defecto

**Parámetros de salida**: `int`
**Descripción**: Obtiene una variable de entorno como entero con valor por defecto.

---

#### **GetEnvBool()**
```go
func GetEnvBool(key string, defaultValue bool) bool
```

**Parámetros de entrada**: 
- `key string`: Clave de la variable de entorno
- `defaultValue bool`: Valor por defecto

**Parámetros de salida**: `bool`
**Descripción**: Obtiene una variable de entorno como boolean con valor por defecto.

---

#### **GetEnvFloat64()**
```go
func GetEnvFloat64(key string, defaultValue float64) float64
```

**Parámetros de entrada**: 
- `key string`: Clave de la variable de entorno
- `defaultValue float64`: Valor por defecto

**Parámetros de salida**: `float64`
**Descripción**: Obtiene una variable de entorno como float64 con valor por defecto.

---

### 🔧 Funciones Helper de Validación de Entorno

#### **IsProduction()**
```go
func IsProduction() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Verifica si el entorno actual es producción.

---

#### **IsDevelopment()**
```go
func IsDevelopment() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Verifica si el entorno actual es desarrollo.

---

#### **IsStaging()**
```go
func IsStaging() bool
```

**Parámetros de entrada**: Ninguno
**Parámetros de salida**: `bool`
**Descripción**: Verifica si el entorno actual es staging.

---

### 🔧 Funciones Helper Privadas (usadas en LoadBase)

#### **getEnv()**
```go
func getEnv(key, defaultValue string) string
```

**Parámetros de entrada**: 
- `key string`: Clave de la variable de entorno
- `defaultValue string`: Valor por defecto

**Parámetros de salida**: `string`
**Descripción**: Función privada para obtener variables de entorno (usada internamente en LoadBase).

---

#### **getEnvInt()**
```go
func getEnvInt(key string, defaultValue int) int
```

**Parámetros de entrada**: 
- `key string`: Clave de la variable de entorno
- `defaultValue int`: Valor por defecto

**Parámetros de salida**: `int`
**Descripción**: Función privada para obtener variables de entorno como entero (usada internamente en LoadBase).

---

## 📈 Características Principales Config

### ✅ **Configuración Unificada**
- Struct BaseConfig que integra todas las configuraciones del sistema
- Configuraciones específicas por módulo (Database, Redis, Queue, etc.)
- Tags JSON para serialización y documentación
- Valores por defecto sensibles para todos los parámetros

### ✅ **Manejo de Variables de Entorno**
- Funciones helper para diferentes tipos de datos (string, int, bool, float64)
- Valores por defecto automáticos si la variable no existe
- Parsing seguro con fallback a valores por defecto
- Funciones de validación de entorno (production, development, staging)

### ✅ **Validación de Configuración**
- Interface ConfigLoader para extensibilidad
- Validaciones de campos requeridos según entorno
- Validaciones de rangos para timeouts y valores numéricos
- Mensajes de error descriptivos en español

### ✅ **Configuración HTTPClient Avanzada**
- Integración con circuit breaker
- Configuración de connection pooling
- Timeouts granulares (dial, TLS handshake, idle)
- Configuración de reintentos con backoff
- Observabilidad con logging de requests lentos

### ✅ **Modularidad y Extensibilidad**
- Interface ConfigLoader para implementaciones personalizadas
- Configuraciones separadas por responsabilidad
- Fácil adición de nuevos módulos de configuración
- Carga automática desde variables de entorno

### ✅ **Configuración de Servicios**
- DatabaseConfig para conexiones SQL Server
- RedisConfig con pool de conexiones
- QueueRedisConfig para RabbitMQ
- ResolutionConfig para módulo de resolución
- Configuración centralizada de observabilidad

---

## 🚀 Ejemplo de Uso Config

### **Carga Básica de Configuración**
```go
// Crear cargador de configuración
loader := config.NewDefaultConfigLoader()

// Cargar configuración base
cfg, err := loader.LoadBase()
if err != nil {
    log.Fatalf("Error loading config: %v", err)
}

// Validar configuración
if err := loader.Validate(cfg); err != nil {
    log.Fatalf("Invalid config: %v", err)
}

log.Printf("Service running on port: %s", cfg.Port)
log.Printf("Environment: %s", cfg.Environment)
```

### **Uso de Helpers de Variables de Entorno**
```go
// Obtener variables con valores por defecto
port := config.GetEnv("PORT", "8080")
maxRetries := config.GetEnvInt("MAX_RETRIES", 3)
debugMode := config.GetEnvBool("DEBUG_MODE", false)
timeout := config.GetEnvFloat64("TIMEOUT_SECONDS", 30.0)

// Verificar entorno
if config.IsProduction() {
    log.Println("Running in production mode")
} else if config.IsDevelopment() {
    log.Println("Running in development mode")
}
```

### **Configuración de Base de Datos**
```go
loader := config.NewDefaultConfigLoader()
cfg, _ := loader.LoadBase()

// Usar configuración de base de datos
dbConfig := cfg.Database
connectionString := fmt.Sprintf(
    "server=%s;port=%d;database=%s;user id=%s;password=%s",
    dbConfig.Host,
    dbConfig.Port,
    dbConfig.Name,
    dbConfig.User,
    dbConfig.Password,
)

db, err := sql.Open("sqlserver", connectionString)
```

### **Configuración de Redis**
```go
cfg, _ := config.NewDefaultConfigLoader().LoadBase()

// Configurar Redis con pool
redisOptions := &redis.Options{
    Addr:     cfg.Redis.Address,
    Password: cfg.Redis.Password,
    DB:       cfg.Redis.Database,
    PoolSize: cfg.Redis.PoolSize,
}

redisClient := redis.NewClient(redisOptions)
```

### **Configuración de Cliente HTTP**
```go
cfg, _ := config.NewDefaultConfigLoader().LoadBase()
httpCfg := cfg.HTTPClient

// Configurar transport con timeouts
transport := &http.Transport{
    MaxIdleConns:        httpCfg.MaxIdleConns,
    MaxIdleConnsPerHost: httpCfg.MaxIdleConnsPerHost,
    IdleConnTimeout:     httpCfg.IdleConnTimeout,
    DialTimeout:         httpCfg.DialTimeout,
    TLSHandshakeTimeout: httpCfg.TLSHandshakeTimeout,
}

// Crear cliente HTTP
client := &http.Client{
    Timeout:   httpCfg.RequestTimeout,
    Transport: transport,
}

// Configurar circuit breaker si está habilitado
if httpCfg.CircuitBreakerEnabled {
    breakerConfig := &circuitbreaker.Config{
        MaxFailures: httpCfg.CircuitBreakerMaxFailures,
        Timeout:     httpCfg.CircuitBreakerTimeout,
    }
    breaker := circuitbreaker.New(breakerConfig)
}
```

### **Variables de Entorno Esperadas**
```bash
# Configuración general
export ENVIRONMENT=production
export PORT=8080
export LOG_LEVEL=info
export SERVICE_NAME=my-service

# Base de datos
export DB_HOST=localhost
export DB_PORT=1433
export DB_NAME=my_database
export DB_USER=sa
export DB_PASSWORD=my_password

# Redis
export REDIS_HOST=localhost
export REDIS_PORT=6379
export REDIS_PASSWORD=
export REDIS_DB=0
export REDIS_POOL_SIZE=1000

# Cola de mensajes
export QUEUE_HOST=localhost
export QUEUE_PORT=5672
export QUEUE_USER=guest
export QUEUE_PASSWORD=guest

# Módulo de resolución
export RESOLUTION_FACTORY_INTERVAL_SECONDS=5
export RESOLUTION_BATCH_SIZE=10
export RESOLUTION_MAX_RETRIES=3
export RESOLUTION_TIMEOUT_SECONDS=30

# Cliente HTTP
export HTTP_REQUEST_TIMEOUT_SECONDS=30
export HTTP_MAX_RETRIES=3
export HTTP_RETRY_WAIT_MIN_SECONDS=1
export HTTP_RETRY_WAIT_MAX_SECONDS=5
export HTTP_CIRCUIT_BREAKER_ENABLED=true
export HTTP_CIRCUIT_BREAKER_MAX_FAILURES=5
export HTTP_CIRCUIT_BREAKER_TIMEOUT_SECONDS=10
export HTTP_MAX_IDLE_CONNS=20
export HTTP_MAX_IDLE_CONNS_PER_HOST=5
export HTTP_DIAL_TIMEOUT_SECONDS=5
export HTTP_TLS_HANDSHAKE_TIMEOUT_SECONDS=5
export HTTP_IDLE_CONN_TIMEOUT_SECONDS=60
export HTTP_ENABLE_REQUEST_LOGGING=false
export HTTP_ENABLE_SLOW_REQUEST_LOGGING=true
export HTTP_SLOW_REQUEST_THRESHOLD_MS=2000
```

### **Validación Personalizada**
```go
// Implementar ConfigLoader personalizado
type CustomConfigLoader struct {
    *config.DefaultConfigLoader
}

func (c *CustomConfigLoader) Validate(cfg interface{}) error {
    // Llamar validación base
    if err := c.DefaultConfigLoader.Validate(cfg); err != nil {
        return err
    }
    
    // Validaciones adicionales
    baseConfig := cfg.(*config.BaseConfig)
    
    if baseConfig.HTTPClient.MaxRetries > 10 {
        return fmt.Errorf("max_retries no debe exceder 10")
    }
    
    if baseConfig.Redis.PoolSize < 1 {
        return fmt.Errorf("redis pool_size debe ser al menos 1")
    }
    
    return nil
}

// Usar cargador personalizado
loader := &CustomConfigLoader{
    DefaultConfigLoader: config.NewDefaultConfigLoader(),
}

cfg, err := loader.LoadBase()
if err != nil {
    log.Fatal(err)
}

if err := loader.Validate(cfg); err != nil {
    log.Fatal(err)
}
```

### **Configuración por Entorno**
```go
cfg, _ := config.NewDefaultConfigLoader().LoadBase()

// Configurar según entorno
switch {
case config.IsProduction():
    // Configuración de producción
    if cfg.Database.Password == "" {
        log.Fatal("DB_PASSWORD es requerido en producción")
    }
    
case config.IsDevelopment():
    // Configuración de desarrollo
    cfg.LogLevel = "debug"
    cfg.HTTPClient.EnableRequestLogging = true
    
case config.IsStaging():
    // Configuración de staging
    cfg.HTTPClient.EnableSlowRequestLogging = true
}
```




---

## �📝 Notas de Versión

**Versión Actual**: 1.0.0
**Última Actualización**: Agosto 2025
**Compatibilidad**: Go 1.26.0+
**Dependencias**: 
- `github.com/microsoft/go-mssqldb`
- `github.com/redis/go-redis/v9`
- `github.com/Sagadark666/go_shared_module/pkg/circuitbreaker`
- `github.com/Sagadark666/go_shared_module/pkg/logging`
