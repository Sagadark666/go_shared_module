# 🗄️ Demo MSSQL Package - Showcase Completo

Este demo demuestra paso a paso todas las funcionalidades implementadas en el paquete `pkg/db/mssql`, incluyendo logging avanzado, circuit breaker protection, y dependency injection.

## 🎯 **Funcionalidades Demostradas**

### ✅ **1. Sistema de Logging Avanzado**
- **Dependency injection** de loggers personalizados
- **Logging configurable** por conexión
- **Detección automática** de queries lentas
- **Logging estructurado** con campos contextuales
- **Múltiples niveles** de logging (DEBUG, INFO, WARN, ERROR)

### ✅ **2. Circuit Breaker Protection**
- **Protección automática** contra fallas de BD
- **Recovery automático** cuando el servicio se recupera
- **Configuración específica** para bases de datos
- **Logging detallado** de estados del circuit breaker

### ✅ **3. Gestión de Conexiones**
- **Múltiples conexiones** con configuraciones independientes
- **Pool de conexiones** configurables
- **Timeouts** y manejo de contextos
- **Cleanup automático** de recursos

### ✅ **4. Transacciones con Logging**
- **Transacciones automáticas** con rollback
- **Logging detallado** de operaciones transaccionales
- **Manejo de errores** robusto

## 🚀 **Cómo Ejecutar el Demo**

### **Prerrequisitos**
```bash
# 1. SQL Server ejecutándose (local o remoto)
# 2. Variables de entorno configuradas (opcional)
# 3. Go 1.26.0+ instalado
```

### **Variables de Entorno Opcionales**
```bash
# Configuración principal
export DB_HOST_PRIMARY="localhost"
export DB_DATABASE_PRIMARY="master"
export DB_USER_PRIMARY="sa"
export DB_PASSWORD_PRIMARY="yourStrongPassword"
export DB_PORT_PRIMARY="1433"

# Configuración secundaria (opcional)
export DB_HOST_SECONDARY="localhost"
export DB_DATABASE_SECONDARY="secondary_db"
export DB_USER_SECONDARY="sa"
export DB_PASSWORD_SECONDARY="yourStrongPassword"
export DB_PORT_SECONDARY="1434"

# Configuración de logging
export DB_ENABLE_QUERY_LOGGING="true"
export DB_ENABLE_SLOW_QUERY_LOGGING="true"
```

### **Ejecutar Demo**
```bash
cd go_shared_module/internal/demo-db-mssql
go run main.go
```

## 🧪 **Pruebas de integración aisladas**

El demo mantiene su configuración manual. La prueba automatizada de
`pkg/db/mssql` usa un contenedor desechable y no requiere ese servidor externo.

Desde la raíz del repositorio, con un runtime compatible con Docker disponible:

```bash
GOWORK=off go test -tags=integration -run '^TestDBManager_ConnectAndTx$' -count=1 -timeout=10m -v ./pkg/db/mssql
```

La imagen fijada es `mcr.microsoft.com/mssql/server:2022-CU18-ubuntu-22.04`.
La prueba acepta explícitamente su EULA, usa Developer edition, genera una
contraseña temporal, obtiene un puerto dinámico, verifica disponibilidad SQL y
crea una base aislada. `t.Cleanup` cierra conexiones y elimina la base y el
contenedor incluso si una aserción falla. No hay fallback a `localhost:1433`.

Las pruebas normales (`GOWORK=off go test ./...`) no inician contenedores.
Las pruebas solicitadas con `integration` fallan si falta infraestructura,
en lugar de omitirse. Consulte [la guía de pruebas](../../README.md#testing)
para requisitos, límites de tiempo, repetición y bloqueos de validación conocidos.

## 📋 **Pasos del Demo Explicados**

### **PASO 1: Configurar Logging**
```go
// Crear logger personalizado con JSON formatter
logger := logging.New(logging.Config{
    Level:       logging.DEBUG,
    Output:      os.Stdout,
    Formatter:   &logging.JSONFormatter{},
    CallerDepth: 3,
})
```
**Muestra:** Configuración de sistema de logging estructurado

### **PASO 2: Dependency Injection**
```go
// Manager con logger personalizado
managerConfig := &mssql.ManagerConfig{
    Logger:        logger,
    ServiceName:   "mssql-demo-service",
    ComponentName: "database-manager",
}
dbManager := mssql.NewDBManagerWithConfig(managerConfig)
```
**Muestra:** Inyección de dependencias opcional preservando compatibilidad

### **PASO 3: Configuraciones de BD**
```go
// Configuración con logging completo
primaryConfig := &mssql.DBConfig{
    // ... configuración de conexión
    Logger:                 logger,           // Logger específico
    EnableQueryLogging:     true,            // Logging de queries
    EnableSlowQueryLogging: true,            // Detección de queries lentas
    SlowQueryThreshold:     500 * time.Millisecond,
}
```
**Muestra:** Configuración granular de logging por conexión

### **PASO 4: Conexiones con Circuit Breaker**
```go
// Conexión protegida por circuit breaker
err := dbManager.Connect(ctx, "primary")
```
**Muestra:** 
- Conexión automática con circuit breaker
- Logging de métricas de conexión
- Manejo de timeouts y errores

### **PASO 5: Operaciones con Logging**
```go
// Query con logging automático
rows, err := dbManager.QueryContext(ctx, "primary", "SELECT 1+1")
```
**Muestra:**
- Logging automático de queries (si habilitado)
- Detección de queries lentas
- Métricas de duración y rendimiento
- Logging de errores detallado

### **PASO 6: Simulación de Fallas**
```go
// Simular fallas para activar circuit breaker
_, err := dbManager.QueryContext(ctx, "primary", "SELECT * FROM tabla_inexistente")
```
**Muestra:**
- Activación automática del circuit breaker
- Logging de fallas y recovery
- Transiciones de estado automáticas

### **PASO 7: Transacciones**
```go
// Transacción con logging
err := dbManager.WithTx(ctx, "primary", func(tx *sql.Tx) error {
    // Operaciones transaccionales con logging automático
    return nil
})
```
**Muestra:**
- Transacciones automáticas con rollback
- Logging detallado de operaciones
- Manejo robusto de errores

### **PASO 8: Métricas y Cleanup**
```go
// Cleanup automático con logging
dbManager.Close()
```
**Muestra:**
- Métricas finales del demo
- Cleanup automático de recursos
- Logging de estado final

## 📊 **Ejemplo de Output del Demo**

```
🚀 MSSQL Package Demo - Complete Feature Showcase
================================================================================

📝 PASO 1: Configurando sistema de logging...
  🔧 Configurando logger con formato JSON...
{"timestamp":"2025-07-30T15:30:45.123Z","level":"info","message":"Sistema de logging configurado correctamente","file":"main.go:85","demo_version":"1.0","component":"mssql-demo","stage":"setup"}

🔧 PASO 2: Configurando DBManager con dependency injection...
{"timestamp":"2025-07-30T15:30:45.124Z","level":"info","message":"DBManager creado con configuración personalizada","file":"main.go:45"}

🗄️ PASO 3: Configurando conexiones con logging habilitado...
  📋 Creando configuración principal con logging habilitado...
{"timestamp":"2025-07-30T15:30:45.125Z","level":"info","message":"Configuración principal creada con logging habilitado","file":"main.go:125","host":"localhost","database":"master","port":1433,"query_logging_enabled":true,"slow_query_logging":true,"slow_query_threshold_ms":500}

🔌 PASO 4: Conectando con protección de Circuit Breaker...
  🔌 Conectando a base de datos principal...
{"timestamp":"2025-07-30T15:30:45.230Z","level":"info","message":"Circuit breaker created for database connection","file":"manager.go:167","connection_name":"primary","circuit_breaker_name":"mssql_primary","max_failures":3,"timeout":"15s","reset_timeout":"60s","max_test_requests":2}
{"timestamp":"2025-07-30T15:30:45.350Z","level":"info","message":"Conexión primaria establecida exitosamente","file":"main.go:180","connection_name":"primary","duration_ms":120,"status":"connected"}
  ✓ Conexiones establecidas con circuit breaker protection

⚡ PASO 5: Ejecutando operaciones con logging detallado...
  ⚡ Ejecutando queries con logging detallado...
    📊 Query simple: SELECT 1+1
{"timestamp":"2025-07-30T15:30:45.352Z","level":"debug","message":"Executing database query","file":"manager.go:195","connection_name":"primary","query":"SELECT 1+1 as result","args_count":0,"operation":"query"}
{"timestamp":"2025-07-30T15:30:45.354Z","level":"debug","message":"Database query completed","file":"manager.go:215","connection_name":"primary","duration_ms":2,"operation":"query","success":true}
{"timestamp":"2025-07-30T15:30:45.355Z","level":"info","message":"Query simple ejecutada exitosamente","file":"main.go:245","query_result":2,"query_type":"simple_math"}
  ✓ Operaciones con logging completadas

🛠️ PASO 6: Simulando fallas y recovery automático...
  🛠️ Simulando fallas para activar circuit breaker...
    ❌ Simulando falla 1/3...
{"timestamp":"2025-07-30T15:30:45.356Z","level":"warn","message":"Falla simulada registrada","file":"main.go:325","failure_attempt":1,"error":"Invalid object name 'tabla_que_no_existe'.","test_type":"circuit_breaker_simulation"}
  ✓ Simulación de circuit breaker completada

💼 PASO 7: Demostrando transacciones con logging...
  💼 Ejecutando transacciones con logging...
{"timestamp":"2025-07-30T15:30:45.358Z","level":"info","message":"Transacción iniciada","file":"main.go:350","operation":"transaction_start","tx_type":"demo_transaction"}
{"timestamp":"2025-07-30T15:30:45.360Z","level":"info","message":"Transacción completada exitosamente","file":"main.go:385","operation":"transaction_complete","status":"committed"}
  ✓ Demostración de transacciones completada

📊 PASO 8: Métricas finales y cleanup...
  📊 Mostrando métricas finales...
{"timestamp":"2025-07-30T15:30:45.361Z","level":"info","message":"Demo completado - métricas finales","file":"main.go:395","demo_phase":"completion","total_connections":1,"demo_successful":true}
  🧹 Realizando cleanup...
{"timestamp":"2025-07-30T15:30:45.362Z","level":"info","message":"Cleanup de conexiones completado","file":"main.go:405","operation":"cleanup","status":"completed"}
  ✓ Métricas y cleanup completados

✅ Demo completado exitosamente!
================================================================================
```

## 🔧 **Configuración Avanzada**

### **Logger Personalizado**
```go
// Logger con archivo de salida
fileWriter, _ := logging.NewFileWriter("./logs", "mssql-demo")
logger := logging.New(logging.Config{
    Level:     logging.INFO,
    Output:    fileWriter,
    Formatter: &logging.JSONFormatter{},
})
```

### **Circuit Breaker Personalizado**
```go
// Configuración específica por entorno
config := &mssql.DBConfig{
    // ... configuración de conexión
    EnableQueryLogging:     os.Getenv("ENVIRONMENT") == "development",
    SlowQueryThreshold:     time.Duration(getEnvInt("SLOW_QUERY_MS", 1000)) * time.Millisecond,
}
```

## 🎯 **Casos de Uso del Demo**

### **✅ Desarrollo**
- Verificar integración de logging
- Probar configuraciones de circuit breaker
- Validar dependency injection

### **✅ Testing**
- Simular fallas de BD
- Verificar recovery automático
- Probar diferentes configuraciones

### **✅ Producción**
- Monitoring de queries lentas
- Alertas de circuit breaker
- Métricas de rendimiento

## 🚨 **Notas Importantes**

1. **SQL Server requerido:** El demo necesita una instancia de SQL Server accesible
2. **Permisos:** El usuario debe tener permisos para crear tablas temporales
3. **Network:** Verificar conectividad y puertos de BD
4. **Logs:** Los logs en formato JSON permiten mejor análisis posterior

## 📚 **Referencias**

- [Documentación Circuit Breaker](../../../pkg/circuitbreaker/README.md)
- [Documentación Logging](../../../pkg/logging/README.md)  
- [Documentación MSSQL Package](../../../pkg/db/mssql/README.md)
