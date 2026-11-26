# 🌐 Web Server and Routing

[Project](../../README.md) · [Demo](../../internal/demo-webserver/README.md) · [Source](../../pkg/webserver/)

## Router and handler contract

`NewRouter()` returns an `http.Handler` backed by `http.ServeMux`.
`Handle(method, path, HandlerFunc)` registers a handler taking `*webserver.Context`.
Register routes and middleware during setup; the router is not a concurrent
configuration service. `Use` installs `func(http.Handler) http.Handler` middleware
in registration order, with the first registered layer outermost. `Group` supports
prefixes, nested groups, and group middleware. `CountRoutes`/`GetRoutes` describe
registered routes, not live traffic metrics.

```go
router := webserver.NewRouter()
router.Handle("GET", "/health", func(c *webserver.Context) {
    c.JSON(http.StatusOK, map[string]string{"status": "ok"})
})
router.Group("/api", func(group *webserver.RouteGroup) {
    group.Handle("GET", "/hello", func(c *webserver.Context) {
        c.Text(http.StatusOK, "Hello "+c.Query("name"))
    })
})
// Use router with an explicitly configured net/http.Server, or the wrapper below.
```

Import `github.com/Sagadark666/go_shared_module/pkg/webserver`. Duplicate or
invalid ServeMux registrations may panic; configure before serving.

## Context and responses

`NewContext` carries writer/request plus a values map. `Set`/`Get` store local
values; `Context()` returns the request context and `WithContext` updates it.
`Param` reads route values, `Query` reads query parameters, and `ShouldBindJSON`
decodes a body without imposing a size limit. Apply `http.MaxBytesReader` before
calling it (generated applications use their own bounded JSON helper). It does
not establish a full validation/authentication policy.
Response helpers include `JSON`, `Text`, `Error`, `Redirect`, `NoContent`, and
`File`. They write responses rather than returning an application-level error;
handlers must choose status codes and return after terminal responses themselves.
`Error` sanitizes 5xx messages to their HTTP status text; 4xx messages retain
the caller-selected text. Only serve authorized file paths; a file response is not a sandbox.

## Managed server lifecycle

`New(*Config)` requires a nonnil config. If `Logger` is nil it uses
`logging.DefaultLogger`. Config fields cover port, read/write/idle/shutdown
timeouts, CORS enablement/origins, trusted-proxy metadata, and request logging.
The constructor does not load `env`/`default` struct tags. Set actual values.
`TrustedProxies` is not a complete implemented proxy-trust policy.

```go
server := webserver.New(&webserver.Config{
    Port: "8080", ReadTimeout: 10*time.Second, WriteTimeout: 10*time.Second,
    IdleTimeout: time.Minute, ShutdownTimeout: 10*time.Second,
    LogRequests: true, EnableCORS: true,
    CORSOrigins: []string{"https://example.com"},
})
server.Router().Handle("GET", "/", func(c *webserver.Context) {
    c.Text(http.StatusOK, "Hello")
})
server.AddShutdownHook(func() { /* close application resources */ })
server.Start()
```

`Start` launches ListenAndServe, then blocks waiting for SIGINT/SIGTERM. It runs
shutdown hooks before calling HTTP shutdown with the configured timeout. Hooks
must return promptly; they are outside that shutdown context. A listen failure
uses Fatal logging and exits. There is no exported context-driven `Stop` method;
use an explicitly owned `http.Server` with `Router` if the application needs a
different lifecycle.

## Middleware and safety limits

The managed server installs request logging and CORS conditionally. Recovery
middleware exists internally but is not installed by `Start`; do not infer a
package-level panic-response contract from its presence. The standard HTTP server
has its own panic handling. `AuthMiddleware` provides a public middleware helper;
inspect its validation callback contract before applying an application's policy.

Structured request logs include method, matched route pattern (or
`<unmatched>`), first response status and duration. Implicit writes/flushes are
recorded as 200. Query strings, bodies, credentials, client addresses and user-agent
values are not recorded. Wrappers expose `Unwrap` for `http.ResponseController`.

The shared CORS fallback accepts configured origins without indexing an empty
list. A wildcard produces `Access-Control-Allow-Origin: *` **without credentials**;
explicit origins retain the legacy credentialed behavior. Only real preflights
(OPTIONS with Origin and requested method) are intercepted. Disallowed methods,
headers and origins get no permissive response headers; actual requests remain
subject to application authentication/authorization. Origin-specific responses and
preflights emit appropriate Vary values. Generated applications disable this
fallback and own their configurable CORS policy in generated middleware; do not
enable both layers.

The standalone router demo uses `net/http` directly and therefore does not
demonstrate every managed server shutdown option.

## Troubleshooting

- Address in use: choose a free port or stop the conflicting development server.
- Unexpected 404/405: check method-qualified paths, prefixes, and query versus
  path parameters; inspect registered routes.
- No JSON body: return after writing an error; check the response status and
  serialization error handling in the source helpers.
- Shutdown delay: inspect application hooks and active handlers, not just the
  HTTP shutdown timeout.

See [logging](logging.md) for formatting/fields and
[configuration](configuration.md) for aggregate environment settings.
