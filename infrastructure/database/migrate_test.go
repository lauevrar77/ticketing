package database_test

import (
	"context"
	"database/sql"
	"testing"

	"osl.ifapme.be/infrastructure/database"
	"osl.ifapme.be/infrastructure/database/postgres"
	"osl.ifapme.be/infrastructure/database/sqlite"
)

// tableExists indique si une table existe dans le schéma courant.
func tableExists(t *testing.T, db *sql.DB, backendName, table string) bool {
	t.Helper()

	var count int
	var err error
	if backendName == "sqlite" {
		err = db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Scan(&count)
	} else {
		err = db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = $1",
			table,
		).Scan(&count)
	}
	if err != nil {
		t.Fatalf("check table %q: %v", table, err)
	}
	return count > 0
}

func TestMigrateCreatesTables(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			_, db := b.newStore(t)

			for _, table := range []string{"tickets", "ticket_comments", "operators", "sessions"} {
				if !tableExists(t, db, b.name, table) {
					t.Errorf("table %q was not created", table)
				}
			}
		})
	}
}

func TestMigrateFailsOnClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			_, db := b.newStore(t)
			_ = db.Close()

			queries := database.Queries(sqlite.Queries{})
			if b.name == "postgres" {
				queries = postgres.Queries{}
			}

			if err := database.Migrate(context.Background(), db, queries); err == nil {
				t.Fatal("Migrate on a closed database should fail")
			}
		})
	}
}

func TestMigrateAddsOperatorActiveColumn(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			_, db := b.newStore(t)
			ctx := context.Background()

			// Recrée une table operators sans la colonne active, comme une
			// installation antérieure.
			drop := "DROP TABLE operators"
			if b.name == "postgres" {
				drop = "DROP TABLE operators CASCADE"
			}
			if _, err := db.ExecContext(ctx, drop); err != nil {
				t.Fatalf("drop operators: %v", err)
			}

			var create string
			if b.name == "sqlite" {
				create = `CREATE TABLE operators (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					email TEXT NOT NULL UNIQUE,
					first_name TEXT NOT NULL DEFAULT '',
					last_name TEXT NOT NULL DEFAULT '',
					password_hash TEXT NOT NULL,
					created_at DATETIME NOT NULL
				)`
			} else {
				create = `CREATE TABLE operators (
					id BIGSERIAL PRIMARY KEY,
					email TEXT NOT NULL UNIQUE,
					first_name TEXT NOT NULL DEFAULT '',
					last_name TEXT NOT NULL DEFAULT '',
					password_hash TEXT NOT NULL,
					created_at TIMESTAMPTZ NOT NULL
				)`
			}
			if _, err := db.ExecContext(ctx, create); err != nil {
				t.Fatalf("create legacy operators: %v", err)
			}

			insert := "INSERT INTO operators (email, first_name, last_name, password_hash, created_at) VALUES ('legacy@example.org', '', '', 'hash', CURRENT_TIMESTAMP)"
			if _, err := db.ExecContext(ctx, insert); err != nil {
				t.Fatalf("insert legacy operator: %v", err)
			}

			queries := database.Queries(sqlite.Queries{})
			if b.name == "postgres" {
				queries = postgres.Queries{}
			}
			if err := database.Migrate(ctx, db, queries); err != nil {
				t.Fatalf("Migrate returned error: %v", err)
			}

			var active bool
			if err := db.QueryRowContext(ctx, "SELECT active FROM operators WHERE email = 'legacy@example.org'").Scan(&active); err != nil {
				t.Fatalf("select active: %v", err)
			}
			if !active {
				t.Error("legacy operator should be active after migration")
			}
		})
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			_, db := b.newStore(t)
			ctx := context.Background()

			queries := database.Queries(sqlite.Queries{})
			if b.name == "postgres" {
				queries = postgres.Queries{}
			}

			if err := database.Migrate(ctx, db, queries); err != nil {
				t.Fatalf("second Migrate returned error: %v", err)
			}
		})
	}
}
