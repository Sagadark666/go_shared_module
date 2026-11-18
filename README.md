# Shared Module for Go Microservices

---

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26.0+-00ADD8?logo=go" alt="Go version">
  <img src="https://img.shields.io/badge/Status-Active-brightgreen">
  <img src="https://img.shields.io/badge/License-MIT-blue.svg">
  <img src="https://img.shields.io/badge/Circuit%20Breaker-Enabled-orange">
</p>

---

## ✨ Overview

Welcome to the **Shared Module**! This repository provides robust, reusable, and well-tested building blocks for Go microservices, including:

- **🔌 Circuit Breaker Protection**: Automatic fault tolerance for all components
- Database connectors (MSSQL, Redis)
- Queue/worker abstractions
- HTTP client/server helpers
- Environment/config management
- Logging utilities

Our goal: **Empower your microservices with clean, idiomatic, and production-ready Go code.**

---

## 🛡️ NEW: Circuit Breaker Protection

**All shared module components now include transparent circuit breaker protection!**

- ✅ **Zero Breaking Changes**: Your existing code continues to work unchanged
- ✅ **Automatic Fault Tolerance**: Protection against cascading failures
- ✅ **Fail Fast**: Quick response when services are down
- ✅ **Auto Recovery**: Automatic restoration when services recover

[📖 Read the full Circuit Breaker documentation](./CIRCUIT_BREAKER.md)

### Quick Demo

```bash
# Run the circuit breaker demo
cd go_shared_module
go run ./examples/circuit_breaker_demo.go

# Or use the script
./scripts/run_circuit_breaker_demo.bat
```

---

## 📁 Project Structure

```
go_shared_module/
├── go.mod, go.sum         # Go module files
├── pkg/                  # Reusable packages (importable from any service)
│   ├── db/               # Database connectors (mssql, redis, queue, etc.)
│   ├── httpclient/       # HTTP client helpers
│   ├── logging/          # Logging utilities
│   └── ...
├── internal/             # Internal demos/tests (not for import)
│   ├── demo-db/          # Demo: test MSSQL module
│   └── demo-redis/       # Demo: test Redis module
├── scripts/              # Helper scripts (Docker, test runners, etc.)
└── tools/                # Dev tools/utilities
```

---

## 🚀 Quick Start

### 1. Clone & Setup

The repository is currently **private**. Access requires an authorized GitHub account and appropriately configured Git/SSH authentication. Ensure your private-module settings (`GOPRIVATE`) include `github.com/Sagadark666/go_shared_module`, and that Go's GitHub repository URLs authenticate through your existing Git/SSH setup. SSH transport configuration does not change the canonical module identity.

```sh
git clone git@github.com:Sagadark666/go_shared_module.git
cd go_shared_module
go mod tidy
```

### 2. Try a Demo (e.g., Redis)

```sh
bash scripts/run-demo-db-redis.sh
```

### 3. Use in Your Service

After a release declaring the GitHub module identity has been published, add the module from your service directory:

```sh
go get github.com/Sagadark666/go_shared_module
```

Select a published revision with the new module identity; older Azure-path releases are separate module identities. Existing consumers must update their dependency and import paths.

Import any package:
```go
import "github.com/Sagadark666/go_shared_module/pkg/db/redis"
```

---

## 🛠️ Key Features

- **Database**: Easy, pooled connections to MSSQL and Redis, with helpers for JSON, cache, and transactions.
- **Queue/Worker**: Simple abstractions for background jobs using Redis.
- **HTTP**: Idiomatic client/server patterns, with error handling and JSON helpers.
- **Config**: Robust environment variable management with sensible defaults.
- **Testing**: Example test files and demo apps for local development.

---

## 📚 Usage Examples

### Logging: Messages and Structured Fields

Level methods (`Debug`, `Info`, `Warn`, `Error`, `Fatal`) retain
`fmt.Sprintf` semantics. Their variadic arguments format the message; they
are **not** interpreted as structured key-value pairs.

```go
import "github.com/Sagadark666/go_shared_module/pkg/logging"

logger := logging.New(logging.Config{Level: logging.DEBUG})
logger.Info("Serving %s on port %d", "api", 8080)

logger.With("method", "GET", "status", 200).Info("HTTP request")

// Existing callers can continue using WithFields unchanged.
logger.WithFields(map[string]interface{}{
    "method": "GET",
    "status": 200,
}).Info("HTTP request")
```

`With(args ...any) *Logger` accepts alternating string keys and values.
Both field APIs derive a logger without mutating the receiver or the supplied
map, preserve inherited fields, and let later values override earlier keys.
Empty argument lists and empty maps preserve inherited fields. Values retain
their original types in `LogEntry.Fields`; all existing formatters continue
receiving the same entry model.

**Invalid-input policy:** an odd argument count or a nonstring key rejects the
entire new batch. A diagnostic is written to stderr, without argument values,
and a derived logger with only inherited fields is returned. No panic or partial
field attachment occurs, and chaining remains available. This follows the
existing formatter/writer error-reporting convention. Duplicate string keys use
the last value, and empty string keys remain valid as with `WithFields`.

A logger and its derived loggers synchronize writes to their shared
formatter/output, including concurrent field derivation and level changes.
Derived levels remain snapshots; changing a parent's level does not change its
existing children. Independently constructed loggers still require a
concurrency-safe writer if they share an output destination.

### MSSQL Connection
```go
import "github.com/Sagadark666/go_shared_module/pkg/db/mssql"
db, err := mssql.Connect(mssql.Config{ /* ... */ })
```

### Redis JSON Cache
```go
import "github.com/Sagadark666/go_shared_module/pkg/db/redis"
err := redis.SetJSON(ctx, "key", myStruct, 10*time.Minute)
```

### Queue Worker
```go
import "github.com/Sagadark666/go_shared_module/pkg/db/queue"
queue.Enqueue(ctx, job)
```

---

<a id="testing"></a>
## 🧪 Testing

### Ordinary Validation — No SQL Server or Docker Required

Use the installed Go 1.26 toolchain. Infrastructure-dependent MSSQL tests are
excluded unless the `integration` build tag is explicitly selected.

```bash
GOWORK=off go build ./...
GOWORK=off go vet ./...
GOWORK=off go test ./...
GOWORK=off go test -race ./...
git diff --check
```

### Containerized MSSQL Integration Test

The integration test uses pinned Testcontainers for Go v0.33.0 dependencies,
imported only from integration-tagged test files. Provision dependencies with
`GOWORK=off go mod tidy` when module downloads are available; this does not start
containers. Normal package tests never invoke the container runtime.

Prerequisites:

- An accessible Docker-compatible runtime supported by
  [Testcontainers for Go](https://golang.testcontainers.org/system_requirements/docker/).
  Existing developer-managed runtime configuration is used; nothing is installed
  or reconfigured automatically.
- Access to pull the pinned image
  `mcr.microsoft.com/mssql/server:2022-CU18-ubuntu-22.04` and Testcontainers'
  standard resource-reaper image when not cached.
- Linux x86-64 container support. Microsoft does not support SQL Server Linux
  images under ARM emulation. See
  [Microsoft's container requirements](https://learn.microsoft.com/en-us/sql/linux/containers/deploy?view=sql-server-ver16).
- At least SQL Server's 2 GB memory minimum; allow about 4 GB available memory,
  two CPUs, and several GB of disk space for a practical test environment.

Running the explicit integration test accepts the SQL Server image's EULA via
`WithAcceptEULA()` and selects Developer edition for this disposable test.

```bash
GOWORK=off go test -tags=integration   -run '^TestDBManager_ConnectAndTx$' -count=1 -timeout=10m -v ./pkg/db/mssql

# Verify two independent container/database lifecycles.
GOWORK=off go test -tags=integration   -run '^TestDBManager_ConnectAndTx$' -count=2 -timeout=20m -v ./pkg/db/mssql
```

Each execution creates a new container with a dynamically mapped host port,
generates a random in-memory SA password, waits for the startup log and actual
SQL authentication/ping, and creates an isolated database. Connection settings
come from that container; `DB_HOST`, `DB_PASSWORD`, and a workstation SQL Server
are not used as fallbacks.

The test retains the real manager connection check, exercises an empty
transaction, and verifies commit persistence and rollback of a failed callback.
It uses `t.Cleanup` to close manager connections, drop its database, close the
administrative connection, and terminate the container, including after failed
assertions. Testcontainers' normal resource reaper is not disabled.

Startup has a five-minute overall bound, including a three-minute startup-log
wait and a one-minute SQL-readiness bound. SQL assertions use a 30-second context;
database cleanup and container termination have separate 30/60-second contexts.
Image download time and runtime resources can affect startup.

Requested integration tests **fail**, rather than silently skip, when the
runtime, image, database readiness, or cleanup fails. Diagnostics identify the
stage and redact the generated password. No test credentials are committed,
saved in environment files, or intentionally printed.

### Current Release-Validation Limitations

The three existing `ExampleSmartFormatter_DevelopmentMode`,
`ExampleSmartFormatter_ProductionMode`, and
`ExampleSmartFormatter_DebuggingMode` names are preserved at the maintainer's
request. Go vet interprets their uppercase suffixes as nonexistent methods, so
the complete ordinary test/vet commands remain blocked by those diagnostics.
Focused logger regression tests can be run separately without disabling vet:

```bash
GOWORK=off go test pkg/logging/logger.go pkg/logging/formatters.go pkg/logging/logger_test.go
GOWORK=off go test -race pkg/logging/logger.go pkg/logging/formatters.go pkg/logging/logger_test.go
```

Container validation is not yet confirmed in the restricted implementation
environment: Docker socket access is denied, and network restrictions prevent
fetching Testcontainers and completing its `go.sum` metadata. Before release,
complete dependency resolution, compile/run the integration test twice, verify
cleanup, and resolve the retained example-name diagnostics.

---

## 🧑‍💻 Contributing

We welcome contributions! Please:
- Write clear, idiomatic Go code
- Add tests for new features
- Document public APIs
- Open issues for bugs or suggestions

---

## 💡 Design Philosophy

- **Clarity**: Code and docs are written for humans first.
- **Reusability**: Everything in `pkg/` is designed to be imported anywhere.
- **Testability**: Demos and tests make it easy to validate modules in isolation.
- **Developer Experience**: Scripts and examples help you get started fast.

---

## 📞 Support & Community

- For questions, open an issue or start a discussion.
- For urgent help, contact the maintainers listed in `CODEOWNERS`.

---

## 📝 License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.

---

<p align="center"><b>Happy coding! 🚀</b></p>
