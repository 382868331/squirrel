package squirrel

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

// TestTaskSQU04ClearAttemptsAllCachedStmts
//
// 目标现象：清理 statement cache 时遇到第一个 Close 错误立即返回，
// 后续语句永远不关闭，造成资源泄漏。
//
// 验证方式：通过公开行为验证。用自定义 database/sql driver 让每个
// 事务预编译语句（*sql.Tx.Prepare 的结果，其 Close 会直接把 driver
// 层的 Close 错误返回给调用者）的 Close 都返回错误并记录调用次数；
// 将这些语句缓存进 stmtCacher 后调用 DBProxyClearer.Clear()，断言
// 全部缓存项都被尝试关闭（driver Close 调用次数必须等于缓存条目数），
// 同时断言 Clear 返回非 nil 错误（不吞错）。
//
// 无论 map 遍历顺序如何，短路实现最多只会关闭第一个语句，因此
// closeCalls 恒等于 1；正确的实现必须尝试关闭全部语句。

var errSQU04Close = errors.New("squ04: simulated close failure")

// squ04Stmt is a fake driver.Stmt whose Close always fails and is counted.
type squ04Stmt struct {
	closeCalls *int
}

func (s *squ04Stmt) Close() error {
	*s.closeCalls++
	return errSQU04Close
}

func (s *squ04Stmt) NumInput() int { return 0 }

func (s *squ04Stmt) Exec(args []driver.Value) (driver.Result, error) {
	return nil, nil
}

func (s *squ04Stmt) Query(args []driver.Value) (driver.Rows, error) {
	return nil, nil
}

type squ04Conn struct {
	closeCalls int
}

func (c *squ04Conn) Prepare(query string) (driver.Stmt, error) {
	return &squ04Stmt{closeCalls: &c.closeCalls}, nil
}

func (c *squ04Conn) Close() error { return nil }

func (c *squ04Conn) Begin() (driver.Tx, error) { return &squ04Tx{}, nil }

type squ04Tx struct{}

func (t *squ04Tx) Commit() error   { return nil }
func (t *squ04Tx) Rollback() error { return nil }

type squ04Driver struct {
	conn *squ04Conn
}

func (d *squ04Driver) Open(name string) (driver.Conn, error) {
	return d.conn, nil
}

type squ04Connector struct {
	conn *squ04Conn
}

func (ct *squ04Connector) Connect(ctx context.Context) (driver.Conn, error) {
	return ct.conn, nil
}

func (ct *squ04Connector) Driver() driver.Driver {
	return &squ04Driver{conn: ct.conn}
}

// txPreparer adapts *sql.Tx to squirrel.PreparerContext so that the
// stmtCacher caches transaction-prepared statements. A transaction
// statement's Close() reports the driver-level close error directly,
// which is exactly the condition under which the Clear() short-circuit
// bug triggers.
type txPreparer struct {
	tx *sql.Tx
}

func (p *txPreparer) Prepare(query string) (*sql.Stmt, error) {
	return p.tx.Prepare(query)
}

func (p *txPreparer) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return p.tx.PrepareContext(ctx, query)
}

func TestTaskSQU04ClearAttemptsAllCachedStmts(t *testing.T) {
	const total = 3

	conn := &squ04Conn{}
	db := sql.OpenDB(&squ04Connector{conn: conn})
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("Begin failed: %v", err)
	}
	defer tx.Rollback()

	sc := NewStmtCacher(&txPreparer{tx: tx})
	queries := []string{"SELECT 1", "SELECT 2", "SELECT 3"}
	for _, q := range queries {
		if _, err := sc.Prepare(q); err != nil {
			t.Fatalf("Prepare(%q) failed: %v", q, err)
		}
	}

	clearer, ok := sc.(DBProxyClearer)
	if !ok {
		t.Fatal("NewStmtCacher result does not implement DBProxyClearer")
	}

	if err := clearer.Clear(); err == nil {
		t.Fatal("expected Clear() to report the statement close error, got nil")
	}

	if got := conn.closeCalls; got != total {
		t.Fatalf("Clear() short-circuited on the first Close error: expected %d Close calls for all cached statements, got %d; remaining cached statements were never closed (resource leak)", total, got)
	}
}
