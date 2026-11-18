# Demo: Circuit Breaker Package

Este demo muestra cómo usar el paquete `pkg/circuitbreaker` para implementar tolerancia a fallos en aplicaciones Go.

## Cómo ejecutar

```sh
cd go_shared_module
GO111MODULE=on go run ./internal/demo-circuitbreaker/main.go
```

## Casos de uso incluidos

### 1. **Circuit Breaker Básico**
- Configuración personalizada
- Callbacks de cambio de estado
- Simulación de fallos y recuperación

### 2. **HTTP Client con Circuit Breaker**
- Integración transparente con httpclient
- Manejo de timeouts y errores HTTP
- Configuración específica para HTTP

### 3. **Múltiples Circuit Breakers**
- Manager global para múltiples servicios
- Pruebas concurrentes
- Métricas agregadas

### 4. **Configuración por Environment**
- Variables de entorno para configuración global
- Configuración dinámica sin cambios de código
- Demostración de diferentes configuraciones

### 5. **Métricas y Observabilidad**
- Monitoreo en tiempo real
- Callbacks de cambio de estado
- Métricas detalladas de rendimiento

### 6. **Helper Functions**
- Helpers para HTTP, Database, Redis, Queue
- Naming conventions automáticas
- Configuraciones específicas por tipo de servicio

## Variables de entorno soportadas

```bash
# Habilitar/deshabilitar circuit breakers globalmente
CIRCUIT_BREAKER_ENABLED=true

# Número máximo de fallos antes de abrir el circuito
CIRCUIT_BREAKER_MAX_FAILURES=5

# Tiempo que permanece abierto antes de probar nuevamente
CIRCUIT_BREAKER_TIMEOUT=10s

# Tiempo para resetear contador de fallos
CIRCUIT_BREAKER_RESET_TIMEOUT=30s

# Habilitar logging de cambios de estado
CIRCUIT_BREAKER_LOGGING=true
```

## Estados del Circuit Breaker

- **🟢 CLOSED**: Operación normal, permite todas las llamadas
- **🔴 OPEN**: Circuito abierto, rechaza llamadas inmediatamente
- **🟡 HALF-OPEN**: Probando si el servicio se recuperó

## Patrones demostrados

### Configuración personalizada
```go
config := &circuitbreaker.Config{
    Name:            "my-service",
    MaxFailures:     3,
    Timeout:         5 * time.Second,
    ResetTimeout:    15 * time.Second,
    MaxTestRequests: 2,
    OnStateChange:   myCallback,
}
cb := circuitbreaker.New(config)
```

### Uso con context
```go
result, err := cb.ExecuteContext(ctx, func(ctx context.Context) (interface{}, error) {
    return myService.DoSomething(ctx)
})
```

### Helpers para servicios específicos
```go
// HTTP
circuitbreaker.ExecuteHTTP(ctx, "GET", url, httpFunc)

// Database  
circuitbreaker.ExecuteDatabase(ctx, "mssql", "primary", dbFunc)

// Redis
circuitbreaker.ExecuteRedis(ctx, "SET", redisFunc)
```

### Manager global
```go
cb := circuitbreaker.Get("my-service")
metrics := circuitbreaker.GetAllMetrics()
enabled := circuitbreaker.IsEnabled()
```

## Ejemplo de salida

```
🎯 Demo: Circuit Breaker Package
=================================

📋 1. Basic Circuit Breaker Demo
================================
🧪 Testing Basic Demo circuit breaker...
  ❌ Call 1: Failed (closed) - simulated failure 1
  ❌ Call 2: Failed (closed) - simulated failure 2
  ❌ Call 3: Failed (closed) - simulated failure 3
🔄 [demo-service] State changed: closed -> open
  🔴 Call 4: Circuit OPEN
  🔴 Call 5: Circuit OPEN
🔄 [demo-service] State changed: open -> half-open
  ✅ Call 6: Success (half-open) - success 6
  ✅ Call 7: Success (half-open) - success 7
🔄 [demo-service] State changed: half-open -> closed
  ✅ Call 8: Success (closed) - success 8
```

## Arquitectura del Circuit Breaker

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│     CLOSED      │───▶│      OPEN       │───▶│   HALF-OPEN     │
│                 │    │                 │    │                 │
│ Normal operation│    │ Rejecting calls │    │ Testing recovery│
│ Counting fails  │    │ Fail fast       │    │ Limited calls   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         ▲                                                 │
         │                                                 │
         └─────────────────────────────────────────────────┘
                           Success threshold met
```

## Integración con otros componentes

### HTTP Client
```go
client := httpclient.New(&httpclient.Config{
    CircuitBreakerEnabled:      true,
    CircuitBreakerMaxFailures:  3,
    CircuitBreakerTimeout:      5 * time.Second,
})
```

### Database
```go
dbManager := mssql.New(&mssql.Config{
    CircuitBreakerEnabled: true,
    // ... otras configuraciones
})
```

### Redis
```go
redisClient := redis.New(&redis.Config{
    CircuitBreakerEnabled: true,
    // ... otras configuraciones
})
```

### Queue
```go
queue := queue.New("my-queue", redisClient)
// Circuit breaker habilitado automáticamente
```

## Casos de uso reales

### Microservicios
- **API Gateway**: Proteger llamadas a servicios downstream
- **Service Mesh**: Integrar con Istio/Linkerd para observabilidad
- **Load Balancer**: Implementar health checks inteligentes

### Bases de datos
- **Connection pooling**: Proteger el pool de conexiones
- **Query timeout**: Evitar queries que cuelgan indefinidamente
- **Failover**: Cambiar a réplicas cuando el primary falla

### Servicios externos
- **Payment gateways**: Manejar indisponibilidad de proveedores
- **Third-party APIs**: Proteger contra rate limiting
- **Email/SMS services**: Implementar retry policies inteligentes

## Métricas y observabilidad

### Prometheus metrics (futura integración)
```
circuit_breaker_state{name="my-service"} 0|1|2  # closed|open|half-open
circuit_breaker_requests_total{name="my-service",result="success|failure"}
circuit_breaker_duration_seconds{name="my-service"}
```

### Logging estructurado
```json
{
  "timestamp": "2025-07-30T10:30:00Z",
  "level": "info",
  "service": "my-service",
  "circuit_breaker": {
    "name": "payment-service",
    "state_from": "closed",
    "state_to": "open",
    "failure_count": 3,
    "success_count": 15
  }
}
```

---

Consulta el código en `main.go` para ver implementaciones detalladas de cada patrón.
