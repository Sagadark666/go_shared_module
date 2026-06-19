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

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		} else if err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	err = fn(tx)
	return err
}
