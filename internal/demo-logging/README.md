# Demo: Logging Package Usage

This demo shows how to use the `shared_module/pkg/logging` package for different logging scenarios in Go microservices.

## How to Run

```sh
cd shared_module
GO111MODULE=on go run ./internal/demo-logging/main.go
```

## What You Will See

- **Console logs** for all levels: DEBUG, INFO, WARN, ERROR
- **Structured fields** (key-value pairs)
- **JSON logs** (switching formatter)
- **Context-based logging**
- **Hooks** (custom actions on log events)
- **File rotation** (logs written to a file per day)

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
