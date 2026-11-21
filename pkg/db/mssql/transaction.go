package mssql

import (
	"context"
	"database/sql"
	"fmt"
)

// WithTx ejecuta una función dentro de una transacción
func (m *DBManager) WithTx(ctx context.Context, connectionName string, fn func(*sql.Tx) error) error {
	db, err := m.GetDB(connectionName)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}

	// Always attempt cleanup on callback failure or panic. After Commit,
	// database/sql returns ErrTxDone from Rollback without another driver call.
	// Cleanup must never overwrite the callback or commit error.
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
