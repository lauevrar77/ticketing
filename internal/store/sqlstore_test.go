package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"osl.ifapme.be/internal/model"
)

func newTestStore(t *testing.T) (*SQLStore, *sql.DB) {
	t.Helper()

	db, dialect, err := Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := Migrate(context.Background(), db, dialect); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}

	return NewSQLStore(db, dialect), db
}

func sampleTicket() *model.Ticket {
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return &model.Ticket{
		PublicToken:   "token-abc",
		Title:         "Imprimante hors service",
		Description:   "L'imprimante du 2e étage ne répond plus.",
		ReporterName:  "Alice",
		ReporterEmail: "alice@example.org",
		Status:        model.StatusNew,
		CreatedAt:     ts,
		UpdatedAt:     ts,
	}
}

func TestCreateAndGetTicketRoundTrip(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	want := sampleTicket()
	if err := s.CreateTicket(ctx, want); err != nil {
		t.Fatalf("CreateTicket returned error: %v", err)
	}

	got, err := s.GetTicketByToken(ctx, want.PublicToken)
	if err != nil {
		t.Fatalf("GetTicketByToken returned error: %v", err)
	}

	if got.Title != want.Title {
		t.Errorf("Title = %q, want %q", got.Title, want.Title)
	}
	if got.Description != want.Description {
		t.Errorf("Description = %q, want %q", got.Description, want.Description)
	}
	if got.ReporterName != want.ReporterName {
		t.Errorf("ReporterName = %q, want %q", got.ReporterName, want.ReporterName)
	}
	if got.ReporterEmail != want.ReporterEmail {
		t.Errorf("ReporterEmail = %q, want %q", got.ReporterEmail, want.ReporterEmail)
	}
	if got.Status != model.StatusNew {
		t.Errorf("Status = %q, want %q", got.Status, model.StatusNew)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, want.UpdatedAt)
	}
	if got.ID == 0 {
		t.Error("ID should be assigned by the database")
	}
}

func TestGetTicketByTokenNotFound(t *testing.T) {
	s, _ := newTestStore(t)

	_, err := s.GetTicketByToken(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestCreateTicketFailsOnClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if err := s.CreateTicket(context.Background(), sampleTicket()); err == nil {
		t.Fatal("CreateTicket on a closed database should fail")
	}
}

func TestGetTicketByTokenScanError(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	_, err := s.GetTicketByToken(context.Background(), "anything")
	if err == nil {
		t.Fatal("GetTicketByToken on a closed database should fail")
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, should not be ErrNotFound", err)
	}
}

func TestGetTicketByTokenInvalidCreatedAt(t *testing.T) {
	s, db := newTestStore(t)
	ctx := context.Background()

	insertRawTicket(t, db, "bad-created", "not-a-date", "2026-01-02T03:04:05Z")

	_, err := s.GetTicketByToken(ctx, "bad-created")
	if err == nil || !strings.Contains(err.Error(), "parse created_at") {
		t.Errorf("error = %v, want parse created_at error", err)
	}
}

func TestGetTicketByTokenInvalidUpdatedAt(t *testing.T) {
	s, db := newTestStore(t)
	ctx := context.Background()

	insertRawTicket(t, db, "bad-updated", "2026-01-02T03:04:05Z", "also-bad")

	_, err := s.GetTicketByToken(ctx, "bad-updated")
	if err == nil || !strings.Contains(err.Error(), "parse updated_at") {
		t.Errorf("error = %v, want parse updated_at error", err)
	}
}

func insertRawTicket(t *testing.T, db *sql.DB, token, createdAt, updatedAt string) {
	t.Helper()

	_, err := db.ExecContext(context.Background(),
		`INSERT INTO tickets
			(public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		token, "T", "D", "", "", "new", createdAt, updatedAt)
	if err != nil {
		t.Fatalf("insert raw ticket: %v", err)
	}
}
