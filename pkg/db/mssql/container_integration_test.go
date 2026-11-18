//go:build integration

package mssql

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	containermssql "github.com/testcontainers/testcontainers-go/modules/mssql"
	"github.com/testcontainers/testcontainers-go/wait"
)

// CU18 contains the SQL Server certificate fix needed by Go 1.23+.
// No latest tag, fixed host port, persistent volume, or external DB fallback.
const integrationSQLImage = "mcr.microsoft.com/mssql/server:2022-CU18-ubuntu-22.04"

type sqlFixture struct {
	config         *DBConfig
	redact         func(string) string
	connectionName string
}

type redactingContainerLogger struct {
	t      *testing.T
	redact func(string) string
}

func (l redactingContainerLogger) Printf(format string, args ...interface{}) {
	l.t.Log(l.redact(fmt.Sprintf(format, args...)))
}

func randomTestID(t *testing.T) string {
	t.Helper()
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		t.Fatalf("generate test credentials/identity: %v", err)
	}
	return hex.EncodeToString(data[:])
}

func startSQLContainer(ctx context.Context, password string, log testcontainers.Logging) (container *containermssql.MSSQLServerContainer, err error) {
	// Testcontainers may panic while discovering an unavailable Docker host.
	// Requested integration tests fail explicitly rather than being skipped.
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("container runtime discovery failed: %v", recovered)
		}
	}()
	return containermssql.Run(ctx, integrationSQLImage,
		testcontainers.WithLogger(log),
		containermssql.WithAcceptEULA(),
		containermssql.WithPassword(password),
		testcontainers.WithEnv(map[string]string{"MSSQL_PID": "Developer"}),
		testcontainers.WithWaitStrategyAndDeadline(3*time.Minute,
			wait.ForLog("SQL Server is now ready for client connections.").WithStartupTimeout(3*time.Minute)),
	)
}

func startMSSQL(t *testing.T) sqlFixture {
	t.Helper()
	password := "Aa1!" + randomTestID(t)
	replacements := strings.NewReplacer(password, "[REDACTED]", url.QueryEscape(password), "[REDACTED]", url.PathEscape(password), "[REDACTED]")
	redact := replacements.Replace
	startup, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	container, err := startSQLContainer(startup, password, redactingContainerLogger{t, redact})
	if container != nil {
		t.Cleanup(func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			if err := container.Terminate(cleanup); err != nil {
				t.Errorf("terminate SQL Server test container: %s", redact(err.Error()))
			}
		})
	}
	if err != nil {
		t.Fatalf("start SQL Server integration container %s: %s; ensure the Docker-compatible runtime is reachable, images can be pulled, and sufficient memory is available",
			integrationSQLImage, redact(err.Error()))
	}
	host, err := container.Host(startup)
	if err != nil {
		t.Fatalf("SQL Server container host: %s", redact(err.Error()))
	}
	port, err := container.MappedPort(startup, "1433/tcp")
	if err != nil {
		t.Fatalf("SQL Server mapped port: %s", redact(err.Error()))
	}

	connection := url.URL{Scheme: "sqlserver", User: url.UserPassword("sa", password), Host: net.JoinHostPort(host, port.Port())}
	query := connection.Query()
	query.Set("database", "master")
	query.Set("connection timeout", "5")
	query.Set("encrypt", "disable") // Disposable test container only.
	connection.RawQuery = query.Encode()
	admin, err := sql.Open("sqlserver", connection.String())
	if err != nil {
		t.Fatalf("open test SQL connection: %s", redact(err.Error()))
	}
	t.Cleanup(func() {
		if err := admin.Close(); err != nil {
			t.Errorf("close test SQL connection: %s", redact(err.Error()))
		}
	})

	// A startup log/port is insufficient: authenticate and ping the actual DB.
	ready, readyCancel := context.WithTimeout(startup, time.Minute)
	defer readyCancel()
	for {
		attempt, attemptCancel := context.WithTimeout(ready, 5*time.Second)
		err = admin.PingContext(attempt)
		attemptCancel()
		if err == nil {
			break
		}
		select {
		case <-ready.Done():
			t.Fatalf("SQL Server database readiness timed out: %s", redact(err.Error()))
		case <-time.After(250 * time.Millisecond):
		}
	}

	// A fresh container owns this database exclusively, including across -count.
	const database = "shared_module_integration"
	setup, setupCancel := context.WithTimeout(startup, 30*time.Second)
	defer setupCancel()
	if _, err = admin.ExecContext(setup, "CREATE DATABASE ["+database+"]"); err != nil {
		t.Fatalf("create isolated SQL database: %s", redact(err.Error()))
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(cleanup, "ALTER DATABASE ["+database+"] SET SINGLE_USER WITH ROLLBACK IMMEDIATE; DROP DATABASE ["+database+"]"); err != nil {
			t.Errorf("drop isolated SQL database: %s", redact(err.Error()))
		}
	})
	return sqlFixture{
		config: &DBConfig{Host: host, Port: port.Int(), Database: database, User: "sa", Password: password},
		redact: redact, connectionName: "integration_" + randomTestID(t),
	}
}
