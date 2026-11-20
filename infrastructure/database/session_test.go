package database_test

import (
	"context"
	"errors"
	"testing"

	"osl.ifapme.be/services"
)

func TestCreateAndGetSession(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			operator := sampleOperator()
			if err := store.CreateOperator(ctx, operator); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}
			stored, err := store.GetOperatorByEmail(ctx, operator.Email)
			if err != nil {
				t.Fatalf("GetOperatorByEmail returned error: %v", err)
			}

			want := sampleSession(stored.ID)
			if err := store.CreateSession(ctx, want); err != nil {
				t.Fatalf("CreateSession returned error: %v", err)
			}

			got, err := store.GetSession(ctx, want.Token)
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
		})
	}
}

func TestGetSessionNotFound(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			_, err := store.GetSession(context.Background(), "missing")
			if !errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestDeleteSession(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			operator := sampleOperator()
			if err := store.CreateOperator(ctx, operator); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}
			stored, err := store.GetOperatorByEmail(ctx, operator.Email)
			if err != nil {
				t.Fatalf("GetOperatorByEmail returned error: %v", err)
			}

			session := sampleSession(stored.ID)
			if err := store.CreateSession(ctx, session); err != nil {
				t.Fatalf("CreateSession returned error: %v", err)
			}
			if err := store.DeleteSession(ctx, session.Token); err != nil {
				t.Fatalf("DeleteSession returned error: %v", err)
			}
			if _, err := store.GetSession(ctx, session.Token); !errors.Is(err, services.ErrNotFound) {
				t.Errorf("GetSession after delete = %v, want ErrNotFound", err)
			}

			if err := store.DeleteSession(ctx, "missing"); err != nil {
				t.Errorf("DeleteSession of a missing token = %v, want nil", err)
			}
		})
	}
}

func TestCreateSessionClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if err := store.CreateSession(context.Background(), sampleSession(1)); err == nil {
				t.Fatal("CreateSession on a closed database should fail")
			}
		})
	}
}

func TestGetSessionClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			_, err := store.GetSession(context.Background(), "token")
			if err == nil {
				t.Fatal("GetSession on a closed database should fail")
			}
			if errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, should not be ErrNotFound", err)
			}
		})
	}
}

func TestDeleteSessionClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if err := store.DeleteSession(context.Background(), "token"); err == nil {
				t.Fatal("DeleteSession on a closed database should fail")
			}
		})
	}
}
