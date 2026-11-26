# 🗄️ MSSQL Demo — Complete Feature Walkthrough

[Project](../../README.md) · [MSSQL reference](../../docs/guides/mssql.md) · [Logging](../../docs/guides/logging.md) · [Circuit breaker](../../docs/guides/circuit-breaker.md)

The [program](main.go) demonstrates named connections, injected loggers,
per-connection query/slow-query visibility, failure simulation, transactions, and
resource cleanup. Library contracts and limitations live in the reference;
this page explains how to run and interpret the demonstration.

## 🚀 Prerequisites and execution

Use Go 1.26.0+, provisioned dependencies, and an accessible development SQL Server.
The SQL user must be allowed to execute the demo's SQL, including temporary-table
operations. Use disposable data: deliberate bad queries are part of the exercise.
The manual demo does not provision SQL Server or reuse the integration test's container.

```bash
export DB_HOST_PRIMARY=localhost
export DB_DATABASE_PRIMARY=master
export DB_USER_PRIMARY=sa
# Supply DB_PASSWORD_PRIMARY securely in your environment.
export DB_PORT_PRIMARY=1433

# Optional secondary connection; the demo attempts it separately.
export DB_HOST_SECONDARY=localhost
export DB_DATABASE_SECONDARY=secondary_db
export DB_USER_SECONDARY=sa
# Supply DB_PASSWORD_SECONDARY securely.
export DB_PORT_SECONDARY=1434
go run ./internal/demo-db-mssql
```

The demo builds explicit logging configuration in Go; do not assume setting
`DB_ENABLE_QUERY_LOGGING` overrides those explicit values. Inspect `main.go` when
experimenting with the selected logger, query flags, and 500ms slow threshold.

## 📋 Eight steps

1. **Logging setup:** DEBUG level, stdout, JSON formatter, caller information,
   and demo/service metadata. Production-style JSON enables later analysis.
2. **Dependency injection:** a `ManagerConfig` supplies a logger, service name,
   and component name without changing manager method signatures.
3. **Connection configuration:** primary/secondary `DBConfig` entries have
   independent connection values and optional logger/slow-query controls.
4. **Connection:** `Connect` creates a pool and checks it behind a per-name breaker.
   Observe connection identity and elapsed-time fields.
5. **Queries:** a simple arithmetic query demonstrates query text, duration,
   success, and result logging. Detailed SQL logging is optional and may be sensitive.
6. **Failure simulation:** nonexistent-table queries create intentional failures;
   repeated failures can open the breaker. These messages are not necessarily
   setup failures. Recovery depends on later permitted operations.
7. **Transactions:** `WithTx` runs a callback with `*sql.Tx`; callback failure
   rolls back. Read the reference's transaction outcome and version notes before use.
8. **Final metrics and cleanup:** summary logs and `Close` release manager pools.
   These are demo observations, not a universal global-manager metrics exporter.

## 📊 Representative output

Expect step headings and structured records for configuration, connection, query,
failure, transaction, and cleanup. Historical sample output below is illustrative;
timestamps, caller lines, language, and exact field sets can change.

## 🔧 Experiments and common problems

For file output, use `logging.NewFileWriter` with an application-owned `Close`;
see the [writer example](../../docs/guides/logging.md#writers-files-and-hooks).
For environment-sensitive logging, set `EnableQueryLogging` explicitly and choose
`SlowQueryThreshold` as a duration. Those fields customize diagnostics, not the
MSSQL breaker's fixed preset.

- Connection refused: verify SQL Server, host, port, network policy, and credentials.
- Secondary connection fails: provision that database/server or focus on primary;
  it is independent configuration, not automatic failover.
- Permission errors: inspect the SQL statements and grant only development permissions.
- Breaker open: inspect the earlier failures and allow the open-state wait/probe.
- No query logs: check DEBUG level and flags. Slow logging is a threshold, not a deadline.

## 🧪 Isolated integration validation

Unlike this manual demo, the tagged test provisions a disposable SQL Server:

```bash
GOWORK=off go test -tags=integration -run '^TestDBManager_ConnectAndTx$' -count=1 -timeout=10m -v ./pkg/db/mssql
```

The [testing guide](../../README.md#testing) owns runtime/image requirements,
license acceptance, random credentials, dynamic ports, readiness, cleanup, and
repeated-run instructions. Ordinary tests do not start SQL Server; explicitly
requested integration tests fail rather than silently skip unavailable infrastructure.

## 📄 Representative Historical Output

These retained examples illustrate message/field shapes, not exact current output.
Runtime messages remain in their original language; caller lines and times are historical.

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
