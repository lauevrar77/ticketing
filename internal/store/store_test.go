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

func TestMigrateAddsOperatorActiveColumn(t *testing.T) {
	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer db.Close()

	// Ancienne table `operators` sans la colonne `active`.
	if _, err := db.Exec(`CREATE TABLE operators (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		first_name TEXT NOT NULL DEFAULT '',
		last_name TEXT NOT NULL DEFAULT '',
		password_hash TEXT NOT NULL,
		created_at TEXT NOT NULL)`); err != nil {
		t.Fatalf("create legacy operators table: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO operators (email, first_name, last_name, password_hash, created_at)
		 VALUES ('legacy@example.org', '', '', 'hash', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert legacy operator: %v", err)
	}

	if err := Migrate(context.Background(), db, dialect); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}

	exists, err := columnExists(context.Background(), db, dialect, "operators", "active")
	if err != nil {
		t.Fatalf("columnExists returned error: %v", err)
	}
	if !exists {
		t.Fatal("Migrate should add the operators.active column")
	}

	var active int
	if err := db.QueryRow(
		`SELECT active FROM operators WHERE email = 'legacy@example.org'`).Scan(&active); err != nil {
		t.Fatalf("scan active: %v", err)
	}
	if active != 1 {
		t.Errorf("legacy operator active = %d, want 1", active)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer db.Close()

	for run := 0; run < 2; run++ {
		if err := Migrate(context.Background(), db, dialect); err != nil {
			t.Fatalf("Migrate run %d returned error: %v", run, err)
		}
	}
}

func TestApplyColumnAdditionsColumnCheckError(t *testing.T) {
	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	db.Close()

	err = applyColumnAdditions(context.Background(), db, dialect, columnAdditions)
	if err == nil || !strings.Contains(err.Error(), "check column") {
		t.Errorf("error = %v, want check column error", err)
	}
}

func TestApplyColumnAdditionsAddError(t *testing.T) {
	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer db.Close()

	// Colonne absente et DDL invalide : l'ALTER doit échouer.
	additions := []columnAddition{{table: "operators", column: "missing", definition: "NOT VALID SQL"}}

	err = applyColumnAdditions(context.Background(), db, dialect, additions)
	if err == nil || !strings.Contains(err.Error(), "add column operators.missing") {
		t.Errorf("error = %v, want add column error", err)
	}
}
