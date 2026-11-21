package mssql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"testing"
	"time"
)

type queryContextKey struct{}

func TestQueryContextResultsAndErrors(t *testing.T) {
	t.Run("original-context-arguments-and-row-ownership", func(t *testing.T) {
		selected, other := &sqlProbe{}, &sqlProbe{}
		manager, _ := newContractManager(t, selected)
		_, otherDB := newContractManager(t, other)
		manager.connections["other"] = otherDB
		ctx, cancel := context.WithTimeout(context.WithValue(context.Background(), queryContextKey{}, "request"), time.Minute)
		defer cancel()
		const query = "SELECT id FROM probe WHERE id=@id AND name=@p2"
		rows, err := manager.QueryContext(ctx, "selected", query, sql.Named("id", int64(42)), "name")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { rows.Close() })
		_, actualCtx, actualQuery, args, closes := selected.snapshot()
		if actualCtx != ctx {
			t.Error("original caller context did not reach driver")
		}
		if actualQuery != query {
			t.Fatalf("query changed: %q", actualQuery)
		}
		expected := []driver.NamedValue{{Name: "id", Ordinal: 1, Value: int64(42)}, {Ordinal: 2, Value: "name"}}
		if !reflect.DeepEqual(args, expected) {
			t.Fatalf("arguments %v, want %v", args, expected)
		}
		if closes != 0 {
			t.Fatal("manager prematurely closed returned rows")
		}
		for _, want := range []int64{42, 43} {
			var value int64
			if !rows.Next() {
				t.Fatalf("rows unavailable: %v", rows.Err())
			}
			if err := rows.Scan(&value); err != nil || value != want {
				t.Fatalf("value=%d err=%v", value, err)
			}
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		_, _, _, _, closes = selected.snapshot()
		if closes != 1 {
			t.Fatalf("driver rows closed %d times", closes)
		}
		if events, _, _, _, _ := other.snapshot(); len(events) != 0 {
			t.Fatal("wrong connection queried")
		}
	})
	t.Run("driver-error", func(t *testing.T) {
		failure := errors.New("query driver failure")
		manager, _ := newContractManager(t, &sqlProbe{queryErr: failure})
		rows, err := manager.QueryContext(context.Background(), "selected", "query")
		if rows != nil || !errors.Is(err, failure) {
			t.Fatalf("rows=%v err=%v", rows, err)
		}
	})
	t.Run("missing-connection", func(t *testing.T) {
		manager, _ := newContractManager(t, &sqlProbe{})
		rows, err := manager.QueryContext(context.Background(), "missing", "query")
		if rows != nil || err == nil {
			t.Fatal("missing connection was accepted")
		}
	})
}

func TestQueryContextCancellation(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		name := "cancel-before"
		if deadline {
			name = "expired-before"
		}
		t.Run(name, func(t *testing.T) {
			p := &sqlProbe{}
			manager, _ := newContractManager(t, p)
			var ctx context.Context
			var cancel context.CancelFunc
			want := context.Canceled
			if deadline {
				ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
				want = context.DeadlineExceeded
			} else {
				ctx, cancel = context.WithCancel(context.Background())
			}
			cancel()
			rows, err := manager.QueryContext(ctx, "selected", "query")
			if rows != nil || !errors.Is(err, want) {
				t.Fatalf("rows=%v err=%v", rows, err)
			}
			events, _, _, _, _ := p.snapshot()
			if len(events) != 0 {
				t.Fatal("driver called after prior cancellation")
			}
		})
	}
	for _, deadline := range []bool{false, true} {
		name := "cancel-in-flight"
		if deadline {
			name = "deadline-in-flight"
		}
		t.Run(name, func(t *testing.T) {
			p := &sqlProbe{entered: make(chan struct{}), release: make(chan struct{})}
			manager, db := newContractManager(t, p)
			var ctx context.Context
			var cancel context.CancelFunc
			want := context.Canceled
			if deadline {
				ctx, cancel = context.WithTimeout(context.Background(), 500*time.Millisecond)
				want = context.DeadlineExceeded
			} else {
				ctx, cancel = context.WithCancel(context.Background())
			}
			defer cancel()
			result := make(chan error, 1)
			go func() {
				rows, err := manager.QueryContext(ctx, "selected", "wait")
				if rows != nil {
					rows.Close()
				}
				result <- err
			}()
			// Release and join even if a regression loses cancellation; no goroutine can
			// retain the test pool after an assertion fails.
			defer func() {
				close(p.release)
				select {
				case <-result:
				case <-time.After(2 * time.Second):
					t.Error("query goroutine did not terminate")
				}
			}()
			select {
			case <-p.entered:
			case <-time.After(2 * time.Second):
				t.Fatal("driver query did not start")
			}
			if !deadline {
				cancel()
			}
			select {
			case err := <-result:
				// Put it back for the deferred join, preserving one cleanup path.
				result <- err
				if !errors.Is(err, want) {
					t.Fatalf("cancellation error=%v, want %v", err, want)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("query ignored caller cancellation/deadline")
			}
			_, actualCtx, _, _, _ := p.snapshot()
			if actualCtx != ctx {
				t.Fatal("driver saw a replaced context")
			}
			if db.Stats().InUse != 0 {
				t.Fatal("canceled query retained pool ownership")
			}
		})
	}
}
