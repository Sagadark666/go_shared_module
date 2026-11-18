# 🎨 Demo Completo del Sistema de Logging - Shared Module

Este demo demuestra **todas las capacidades** del sistema de logging del shared module, incluyendo el **SmartFormatter** con detección automática de entorno y características avanzadas.

## 🎯 ¿Qué incluye este demo?

### ✅ **PARTE 1: SmartFormatter - Detección Automática**
- **🔧 Modo Desarrollo**: Formato amigable con colores y emojis  
- **🚀 Modo Producción**: JSON compacto para herramientas de observabilidad
- **🔍 Modo Debugging**: JSON legible con indentación
- **📦 Modo Compacto**: Menos verbose para logs abundantes
- **☸️ Detección Kubernetes**: Automática cuando detecta contenedores
- **⚙️ Override Manual**: Control explícito del formato

### ✅ **PARTE 2: Características Avanzadas**
- **📝 Comparación de Formatters**: TextFormatter, JSONFormatter, DevelopmentFormatter
- **🏗️ Logging Estructurado**: Campos organizados y contextuales
- **🔗 Context Logging**: Propagación de contexto entre funciones
- **🪝 Hooks**: Procesamiento personalizado de logs (alertas, métricas)
- **📁 Rotación de Archivos**: Logs a archivos con rotación diaria

## 🏗️ Mensajes y campos estructurados

Los métodos `Debug`, `Info`, `Warn`, `Error` y `Fatal` conservan semántica
`fmt.Sprintf`. Los campos se agregan por separado con `WithFields` o `With`:

```go
logger.Info("Service %s started on port %d", "api", 8080)
logger.With("method", "GET", "status", 200).Info("HTTP request")
```

`With` devuelve un logger derivado, conserva los campos heredados y permite
sobrescribir claves sin modificar el logger original. Una cantidad impar de
argumentos o una clave que no sea string rechaza todo el lote: informa el error
por stderr sin imprimir los valores y devuelve un logger derivado con los
campos heredados. No provoca panic ni adjunta pares parciales. Los formatters
siguen recibiendo los campos mediante `LogEntry.Fields`.

## 🚀 Ejecutar el Demo

```bash
cd internal/demo-logging

# Ejecutar demo completo
go run main.go
```

## 📊 Salidas Esperadas por Sección

### 🎯 **PARTE 1: SmartFormatter**

#### **🔧 Modo Desarrollo** (por defecto)
```
18:51:35.244 ℹ️ [INFO] main.go:67
  📝 🚀 Starting application with SmartFormatter

18:51:35.245 🔍 [DEBUG] main.go:75
  📝 Executing cache operation
  🔍 Fields:
     ⚡ operation: SET
     🔑 key: user:123
     🧩 component: cache
     🚀 service: user-service
```

#### **🚀 Modo Producción** (ENV=production)
```json
{"timestamp":"2025-07-30T18:51:35.244848000Z","level":"info","message":"🚀 Starting application with SmartFormatter","file":"main.go:67"}
{"timestamp":"2025-07-30T18:51:35.245000000Z","level":"debug","message":"Executing cache operation","file":"main.go:75","operation":"SET","key":"user:123","component":"cache","service":"user-service"}
```

#### **🔍 Modo Debugging** (LOG_PRETTY=true)
```json
{
  "timestamp": "2025-07-30T18:51:35.244848Z",
  "level": "info",
  "message": "🚀 Starting application with SmartFormatter",
  "file": "main.go:67"
}
{
  "timestamp": "2025-07-30T18:51:35.245000Z",
  "level": "debug", 
  "message": "Executing cache operation",
  "file": "main.go:75",
  "operation": "SET",
  "key": "user:123",
  "component": "cache",
  "service": "user-service"
}
```

### 🛠️ **PARTE 2: Características Avanzadas**

#### **📝 Comparación de Formatters**
Muestra el mismo log con diferentes formatters:
- **TextFormatter**: Formato de texto tradicional
- **JSONFormatter**: JSON compacto para máquinas
- **DevelopmentFormatter**: Formato visual con emojis

#### **🏗️ Logging Estructurado**
```
18:51:35.250 ℹ️ [INFO] main.go:145
  📝 Transaction completed
  🔍 Fields:
     👤 user_id: 123
     • action: purchase
     • product_id: 456
     • amount: 99.99
     • currency: USD
```

#### **🔗 Context Logging**
Demuestra cómo los campos se propagan entre funciones:
```
18:51:35.255 ℹ️ [INFO] main.go:178
  📝 Processing request
  🔍 Fields:
     • request_id: req_abc123
     👤 user_id: 456

18:51:35.256 ℹ️ [INFO] main.go:185
  📝 Validating user credentials
  🔍 Fields:
     • request_id: req_abc123
     👤 user_id: 456
     • function: processUser
     • step: validation
```

#### **🪝 Hooks**
```
18:51:35.260 ⚠️ [WARN] main.go:220
  📝 Alto uso de CPU detectado - activa hook de métricas
   📊 [METRICS HOOK] Incrementando contador de warnings/errors

18:51:35.261 ❌ [ERROR] main.go:221
  📝 Fallo en conexión a BD - activa ambos hooks
   🚨 [ALERT HOOK] Error detectado - enviando notificación!
   📊 [METRICS HOOK] Incrementando contador de warnings/errors
```

#### **📁 Rotación de Archivos**
```
   📁 Escribiendo logs a archivo ./logs/demo-logging-2025-07-30.log
   
   📁📺 Escribiendo logs a archivo Y consola:
18:51:35.265 ℹ️ [INFO] main.go:285
  📝 Este log va al archivo Y a la consola
  🔍 Fields:
     • destination: file_and_console
     • rotation: daily
     
   ✅ Logs guardados en ./logs/ con rotación automática diaria
```

## ⚙️ Variables de Control del SmartFormatter

### **🎯 Control de Entorno**
```bash
ENV=development        # Formato amigable (default)
ENV=production         # JSON compacto para herramientas
ENV=staging           # JSON legible para debugging
ENV=test              # JSON legible para testing
```

### **🎨 Control de Formato Manual**
```bash
LOG_FORMAT=pretty      # Fuerza formato amigable
LOG_FORMAT=json        # Fuerza JSON compacto  
LOG_FORMAT=json-pretty # Fuerza JSON legible
LOG_FORMAT=dev         # Alias para pretty
LOG_FORMAT=debug       # Alias para json-pretty
```

### **🔧 Opciones Específicas**
```bash
LOG_PRETTY=true       # JSON con indentación
LOG_COMPACT=true      # Formato compacto (menos verbose)
NO_COLOR=true         # Deshabilitar colores
```

### **🤖 Detección Automática**
El SmartFormatter detecta automáticamente:

```bash
# Herramientas de Observabilidad (→ JSON compacto)
DD_API_KEY=xxx                    # DataDog
SPLUNK_TOKEN=xxx                  # Splunk
NEW_RELIC_LICENSE_KEY=xxx         # New Relic
ELASTIC_APM_SERVER_URL=xxx        # Elastic APM

# Contenedores/Kubernetes (→ JSON compacto)
KUBERNETES_SERVICE_HOST=10.0.0.1 # Kubernetes
CONTAINER=true                    # Docker/Podman

# CI/CD (→ JSON legible para debugging)
GITHUB_ACTIONS=true               # GitHub Actions
GITLAB_CI=true                    # GitLab CI
JENKINS_URL=xxx                   # Jenkins
CI=true                          # General CI
```

## 🎯 Casos de Uso Demostrados

### **💻 Desarrollo Local**
```bash
# Sin configuración = experiencia óptima
go run main.go
```
**→ Formato amigable con colores y emojis**

### **🐳 Docker Development**
```bash
# Desarrollo en contenedor con debugging
docker run -e LOG_PRETTY=true my-app
```
**→ JSON legible para facilitar debugging**

### **☁️ Producción/Kubernetes**
```bash
# Detecta K8s automáticamente
kubectl apply -f deployment.yaml
```
**→ JSON compacto para Grafana/DataDog/Splunk**

### **🔍 Debugging en Producción**
```bash
# Cuando necesitas investigar problemas
kubectl exec -it pod -- env LOG_PRETTY=true ./app
```
**→ JSON legible para análisis manual**

### **🔄 CI/CD Pipeline**
```bash
# GitHub Actions detectado automáticamente
# En workflow YAML no necesitas configurar nada
```
**→ JSON legible para logs de pipeline**

## 🎓 Casos de Aprendizaje

### **📚 Para Desarrolladores Nuevos**
- **Paso 1**: Ejecuta el demo y observa los diferentes formatos
- **Paso 2**: Prueba las variables de entorno para ver cómo cambia
- **Paso 3**: Examina el código para entender los hooks y contextos

### **🛠️ Para DevOps**
- **Observa** cómo el sistema detecta automáticamente herramientas
- **Prueba** la integración con contenedores simulando variables
- **Experimenta** con archivos de log y rotación

### **🔧 Para Arquitectos**
- **Analiza** la estrategia de detección de entorno
- **Evalúa** la compatibilidad con herramientas existentes
- **Considera** la implementación en microservicios

## 🏆 Características Destacadas

### ✅ **Para Desarrolladores**
- **🎨 Legible**: Colores, emojis, campos organizados
- **⚡ Rápido**: No pensar en configuración
- **🔧 Flexible**: Override cuando sea necesario
- **🪝 Extensible**: Hooks para funcionalidad personalizada

### ✅ **Para DevOps**
- **📊 Compatible**: JSON para herramientas existentes
- **🤖 Automático**: Detecta el entorno sin configuración
- **🔍 Debuggeable**: JSON legible cuando se necesita
- **📁 Escalable**: Rotación automática de archivos

### ✅ **Para Producción**
- **📈 Eficiente**: JSON compacto para volumen alto
- **🛠️ Integrable**: Compatible con ELK, DataDog, Splunk
- **🚨 Alertable**: Estructura consistente para alertas
- **🔒 Confiable**: Manejo robusto de errores

## 🧪 Testing

### **🔬 Unit Tests**
El demo incluye tests automáticos para verificar:
```bash
# Ejecutar tests del sistema de logging
cd pkg/logging
go test -v
```

### **🎮 Testing Manual**
```bash
# Probar diferentes entornos
ENV=production go run main.go
LOG_FORMAT=json-pretty go run main.go
KUBERNETES_SERVICE_HOST=10.0.0.1 go run main.go
```

---

## 🎉 Conclusión

Este demo demuestra cómo el sistema de logging del shared module ofrece:

1. **🎯 Inteligencia**: Detecta automáticamente el contexto apropiado
2. **👥 Amigabilidad**: Formato legible para desarrolladores  
3. **🤖 Compatibilidad**: JSON estructurado para herramientas
4. **⚙️ Flexibilidad**: Override manual cuando sea necesario
5. **🔧 Extensibilidad**: Hooks y contextos para casos avanzados

**¡Un sistema de logging que crece con tus necesidades y se adapta automáticamente al entorno!** 🚀

---

### 📚 Referencias Relacionadas

- [SmartFormatter Documentation](../pkg/logging/README.md)
- [Demo Redis con Logging](../demo-db-redis/README.md)
- [Demo MSSQL con Logging](../demo-db-mssql/README.md)
- [Shared Module Architecture](../../README.md)

---

## Example Output

```
2025-07-28T10:00:00.000Z [DEBUG] main.go:15 - Debug log: useful for development, value=42
2025-07-28T10:00:00.000Z [INFO] main.go:16 - Info log: service started at 2025-07-28T10:00:00Z
2025-07-28T10:00:00.000Z [WARN] main.go:17 - Warning log: something might be wrong
2025-07-28T10:00:00.000Z [ERROR] main.go:18 - Error log: failed to connect to DB
2025-07-28T10:00:00.000Z [INFO] main.go:21 - User action logged | user_id=123 action=login
{"timestamp":"2025-07-28T10:00:00.000Z","level":"info","message":"This is a JSON log","file":"main.go:25"}
2025-07-28T10:00:00.000Z [INFO] main.go:29 - Logging from context
2025-07-28T10:00:00.000Z [INFO] main.go:35 - This is a normal log
[HOOK] Error detected: This triggers the hook!
2025-07-28T10:00:00.000Z [ERROR] main.go:36 - This triggers the hook!
2025-07-28T10:00:00.000Z [INFO] main.go:42 - This log goes to a file with rotation!
```

---

## Key Patterns

- **logger.Debug/Info/Warn/Error/Fatal**: Standard log levels
- **logger.WithFields(map[string]interface{})**: Structured logging
- **JSONFormatter**: Machine-readable logs
- **WithContext/FromContext**: Context propagation
- **Hooks**: Custom actions (e.g., alerting)
- **FileWriter**: Daily log file rotation

---

See `main.go` for full code and comments.
