# 🌐 HTTP Client with Transparent Logging Demo

[Project](../../README.md) · [HTTP client reference](../../docs/guides/http-client.md) · [Logging](../../docs/guides/logging.md)

## 🎯 What this demonstrates

The [program](main.go) walks through five ways to use the existing client API:

1. **Basic use:** default error/retry observability without detailed success logs.
2. **Injected logger:** service-specific fields and successful-request logs.
3. **Granular controls:** select request, error, retry, breaker, and slow-request
   logging independently; observe fast versus slow calls.
4. **Failures and retries:** timeout/network failures, retryable 500 responses,
   and nonretryable 404 responses.
5. **Environment controls:** configure logging without changing application code.

This is an interactive learning program, not an offline test or a performance
benchmark. It logs request/response status, duration, retries, and error context;
it does not install an APM exporter. Format selection supports readable local
output, compact production JSON, and indented debugging JSON.

## 🚀 Prerequisites and execution

Use Go 1.26.0+, provision module dependencies/private repository access, and allow
outbound HTTP/DNS access to the endpoints in `main.go` (including httpbin).
From the repository root:

```bash
go run ./internal/demo-httpclient
ENV=production go run ./internal/demo-httpclient
LOG_FORMAT=json-pretty go run ./internal/demo-httpclient
```

The demo intentionally makes failing/slow calls; allow time for retries/timeouts.
No database is required. It uses injected loggers and environment changes within
the program, so not every step inherits the same initial settings.

## ⚙️ Configuration for experiments

```bash
export SERVICE_NAME=user-service
export HTTP_ENABLE_REQUEST_LOGGING=true
export HTTP_ENABLE_ERROR_LOGGING=true
export HTTP_ENABLE_RETRY_LOGGING=true
export HTTP_ENABLE_CB_LOGGING=true
export HTTP_ENABLE_SLOW_REQUEST_LOGGING=true
export HTTP_SLOW_REQUEST_THRESHOLD=2s
go run ./internal/demo-httpclient
```

The [reference](../../docs/guides/http-client.md#logging-controls) owns the complete
defaults table and retry contract. Enable details locally, keep error/retry
visibility in production, and choose slow thresholds appropriate to the service.
Logging has a cost; the demonstration does not establish a zero-overhead guarantee.

## 📊 Expected results and troubleshooting

Expect section headings, HTTP status/body summaries, structured request fields,
retry messages, and intentional error reports. Representative requests include
GET/POST and calls with headers/query parameters; exact output and timing depend
on endpoint availability and formatter selection.

```text
GET https://httpbin.org/get → status 200 and a JSON body
POST https://httpbin.org/post → status 200 and a JSON body
Failure/timeout examples → errors, retry attempts, or breaker rejection
```

If the demo fails before a request, inspect dependency access. For DNS/TLS/timeouts,
check network policy and endpoint reachability. For missing success logs, check
the selected logger level and category flag. For JSON parse errors, inspect the
actual response first. Use [main.go](main.go) to relate each emitted message to
the example; consult the reference before transferring retry behavior to writes.
