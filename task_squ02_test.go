package squirrel

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"
)

// The types below exist only to obtain a real *sql.Stmt whose driver-level
// Close call can be observed from the test, so we can prove that
// stmtCacher.Close skips nil cache entries and still closes the remaining
// (non-nil) statements instead of panicking.

type taskSQU02Stmt struct {
	closed bool
}

func (s *taskSQU02Stmt) Close() error  { s.closed = true; return nil }
func (s *taskSQU02Stmt) NumInput() int { return 0 }
func (s *taskSQU02Stmt) Exec(args []driver.Value) (driver.Result, error) {
	return nil, nil
}
func (s *taskSQU02Stmt) Query(args []driver.Value) (driver.Rows, error) {
	return nil, nil
}

type taskSQU02StmtHolder struct {
	stmt *taskSQU02Stmt
}

func (h *taskSQU02StmtHolder) Current() *taskSQU02Stmt { return h.stmt }
func (h *taskSQU02StmtHolder) Reset()                  { h.stmt = &taskSQU02Stmt{} }

var taskSQU02Stmts = &taskSQU02StmtHolder{}

type taskSQU02Conn struct{}

func (*taskSQU02Conn) Prepare(query string) (driver.Stmt, error) {
	return taskSQU02Stmts.Current(), nil
}
func (*taskSQU02Conn) Close() error               { return nil }
func (*taskSQU02Conn) Begin() (driver.Tx, error)  { return nil, nil }

type taskSQU02Driver struct{}

func (taskSQU02Driver) Open(name string) (driver.Conn, error) { return &taskSQU02Conn{}, nil }

func init() {
	sql.Register("task_squ02", taskSQU02Driver{})
}

// taskSQU02Preparer mimics an underlying Preparer that returns a nil
// *sql.Stmt without error for "nil-query" (a broken/injected preparer),
// caching the nil statement in the stmtCacher.
type taskSQU02Preparer struct {
	real *sql.Stmt
}

func (p *taskSQU02Preparer) Prepare(query string) (*sql.Stmt, error) {
	if query == "nil-query" {
		return nil, nil
	}
	return p.real, nil
}

func (p *taskSQU02Preparer) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return p.Prepare(query)
}

// TestTaskSQU02StmtCacheCloseSkipsNilInjected injects a nil *sql.Stmt entry
// directly into the cache together with a real statement, then closes the
// cache. Close must not panic and must still close the non-nil statement.
func TestTaskSQU02StmtCacheCloseSkipsNilInjected(t *testing.T) {
	taskSQU02Stmts.Reset()

	db, err := sql.Open("task_squ02", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	realStmt, err := db.Prepare("SELECT 1")
	if err != nil {
		t.Fatalf("db.Prepare: %v", err)
	}

	sc := &stmtCacher{
		cache: map[string]*sql.Stmt{
			"nil-query":   nil,
			"real-query": realStmt,
		},
	}

	if err := sc.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if !taskSQU02Stmts.Current().closed {
		t.Fatal("Close did not continue cleanup: the non-nil statement was not closed")
	}
}

// TestTaskSQU02StmtCacheCloseWithNilFromPrepare exercises the public API path:
// a nil *sql.Stmt returned by Prepare gets cached, and Close must tolerate it.
func TestTaskSQU02StmtCacheCloseWithNilFromPrepare(t *testing.T) {
	taskSQU02Stmts.Reset()

	db, err := sql.Open("task_squ02", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	realStmt, err := db.Prepare("SELECT 1")
	if err != nil {
		t.Fatalf("db.Prepare: %v", err)
	}

	sc := NewStmtCacher(&taskSQU02Preparer{real: realStmt})
	if _, err := sc.Prepare("nil-query"); err != nil {
		t.Fatalf("Prepare(nil-query): %v", err)
	}
	if _, err := sc.Prepare("real-query"); err != nil {
		t.Fatalf("Prepare(real-query): %v", err)
	}

	if err := sc.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if !taskSQU02Stmts.Current().closed {
		t.Fatal("Close did not continue cleanup: the non-nil statement was not closed")
	}
}
