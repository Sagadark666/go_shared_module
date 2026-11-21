package mssql

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
)

func TestWithTxOutcomes(t *testing.T) {
	beginFailure := errors.New("begin failure")
	callbackFailure := errors.New("callback failure")
	commitFailure := errors.New("commit failure")
	cleanupFailure := errors.New("rollback failure")
	for _, tc := range []struct {
		name                                                   string
		beginErr, callbackErr, commitErr, rollbackErr, wantErr error
		panicValue                                             any
		events                                                 []string
		called                                                 bool
	}{
		{name: "commit-success", events: []string{"begin", "commit"}, called: true},
		{name: "begin-failure", beginErr: beginFailure, wantErr: beginFailure, events: []string{"begin"}},
		{name: "callback-error", callbackErr: callbackFailure, wantErr: callbackFailure, events: []string{"begin", "rollback"}, called: true},
		{name: "rollback-error-preserves-callback", callbackErr: callbackFailure, rollbackErr: cleanupFailure, wantErr: callbackFailure, events: []string{"begin", "rollback"}, called: true},
		{name: "commit-error", commitErr: commitFailure, wantErr: commitFailure, events: []string{"begin", "commit"}, called: true},
		{name: "panic", panicValue: callbackFailure, events: []string{"begin", "rollback"}, called: true},
		{name: "rollback-error-preserves-panic", panicValue: callbackFailure, rollbackErr: cleanupFailure, events: []string{"begin", "rollback"}, called: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &sqlProbe{beginErr: tc.beginErr, commitErr: tc.commitErr, rollbackErr: tc.rollbackErr}
			manager, db := newContractManager(t, p)
			called := false
			var result error
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				result = manager.WithTx(context.Background(), "selected", func(tx *sql.Tx) error {
					called = true
					if tx == nil {
						t.Fatal("callback received nil transaction")
					}
					if tc.panicValue != nil {
						panic(tc.panicValue)
					}
					return tc.callbackErr
				})
			}()
			if called != tc.called {
				t.Fatalf("callback called=%t, want %t", called, tc.called)
			}
			if recovered != tc.panicValue {
				t.Fatalf("panic=%v, want %v", recovered, tc.panicValue)
			}
			if !errors.Is(result, tc.wantErr) {
				t.Fatalf("error=%v, want %v", result, tc.wantErr)
			}
			events, _, _, _, _ := p.snapshot()
			if !reflect.DeepEqual(events, tc.events) {
				t.Fatalf("transaction events %v, want %v", events, tc.events)
			}
			// database/sql marks a transaction done even on commit failure. Deferred
			// Rollback then returns ErrTxDone without a second driver transaction call.
			// Pool ownership must nevertheless have been released before WithTx returns.
			if db.Stats().InUse != 0 {
				t.Fatal("transaction retained a pool connection")
			}
		})
	}
	t.Run("missing-connection", func(t *testing.T) {
		manager, _ := newContractManager(t, &sqlProbe{})
		called := false
		err := manager.WithTx(context.Background(), "missing", func(*sql.Tx) error { called = true; return nil })
		if err == nil || called {
			t.Fatalf("missing connection: %v callback=%t", err, called)
		}
	})
}
