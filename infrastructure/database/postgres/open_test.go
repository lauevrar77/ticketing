package postgres

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
)

func TestOpen(t *testing.T) {
	db, err := Open("postgres:///ticketing_test?host=/tmp&sslmode=disable")
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatalf("Ping returned error: %v", err)
	}
}

func TestOpenWithPropagatesError(t *testing.T) {
	wantErr := errors.New("boom")

	_, err := openWith("pgx", "x", func(string, string) (*sql.DB, error) {
		return nil, wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
	if err == nil || !strings.Contains(err.Error(), "open postgres") {
		t.Errorf("error = %v, want open postgres prefix", err)
	}
}
