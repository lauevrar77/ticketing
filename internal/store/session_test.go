package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"osl.ifapme.be/internal/model"
)

func sampleSession() *model.Session {
	return &model.Session{
		Token:      "session-token",
		OperatorID: 1,
		CreatedAt:  time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		ExpiresAt:  time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
	}
}

func TestCreateAndGetSession(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	want := sampleSession()
	if err := s.CreateSession(ctx, want); err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	got, err := s.GetSession(ctx, want.Token)
	if err != nil {
		t.Fatalf("GetSession returned error: %v", err)
	}
	if got.Token != want.Token {
		t.Errorf("Token = %q, want %q", got.Token, want.Token)
	}
	if got.OperatorID != want.OperatorID {
		t.Errorf("OperatorID = %d, want %d", got.OperatorID, want.OperatorID)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if !got.ExpiresAt.Equal(want.ExpiresAt) {
		t.Errorf("ExpiresAt = %v, want %v", got.ExpiresAt, want.ExpiresAt)
	}
}

func TestGetSessionNotFound(t *testing.T) {
	s, _ := newTestStore(t)

	_, err := s.GetSession(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestDeleteSession(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	if err := s.CreateSession(ctx, sampleSession()); err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if err := s.DeleteSession(ctx, "session-token"); err != nil {
		t.Fatalf("DeleteSession returned error: %v", err)
	}

	if _, err := s.GetSession(ctx, "session-token"); !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound after delete", err)
	}

	if err := s.DeleteSession(ctx, "missing"); err != nil {
		t.Errorf("DeleteSession of a missing token = %v, want nil", err)
	}
}

func TestCreateSessionClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if err := s.CreateSession(context.Background(), sampleSession()); err == nil {
		t.Fatal("CreateSession on a closed database should fail")
	}
}

func TestGetSessionScanError(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	_, err := s.GetSession(context.Background(), "session-token")
	if err == nil {
		t.Fatal("GetSession on a closed database should fail")
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, should not be ErrNotFound", err)
	}
}

func TestDeleteSessionClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if err := s.DeleteSession(context.Background(), "session-token"); err == nil {
		t.Fatal("DeleteSession on a closed database should fail")
	}
}

func TestGetSessionInvalidCreatedAt(t *testing.T) {
	s, db := newTestStore(t)
	insertRawSession(t, db, "bad-created", "not-a-date", "2026-01-03T03:04:05Z")

	_, err := s.GetSession(context.Background(), "bad-created")
	if err == nil || !strings.Contains(err.Error(), "parse session created_at") {
		t.Errorf("error = %v, want parse session created_at error", err)
	}
}

func TestGetSessionInvalidExpiresAt(t *testing.T) {
	s, db := newTestStore(t)
	insertRawSession(t, db, "bad-expires", "2026-01-02T03:04:05Z", "not-a-date")

	_, err := s.GetSession(context.Background(), "bad-expires")
	if err == nil || !strings.Contains(err.Error(), "parse session expires_at") {
		t.Errorf("error = %v, want parse session expires_at error", err)
	}
}

func insertRawSession(t *testing.T, db *sql.DB, token, createdAt, expiresAt string) {
	t.Helper()

	_, err := db.ExecContext(context.Background(),
		`INSERT INTO sessions (token, operator_id, created_at, expires_at)
		 VALUES (?, ?, ?, ?)`,
		token, 1, createdAt, expiresAt)
	if err != nil {
		t.Fatalf("insert raw session: %v", err)
	}
}
