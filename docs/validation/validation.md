# 🧪 Shared-module validation

[Project README](../../README.md) · [MSSQL integration](../guides/mssql.md)

Run ordinary source validation from this repository:

```bash
make validate
```

This executes every independent check, prints its outcome, and returns nonzero
if any check fails. Later successes cannot conceal an earlier failure. Docker or
SQL Server is not required. Use the installed Go 1.26 toolchain and provisioned
public dependencies; the command does not install or configure development tools.

The repository owns these reusable targets:

| Target | Command |
|---|---|
| `validate-unit` | `GOWORK=off go test -json -count=1 ./...` |
| `validate-race` | `GOWORK=off go test -json -race -count=1 ./...` |
| `validate-vet` | `GOWORK=off go vet ./...` |
| `validate-build` | `GOWORK=off go build ./...` |
| `validate-diff` | `git diff --check` |

`GO` may select an installed Go binary. Source checks do not select integration
build tags. A failing Go check propagates through its Make target; Make may wrap
its exit code. The generator's LOCAL validation pipeline invokes each named target
against the exact selected checkout and records each target's output, duration,
exit code and classification in its existing consolidated report. There is no
second report format here. Keep these target names compatible with that runner.

## Explicit isolated integration

```bash
make validate-integration
make validate-integration INTEGRATION_TIMEOUT=15m
```

The existing `integration`-tagged tests are currently in `pkg/db/mssql`. After
reviewing all current tests for infrastructure isolation, this target now uses
`go test -json -tags=integration -race -count=1 ./...` with a bounded timeout.
Go discovers all packages, so a future tagged integration package is automatically
included. Build tags are additive: ordinary tests also run in this explicit command.
It does not run vet/build, the generator, or generated-application campaigns.
Ordinary source validation still does not enable integration tags.

New integration tests must be explicitly tagged and use disposable isolated
services. Discovery alone is not a safety proof; review external-service access,
cleanup and test initialization before adding tests.
Current MSSQL fixtures have been reviewed; no implicit external endpoint is enabled.

It uses the established SQL Server Testcontainers fixture, pinned to
`mcr.microsoft.com/mssql/server:2022-CU18-ubuntu-22.04`, with explicit EULA acceptance,
random test credentials, an isolated database, dynamically mapped ports, readiness
waiting, and cleanup. An accessible Docker-compatible runtime, cached image or
image-pull access, and sufficient memory for SQL Server are required. See the
[MSSQL reference](../guides/mssql.md) for fixture and resource details.

Requested tests fail explicitly if infrastructure is unavailable; they are never
silently skipped and never fall back to localhost or a shared database. Diagnose
runtime/socket/network/image provisioning failures as infrastructure blockers;
failed SQL assertions, race reports and cleanup failures remain failures. Preserve
original test output when sharing evidence. No global Docker, Git, Go or SSH
configuration is changed by these targets.

## Test discovery and evidence

The source targets emit standard Go test JSON while retaining nonzero outcomes.
The generator's existing runner consumes those events without rerunning tests and
reports executed/pass/fail/skip counts, incomplete/blocked evidence, zero matching
filters and packages with no test files. Counts include subtests, not assertions;
statement coverage alone is not qualification. Test-result caching is disabled by
`-count=1`; compilation caching remains enabled.

Use `GOWORK=off go test -json -list . -count=1 ./...` to list ordinary entries and
add `-tags=integration` to list tagged entries. Listing compiles test binaries but
does not run their bodies. Output-free examples compile but are not executable
assertions. Keep behavior-focused tests alongside their owning packages, with
fixtures in package-local `testdata/` directories.
