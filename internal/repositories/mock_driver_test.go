package repositories

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"strings"
	"sync"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type recordedQuery struct {
	Kind string
	SQL  string
	Args []any
}

type scriptedQuery struct {
	Columns []string
	Rows    [][]driver.Value
	Err     error
}

type scriptedExec struct {
	RowsAffected int64
	Err          error
}

type mockDBState struct {
	mu          sync.Mutex
	queries     []scriptedQuery
	execs       []scriptedExec
	recorded    []recordedQuery
	txStarts    int
	txCommits   int
	txRollbacks int
}

func (s *mockDBState) pushQuery(columns []string, rows ...[]driver.Value) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries = append(s.queries, scriptedQuery{Columns: columns, Rows: rows})
}

func (s *mockDBState) pushQueryErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queries = append(s.queries, scriptedQuery{Err: err})
}

func (s *mockDBState) pushExec(rowsAffected int64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.execs = append(s.execs, scriptedExec{RowsAffected: rowsAffected, Err: err})
}

func (s *mockDBState) record(kind, query string, namedArgs []driver.NamedValue) {
	args := make([]any, len(namedArgs))
	for i, arg := range namedArgs {
		args[i] = arg.Value
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recorded = append(s.recorded, recordedQuery{Kind: kind, SQL: query, Args: args})
}

func (s *mockDBState) popQuery() (scriptedQuery, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queries) == 0 {
		return scriptedQuery{}, false
	}
	next := s.queries[0]
	s.queries = s.queries[1:]
	return next, true
}

func (s *mockDBState) popExec() (scriptedExec, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.execs) == 0 {
		return scriptedExec{RowsAffected: 1}, false
	}
	next := s.execs[0]
	s.execs = s.execs[1:]
	return next, true
}

type mockConnector struct {
	state *mockDBState
}

func (c *mockConnector) Connect(context.Context) (driver.Conn, error) {
	return &mockConn{state: c.state}, nil
}

func (c *mockConnector) Driver() driver.Driver {
	return mockDriver{}
}

type mockDriver struct{}

func (mockDriver) Open(string) (driver.Conn, error) {
	return &mockConn{state: &mockDBState{}}, nil
}

type mockConn struct {
	state *mockDBState
}

func (c *mockConn) Prepare(string) (driver.Stmt, error) { return nil, nil }
func (c *mockConn) Close() error                        { return nil }

func (c *mockConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *mockConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.state.mu.Lock()
	c.state.txStarts++
	c.state.recorded = append(c.state.recorded, recordedQuery{Kind: "BEGIN"})
	c.state.mu.Unlock()
	return &mockTx{state: c.state}, nil
}

func (c *mockConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.record("EXEC", query, args)
	res, _ := c.state.popExec()
	if res.Err != nil {
		return nil, res.Err
	}
	return driver.RowsAffected(res.RowsAffected), nil
}

func (c *mockConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.record("QUERY", query, args)
	if strings.Contains(strings.ToUpper(query), "VERSION()") {
		return &mockRows{
			columns: []string{"version"},
			rows:    [][]driver.Value{{"PostgreSQL 16.0"}},
		}, nil
	}
	res, ok := c.state.popQuery()
	if !ok {
		return &mockRows{}, nil
	}
	if res.Err != nil {
		return nil, res.Err
	}
	return &mockRows{columns: res.Columns, rows: res.Rows}, nil
}

type mockTx struct {
	state *mockDBState
}

func (tx *mockTx) Commit() error {
	tx.state.mu.Lock()
	tx.state.txCommits++
	tx.state.recorded = append(tx.state.recorded, recordedQuery{Kind: "COMMIT"})
	tx.state.mu.Unlock()
	return nil
}

func (tx *mockTx) Rollback() error {
	tx.state.mu.Lock()
	tx.state.txRollbacks++
	tx.state.recorded = append(tx.state.recorded, recordedQuery{Kind: "ROLLBACK"})
	tx.state.mu.Unlock()
	return nil
}

type mockRows struct {
	columns []string
	rows    [][]driver.Value
	idx     int
}

func (r *mockRows) Columns() []string { return r.columns }
func (r *mockRows) Close() error      { return nil }

func (r *mockRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func openMockGormDB(t *testing.T) (*gorm.DB, *mockDBState) {
	t.Helper()
	state := &mockDBState{}
	sqlDB := sql.OpenDB(&mockConnector{state: state})
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Silent),
		TranslateError: true,
	})
	if err != nil {
		t.Fatalf("failed to open mock gorm db: %v", err)
	}
	state.mu.Lock()
	state.recorded = nil
	state.mu.Unlock()
	return db, state
}

func driverValue(values ...any) []driver.Value {
	out := make([]driver.Value, len(values))
	for i, v := range values {
		out[i] = v
	}
	return out
}
