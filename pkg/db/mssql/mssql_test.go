//go:build integration

package mssql

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

func TestDBManager_ConnectAndTx(t *testing.T) {
	fixture := startMSSQL(t)
	manager := NewDBManager()
	manager.AddConfig(fixture.connectionName, fixture.config)
	// Cleanup order: manager connections, database, admin connection, container.
	t.Cleanup(manager.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Preserve the original real-manager connection assertion.
	if err := manager.Connect(ctx, fixture.connectionName); err != nil {
		t.Fatalf("Connect failed: %s", fixture.redact(err.Error()))
	}
	db, err := manager.GetDB(fixture.connectionName)
	if err != nil {
		t.Fatalf("GetDB failed: %s", fixture.redact(err.Error()))
	}
	var database string
	if err = db.QueryRowContext(ctx, "SELECT DB_NAME()").Scan(&database); err != nil {
		t.Fatalf("verify test database: %s", fixture.redact(err.Error()))
	}
	if database != fixture.config.Database {
		t.Fatalf("connected to %q instead of isolated test database", database)
	}

	// Exercise the empty transaction originally outlined in this test.
	if err = manager.WithTx(ctx, fixture.connectionName, func(tx *sql.Tx) error { return nil }); err != nil {
		t.Fatalf("empty WithTx failed: %s", fixture.redact(err.Error()))
	}

	if _, err = db.ExecContext(ctx, "CREATE TABLE dbo.transaction_probe (id int PRIMARY KEY)"); err != nil {
		t.Fatalf("create transaction fixture: %s", fixture.redact(err.Error()))
	}
	if err = manager.WithTx(ctx, fixture.connectionName, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO dbo.transaction_probe (id) VALUES (1)")
		return err
	}); err != nil {
		t.Fatalf("transaction commit failed: %s", fixture.redact(err.Error()))
	}
	rollback := errors.New("intentional integration rollback")
	err = manager.WithTx(ctx, fixture.connectionName, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO dbo.transaction_probe (id) VALUES (2)"); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		if err == nil {
			t.Fatal("WithTx lost the callback error")
		}
		t.Fatalf("WithTx rollback error: %s", fixture.redact(err.Error()))
	}
	var committed, rolledBack int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM dbo.transaction_probe WHERE id=1").Scan(&committed); err != nil {
		t.Fatalf("read committed transaction: %s", fixture.redact(err.Error()))
	}
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM dbo.transaction_probe WHERE id=2").Scan(&rolledBack); err != nil {
		t.Fatalf("read rolled-back transaction: %s", fixture.redact(err.Error()))
	}
	if committed != 1 || rolledBack != 0 {
		t.Fatalf("transaction persistence: committed=%d rolled_back=%d", committed, rolledBack)
	}
}
