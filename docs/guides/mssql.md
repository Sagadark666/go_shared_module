# 🗄️ MSSQL: Connections, Transactions, and Diagnostics

[Project and testing](../../README.md#testing) · [Runnable demo](../../internal/demo-db-mssql/README.md) · [Source](../../pkg/db/mssql/)

## Connection ownership

`DBManager` owns named `database/sql` pools and independent connection configurations.
Both `NewDBManager()` and `NewDBManagerWithConfig(*ManagerConfig)` return the same
process singleton, guarded by `sync.Once`. The first constructor call determines
its logger; later configuration calls do not rebuild it. Use the configured
constructor first when injecting a logger. There is no `mssql.New` constructor or
package-level `mssql.Connect` function. `AddConfig(name, *DBConfig)` registers a
configuration; it does not establish a connection. Call `Connect(ctx, name)`
before `GetDB`, queries, or transactions. An already-connected name is reused.

```go
manager := mssql.NewDBManager()
manager.AddConfig("primary", &mssql.DBConfig{
    Host: "localhost", Port: 1433, Database: "example",
    User: os.Getenv("DB_USER"), Password: os.Getenv("DB_PASSWORD"),
    EnableQueryLogging: false,
    EnableSlowQueryLogging: true, SlowQueryThreshold: time.Second,
})
defer manager.Close()
if err := manager.Connect(ctx, "primary"); err != nil {
    return err
}
rows, err := manager.QueryContext(ctx, "primary", "SELECT 1 AS result")
if err != nil {
    return err
}
defer rows.Close()
for rows.Next() {
    var result int
    if err := rows.Scan(&result); err != nil { return err }
}
return rows.Err()
```

Examples are fragments inside application functions with the indicated imports.
Use the canonical import `github.com/Sagadark666/go_shared_module/pkg/db/mssql`.
Never commit database passwords. `GetConfigFromEnv()` reads `DB_HOST`, `DB_DATABASE`,
`DB_USER`, and `DB_PASSWORD` (port is fixed at 1433 in that helper);
explicit `DBConfig` values allow several
independent databases. Constructor defaults and environment-loader defaults are
separate; struct tags are not an automatic configuration loader.

## Pools, cleanup, and context limitations

The connection implementation sets 25 maximum open connections, 5 idle connections,
and a five-minute connection lifetime. These are implementation defaults, not
configurable `DBConfig` fields. Initial ping is bounded by five seconds and the
supplied context. Call `CloseConnection(name)` for one pool or `Close()` for all.
Close returned rows and prepared statements separately.

`QueryContext`, `ExecContext`, and `PrepareContext` wrap operations with logging
and a per-connection circuit breaker. The current checkout forwards the original
caller context to the context-aware SQL operations; no extra query deadline is
introduced. Drivers must support cancellation to interrupt in-flight operations.
Returned rows and statements remain caller-owned and must be closed.

The historical `v0.2.0` query wrapper calls non-context `Query`. The local
`v0.2.1` tag contains the context-forwarding correction; selecting `v0.2.0` does
not include it. This documents inspected tagged source, not a fresh remote
download or qualification result.

## Transactions

```go
err := manager.WithTx(ctx, "primary", func(tx *sql.Tx) error {
    _, err := tx.ExecContext(ctx, "INSERT INTO example(value) VALUES (@p1)", value)
    return err
})
```

`WithTx` starts `BeginTx(ctx, nil)` and returns success only after both callback
and commit succeed. Begin failures preserve their underlying error via `%w`;
callback and commit errors are returned without losing their identity. Callback
errors prevent commit. Callback panics propagate after rollback cleanup.

Rollback is always attempted on exit, and cleanup errors never overwrite the
primary callback/commit failure or panic. After a commit attempt, `database/sql`
marks the transaction done; deferred rollback returns `sql.ErrTxDone` without a
second driver transaction call. A commit error is observable but does not itself
establish the server-side outcome. Transaction statements must use `tx`; manager
methods operate on the pool, outside that transaction.

The historical `v0.2.0` implementation can lose deferred commit errors; the local
`v0.2.1` tag contains the correction without a public signature change. Consumer
adoption and qualification remain separate steps. Hermetic driver tests inject commit/rollback failures and
context cancellation independently of the isolated SQL Server integration suite.

## Observability and resilience

`ManagerConfig` supports `Logger`, `ServiceName`, and `ComponentName`. Each
`DBConfig` can override the logger and enable query and slow-query logging with
`EnableQueryLogging`, `EnableSlowQueryLogging`, and `SlowQueryThreshold`.
`GetLogger` and `GetConnectionLogger` expose derived loggers. Logs include the
connection name, operation, elapsed time, and error context. Query text may be
sensitive; enable query logging deliberately. It does not turn transaction
statements into automatically traced queries.

Each named connection uses a directly constructed `DatabaseConfig` breaker:
3 failures, 15s open wait, 60s failure-reset interval, and a success threshold of 2.
It is not controlled by the global manager's environment variables or listed in
global-manager metrics. See [circuit-breaker scope](circuit-breaker.md#http-client-configuration).

## Troubleshooting and validation

- Unknown name: register configuration and connect before querying.
- Ping failure: verify host, mapped port, credentials, database existence, and
  network access; repeated failures can open the connection's breaker.
- Slow operations: inspect server load, SQL plans, locks, pool usage, and logging
  thresholds. A breaker wait is not a query deadline.
- Resource growth: check rows/statements and close the manager at shutdown.

The manual demo requires a SQL Server instance. Automated tests provision a pinned
disposable server only when the `integration` build tag is selected. Requirements,
EULA acceptance, dynamic ports, readiness, cleanup, and commands remain centralized
in the [project testing guide](../../README.md#testing).
