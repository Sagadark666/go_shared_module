# 🚀 Demo: Queue Package con Logging Integrado

Este demo demuestra cómo usar el paquete `github.com/Sagadark666/go_shared_module/pkg/db/queue` con **logging estructurado integrado** de manera **transparente** para los desarrolladores.

## 🎯 Características Demostradas

### ✅ **Transparencia Total**
- **API completamente compatible** - código existente funciona sin cambios
- **Logging automático** en puntos críticos (errores, circuit breaker)
- **Configuración opcional** - funciona con o sin configuración

### ✅ **Configuración Granular**
- **Por operación**: logging de enqueue/dequeue exitosos
- **Por worker**: logging de eventos del worker
- **Por job**: logging de procesamiento individual
- **Por circuit breaker**: eventos de estado del CB

### ✅ **Control por Variables de Entorno**
- **Plug & play** - configuración sin cambios de código
- **Diferentes entornos** - desarrollo vs producción
- **Override granular** - control fino por tipo de logging

## 🚀 Ejecutar el Demo

```bash
cd internal/demo-db-queue

# Asegúrate de tener Redis corriendo
# docker run -d -p 6379:6379 redis:alpine

# Ejecutar demo completo
go run main.go
```

## 📊 Demos Incluidos

### **📋 DEMO 1: Uso Básico (Backward Compatible)**
```go
//  Funciona exactamente igual que antes
queue := queue.New("my-queue", redisClient)
queue.Enqueue(ctx, job)
queue.Dequeue(ctx, timeout, &job)
```

**Resultado**: Logs automáticos solo para errores críticos y circuit breaker.

### **📋 DEMO 2: Con Logger Personalizado**
```go
//  Logger específico del servicio
serviceLogger := logging.DefaultLogger.WithFields(map[string]interface{}{
    "service": "payment-service",
    "version": "1.2.3",
})

QueueRedisConfig := &queue.QueueRedisConfig{
    RedisClient:               client,
    Logger:                    serviceLogger,
    ServiceName:               "payment-service",
    ComponentName:             "transaction-queue",
    EnableDetailedLogging:     true,  // Log operaciones exitosas
    EnableErrorLogging:        true,  // Log errores
    EnableCircuitBreakerLogging: true, // Log CB events
}

advancedQueue := queue.NewQueue("payments", QueueRedisConfig)
```

**Resultado**: Logs estructurados con contexto del servicio y operaciones detalladas.

### **📋 DEMO 3: Workers con Logging Detallado**
```go
workerOptions := &queue.WorkerOptions{
    EnableWorkerLogging: true, // Log eventos del worker
    EnableJobLogging:    true, // Log jobs individuales
    ServiceName:         "demo-service",
    Callbacks: queue.WorkerCallbacks{
        OnSuccess: func(item interface{}) {
            // Callback de éxito
        },
        OnError: func(item interface{}, err error) {
            // Callback de error
        },
    },
}

myQueue.StartWorker(ctx, processor, &Job{}, workerOptions)
```

**Resultado**: Tracking completo de workers, jobs, reintentos y performance.

### **📋 DEMO 4: Control por Variables de Entorno**
```bash
# Modo desarrollo (logs detallados)
SERVICE_NAME=test-service
QUEUE_ENABLE_DETAILED_LOGGING=true
QUEUE_ENABLE_WORKER_LOGGING=true
QUEUE_ENABLE_JOB_LOGGING=true

# Modo producción (solo errores críticos)
SERVICE_NAME=prod-service
QUEUE_ENABLE_DETAILED_LOGGING=false
QUEUE_ENABLE_ERROR_LOGGING=true
QUEUE_ENABLE_CB_LOGGING=true
QUEUE_ENABLE_WORKER_LOGGING=false
QUEUE_ENABLE_JOB_LOGGING=false
```

**Resultado**: Configuración automática sin cambios de código.

## 🔧 Variables de Entorno Disponibles

### **🎯 Configuración General**
```bash
SERVICE_NAME=my-service                    # Nombre del servicio en logs
REDIS_ADDRESS=localhost:6379               # Dirección Redis
REDIS_PASSWORD=                           # Password Redis (opcional)
REDIS_DB=0                                # Base de datos Redis
```

### **📝 Control de Logging**
```bash
# Queue operations
QUEUE_ENABLE_DETAILED_LOGGING=false      # Log operaciones exitosas
QUEUE_ENABLE_ERROR_LOGGING=true          # Log errores (recomendado)
QUEUE_ENABLE_CB_LOGGING=true             # Log circuit breaker events

# Worker operations  
QUEUE_ENABLE_WORKER_LOGGING=true         # Log eventos del worker
QUEUE_ENABLE_JOB_LOGGING=false           # Log jobs individuales
```

## 📊 Ejemplos de Salida de Logs

### **🔧 Modo Desarrollo** (SmartFormatter)
```
18:51:35.244 ℹ️ [INFO] queue.go:67
  📝 Queue initialized
  🔍 Fields:
     • queue_name: queue:demo-basic
     🧩 component: queue
     🚀 service: unknown
     • circuit_breaker: true
     • detailed_logging: false

18:51:35.245 ℹ️ [INFO] worker.go:75
  📝 Worker started
  🔍 Fields:
     • queue_name: queue:demo-worker
     • worker_id: worker_1722361895245000
     ⏱️ poll_interval: 500ms
     🔢 retry_count: 2
```

### **🚀 Modo Producción** (JSON)
```json
{"timestamp":"2025-07-30T18:51:35.244Z","level":"info","message":"Queue initialized","file":"queue.go:67","queue_name":"queue:demo-basic","component":"queue","service":"payment-service","circuit_breaker":true}
{"timestamp":"2025-07-30T18:51:35.245Z","level":"info","message":"Worker started","file":"worker.go:75","queue_name":"queue:demo-worker","worker_id":"worker_1722361895245000","poll_interval":"500ms","retry_count":2}
```

### **❌ Errores y Circuit Breaker**
```
18:51:35.250 ⚠️ [WARN] queue.go:145
  📝 Enqueue blocked by circuit breaker
  🔍 Fields:
     • queue_name: queue:demo-basic
     🔧 cb_state: OPEN
     🏷️ item_type: *main.DemoJob

18:51:35.251 ❌ [ERROR] worker.go:220
  📝 Job processing failed after all retries
  🔍 Fields:
     • queue_name: queue:demo-worker
     • worker_id: worker_1722361895245000
     🏷️ job_type: *main.DemoJob
     🔢 total_attempts: 3
     ❌ final_error: simulated failure for job 999
```

## 🎓 Para Desarrolladores

### **🛠️ Integración en Microservicios Existentes**

#### **Paso 1: Sin cambios (Backward Compatible)**
```go
// Tu código existente funciona sin modificaciones
queue := queue.New("notifications", redisClient)
queue.Enqueue(ctx, notification)
```

#### **Paso 2: Agregar logging básico (variables de entorno)**
```bash
# En tu deployment/docker-compose
SERVICE_NAME=notification-service
QUEUE_ENABLE_ERROR_LOGGING=true
QUEUE_ENABLE_CB_LOGGING=true
```

#### **Paso 3: Logging avanzado (configuración programática)**
```go
// Logger específico de tu servicio
logger := logging.DefaultLogger.WithFields(map[string]interface{}{
    "service": "notification-service",
    "version": os.Getenv("APP_VERSION"),
})

QueueRedisConfig := &queue.QueueRedisConfig{
    RedisClient:          redisClient,
    Logger:               logger,
    ServiceName:          "notification-service",
    EnableDetailedLogging: true, // En desarrollo
}

notificationQueue := queue.NewQueue("notifications", QueueRedisConfig)
```

## ✅ Ventajas de esta Implementación

### **👥 Para Desarrolladores**
- **🔄 Zero breaking changes** - código existente funciona
- **📝 Transparente** - logging automático donde es útil
- **🎛️ Configurable** - control granular cuando se necesita
- **🚀 SmartFormatter** - logs legibles en desarrollo, JSON en producción

### **🛠️ Para DevOps**
- **📊 Observabilidad** - métricas automáticas de queue operations
- **🔍 Debuggeable** - contexto estructurado para troubleshooting
- **⚙️ Configurable** - control por variables de entorno
- **📈 Production-ready** - JSON estructurado para herramientas

### **🏗️ Para Arquitectos**
- **🔌 No invasivo** - no afecta la API del paquete
- **📦 Consistente** - mismo patrón que Redis y MSSQL packages
- **🎯 Granular** - logging específico por tipo de operación
- **🔄 Escalable** - configuración por servicio/entorno

---

## 🎉 Conclusión

El paquete queue ahora ofrece **logging estructurado inteligente** manteniendo **100% de compatibilidad** con código existente. Los desarrolladores obtienen observabilidad automática sin esfuerzo adicional, mientras que DevOps obtiene el control granular necesario para producción.

**¡Un paquete que crece con tus necesidades sin complicar el desarrollo!** 🚀
