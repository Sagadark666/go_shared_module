# 🌐 HTTP Client: Requests, Retries, and Observability

[Project](../README.md) · [Demo](../internal/demo-httpclient/README.md) · [Source](../pkg/httpclient/)

## Construction and request contract

Import `github.com/Sagadark666/go_shared_module/pkg/httpclient`.
`New(nil)` uses `DefaultConfig`; an explicit `*Config` is used as supplied rather
than merged field by field. Start with `DefaultConfig()` when changing one option.

```go
cfg := httpclient.DefaultConfig()
cfg.Timeout = 10*time.Second
cfg.ServiceName = "user-service"
cfg.EnableRequestLogging = true
client := httpclient.New(cfg)
response, err := client.Get(ctx, "https://api.example.com/users", nil)
if err != nil { return err }
var users []User
if err := response.ParseJSON(&users); err != nil { return err }
```

`Get` accepts context, URL, and headers. `Post`/`Put` also accept a body;
`Delete` accepts headers. `Do(ctx, *Request)` supports explicit method, URL,
headers, body, and query parameters. Supply authentication through headers.
Do not substitute standard-library request signatures for this API. `Response`
buffers body bytes and exposes status, headers, `ParseJSON`, `GetHeader`,
`IsSuccess`, and `WriteBody`. JSON decoding still requires the correct destination
type and a JSON response. A success status alone is not proof of a valid payload.

## Defaults and transport controls

| `DefaultConfig` field | Value | Meaning |
|---|---|---|
| `Timeout` | 30s | HTTP client timeout |
| `DialTimeout` / `TLSHandshakeTimeout` | 5s / 5s | Transport setup |
| `IdleConnTimeout` | 90s | Idle connection retention |
| `MaxIdleConns` / `MaxIdleConnsPerHost` | 100 / 10 | Idle pool limits |
| `RetryCount` | 3 | Retry budget |
| `RetryWaitMin` / `RetryWaitMax` | 500ms / 2s | Backoff inputs |
| `RetryMaxWaitTime` | 0 | No additional per-wait cap |
| `TLSConfig` | TLS 1.2 minimum | TLS configuration |

The client owns an HTTP transport. Reuse clients rather than constructing one per
request. Context cancellation and client timeouts remain separate from breaker
open-state waits. Custom TLS configuration is security-sensitive; do not disable
certificate checks to conceal connection errors.

## Retries, errors, and breaker scope

The retry predicates include temporary/timeout network errors, HTTP 408 and 429,
and 5xx responses. Context cancellation/deadline errors are not retried by the
network predicate. The backoff implementation is quadratic in attempt number,
bounded by `RetryWaitMax` before a 0.5–1.5 jitter factor, then optionally capped
by `RetryMaxWaitTime`. It is not a strict exponential or exact-maximum scheduler.
Retries can repeat side effects: applications must decide whether a request is
safe to repeat and arrange idempotency where needed.

Inspect `HTTPError` for response-related failures and `IsTimeoutError` for timeout
classification. Handle context, network, HTTP status, body-read, and JSON parsing
failures distinctly. This package is not a fallback/cache implementation.

Default breaker settings are enabled, 5 failures, 10s open time, reset time three
times that timeout, and success threshold 3. An explicit zero-value `Config`
disables the breaker because `CircuitBreakerEnabled` is false. It is constructed
locally, outside global-manager settings and metrics. See [circuit breaker](circuit-breaker.md).

## Logging controls

Inject `Logger` or use the default logger, and set `ServiceName`/`ComponentName`.
`DefaultConfig` reads these keys; it does not read every HTTP field from the
environment:

| Key | Default | Records |
|---|---|---|
| `SERVICE_NAME` | `unknown` | Service identity |
| `HTTP_ENABLE_REQUEST_LOGGING` | `false` | Successful requests |
| `HTTP_ENABLE_ERROR_LOGGING` | `true` | Failures |
| `HTTP_ENABLE_RETRY_LOGGING` | `true` | Retry reasons/attempts |
| `HTTP_ENABLE_CB_LOGGING` | `true` | Breaker rejection |
| `HTTP_ENABLE_SLOW_REQUEST_LOGGING` | `true` | Slow requests |
| `HTTP_SLOW_REQUEST_THRESHOLD` | `2s` | Duration string |

These keys differ from the aggregate [configuration loader](configuration.md),
which uses some integer-seconds/milliseconds settings. There is no automatic
conversion between those config structs. Logs report method, URL, status,
duration, size, attempts, and errors as applicable. Avoid credentials and personal
information in URLs/log fields. Logging is useful observability, not a built-in
Prometheus exporter or a performance guarantee.

## Troubleshooting

- Timeout: distinguish DNS/dial/TLS/body latency and inspect the caller deadline.
- Unexpected repeated writes: inspect retry settings and endpoint idempotency.
- No detailed logs: enable the category and ensure the logger level admits it.
- Open circuit: diagnose the upstream failure, then allow recovery probes.
- Invalid JSON: inspect status/content type and body before selecting a schema.

The demo uses public HTTP endpoints and intentionally exercises failures; it
requires network access and is not an offline unit test. See its README for
execution and representative output.
