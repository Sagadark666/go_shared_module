# HTTP Client with Transparent Logging Demo

Este demo muestra las capacidades del paquete `httpclient` con logging transparente e inteligente.

## 🚀 Características Demostradas

### ✅ **Backward Compatibility**
- El cliente funciona exactamente igual que antes
- No se requieren cambios en código existente
- Logging automático solo para errores críticos

### ✅ **Logging Granular y Configurable**
- Control individual de cada tipo de logging
- Logger personalizado por dependency injection
- Variables de entorno para configuración sin código

### ✅ **Observabilidad Completa**
- **Request/Response metrics**: duración, tamaño, status codes
- **Retry logic**: intentos, backoff, razones de reintento
- **Circuit breaker**: estado, bloqueos automáticos
- **Error tracking**: tipos de error, etapas de fallo
- **Performance monitoring**: detección de requests lentos

### ✅ **Detección Automática de Entorno**
- Formato de desarrollo con colores para debugging local
- JSON compacto para producción y herramientas de observabilidad
- JSON legible para debugging en CI/CD

## 🛠️ **Ejecutar el Demo**

```bash
cd go_shared_module
go run ./internal/demo-httpclient/main.go
```

## 📋 **Demos Incluidos**

### **Demo 1: Backward Compatibility**
- Cliente básico sin configuración especial
- Solo logs de errores críticos
- API idéntica a la versión anterior

### **Demo 2: Logger Personalizado**
- Cliente con logger inyectado
- Logging completo de requests exitosos
- Campos personalizados de contexto

### **Demo 3: Control Granular**
- Configuración selectiva de tipos de logging
- Requests rápidos sin logging, lentos con warning
- Optimización para diferentes casos de uso

### **Demo 4: Errores y Reintentos**
- Simulación de timeouts con reintentos automáticos
- Errores 500 (retryable) vs 404 (no retryable)
- Logging detallado de estrategias de reintento

### **Demo 5: Variables de Entorno**
- Configuración sin código usando env vars
- Control granular por servicio
- Ideal para contenedores y microservicios

## 🔧 **Variables de Entorno Disponibles**

```bash
# Identificación del servicio
SERVICE_NAME=user-service

# Control de logging granular
HTTP_ENABLE_REQUEST_LOGGING=false     # Log requests exitosos
HTTP_ENABLE_ERROR_LOGGING=true        # Log errores (recomendado)
HTTP_ENABLE_RETRY_LOGGING=true        # Log reintentos
HTTP_ENABLE_CB_LOGGING=true           # Log circuit breaker
HTTP_ENABLE_SLOW_REQUEST_LOGGING=true # Log requests lentos
HTTP_SLOW_REQUEST_THRESHOLD=2s        # Umbral para requests lentos
```

## 🎯 **Beneficios**

1. **Transparente**: API backwards-compatible al 100%
2. **Configurable**: Control granular sin complejidad
3. **Observabilidad**: Métricas útiles para APM y alertas
4. **Performance**: Logging inteligente que no impacta rendimiento
5. **Debugging**: Información detallada cuando se necesita
6. **Producción-ready**: JSON estructurado para herramientas
[demo-httpclient] Realizando GET a https://httpbin.org/get ...
Status: 200
Body: { ...json... }
[demo-httpclient] Realizando POST a https://httpbin.org/post ...
Status: 200
Body: { ...json... }
[demo-httpclient] Realizando GET con headers y query ...
Status: 200
Body: { ...json... }
```

---

Consulta el código en `main.go` para ver cómo se implementa cada patrón.
