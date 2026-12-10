package database_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"osl.ifapme.be/infrastructure/database"
	"osl.ifapme.be/infrastructure/database/sqlite"
)

// failingQueries hérite du SQL SQLite et surcharge certaines requêtes pour
// provoquer des erreurs de scan ou de migration.
type failingQueries struct {
	sqlite.Queries

	schema          []string
	columnAdditions []database.ColumnAddition
	columnExists    string
	listTickets     string
	searchTickets   string
	listOperators   string
	listComments    string
}

func (f failingQueries) Schema() []string { return f.schema }

func (f failingQueries) ColumnAdditions() []database.ColumnAddition { return f.columnAdditions }

func (f failingQueries) ColumnExists(string) string { return f.columnExists }

func (f failingQueries) ListTickets() string { return f.listTickets }

func (f failingQueries) SearchTickets(string) string { return f.searchTickets }

func (f failingQueries) ListOperators() string { return f.listOperators }

func (f failingQueries) ListComments() string { return f.listComments }

func TestMigrateSchemaError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "schema.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	queries := failingQueries{schema: []string{"CREATE TABLE"}}

	err = database.Migrate(context.Background(), db, queries)
	if err == nil || !strings.Contains(err.Error(), "apply migration") {
		t.Errorf("error = %v, want apply migration error", err)
	}
}

func TestMigrateColumnExistsError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "exists.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	queries := failingQueries{
		columnAdditions: []database.ColumnAddition{{
			Table:      "operators",
			Column:     "active",
			Definition: "ALTER TABLE operators ADD COLUMN active BOOLEAN",
		}},
		columnExists: "SELECT",
	}

	err = database.Migrate(context.Background(), db, queries)
	if err == nil || !strings.Contains(err.Error(), "check column") {
		t.Errorf("error = %v, want check column error", err)
	}
}

func TestMigrateColumnAdditionError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "addition.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	queries := failingQueries{
		columnAdditions: []database.ColumnAddition{{
			Table:      "missing",
			Column:     "active",
			Definition: "ALTER TABLE missing ADD COLUMN active BOOLEAN",
		}},
		columnExists: "SELECT COUNT(*) FROM pragma_table_info('missing') WHERE name = ?",
	}

	err = database.Migrate(context.Background(), db, queries)
	if err == nil || !strings.Contains(err.Error(), "add column") {
		t.Errorf("error = %v, want add column error", err)
	}
}

func TestListTicketsScanError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "tickets.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	store := database.New(db, failingQueries{listTickets: "SELECT 1"})

	if _, err := store.ListTickets(context.Background()); err == nil {
		t.Fatal("ListTickets should fail when the row cannot be scanned")
	}
}

func TestSearchTicketsScanError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "search.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	store := database.New(db, failingQueries{searchTickets: "SELECT 1"})

	if _, err := store.SearchTickets(context.Background(), "x"); err == nil {
		t.Fatal("SearchTickets should fail when the row cannot be scanned")
	}
}

func TestListOperatorsScanError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "operators.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	store := database.New(db, failingQueries{listOperators: "SELECT 1"})

	if _, err := store.ListOperators(context.Background()); err == nil {
		t.Fatal("ListOperators should fail when the row cannot be scanned")
	}
}

func TestListCommentsScanError(t *testing.T) {
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "comments.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	store := database.New(db, failingQueries{listComments: "SELECT 1"})

	if _, err := store.ListComments(context.Background(), 1); err == nil {
		t.Fatal("ListComments should fail when the row cannot be scanned")
	}
}
