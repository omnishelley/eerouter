// Package store implements all persistence for eeRouter. It supports two SQL
// dialects: MySQL (standard mode) and SQLite (lite mode). Only a handful of
// SQL fragments differ between them; those are isolated in the helpers below.
package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"modernc.org/sqlite"
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// ErrConflict is returned for duplicate unique keys.
var ErrConflict = errors.New("conflict")

type Store struct {
	db     *sql.DB
	sqlite bool
}

// New wraps a MySQL connection.
func New(db *sql.DB) *Store { return &Store{db: db} }

// NewSQLite wraps a SQLite connection. It switches a few SQL fragments from
// MySQL to SQLite syntax and casts boolean columns to text so they scan into
// Go bool fields (SQLite returns INTEGER 0/1, which database/sql refuses to
// convert to bool).
func NewSQLite(db *sql.DB) *Store { return &Store{db: db, sqlite: true} }

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) IsSQLite() bool { return s.sqlite }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func now() time.Time { return time.Now().UTC() }

// likePattern escapes LIKE wildcards so user search text is matched literally.
func likePattern(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(q) + "%"
}

// likeClause returns a LIKE predicate using the dialect's escape syntax.
// MySQL treats backslash as the default escape character; SQLite requires an
// explicit ESCAPE clause.
func (s *Store) likeClause(col string) string {
	if s.sqlite {
		return col + ` LIKE ? ESCAPE '\'`
	}
	return col + " LIKE ?"
}

// boolCol wraps a 0/1 integer column so it scans into a Go bool on both
// drivers. MySQL's TINYINT(1) already scans into bool; SQLite's INTEGER does
// not, so it is cast to text ("1"/"0"), which database/sql parses.
func (s *Store) boolCol(col string) string {
	if s.sqlite {
		return "CAST(" + col + " AS TEXT)"
	}
	return col
}

func isDuplicate(err error) bool {
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1062 {
		return true
	}
	var se *sqlite.Error
	if errors.As(err, &se) {
		// SQLITE_CONSTRAINT_UNIQUE (2067) and SQLITE_CONSTRAINT_PRIMARYKEY (1555).
		code := se.Code()
		if code == 2067 || code == 1555 || code == 19 {
			return true
		}
	}
	return false
}

func mapErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if isDuplicate(err) {
		return ErrConflict
	}
	return err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
