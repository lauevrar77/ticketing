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

func TestListTicketsOrdersNewestFirst(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	older := sampleTicket()
	older.PublicToken = "older"
	older.CreatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	older.UpdatedAt = older.CreatedAt

	newer := sampleTicket()
	newer.PublicToken = "newer"
	newer.CreatedAt = time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	newer.UpdatedAt = newer.CreatedAt

	if err := s.CreateTicket(ctx, older); err != nil {
		t.Fatalf("CreateTicket older: %v", err)
	}
	if err := s.CreateTicket(ctx, newer); err != nil {
		t.Fatalf("CreateTicket newer: %v", err)
	}

	tickets, err := s.ListTickets(ctx)
	if err != nil {
		t.Fatalf("ListTickets returned error: %v", err)
	}
	if len(tickets) != 2 {
		t.Fatalf("len = %d, want 2", len(tickets))
	}
	if tickets[0].PublicToken != "newer" {
		t.Errorf("first ticket = %q, want newer", tickets[0].PublicToken)
	}
	if tickets[1].PublicToken != "older" {
		t.Errorf("second ticket = %q, want older", tickets[1].PublicToken)
	}
}

func TestListTicketsEmpty(t *testing.T) {
	s, _ := newTestStore(t)

	tickets, err := s.ListTickets(context.Background())
	if err != nil {
		t.Fatalf("ListTickets returned error: %v", err)
	}
	if len(tickets) != 0 {
		t.Errorf("len = %d, want 0", len(tickets))
	}
}

func TestListTicketsClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if _, err := s.ListTickets(context.Background()); err == nil {
		t.Fatal("ListTickets on a closed database should fail")
	}
}

func TestListTicketsScanError(t *testing.T) {
	s, db := newTestStore(t)
	insertRawTicket(t, db, "bad", "not-a-date", "2026-01-02T03:04:05Z")

	_, err := s.ListTickets(context.Background())
	if err == nil || !strings.Contains(err.Error(), "parse created_at") {
		t.Errorf("error = %v, want parse created_at error", err)
	}
}

func TestUpdateTicketWithCommentSuccess(t *testing.T) {
	s, db := newTestStore(t)
	ctx := context.Background()

	ticket := sampleTicket()
	if err := s.CreateTicket(ctx, ticket); err != nil {
		t.Fatalf("CreateTicket returned error: %v", err)
	}
	stored, err := s.GetTicketByToken(ctx, ticket.PublicToken)
	if err != nil {
		t.Fatalf("GetTicketByToken returned error: %v", err)
	}

	now := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	comment := &model.Comment{
		TicketID:  stored.ID,
		Author:    "Ada Lovelace",
		Body:      "Pris en charge",
		OldStatus: model.StatusNew,
		NewStatus: model.StatusInProgress,
		CreatedAt: now,
	}
	if err := s.UpdateTicketWithComment(ctx, stored.ID, comment); err != nil {
		t.Fatalf("UpdateTicketWithComment returned error: %v", err)
	}

	updated, err := s.GetTicketByToken(ctx, ticket.PublicToken)
	if err != nil {
		t.Fatalf("GetTicketByToken returned error: %v", err)
	}
	if updated.Status != model.StatusInProgress {
		t.Errorf("status = %q, want %q", updated.Status, model.StatusInProgress)
	}
	if !updated.UpdatedAt.Equal(now) {
		t.Errorf("UpdatedAt = %v, want %v", updated.UpdatedAt, now)
	}

	var (
		author, body, oldStatus, newStatus, createdAt string
	)
	row := db.QueryRowContext(ctx,
		"SELECT author, body, old_status, new_status, created_at FROM ticket_comments WHERE ticket_id = ?",
		stored.ID)
	if err := row.Scan(&author, &body, &oldStatus, &newStatus, &createdAt); err != nil {
		t.Fatalf("scan comment: %v", err)
	}
	if author != "Ada Lovelace" || body != "Pris en charge" {
		t.Errorf("comment = %q / %q, want Ada Lovelace / Pris en charge", author, body)
	}
	if oldStatus != "new" || newStatus != "in_progress" {
		t.Errorf("comment statuses = %q / %q, want new / in_progress", oldStatus, newStatus)
	}
	if createdAt != now.Format(time.RFC3339) {
		t.Errorf("comment created_at = %q, want %q", createdAt, now.Format(time.RFC3339))
	}
}

func TestUpdateTicketWithCommentUpdateError(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	err := s.UpdateTicketWithComment(context.Background(), 1, &model.Comment{})
	if err == nil || !strings.Contains(err.Error(), "update ticket status") {
		t.Errorf("error = %v, want update ticket status error", err)
	}
}

func TestUpdateTicketWithCommentInsertError(t *testing.T) {
	s, db := newTestStore(t)
	ctx := context.Background()

	ticket := sampleTicket()
	if err := s.CreateTicket(ctx, ticket); err != nil {
		t.Fatalf("CreateTicket returned error: %v", err)
	}
	stored, err := s.GetTicketByToken(ctx, ticket.PublicToken)
	if err != nil {
		t.Fatalf("GetTicketByToken returned error: %v", err)
	}

	if _, err := db.ExecContext(ctx, "DROP TABLE ticket_comments"); err != nil {
		t.Fatalf("drop table: %v", err)
	}

	err = s.UpdateTicketWithComment(ctx, stored.ID, &model.Comment{TicketID: stored.ID})
	if err == nil || !strings.Contains(err.Error(), "insert comment") {
		t.Errorf("error = %v, want insert comment error", err)
	}
}

func TestListCommentsOrdersOldestFirst(t *testing.T) {
	s, db := newTestStore(t)
	ctx := context.Background()

	insertRawComment(t, db, 1, "Ada", "first", "new", "in_progress", "2026-01-01T00:00:00Z")
	insertRawComment(t, db, 1, "Bob", "second", "in_progress", "resolved", "2026-02-01T00:00:00Z")
	insertRawComment(t, db, 2, "Eve", "other ticket", "new", "closed", "2026-01-15T00:00:00Z")

	comments, err := s.ListComments(ctx, 1)
	if err != nil {
		t.Fatalf("ListComments returned error: %v", err)
	}
	if len(comments) != 2 {
		t.Fatalf("len = %d, want 2", len(comments))
	}
	if comments[0].Body != "first" {
		t.Errorf("first comment = %q, want first", comments[0].Body)
	}
	if comments[0].OldStatus != model.StatusNew || comments[0].NewStatus != model.StatusInProgress {
		t.Errorf("statuses = %q / %q, want new / in_progress", comments[0].OldStatus, comments[0].NewStatus)
	}
	if !comments[0].CreatedAt.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("CreatedAt = %v, want 2026-01-01", comments[0].CreatedAt)
	}
	if comments[1].Body != "second" {
		t.Errorf("second comment = %q, want second", comments[1].Body)
	}
}

func TestListCommentsEmpty(t *testing.T) {
	s, _ := newTestStore(t)

	comments, err := s.ListComments(context.Background(), 1)
	if err != nil {
		t.Fatalf("ListComments returned error: %v", err)
	}
	if len(comments) != 0 {
		t.Errorf("len = %d, want 0", len(comments))
	}
}

func TestListCommentsClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if _, err := s.ListComments(context.Background(), 1); err == nil {
		t.Fatal("ListComments on a closed database should fail")
	}
}

func TestListCommentsScanError(t *testing.T) {
	s, db := newTestStore(t)
	insertRawComment(t, db, 1, "Ada", "broken", "", "", "not-a-date")

	_, err := s.ListComments(context.Background(), 1)
	if err == nil || !strings.Contains(err.Error(), "parse comment created_at") {
		t.Errorf("error = %v, want parse comment created_at error", err)
	}
}

func TestListCommentsScanTypeError(t *testing.T) {
	s, db := newTestStore(t)
	ctx := context.Background()

	// Table recréée sans contrainte NOT NULL pour pouvoir insérer un body NULL,
	// que le scan vers une chaîne doit refuser.
	if _, err := db.ExecContext(ctx, "DROP TABLE ticket_comments"); err != nil {
		t.Fatalf("drop table: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE ticket_comments (
		id INTEGER PRIMARY KEY, ticket_id INTEGER, author TEXT, body TEXT,
		old_status TEXT, new_status TEXT, created_at TEXT)`); err != nil {
		t.Fatalf("recreate table: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO ticket_comments (ticket_id, author, body, old_status, new_status, created_at)
		 VALUES (1, 'Ada', NULL, '', '', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert null body: %v", err)
	}

	if _, err := s.ListComments(ctx, 1); err == nil {
		t.Fatal("ListComments should fail when a comment column is NULL")
	}
}

func insertRawComment(t *testing.T, db *sql.DB, ticketID int64, author, body, oldStatus, newStatus, createdAt string) {
	t.Helper()

	_, err := db.ExecContext(context.Background(),
		`INSERT INTO ticket_comments
			(ticket_id, author, body, old_status, new_status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		ticketID, author, body, oldStatus, newStatus, createdAt)
	if err != nil {
		t.Fatalf("insert raw comment: %v", err)
	}
}
