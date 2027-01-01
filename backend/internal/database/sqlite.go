package database

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"eerouter/internal/config"
)

//go:embed schema.sqlite.sql
var sqliteSchemaSQL string

// sqliteDSN builds a file: URI with per-connection pragmas enforced by the
// driver. _time_format=sqlite makes the driver write time.Time values in a
// fixed UTC-offset layout that sorts lexicographically and works with SQLite
// date functions, rather than time.Time.String() (which includes monotonic
// clock readings).
func sqliteDSN(absPath string) string {
	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Set("_time_format", "sqlite")
	q.Set("_txlock", "immediate")
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(absPath), RawQuery: q.Encode()}
	return u.String()
}

// OpenSQLite opens (creating if needed) the local SQLite database file and
// applies the lite schema. WAL mode keeps readers concurrent with the single
// writer; foreign_keys enforces ON DELETE CASCADE like MySQL does.
func OpenSQLite(ctx context.Context, cfg config.SQLiteConfig) (*sql.DB, error) {
	path := strings.TrimSpace(cfg.Path)
	if path == "" {
		path = "eerouter.db"
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("解析 SQLite 路径失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, fmt.Errorf("创建 SQLite 目录失败: %w", err)
	}
	db, err := sql.Open("sqlite", sqliteDSN(abs))
	if err != nil {
		return nil, fmt.Errorf("初始化 SQLite 连接失败: %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("连接 SQLite(%s) 失败: %w", path, err)
	}
	if _, err := db.ExecContext(ctx, sqliteSchemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("执行 SQLite 结构初始化失败: %w", err)
	}
	return db, nil
}
