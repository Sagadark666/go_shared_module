# 🗄️ MSSQL: Connections, Transactions, and Diagnostics

[Project and testing](../README.md#testing) · [Runnable demo](../internal/demo-db-mssql/README.md) · [Source](../pkg/db/mssql/)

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
and a per-connection circuit breaker. Despite the method names, current code uses
the underlying non-context `Query`, `Exec`, and `Prepare` calls. Do not rely on
these wrappers to cancel an in-flight SQL operation. Use the returned `*sql.DB`
and its context-aware APIs when that guarantee is required; those direct calls
bypass the wrapper's logging and breaker.

## Transactions

```go
err := manager.WithTx(ctx, "primary", func(tx *sql.Tx) error {
    _, err := tx.ExecContext(ctx, "INSERT INTO example(value) VALUES (@p1)", value)
    return err
})
```

`WithTx` starts `BeginTx(ctx, nil)`, rolls back on callback error, and rolls back
and re-panics on panic. It attempts commit on callback success. **Current
limitation:** its return value is unnamed; a commit error assigned in the deferred
function is not propagated to the caller. A nil result is not proof that commit
succeeded. Transaction statements must use `tx`; manager methods operate on the
pool, outside that transaction. This reference describes existing behavior and
does not repair it.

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
in the [project testing guide](../README.md#testing).
