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
		Active:       true,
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
	if !got.Active {
		t.Error("Active = false, want true")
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

func TestCreateInactiveOperator(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	inactive := sampleOperator()
	inactive.Email = "inactive@example.org"
	inactive.Active = false
	if err := s.CreateOperator(ctx, inactive); err != nil {
		t.Fatalf("CreateOperator returned error: %v", err)
	}

	got, err := s.GetOperatorByEmail(ctx, inactive.Email)
	if err != nil {
		t.Fatalf("GetOperatorByEmail returned error: %v", err)
	}
	if got.Active {
		t.Error("Active = true, want false")
	}
}

func TestListOperators(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	first := sampleOperator()
	first.Email = "first@example.org"
	second := sampleOperator()
	second.Email = "second@example.org"

	if err := s.CreateOperator(ctx, first); err != nil {
		t.Fatalf("CreateOperator first: %v", err)
	}
	if err := s.CreateOperator(ctx, second); err != nil {
		t.Fatalf("CreateOperator second: %v", err)
	}

	operators, err := s.ListOperators(ctx)
	if err != nil {
		t.Fatalf("ListOperators returned error: %v", err)
	}
	if len(operators) != 2 {
		t.Fatalf("len = %d, want 2", len(operators))
	}
	if operators[0].Email != "first@example.org" || operators[1].Email != "second@example.org" {
		t.Errorf("order = %q, %q, want first then second", operators[0].Email, operators[1].Email)
	}
}

func TestListOperatorsEmpty(t *testing.T) {
	s, _ := newTestStore(t)

	operators, err := s.ListOperators(context.Background())
	if err != nil {
		t.Fatalf("ListOperators returned error: %v", err)
	}
	if len(operators) != 0 {
		t.Errorf("len = %d, want 0", len(operators))
	}
}

func TestListOperatorsClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if _, err := s.ListOperators(context.Background()); err == nil {
		t.Fatal("ListOperators on a closed database should fail")
	}
}

func TestListOperatorsScanError(t *testing.T) {
	s, db := newTestStore(t)
	insertRawOperator(t, db, "bad@example.org", "not-a-date")

	_, err := s.ListOperators(context.Background())
	if err == nil || !strings.Contains(err.Error(), "parse operator created_at") {
		t.Errorf("error = %v, want parse operator created_at error", err)
	}
}

func TestUpdateOperatorPassword(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	operator := sampleOperator()
	if err := s.CreateOperator(ctx, operator); err != nil {
		t.Fatalf("CreateOperator returned error: %v", err)
	}
	stored, err := s.GetOperatorByEmail(ctx, operator.Email)
	if err != nil {
		t.Fatalf("GetOperatorByEmail returned error: %v", err)
	}

	if err := s.UpdateOperatorPassword(ctx, stored.ID, "new-hash"); err != nil {
		t.Fatalf("UpdateOperatorPassword returned error: %v", err)
	}

	got, err := s.GetOperatorByID(ctx, stored.ID)
	if err != nil {
		t.Fatalf("GetOperatorByID returned error: %v", err)
	}
	if got.PasswordHash != "new-hash" {
		t.Errorf("PasswordHash = %q, want new-hash", got.PasswordHash)
	}
}

func TestUpdateOperatorPasswordClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if err := s.UpdateOperatorPassword(context.Background(), 1, "hash"); err == nil {
		t.Fatal("UpdateOperatorPassword on a closed database should fail")
	}
}

func TestSetOperatorActive(t *testing.T) {
	s, _ := newTestStore(t)
	ctx := context.Background()

	operator := sampleOperator()
	if err := s.CreateOperator(ctx, operator); err != nil {
		t.Fatalf("CreateOperator returned error: %v", err)
	}
	stored, err := s.GetOperatorByEmail(ctx, operator.Email)
	if err != nil {
		t.Fatalf("GetOperatorByEmail returned error: %v", err)
	}

	if err := s.SetOperatorActive(ctx, stored.ID, false); err != nil {
		t.Fatalf("SetOperatorActive(false) returned error: %v", err)
	}
	got, err := s.GetOperatorByID(ctx, stored.ID)
	if err != nil {
		t.Fatalf("GetOperatorByID returned error: %v", err)
	}
	if got.Active {
		t.Error("Active = true, want false after deactivation")
	}

	if err := s.SetOperatorActive(ctx, stored.ID, true); err != nil {
		t.Fatalf("SetOperatorActive(true) returned error: %v", err)
	}
	got, err = s.GetOperatorByID(ctx, stored.ID)
	if err != nil {
		t.Fatalf("GetOperatorByID returned error: %v", err)
	}
	if !got.Active {
		t.Error("Active = false, want true after reactivation")
	}
}

func TestSetOperatorActiveClosedDatabase(t *testing.T) {
	s, db := newTestStore(t)
	_ = db.Close()

	if err := s.SetOperatorActive(context.Background(), 1, true); err == nil {
		t.Fatal("SetOperatorActive on a closed database should fail")
	}
}

func TestColumnExists(t *testing.T) {
	s, db := newTestStore(t)
	_ = s
	ctx := context.Background()

	exists, err := columnExists(ctx, db, SQLite, "operators", "active")
	if err != nil {
		t.Fatalf("columnExists returned error: %v", err)
	}
	if !exists {
		t.Error("active column should exist")
	}

	exists, err = columnExists(ctx, db, SQLite, "operators", "missing")
	if err != nil {
		t.Fatalf("columnExists returned error: %v", err)
	}
	if exists {
		t.Error("missing column should not exist")
	}
}

func TestColumnExistsClosedDatabase(t *testing.T) {
	_, db := newTestStore(t)
	_ = db.Close()

	if _, err := columnExists(context.Background(), db, SQLite, "operators", "active"); err == nil {
		t.Fatal("columnExists on a closed database should fail")
	}
}
