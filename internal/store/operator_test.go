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

func sampleOperator() *model.Operator {
	return &model.Operator{
		Email:        "ada@example.org",
		FirstName:    "Ada",
		LastName:     "Lovelace",
		PasswordHash: "pbkdf2_sha256$1000$c2FsdA$aGFzaA",
		CreatedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func TestCreateAndGetOperatorByEmail(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	want := sampleOperator()
	if err := s.CreateOperator(ctx, want); err != nil {
		t.Fatalf("CreateOperator returned error: %v", err)
	}

	got, err := s.GetOperatorByEmail(ctx, want.Email)
	if err != nil {
		t.Fatalf("GetOperatorByEmail returned error: %v", err)
	}
	if got.Email != want.Email {
		t.Errorf("Email = %q, want %q", got.Email, want.Email)
	}
	if got.FirstName != want.FirstName || got.LastName != want.LastName {
		t.Errorf("names = %q %q, want Ada Lovelace", got.FirstName, got.LastName)
	}
	if got.PasswordHash != want.PasswordHash {
		t.Errorf("PasswordHash = %q, want %q", got.PasswordHash, want.PasswordHash)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if got.ID == 0 {
		t.Error("ID should be assigned by the database")
	}
}

func TestGetOperatorByID(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	want := sampleOperator()
	if err := s.CreateOperator(ctx, want); err != nil {
		t.Fatalf("CreateOperator returned error: %v", err)
	}
	byEmail, err := s.GetOperatorByEmail(ctx, want.Email)
	if err != nil {
		t.Fatalf("GetOperatorByEmail returned error: %v", err)
	}

	got, err := s.GetOperatorByID(ctx, byEmail.ID)
	if err != nil {
		t.Fatalf("GetOperatorByID returned error: %v", err)
	}
	if got.Email != want.Email {
		t.Errorf("Email = %q, want %q", got.Email, want.Email)
	}
}

func TestGetOperatorByEmailNotFound(t *testing.T) {
	s, _ := newTestStore(t)

	_, err := s.GetOperatorByEmail(context.Background(), "missing@example.org")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestGetOperatorByIDNotFound(t *testing.T) {
	s, _ := newTestStore(t)

	_, err := s.GetOperatorByID(context.Background(), 999)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestCountOperators(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	count, err := s.CountOperators(ctx)
	if err != nil {
		t.Fatalf("CountOperators returned error: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}

	if err := s.CreateOperator(ctx, sampleOperator()); err != nil {
		t.Fatalf("CreateOperator returned error: %v", err)
	}

	count, err = s.CountOperators(ctx)
	if err != nil {
		t.Fatalf("CountOperators returned error: %v", err)
	}
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestCreateOperatorClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if err := s.CreateOperator(context.Background(), sampleOperator()); err == nil {
		t.Fatal("CreateOperator on a closed database should fail")
	}
}

func TestGetOperatorByEmailScanError(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	_, err := s.GetOperatorByEmail(context.Background(), "ada@example.org")
	if err == nil {
		t.Fatal("GetOperatorByEmail on a closed database should fail")
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, should not be ErrNotFound", err)
	}
}

func TestGetOperatorByIDScanError(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	_, err := s.GetOperatorByID(context.Background(), 1)
	if err == nil {
		t.Fatal("GetOperatorByID on a closed database should fail")
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, should not be ErrNotFound", err)
	}
}

func TestCountOperatorsClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if _, err := s.CountOperators(context.Background()); err == nil {
		t.Fatal("CountOperators on a closed database should fail")
	}
}

func TestGetOperatorByEmailInvalidCreatedAt(t *testing.T) {
	s, db := newTestStore(t)
	insertRawOperator(t, db, "bad@example.org", "not-a-date")

	_, err := s.GetOperatorByEmail(context.Background(), "bad@example.org")
	if err == nil || !strings.Contains(err.Error(), "parse operator created_at") {
		t.Errorf("error = %v, want parse operator created_at error", err)
	}
}

func insertRawOperator(t *testing.T, db *sql.DB, email, createdAt string) {
	t.Helper()

	_, err := db.ExecContext(context.Background(),
		`INSERT INTO operators (email, first_name, last_name, password_hash, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		email, "", "", "", createdAt)
	if err != nil {
		t.Fatalf("insert raw operator: %v", err)
	}
}
