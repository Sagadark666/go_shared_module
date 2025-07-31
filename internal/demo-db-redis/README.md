# 🚀 Demo Redis Package - Shared Module

Este demo demuestra todas las capacidades avanzadas del paquete `pkg/db/redis` del shared module, incluyendo logging detallado, circuit breaker, dependency injection, y operaciones específicas de validación.

## 📋 Tabla de Contenidos

- [🎯 Objetivos del Demo](#-objetivos-del-demo)
- [🏗️ Arquitectura](#️-arquitectura)
- [🚀 Ejecución Rápida](#-ejecución-rápida)
- [📊 Pasos del Demo](#-pasos-del-demo)
- [🔧 Configuración Avanzada](#-configuración-avanzada)
- [📝 Logs y Monitoreo](#-logs-y-monitoreo)
- [🧪 Casos de Uso](#-casos-de-uso)
- [🛠️ Troubleshooting](#️-troubleshooting)

## 🎯 Objetivos del Demo

Este demo está diseñado para mostrar:

✅ **Backward Compatibility**: Uso tradicional del paquete Redis sin cambios de API  
✅ **Logging Avanzado**: Integración completa con el sistema de logging estructurado  
✅ **Circuit Breaker**: Protección automática contra fallos de Redis  
✅ **Dependency Injection**: Uso avanzado con configuración específica por servicio  
✅ **Operaciones Específicas**: Funciones especializadas para casos de uso comunes  
✅ **Monitoreo de Performance**: Detección de operaciones lentas y métricas detalladas  

## 🏗️ Arquitectura

```
Demo Redis Package
├── 🔌 Conexión Redis (con circuit breaker)
├── 📊 Logging Estructurado (JSON + archivo)
├── 🏗️ Dependency Injection (CacheService)
├── 🔍 Operaciones de Validación
└── 📈 Monitoreo de Performance
```

### Componentes Principales:

- **Global Redis Client**: Cliente compartido con backward compatibility
- **CacheService**: Servicio con dependency injection para casos avanzados
- **Circuit Breaker**: Protección automática contra fallos
- **Structured Logging**: Logs JSON con contexto completo
- **Performance Monitoring**: Detección de operaciones lentas

## 🚀 Ejecución Rápida

### Prerequisitos

```bash
# Instalar y ejecutar Redis
docker run -d --name redis-demo -p 6379:6379 redis:7-alpine

# O usar Redis local
redis-server
```

### Ejecutar Demo Básico

```bash
cd internal/demo-db-redis

# ✅ Demo en modo desarrollo (formato legible con colores y emojis - AUTO-DETECTADO)
go run main.go

# ✅ Demo en modo compacto (menos verbose)
LOG_COMPACT=true go run main.go

# ✅ Demo en modo producción (JSON estructurado)
ENV=production go run main.go

# ✅ Demo en modo debugging (JSON legible con indentación)
LOG_PRETTY=true go run main.go

# ✅ Demo sin colores (para CI/CD - AUTO-DETECTADO)
NO_COLOR=1 go run main.go

# ✅ Demo con modo interactivo (monitoreo continuo)
DEMO_INTERACTIVE=true go run main.go

# ✅ Override manual de formato
LOG_FORMAT=json-pretty go run main.go
LOG_FORMAT=pretty go run main.go
LOG_FORMAT=json go run main.go
```

### 🎯 Demo de Formatos de Logging

Para ver todos los formatos disponibles:

```bash
# Demo específico de formatos
cd internal/demo-logging-formats
go run main.go
```

### Ejecutar con Docker

```bash
# Construir imagen
docker build -t redis-demo .

# Ejecutar demo
docker run --rm --link redis-demo:redis redis-demo

# Modo interactivo
docker run --rm --link redis-demo:redis -e DEMO_INTERACTIVE=true redis-demo
```

## 📊 Pasos del Demo

### PASO 1: Configuración de Logging Avanzado 📝
- Configuración de logger personalizado con archivo y consola
- Formato JSON estructurado para análisis automático
- Múltiples writers (consola + archivo)

### PASO 2: Inicialización Básica - Backward Compatibility ⚡
- Uso del método `redis.Init()` tradicional
- Variables de entorno estándar
- Sin modificaciones en código existente

### PASO 3: Operaciones Básicas sin Logging 🔧
- Operaciones Set/Get tradicionales
- Serialización JSON automática
- Sin logging personalizado (solo interno)

### PASO 4: Inicialización Avanzada con Logging 🚀
- Configuración completa con `redis.InitWithConfig()`
- Logger personalizado integrado
- Configuración de umbrales de performance

### PASO 5: Operaciones con Logging Detallado 📊
- Logs estructurados para cada operación
- Detección automática de operaciones lentas
- Métricas de duración y performance

### PASO 6: Dependency Injection con CacheService 🏗️
- Servicio independiente con configuración específica
- Logger dedicado por servicio
- Configuración granular de comportamiento

### PASO 7: Operaciones Específicas de Validación 🔍
- Funciones especializadas para validación de datos
- Nomenclatura consistente de claves
- Operaciones batch optimizadas

### PASO 8: Circuit Breaker y Manejo de Errores ⚡
- Protección automática contra fallos
- Logging detallado de estados del circuit breaker
- Recuperación automática

### PASO 9: Modo Interactivo - Monitoreo Continuo 📈
- Operaciones periódicas de monitoreo
- Heartbeat automático
- Limpieza automática de datos antiguos

## 🔧 Configuración Avanzada

### Variables de Entorno

```bash
# Conexión Redis
REDIS_ADDRESS=localhost:6379          # Dirección del servidor Redis
REDIS_PASSWORD=                       # Contraseña (opcional)
REDIS_DB=0                           # Base de datos (0-15)

# Configuración de Logging
SERVICE_NAME=redis-demo              # Nombre del servicio
REDIS_ENABLE_OPERATION_LOGGING=false # Logs de cada operación
REDIS_ENABLE_SLOW_OPERATION_LOGGING=true # Logs de operaciones lentas
REDIS_SLOW_OPERATION_THRESHOLD=100ms # Umbral para operaciones lentas

# ✅ Nuevas opciones de formato de logging (SmartFormatter)
ENV=development                  # development, production, local, staging, test
LOG_FORMAT=pretty               # pretty, json, json-pretty, dev, debug
LOG_PRETTY=true                 # Fuerza JSON legible con indentación
LOG_COMPACT=true                # Formato compacto en desarrollo
NO_COLOR=1                      # Deshabilitar colores
TERM=xterm-256color             # Habilitar colores

# ✅ Detección automática (no necesitas configurar)
KUBERNETES_SERVICE_HOST=xxx     # Auto-detecta Kubernetes → JSON
DD_API_KEY=xxx                  # Auto-detecta DataDog → JSON
GITHUB_ACTIONS=true             # Auto-detecta CI/CD → JSON legible

# Demo
DEMO_INTERACTIVE=false               # Modo interactivo
```

### Configuración Programática

```go
config := &redis.Config{
    Address:                    "localhost:6379",
    Password:                   "",
    DB:                         0,
    Logger:                     customLogger,
    ServiceName:                "my-service",
    ComponentName:              "redis-cache",
    EnableOperationLogging:     true,
    EnableSlowOperationLogging: true,
    SlowOperationThreshold:     50 * time.Millisecond,
}

redis.InitWithConfig(config)
```

## 📝 Logs y Monitoreo

### ✅ SmartFormatter - Detección Automática de Entorno

El sistema de logging ahora usa **SmartFormatter** que detecta automáticamente el entorno y ajusta el formato:

#### 🔧 Modo Desarrollo (ENV=development o no definido):
```
18:51:35.244 🔍 [DEBUG] cache.go:18
  📝 Executing Redis operation
  🔍 Fields:
     ⚡ operation: SET_VALIDATION_CACHE
     🔑 key: user-service_cache_id_1001
     🧩 component: redis-cache
     🚀 service: redis-advanced-demo

18:51:35.245 ✅ [INFO] connection.go:65
  📝 Connected to Redis successfully
  🔍 Fields:
     🗄️ address: localhost:6379
     🗄️ database: 0
     ⏱️ connection_duration: 2.345ms

18:51:35.258 ❌ [ERROR] cache.go:33
  📝 Redis operation failed
  🔍 Fields:
     ⚡ operation: GET
     🔑 key: nonexistent:key
     ⏱️ duration: 670µs
     ❌ error: redis: nil
```

#### 🔧 Modo Compacto (LOG_COMPACT=true):
```
18:51:35.244 🔍 [DEBUG] cache.go:18
  📝 Executing Redis operation
  🔍 operation: SET_VALIDATION_CACHE • key: user-service_cache_id_1001 • component: redis-cache • service: redis-advanced-demo

18:51:35.245 ✅ [INFO] connection.go:65
  📝 Connected to Redis successfully
  🔍 address: localhost:6379 • database: 0 • connection_duration: 2.345ms
```

#### 🚀 Modo Producción (ENV=production):
```json
{"timestamp":"2025-07-30T18:51:35.244848000Z","level":"debug","message":"Executing Redis operation","file":"cache.go:18","operation":"SET_VALIDATION_CACHE","key":"user-service_cache_id_1001","component":"redis-cache","service":"redis-advanced-demo"}
{"timestamp":"2025-07-30T18:51:35.245000000Z","level":"info","message":"Connected to Redis successfully","file":"connection.go:65","address":"localhost:6379","database":0,"connection_duration":"2.345ms"}
```

### Formato de Logs

```json
{
  "timestamp": "2025-07-30T10:30:45.123Z",
  "level": "info",
  "message": "Redis operation completed successfully",
  "component": "redis-cache",
  "service": "redis-demo",
  "operation": "SET",
  "key": "demo:user:1",
  "duration": "2.345ms",
  "duration_ms": 2
}
```

### Tipos de Logs

| Nivel | Descripción | Cuándo se genera |
|-------|-------------|------------------|
| `DEBUG` | Operaciones normales | Cada operación (si está habilitado) |
| `INFO` | Conexiones y configuración | Inicio, reconexión |
| `WARN` | Operaciones lentas | Duración > threshold |
| `ERROR` | Errores de operación | Fallos de Redis |
| `FATAL` | Errores críticos | Fallos de inicialización |

### Archivos de Log

```
logs/
├── demo-redis-2025-07-30.log    # Logs diarios rotativos
├── demo-redis-2025-07-29.log
└── ...
```

## 🧪 Casos de Uso

### 1. Migración de Código Existente

```go
// ✅ ANTES (sigue funcionando igual)
redis.Init()
redis.Set(ctx, "key", "value", time.Hour)

// ✅ DESPUÉS (con logging avanzado)
config := &redis.Config{Logger: myLogger}
redis.InitWithConfig(config)
redis.Set(ctx, "key", "value", time.Hour) // Ahora con logs!
```

### 2. Servicios con Configuración Específica

```go
// Servicio de cache de usuarios
userCacheConfig := &redis.CacheConfig{
    Logger:                 userServiceLogger,
    ServiceName:           "user-service",
    ComponentName:         "user-cache",
    EnableOperationLogging: true,
    SlowOperationThreshold: 10 * time.Millisecond,
}

userCache := redis.NewCacheService(userCacheConfig)
userCache.SetJSON(ctx, "user:123", user, time.Hour)
```

### 3. Operaciones de Validación

```go
// Guardar resultado de validación
result := ValidationResult{
    JobID:   1001,
    Service: "order-service", 
    Status:  "success",
}

redis.SetValidationCache(ctx, "order-service", 1001, result, time.Hour)

// Recuperar resultado
var retrieved ValidationResult
redis.GetValidationCache(ctx, "order-service", 1001, &retrieved)
```

## 🛠️ Troubleshooting

### Problemas Comunes

#### 1. Redis no conecta

```bash
# Verificar que Redis esté ejecutándose
redis-cli ping
# Respuesta esperada: PONG

# Verificar logs del demo
tail -f logs/demo-redis-*.log | grep -i error
```

#### 2. Logs no aparecen

```bash
# Verificar configuración de logging
export REDIS_ENABLE_OPERATION_LOGGING=true
go run main.go

# Verificar permisos de escritura en logs/
ls -la logs/
```

#### 3. Circuit Breaker se activa

```json
{
  "level": "warn",
  "message": "Redis operation failed - circuit breaker open",
  "operation": "SET",
  "error": "circuit breaker open"
}
```

**Solución**: Verificar conectividad con Redis y esperar a que el circuit breaker se recupere automáticamente.

#### 4. Operaciones lentas

```json
{
  "level": "warn", 
  "message": "Slow Redis operation detected",
  "duration": "150ms",
  "operation": "SET_JSON"
}
```

**Solución**: Revisar la carga del servidor Redis o ajustar el umbral de `SlowOperationThreshold`.

### Debug Mode

```bash
# Ejecutar con logs de debug
export REDIS_ENABLE_OPERATION_LOGGING=true
export REDIS_SLOW_OPERATION_THRESHOLD=1ms
go run main.go
```

### Métricas de Performance

El demo genera automáticamente métricas de:
- Duración de operaciones
- Frecuencia de operaciones lentas  
- Estados del circuit breaker
- Errores de conectividad

## 📚 Referencias

- [Redis Go Client Documentation](https://redis.uptrace.dev/)
- [Circuit Breaker Pattern](../../pkg/circuitbreaker/README.md)
- [Logging Package](../../pkg/logging/README.md)
- [Shared Module Architecture](../../README.md)

---

## 🎉 Conclusión

Este demo demuestra cómo el paquete `pkg/db/redis` proporciona:

✅ **Transparencia total** para desarrolladores existentes  
✅ **Capacidades avanzadas** opcionales para nuevos proyectos  
✅ **Observabilidad completa** con logging estructurado  
✅ **Resiliencia** con circuit breaker integrado  
✅ **Flexibilidad** con dependency injection  
✅ **Experiencia de desarrollo mejorada** con SmartFormatter automático  

### 🎨 Nuevas Características de Logging:

- **🔄 Auto-detección de entorno**: Desarrollo vs Producción automático
- **🎨 Formato visual**: Colores, emojis y estructura legible en desarrollo  
- **📊 Campos prioritarios**: Información importante primero
- **⚙️ Configuración flexible**: Variables de entorno para personalizar
- **🚀 Performance en producción**: JSON compacto para sistemas de monitoreo

El paquete está diseñado para crecer con tus necesidades: comenzar simple y añadir capacidades avanzadas cuando las necesites, **ahora con una experiencia de logging que no abruma a los desarrolladores**.

**¡Disfruta desarrollando con Redis de manera profesional! 🚀**
