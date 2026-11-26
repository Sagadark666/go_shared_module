# 🛡️ Demo: Circuit Breaker Package

[Project](../../README.md) · [Complete reference](../../docs/guides/circuit-breaker.md) · [Program](main.go)

This demo illustrates failure tolerance through state transitions and recovery.
Configuration contracts, helper presets, component integration, and troubleshooting
are centralized in the reference; this page explains the executable scenarios.

## 🚀 Prerequisites and execution

Use Go 1.26.0+, provisioned module dependencies, and outbound network access for
the HTTP examples (including httpbin). Basic simulated service failures do not
require a database. The demo does not provision Redis or SQL Server.

```sh
go run ./internal/demo-circuitbreaker
```

Run from the repository root. Expect waits for recovery/timeouts and intentional
failures. The full program runs sequential scenarios, not a single quick health check.
The historical `scripts/run_circuit_breaker_demo.sh` still builds a nonexistent
`examples/circuit_breaker_demo.go`; use the direct command above. Script repair
is outside this documentation-only task.

## 📋 Included scenarios

1. **Basic breaker:** custom configuration and state-change callbacks, with
   simulated failures followed by recovery.
2. **HTTP client:** real calls demonstrate timeout/status errors and locally
   configured HTTP protection.
3. **Multiple breakers:** global manager lookup, concurrent operations, and
   aggregate metrics for manager-registered instances.
4. **Environment:** manager configuration examples. Values are loaded at first
   manager access, not dynamically reloaded; changing them later in this program
   does not reconfigure an existing manager.
5. **Observability:** inspect metrics and callbacks; these are not a Prometheus exporter.
6. **Helpers:** HTTP/database/Redis/queue naming and execution helpers use the manager.
7. **Service recovery:** observe fail-fast behavior and later recovery attempts.

## ⚙️ Configuration for experiments

```bash
export CIRCUIT_BREAKER_ENABLED=true
export CIRCUIT_BREAKER_MAX_FAILURES=5
export CIRCUIT_BREAKER_TIMEOUT=10s
export CIRCUIT_BREAKER_RESET_TIMEOUT=30s
export CIRCUIT_BREAKER_LOGGING=true
go run ./internal/demo-circuitbreaker
```

These variables affect manager-created breakers, not every component-local
breaker. Direct `New`/HTTP examples use explicit Go configurations. Use the
[configuration-scope notes](../../docs/guides/circuit-breaker.md#http-client-configuration)
before adapting an environment example. The manager is first used before the
environment demonstration, so launch a new process to test new manager defaults.

## 📊 Expected output

Look for closed → open → half-open → closed state messages, failed simulated
operations, fail-fast errors, and recovery successes. Exact counts/timing vary
with concurrency and external services. Half-open requests are not currently
limited by a concurrency gate; the success threshold must not be described as
a maximum concurrent-request count.

## 🛠️ Troubleshooting and applying the patterns

- Missing HTTP results: check DNS/network policy and endpoint availability.
- No new environment effect: the singleton manager already loaded configuration.
- Open breaker: inspect the underlying errors and allow a recovery operation;
  `Timeout` is an open-state wait, not an execution deadline.
- Unexpected global metrics: locally constructed breakers are not registered.

Typical applications include protecting downstream APIs, database/cache calls,
and payment/email providers. Fallbacks, idempotency, alerting, replica failover,
service-mesh integration, and Prometheus export are application integrations,
not capabilities installed by running this demo. See the complete reference for
custom callbacks, `ExecuteContext`, monitoring, error handling, and helper APIs.

## 📄 Representative Historical Output

These retained examples illustrate message/field shapes, not exact current output.
Runtime messages remain in their original language; caller lines and times are historical.

```
🎯 Demo: Circuit Breaker Package
=================================

📋 1. Basic Circuit Breaker Demo
================================
🧪 Testing Basic Demo circuit breaker...
  ❌ Call 1: Failed (closed) - simulated failure 1
  ❌ Call 2: Failed (closed) - simulated failure 2
  ❌ Call 3: Failed (closed) - simulated failure 3
🔄 [demo-service] State changed: closed -> open
  🔴 Call 4: Circuit OPEN
  🔴 Call 5: Circuit OPEN
🔄 [demo-service] State changed: open -> half-open
  ✅ Call 6: Success (half-open) - success 6
  ✅ Call 7: Success (half-open) - success 7
🔄 [demo-service] State changed: half-open -> closed
  ✅ Call 8: Success (closed) - success 8
```
