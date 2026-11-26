# 🌐 Demo: pkg/webserver

[Project](../../README.md) · [Web server reference](../../docs/guides/web-server.md) · [Program](main.go)

## 🎯 Purpose

This demo progresses from simple handlers to middleware and grouped routes using
`pkg/webserver.Router` with `net/http`. It is not a demonstration of every managed
`webserver.Server` lifecycle option; see the reference for shutdown hooks/timeouts.

## 🚀 Prerequisites and execution

Use Go 1.26.0+, available module dependencies, and a free local port 8080.
Run from the repository root so the file example can find `README.md`:

```sh
go run ./internal/demo-webserver
```

Keep this process running while making requests from another terminal; Ctrl+C
stops the demonstration. It does not require a database.

## 📋 Included cases and expected results

| Request | Demonstrated behavior |
|---|---|
| `http://localhost:8080/` | Hello-world plain text |
| `http://localhost:8080/json` | JSON response |
| `http://localhost:8080/hello?nombre=Juan` | Query parameter and validation/error response |
| `http://localhost:8080/api/time` | Prefixed route and group middleware |
| `http://localhost:8080/api/echo?msg=hola` | Grouped echo response |
| `http://localhost:8080/redirect` | Redirect |
| `http://localhost:8080/file` | Local README file response when available |

Global middleware logs requests. The `/api` group demonstrates additional
middleware scoped to related routes. Inspect [main.go](main.go) for handler and
middleware composition instead of duplicating the complete router reference here.

## 🛠️ Common execution problems

- Address in use: stop the conflicting development process or adjust your local
  experiment; no automatic port allocation is performed.
- File response fails: launch from the repository root and check the file exists.
- 404/405: check the exact method and path; query parameters are not route prefixes.
- Dependencies unavailable: configure authorized private module access before
  running; the demo does not install credentials.
