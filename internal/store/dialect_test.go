package store

import (
	"strings"
	"testing"
)

func TestDriverName(t *testing.T) {
	if got := SQLite.DriverName(); got != "sqlite" {
		t.Errorf("SQLite.DriverName() = %q, want sqlite", got)
	}
	if got := Postgres.DriverName(); got != "pgx" {
		t.Errorf("Postgres.DriverName() = %q, want pgx", got)
	}
}

func TestPlaceholder(t *testing.T) {
	if got := SQLite.Placeholder(1); got != "?" {
		t.Errorf("SQLite.Placeholder(1) = %q, want ?", got)
	}
	if got := Postgres.Placeholder(1); got != "$1" {
		t.Errorf("Postgres.Placeholder(1) = %q, want $1", got)
	}
	if got := Postgres.Placeholder(2); got != "$2" {
		t.Errorf("Postgres.Placeholder(2) = %q, want $2", got)
	}
}

func TestRebindSQLiteIsPassThrough(t *testing.T) {
	query := "SELECT * FROM tickets WHERE title = ? AND status = ?"
	if got := SQLite.Rebind(query); got != query {
		t.Errorf("SQLite.Rebind() = %q, want unchanged %q", got, query)
	}
}

func TestRebindPostgresNumbersPlaceholders(t *testing.T) {
	got := Postgres.Rebind("INSERT INTO tickets (a, b, c) VALUES (?, ?, ?)")
	want := "INSERT INTO tickets (a, b, c) VALUES ($1, $2, $3)"
	if got != want {
		t.Errorf("Postgres.Rebind() = %q, want %q", got, want)
	}
}

func TestRebindPostgresWithoutPlaceholders(t *testing.T) {
	query := "SELECT now()"
	if got := Postgres.Rebind(query); got != query {
		t.Errorf("Postgres.Rebind() = %q, want unchanged %q", got, query)
	}
}

func TestColumnExistsQuery(t *testing.T) {
	sqliteQuery := SQLite.ColumnExistsQuery("operators")
	if !strings.Contains(sqliteQuery, "pragma_table_info('operators')") {
		t.Errorf("SQLite.ColumnExistsQuery = %q, want pragma_table_info", sqliteQuery)
	}

	pgQuery := Postgres.ColumnExistsQuery("operators")
	if !strings.Contains(pgQuery, "information_schema.columns") {
		t.Errorf("Postgres.ColumnExistsQuery = %q, want information_schema", pgQuery)
	}
	if !strings.Contains(pgQuery, "table_name = 'operators'") {
		t.Errorf("Postgres.ColumnExistsQuery = %q, want table_name filter", pgQuery)
	}
}

func TestSchemaUsesDialectSpecificPrimaryKey(t *testing.T) {
	sqliteSchema := strings.Join(SQLite.Schema(), "\n")
	if !strings.Contains(sqliteSchema, "INTEGER PRIMARY KEY AUTOINCREMENT") {
		t.Errorf("SQLite schema missing AUTOINCREMENT primary key:\n%s", sqliteSchema)
	}
	if strings.Contains(sqliteSchema, "BIGSERIAL") {
		t.Errorf("SQLite schema must not use BIGSERIAL:\n%s", sqliteSchema)
	}

	pgSchema := strings.Join(Postgres.Schema(), "\n")
	if !strings.Contains(pgSchema, "BIGSERIAL PRIMARY KEY") {
		t.Errorf("Postgres schema missing BIGSERIAL primary key:\n%s", pgSchema)
	}
	if strings.Contains(pgSchema, "AUTOINCREMENT") {
		t.Errorf("Postgres schema must not use AUTOINCREMENT:\n%s", pgSchema)
	}
}
