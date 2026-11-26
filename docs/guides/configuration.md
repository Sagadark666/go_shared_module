# ⚙️ Configuration Loading and Environment Contracts

[Project](../../README.md) · [Source](../../pkg/config/)

## Loader ownership and precedence

`ConfigLoader` exposes `LoadBase`, `Validate`, and `LoadEnvFile`.
`NewDefaultConfigLoader` initializes a loader using `.env`. `LoadBase` loads
environment values into a `*BaseConfig`; validation is a separate explicit call.

```go
loader := config.NewDefaultConfigLoader()
cfg, err := loader.LoadBase()
if err != nil { return err }
if err := loader.Validate(cfg); err != nil { return err }
// Explicitly map cfg.Database/Redis/HTTPClient into the relevant component config.
```

Import `github.com/Sagadark666/go_shared_module/pkg/config`. Pre-existing process
environment values take precedence over file values, which precede getter
defaults. Even an existing empty process variable prevents the file from setting
it; getters then generally treat an empty value as absent and return a default.
The loader modifies the process environment; it is not a pure config parser.

## File search, parsing, and reload limitations

`LoadEnvFile(filename)` searches the requested path, an explicit current-directory
form, one and two parent directories, and `config/filename`, in that order. The
first existing file is selected. This can select a parent project's file when
the process runs from a nested directory. Use a controlled working directory or
an explicit path. Missing files are informational, not errors; file-open and
scanner failures are returned.

The parser accepts simple `KEY=VALUE`, skips blanks/comments, trims surrounding
whitespace/quote characters, and warns on malformed lines. It does not implement
shell expansion, command execution, or a complete dotenv grammar. Invalid-line
diagnostics include the source line: never put secrets in malformed entries or
commit credentials in example files.

The loader has a single `envLoaded` flag. Once any file load finishes—even when
the file is missing—later loads on that instance do nothing. Although `LoadBase`
attempts `.env.development` or `.env.production`, the initial `.env` load already
sets this flag. Do not document environment-specific overlays or hot reload as
working features. Configure the process before loading.

## What BaseConfig contains

| Area | Representative keys | Notes |
|---|---|---|
| Service | `ENVIRONMENT`, `PORT`, `LOG_LEVEL`, `SERVICE_NAME` | Defaults: development, 8080, info, historical service name |
| SQL | `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` | Connection values; no connection is established |
| Redis | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`, `REDIS_POOL_SIZE` | Builds address; differs from Redis package `REDIS_ADDRESS` |
| Redis metadata | `BREAKER_MAX_REQUESTS`, `BREAKER_INTERVAL_SECONDS`, `BREAKER_TIMEOUT_SECONDS`, `REDIS_DO_LOG`, `REDIS_DO_LOGGING_SLOW_OP`, `REDIS_LOGGING_SLOW_OP_THRESHOLD_MS` | Configuration fields, not automatic breaker wiring |
| Queue | `QUEUE_NAME`, `QUEUE_ENABLE_DETAILED_LOGGING`, `QUEUE_ENABLE_ERROR_LOGGING`, `QUEUE_ENABLE_CB_LOGGING` | Some aggregate fields are strings |
| HTTP | `HTTP_REQUEST_TIMEOUT_SECONDS`, `HTTP_MAX_RETRIES`, `HTTP_RETRY_WAIT_MIN_SECONDS`, `HTTP_RETRY_WAIT_MAX_SECONDS` | Integer settings converted to durations |
| HTTP breaker | `HTTP_CIRCUIT_BREAKER_ENABLED`, `HTTP_CIRCUIT_BREAKER_MAX_FAILURES`, `HTTP_CIRCUIT_BREAKER_TIMEOUT_SECONDS` | Must be mapped into HTTP client config |
| HTTP transport | `HTTP_MAX_IDLE_CONNS`, `HTTP_MAX_IDLE_CONNS_PER_HOST`, `HTTP_DIAL_TIMEOUT_SECONDS`, `HTTP_TLS_HANDSHAKE_TIMEOUT_SECONDS`, `HTTP_IDLE_CONN_TIMEOUT_SECONDS` | Transport configuration |
| HTTP logs | `HTTP_ENABLE_REQUEST_LOGGING`, `HTTP_ENABLE_SLOW_REQUEST_LOGGING`, `HTTP_SLOW_REQUEST_THRESHOLD_MS` | Different duration key from HTTP package defaults |
| API/CORS | `API_VERSIONS`, `API_CORS_ENABLED`, `API_CORS_ALLOW_ALL`, `API_CORS_ALLOWED_ORIGINS`, `API_CORS_ALLOWED_METHODS`, `API_CORS_ALLOWED_HEADERS`, `API_CORS_MAX_AGE` | Not automatically applied to webserver |
| Security | `SECURITY_PRIVATE_KEY`, `SECURITY_PRIVATE_SIGNING_METHOD` | Supply through protected deployment settings |
| Resolution | `RESOLUTION_FACTORY_INTERVAL_SECONDS`, `RESOLUTION_BATCH_SIZE`, `RESOLUTION_MAX_RETRIES`, `RESOLUTION_TIMEOUT_SECONDS` | Domain-specific settings retained for compatibility |
| External APIs | `ORCH_URL`, `ORCH_PORT`, `ORCH_API`, `CATALOG_URL`, `DOCUMENT_URI`, `DOCUMENT_PORT`, `REGISTRADURIA_URI`, `REGISTRADURIA_PORT`, `SIT_API`, `SIT_PORT` | Historical environment-specific defaults; override deliberately |
| MongoDB | `MONGODB_HOST`, `MONGODB_PORT`, `MONGODB_USER`, `MONGODB_PASSWORD`, `MONGODB_DATABASE`, `MONGODB_POOL_SIZE`, `MONGODB_CONNECT_TIMEOUT`, `MONGODB_MAX_RETRIES`, `MONGODB_LOGGING_ENABLE` | No MongoDB connector is initialized by this loader |

See [types.go](../../pkg/config/types.go) for the full exported nested data model and
[load.go](../../pkg/config/load.go) for exact current defaults and conversions. Those
defaults are compatibility values, not production recommendations. In particular,
the SQL fallback password and historical external API addresses are unsuitable
deployment defaults; explicitly override them.

```bash
export ENVIRONMENT=development
export PORT=8080
export DB_HOST=localhost
export DB_NAME=example
export REDIS_HOST=localhost
export REDIS_PORT=6379
export HTTP_REQUEST_TIMEOUT_SECONDS=30
export RESOLUTION_FACTORY_INTERVAL_SECONDS=5
```

## Helpers and validation boundaries

`GetEnv`, `GetEnvInt`, `GetEnvBool`, and `GetEnvFloat64` return the supplied
fallback for empty or unparseable values. `GetEnvList` splits on commas, trims
entries, omits empties, and falls back for an empty result. `IsProduction`,
`IsDevelopment`, and `IsStaging` compare `ENVIRONMENT` with exact names.
This differs from SmartFormatter's broader environment detection.

`Validate` accepts only `*BaseConfig`. It checks nonempty port/database host,
HTTP request timeout between one second and five minutes, and resolution factory
interval of at least one second. In production it rejects an empty SQL password
and warns about an empty remote Redis password. It does not validate every nested
setting, reject the historical fallback SQL password, prove network accessibility,
or install credentials. Applications must add domain and deployment validation.

## Integration and troubleshooting

Loading a struct is distinct from constructing [MSSQL](mssql.md),
[Redis](redis.md), [HTTP](http-client.md), [queues](queues.md), or the
[web server](web-server.md). Map their differing types and units explicitly.
For surprising values, inspect process variables first, then the selected file,
then defaults; do not assume file changes reload. For parse errors, check units
and use integer settings where the key ends in `_SECONDS` or `_MS`.
