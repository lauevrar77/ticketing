package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenSQLite(t *testing.T) {
	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open sqlite returned error: %v", err)
	}
	defer db.Close()

	if dialect != SQLite {
		t.Errorf("dialect = %v, want SQLite", dialect)
	}
	if db == nil {
		t.Fatal("db is nil")
	}
}

func TestOpenPostgresIsLazy(t *testing.T) {
	db, dialect, err := Open("postgres", "postgres://user:pass@localhost:5432/db?sslmode=disable")
	if err != nil {
		t.Fatalf("Open postgres returned error: %v", err)
	}
	defer db.Close()

	if dialect != Postgres {
		t.Errorf("dialect = %v, want Postgres", dialect)
	}
}

func TestOpenUnsupportedDriver(t *testing.T) {
	_, _, err := Open("mysql", "whatever")
	if err == nil {
		t.Fatal("Open with unsupported driver should fail")
	}
	if !strings.Contains(err.Error(), "unsupported database driver") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestOpenPropagatesOpenerError(t *testing.T) {
	wantErr := errors.New("boom")
	_, _, err := open("sqlite", "x", func(string, string) (*sql.DB, error) {
		return nil, wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestMigrateCreatesTables(t *testing.T) {
	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer db.Close()

	if err := Migrate(context.Background(), db, dialect); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}

	for _, table := range []string{"tickets", "ticket_comments", "operators", "sessions"} {
		var name string
		row := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name = ?", table)
		if err := row.Scan(&name); err != nil {
			t.Fatalf("table %q not created: %v", table, err)
		}
	}
}

func TestMigrateFailsOnClosedDatabase(t *testing.T) {
	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	db.Close()

	if err := Migrate(context.Background(), db, dialect); err == nil {
		t.Fatal("Migrate on a closed database should fail")
	}
}
