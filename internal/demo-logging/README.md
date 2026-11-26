# 🎨 Logging Demo — Formatters and Advanced Usage

[Project](../../README.md) · [Logging reference](../../docs/guides/logging.md) · [Program](main.go)

## 🎯 What the demo includes

**Part 1 — SmartFormatter:** compare readable development output, compact
production JSON, and indented debugging JSON with explicit and automatic selection.
Fields include service identity, operations, and timing so that the same event is
readable locally and machine-consumable in deployment logs.

**Part 2 — Advanced usage:** compare formatters, structured fields, context loggers,
file/console writers, file rotation, and the historical hook example. The hook
dispatch limitation is documented in the reference; the demo's printed narration
does not prove promoted level methods execute hooks.

## 🚀 Run

Use Go 1.26.0+ with dependencies available. No database or container is required.
The program writes log files, so run in a writable development directory.
From the repository root:

```bash
go run ./internal/demo-logging
ENV=production go run ./internal/demo-logging
LOG_FORMAT=json-pretty go run ./internal/demo-logging
LOG_COMPACT=true go run ./internal/demo-logging
NO_COLOR=1 go run ./internal/demo-logging
```

The program changes some environment variables to illustrate several formats in
one run. An initial shell override therefore need not control every section.
It also demonstrates multiple writers and daily file rotation; inspect file paths
in `main.go` before running from another directory. Close files and manage retention
in applications; output rotation alone does not delete old logs.

## 🏗️ Messages and structured fields

```go
logger.Info("Serving %s on port %d", "api", 8080)
logger.With("method", "GET", "status", 200).Info("HTTP request")
logger.WithFields(map[string]interface{}{"method": "GET", "status": 200}).Info("HTTP request")
```

Level arguments format messages; they are not key-value fields. `With`/`WithFields`
preserve inherited metadata without mutating the receiver. Invalid `With` batches
are rejected predictably; the [reference](../../docs/guides/logging.md#message-and-field-contracts)
owns that policy and concurrency/caller guarantees.

## 📊 Reading the output

- **Development:** colors where supported, emojis, caller, and expanded or compact fields.
- **Production:** compact JSON suitable for aggregation.
- **Debugging:** indented JSON for investigation.
- **Structured fields:** compare typed key/value output with message interpolation.
- **Context:** trace a derived logger through `WithContext`/`FromContext`.
- **Writers:** compare stdout, a rotating file, and combined destinations.

These are learning examples for developers, operational log configuration, and
architectural integration; no log collector or alert pipeline is provisioned.
Historical representative output is retained below, not used as exact assertions.

## ⚙️ Environment experiments

```bash
# Force readable local output, even inside a container.
LOG_FORMAT=pretty go run ./internal/demo-logging
# Inspect production-style messages without compact JSON.
ENV=production LOG_PRETTY=true go run ./internal/demo-logging
# Exercise CI/container heuristics without installing infrastructure.
GITHUB_ACTIONS=true go run ./internal/demo-logging
KUBERNETES_SERVICE_HOST=10.0.0.1 go run ./internal/demo-logging
```

For exact override priority, aliases, and automatic detection order, see
[formatter selection](../../docs/guides/logging.md#formatter-selection). Never invent
telemetry API keys to trigger a formatter; use an explicit format override.
Explicit environment choices can take precedence over heuristics.

## 🧪 Tests and troubleshooting

```bash
GOWORK=off go test ./pkg/logging
GOWORK=off go test -race ./pkg/logging
```

Tests verify behavior independently of visual inspection. If messages are missing,
check level filtering first. If colors/format differ, check overrides, terminal
capability, and CI/container environment. If files are missing, inspect the actual
output directory and permissions. For hook behavior, use the reference's verified
limitation rather than expecting the historical example output to be current.

## 📚 Related demonstrations

- [Redis logging](../demo-db-redis/README.md)
- [MSSQL logging](../demo-db-mssql/README.md)
- [HTTP logging](../demo-httpclient/README.md)

## 📄 Representative Historical Output

These retained examples illustrate message/field shapes, not exact current output.
Runtime messages remain in their original language; caller lines and times are historical.
For hooks, the reference limitation takes precedence over the historical `[HOOK]` line.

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
