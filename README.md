# Shared Module for Go Microservices

---

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go" alt="Go version">
  <img src="https://img.shields.io/badge/Status-Active-brightgreen">
  <img src="https://img.shields.io/badge/License-MIT-blue.svg">
</p>

---

## ✨ Overview

Welcome to the **Shared Module**! This repository provides robust, reusable, and well-tested building blocks for Go microservices, including:

- Database connectors (MSSQL, Redis)
- Queue/worker abstractions
- HTTP client/server helpers
- Environment/config management
- Logging utilities

Our goal: **Empower your microservices with clean, idiomatic, and production-ready Go code.**

---

## 📁 Project Structure

```
shared_module/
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

```sh
git clone <your-repo-url>
cd shared_module
go mod tidy
```

### 2. Try a Demo (e.g., Redis)

```sh
bash scripts/run-demo-db-redis.sh
```

### 3. Use in Your Service

Import any package:
```go
import "example.com/shared-module/pkg/db/redis"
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

### MSSQL Connection
```go
import "example.com/shared-module/pkg/db/mssql"
db, err := mssql.Connect(mssql.Config{ /* ... */ })
```

### Redis JSON Cache
```go
import "example.com/shared-module/pkg/db/redis"
err := redis.SetJSON(ctx, "key", myStruct, 10*time.Minute)
```

### Queue Worker
```go
import "example.com/shared-module/pkg/db/queue"
queue.Enqueue(ctx, job)
```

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
