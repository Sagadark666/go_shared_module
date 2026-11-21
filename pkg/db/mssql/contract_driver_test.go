package mssql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"sync"
	"testing"

	"github.com/Sagadark666/go_shared_module/pkg/circuitbreaker"
	"github.com/Sagadark666/go_shared_module/pkg/logging"
)

// A private in-process driver injects outcomes without changing the manager API
// or the package singleton. Every test owns its manager, pool, and driver state.
type sqlProbe struct {
	mu                                         sync.Mutex
	beginErr, commitErr, rollbackErr, queryErr error
	events                                     []string
	queryCtx                                   context.Context
	query                                      string
	args                                       []driver.NamedValue
	rowCloses                                  int
	entered                                    chan struct{}
	release                                    chan struct{}
}

func (p *sqlProbe) record(event string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
}
func (p *sqlProbe) snapshot() ([]string, context.Context, string, []driver.NamedValue, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.events...), p.queryCtx, p.query, append([]driver.NamedValue(nil), p.args...), p.rowCloses
}

type probeConnector struct{ probe *sqlProbe }

func (c probeConnector) Connect(context.Context) (driver.Conn, error) {
	return &probeConnection{c.probe}, nil
}
func (probeConnector) Driver() driver.Driver { return probeDriver{} }

type probeDriver struct{}

func (probeDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("use the test connector")
}

type probeConnection struct{ probe *sqlProbe }

func (c *probeConnection) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected Prepare")
}
func (c *probeConnection) Close() error { c.probe.record("connection-close"); return nil }
func (c *probeConnection) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}
func (c *probeConnection) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.probe.record("begin")
	if c.probe.beginErr != nil {
		return nil, c.probe.beginErr
	}
	return probeTransaction{c.probe}, nil
}
func (c *probeConnection) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	p := c.probe
	p.mu.Lock()
	p.queryCtx, p.query, p.args = ctx, query, append([]driver.NamedValue(nil), args...)
	p.events = append(p.events, "query")
	p.mu.Unlock()
	if p.entered != nil {
		close(p.entered)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-p.release:
			return nil, errors.New("test released a query that lost cancellation")
		}
	}
	if p.queryErr != nil {
		return nil, p.queryErr
	}
	return &probeRows{probe: p}, nil
}

type probeTransaction struct{ probe *sqlProbe }

func (tx probeTransaction) Commit() error   { tx.probe.record("commit"); return tx.probe.commitErr }
func (tx probeTransaction) Rollback() error { tx.probe.record("rollback"); return tx.probe.rollbackErr }

type probeRows struct {
	probe *sqlProbe
	index int
}

func (*probeRows) Columns() []string { return []string{"id"} }
func (r *probeRows) Close() error {
	r.probe.mu.Lock()
	defer r.probe.mu.Unlock()
	r.probe.rowCloses++
	return nil
}
func (r *probeRows) Next(values []driver.Value) error {
	if r.index >= 2 {
		return io.EOF
	}
	values[0] = int64(42 + r.index)
	r.index++
	return nil
}
func newContractManager(t *testing.T, probe *sqlProbe) (*DBManager, *sql.DB) {
	t.Helper()
	db := sql.OpenDB(probeConnector{probe})
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	logger := logging.New(logging.Config{Output: io.Discard, Level: logging.DEBUG, Formatter: &logging.JSONFormatter{}})
	manager := &DBManager{
		connections: map[string]*sql.DB{"selected": db}, configs: map[string]*DBConfig{"selected": {}},
		circuitBreakers: make(map[string]*circuitbreaker.Breaker), loggers: map[string]*logging.Logger{"selected": logger}, logger: logger,
	}
	return manager, db
}
