# 🎨 Logging: Messages, Fields, Formatters, and Outputs

[Project](../../README.md) · [Demo](../../internal/demo-logging/README.md) · [Source](../../pkg/logging/)

## Message and field contracts

`Debug`, `Info`, `Warn`, `Error`, and `Fatal` take printf-style messages. Variadic
arguments are never inferred to be structured fields. For arbitrary message text,
use a constant format; for metadata, derive a logger.

```go
logger := logging.New(logging.Config{
    Level: logging.DEBUG, Output: os.Stdout,
    Formatter: logging.NewSmartFormatter(),
})
logger.Info("Serving %s on port %d", "api", 8080)
logger.Info("%s", message) // Literal percent signs stay literal.
logger.With("method", "GET", "status", 200).Info("HTTP request")
logger.WithFields(map[string]interface{}{
    "method": "GET", "status": 200,
}).Info("HTTP request")
```

Import `github.com/Sagadark666/go_shared_module/pkg/logging`. `WithFields` and
`With` copy the field map and preserve inherited fields without mutating the
receiver or supplied map. Later keys override earlier values, including duplicate
keys in `With`; empty string keys are valid. Empty batches preserve inherited
fields. Values retain their types in `LogEntry.Fields`; this is a shallow copy,
so callers still own synchronization for mutable values stored inside fields.

`With` requires alternating string keys and values. An odd count or nonstring
key rejects the entire new batch, emits a diagnostic to stderr without argument
values, and returns a derived logger containing only inherited fields. It neither
panics nor accepts partial malformed pairs. Chaining remains available.

`New` defaults output to stdout, formatter to `TextFormatter`, and `CallerDepth`
to 3 when omitted. Level zero is `DEBUG`; set it deliberately. `SetLevel` changes
the receiver. Derived logger levels are snapshots, not live parent bindings.
`Fatal` logs at FATAL and calls `os.Exit(1)`; deferred cleanup does not run.

## Formatter selection

`Formatter.Format(LogEntry)` returns bytes/error. Entries carry timestamp, level,
message, file, line, and fields. Available formatters include `TextFormatter`,
`JSONFormatter`, `PrettyJSONFormatter`, `DevelopmentFormatter`, and `SmartFormatter`.
The development formatter adds emojis, colors, priority fields, and compact or
expanded field output. JSON formats support machine ingestion; no collector is
installed automatically.

| SmartFormatter control | Behavior |
|---|---|
| `LOG_FORMAT=pretty`, `dev`, `development` | Development output |
| `LOG_FORMAT=json` | Compact JSON |
| `LOG_FORMAT=json-pretty`, `debug` | Indented debugging JSON |
| `LOG_PRETTY=true` | Debugging JSON when no recognized format override applies |
| `LOG_COMPACT=true` | Compact development fields, captured at construction |
| `NO_COLOR`, terminal detection | Control development color support |

Automatic environment detection considers `ENV`, then `ENVIRONMENT`, then
`GO_ENV`: production/prod/live selects JSON; staging/test/testing selects debugging
JSON; development/dev/local selects development output. Otherwise it checks
observability tooling, containers/Kubernetes, then CI before defaulting to
development. Explicit production takes precedence over container/CI heuristics.
Do not set dummy telemetry credentials merely to select a format; use `LOG_FORMAT`.

```text
🔧 Development → readable time, level, caller, message, and expanded fields
🚀 Production  → compact JSON for log aggregation
🔍 Debugging   → indented JSON for inspection
```

## Context, callers, concurrency, and errors

`WithContext(ctx, logger)` stores a logger; `FromContext(ctx)` returns it or
`DefaultLogger`. `WithFieldsContext` attaches a derived logger to a context.
Set a correct `CallerDepth` when wrapping level methods; inherited derivation
preserves it. Context propagation does not automatically add arbitrary request
fields—you attach those explicitly.

A logger and its derivatives synchronize formatter/output writes and level
access through a shared mutex. Independently constructed loggers sharing one
writer require that writer to be concurrency-safe. Do not concurrently mutate
formatter configuration or field values without synchronization. Formatter/write
errors are reported to stderr; level methods do not return errors.

## Writers, files, and hooks

```go
file, err := logging.NewFileWriter("./logs", "service")
if err != nil { return err }
defer file.Close()
logger := logging.New(logging.Config{
    Level: logging.INFO,
    Output: logging.NewMultiWriter(os.Stdout, file),
    Formatter: &logging.JSONFormatter{},
})
```

`FileWriter` creates the directory, appends to date-named files, and rotates when
the date changes on a write. It does not enforce retention or compression.
The caller owns `Close`; `MultiWriter` does not close its destinations. Ensure
permissions, disk space, and retention outside this library. Partial/multiple
destination failures should not be mistaken for durable delivery guarantees.

`Hook`/`HookFunc` and `NewHookedLogger` provide extension types for inspecting
entries. **Limitation:** `HookedLogger` embeds `*Logger`, while its hook-dispatch
method is unexported. Promoted public level calls use `Logger` methods and do not
dispatch through that private method. Do not rely on the demo's historical hook
claims for production alert delivery without verifying this path. No hook API
changes are made as part of documentation standardization.

## Operational use and troubleshooting

Use readable output locally, compact JSON for aggregation, and an explicit
debugging override during investigations. Check level filtering before diagnosing
missing messages. If output changes unexpectedly, inspect format overrides and
environment/container detection. Never include secrets just because fields are
structured. Unit tests cover printf semantics, fields, invalid input, inheritance,
callers, formatter compatibility, and concurrent derivation/level changes.
