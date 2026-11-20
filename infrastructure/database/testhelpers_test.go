package database_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"osl.ifapme.be/infrastructure/database"
	"osl.ifapme.be/infrastructure/database/postgres"
	"osl.ifapme.be/infrastructure/database/sqlite"
	"osl.ifapme.be/models"
)

const defaultPostgresDSN = "postgres:///ticketing_test?host=/tmp&sslmode=disable"

// backend décrit un backend de test : son nom et la fabrique de store associée.
type backend struct {
	name     string
	newStore func(t *testing.T) (*database.Store, *sql.DB)
}

// allBackends renvoie les deux backends testés par la suite d'intégration.
func allBackends() []backend {
	return []backend{
		{name: "sqlite", newStore: newSQLiteStore},
		{name: "postgres", newStore: newPostgresStore},
	}
}

// newSQLiteStore ouvre une base SQLite temporaire et applique les migrations.
func newSQLiteStore(t *testing.T) (*database.Store, *sql.DB) {
	t.Helper()

	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := database.Migrate(context.Background(), db, sqlite.Queries{}); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	return database.New(db, sqlite.Queries{}), db
}

// postgresDSN renvoie le DSN de test, surchargeable par TEST_POSTGRES_DSN.
func postgresDSN() string {
	if dsn := os.Getenv("TEST_POSTGRES_DSN"); dsn != "" {
		return dsn
	}
	return defaultPostgresDSN
}

// newPostgresStore crée un schéma unique, applique les migrations et renvoie un
// store isolé. Le schéma est supprimé en fin de test.
func newPostgresStore(t *testing.T) (*database.Store, *sql.DB) {
	t.Helper()

	dsn := postgresDSN()
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open postgres admin: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	schema := uniqueSchemaName(t)
	if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatalf("create schema %s: %v", schema, err)
	}

	db, err := sql.Open("pgx", dsn+"&search_path="+schema)
	if err != nil {
		t.Fatalf("open postgres schema: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE")
	})

	if err := database.Migrate(context.Background(), db, postgres.Queries{}); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}

	return database.New(db, postgres.Queries{}), db
}

// uniqueSchemaName construit un nom de schéma sûr et unique.
func uniqueSchemaName(t *testing.T) string {
	t.Helper()

	name := strings.ToLower(t.Name())
	replacer := strings.NewReplacer("/", "_", "-", "_", " ", "_")
	name = replacer.Replace(name)
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, name)
	if len(name) > 40 {
		name = name[:40]
	}

	return fmt.Sprintf("test_%s_%d", name, time.Now().UnixNano())
}

// sampleTicket renvoie un ticket de test déterministe.
func sampleTicket() *models.Ticket {
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return &models.Ticket{
		PublicToken:   "token-abc",
		Title:         "Écran cassé",
		Description:   "L'écran ne s'allume plus.",
		ReporterName:  "Ada Lovelace",
		ReporterEmail: "ada@example.org",
		Status:        models.StatusNew,
		CreatedAt:     ts,
		UpdatedAt:     ts,
	}
}

// sampleOperator renvoie un opérateur de test déterministe.
func sampleOperator() *models.Operator {
	return &models.Operator{
		Email:        "ada@example.org",
		FirstName:    "Ada",
		LastName:     "Lovelace",
		PasswordHash: "hash",
		Active:       true,
		CreatedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

// sampleSession renvoie une session de test déterministe.
func sampleSession(operatorID int64) *models.Session {
	return &models.Session{
		Token:      "session-token",
		OperatorID: operatorID,
		CreatedAt:  time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		ExpiresAt:  time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
	}
}
