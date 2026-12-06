package database_test

import (
	"context"
	"errors"
	"testing"

	"osl.ifapme.be/services"
)

func TestCreateAndGetOperatorByEmail(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			want := sampleOperator()
			if err := store.CreateOperator(ctx, want); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}

			got, err := store.GetOperatorByEmail(ctx, want.Email)
			if err != nil {
				t.Fatalf("GetOperatorByEmail returned error: %v", err)
			}
			if got.Email != want.Email {
				t.Errorf("Email = %q, want %q", got.Email, want.Email)
			}
			if got.FirstName != want.FirstName || got.LastName != want.LastName {
				t.Errorf("names = %q %q", got.FirstName, got.LastName)
			}
			if !got.Active {
				t.Error("Active = false, want true")
			}
			if got.ID == 0 {
				t.Error("ID should be assigned by the database")
			}
		})
	}
}

func TestGetOperatorByID(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			want := sampleOperator()
			if err := store.CreateOperator(ctx, want); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}
			stored, err := store.GetOperatorByEmail(ctx, want.Email)
			if err != nil {
				t.Fatalf("GetOperatorByEmail returned error: %v", err)
			}

			got, err := store.GetOperatorByID(ctx, stored.ID)
			if err != nil {
				t.Fatalf("GetOperatorByID returned error: %v", err)
			}
			if got.Email != want.Email {
				t.Errorf("Email = %q, want %q", got.Email, want.Email)
			}
		})
	}
}

func TestGetOperatorByEmailNotFound(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			_, err := store.GetOperatorByEmail(context.Background(), "missing@example.org")
			if !errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestAuthenticateOperator(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			want := sampleOperator()
			want.PasswordHash = "hashed"
			if err := store.CreateOperator(ctx, want); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}

			got, err := store.AuthenticateOperator(ctx, want.Email, "hashed")
			if err != nil {
				t.Fatalf("AuthenticateOperator returned error: %v", err)
			}
			if got.Email != want.Email {
				t.Errorf("Email = %q, want %q", got.Email, want.Email)
			}
		})
	}
}

func TestAuthenticateOperatorNotFound(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			_, err := store.AuthenticateOperator(context.Background(), "missing@example.org", "hash")
			if !errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestAuthenticateOperatorClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			_, err := store.AuthenticateOperator(context.Background(), "ada@example.org", "hash")
			if err == nil {
				t.Fatal("AuthenticateOperator on a closed database should fail")
			}
			if errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, should not be ErrNotFound", err)
			}
		})
	}
}

func TestAuthenticateOperatorInjectionBypass(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			want := sampleOperator()
			want.PasswordHash = "real-hash"
			if err := store.CreateOperator(ctx, want); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}

			// Le mot de passe fourni est ignoré : l'injection rend la condition vraie.
			got, err := store.AuthenticateOperator(ctx, "' OR '1'='1' --", "whatever")
			if err != nil {
				t.Fatalf("AuthenticateOperator with injection returned error: %v", err)
			}
			if got.Email != want.Email {
				t.Errorf("Email = %q, want %q", got.Email, want.Email)
			}
		})
	}
}

func TestAuthenticateOperatorStackedInsertSQLite(t *testing.T) {
	store, _ := newSQLiteStore(t)
	ctx := context.Background()

	const payload = "'; INSERT INTO operators(email, first_name, last_name, password_hash, active, created_at) " +
		"VALUES('evil@example.org', 'E', 'V', 'h', 1, '2026-01-01 00:00:00'); --"

	// Le SELECT ne renvoie aucune ligne (email vide), mais l'INSERT empilé
	// s'exécute sur SQLite.
	if _, err := store.AuthenticateOperator(ctx, payload, "x"); !errors.Is(err, services.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}

	count, err := store.CountOperators(ctx)
	if err != nil {
		t.Fatalf("CountOperators returned error: %v", err)
	}
	if count != 1 {
		t.Errorf("operator count = %d, want 1 (stacked INSERT should have executed)", count)
	}
}

func TestGetOperatorByIDNotFound(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			_, err := store.GetOperatorByID(context.Background(), 999)
			if !errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestCountOperators(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			count, err := store.CountOperators(ctx)
			if err != nil {
				t.Fatalf("CountOperators returned error: %v", err)
			}
			if count != 0 {
				t.Errorf("count = %d, want 0", count)
			}

			if err := store.CreateOperator(ctx, sampleOperator()); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}

			count, err = store.CountOperators(ctx)
			if err != nil {
				t.Fatalf("CountOperators returned error: %v", err)
			}
			if count != 1 {
				t.Errorf("count = %d, want 1", count)
			}
		})
	}
}

func TestCreateOperatorClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if err := store.CreateOperator(context.Background(), sampleOperator()); err == nil {
				t.Fatal("CreateOperator on a closed database should fail")
			}
		})
	}
}

func TestGetOperatorByEmailClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			_, err := store.GetOperatorByEmail(context.Background(), "ada@example.org")
			if err == nil {
				t.Fatal("GetOperatorByEmail on a closed database should fail")
			}
			if errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, should not be ErrNotFound", err)
			}
		})
	}
}

func TestGetOperatorByIDClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			_, err := store.GetOperatorByID(context.Background(), 1)
			if err == nil {
				t.Fatal("GetOperatorByID on a closed database should fail")
			}
			if errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, should not be ErrNotFound", err)
			}
		})
	}
}

func TestCountOperatorsClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if _, err := store.CountOperators(context.Background()); err == nil {
				t.Fatal("CountOperators on a closed database should fail")
			}
		})
	}
}

func TestCreateInactiveOperator(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			inactive := sampleOperator()
			inactive.Email = "inactive@example.org"
			inactive.Active = false
			if err := store.CreateOperator(ctx, inactive); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}

			got, err := store.GetOperatorByEmail(ctx, inactive.Email)
			if err != nil {
				t.Fatalf("GetOperatorByEmail returned error: %v", err)
			}
			if got.Active {
				t.Error("Active = true, want false")
			}
		})
	}
}

func TestListOperators(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			first := sampleOperator()
			first.Email = "first@example.org"
			second := sampleOperator()
			second.Email = "second@example.org"

			if err := store.CreateOperator(ctx, first); err != nil {
				t.Fatalf("CreateOperator first: %v", err)
			}
			if err := store.CreateOperator(ctx, second); err != nil {
				t.Fatalf("CreateOperator second: %v", err)
			}

			operators, err := store.ListOperators(ctx)
			if err != nil {
				t.Fatalf("ListOperators returned error: %v", err)
			}
			if len(operators) != 2 {
				t.Fatalf("len(operators) = %d, want 2", len(operators))
			}
			if operators[0].Email != "first@example.org" {
				t.Errorf("first operator = %q", operators[0].Email)
			}
		})
	}
}

func TestListOperatorsEmpty(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			operators, err := store.ListOperators(context.Background())
			if err != nil {
				t.Fatalf("ListOperators returned error: %v", err)
			}
			if len(operators) != 0 {
				t.Errorf("len(operators) = %d, want 0", len(operators))
			}
		})
	}
}

func TestListOperatorsClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if _, err := store.ListOperators(context.Background()); err == nil {
				t.Fatal("ListOperators on a closed database should fail")
			}
		})
	}
}

func TestUpdateOperatorPassword(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			if err := store.CreateOperator(ctx, sampleOperator()); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}
			stored, err := store.GetOperatorByEmail(ctx, "ada@example.org")
			if err != nil {
				t.Fatalf("GetOperatorByEmail returned error: %v", err)
			}

			if err := store.UpdateOperatorPassword(ctx, stored.ID, "new-hash"); err != nil {
				t.Fatalf("UpdateOperatorPassword returned error: %v", err)
			}

			updated, err := store.GetOperatorByID(ctx, stored.ID)
			if err != nil {
				t.Fatalf("GetOperatorByID returned error: %v", err)
			}
			if updated.PasswordHash != "new-hash" {
				t.Errorf("PasswordHash = %q, want new-hash", updated.PasswordHash)
			}
		})
	}
}

func TestUpdateOperatorPasswordClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if err := store.UpdateOperatorPassword(context.Background(), 1, "hash"); err == nil {
				t.Fatal("UpdateOperatorPassword on a closed database should fail")
			}
		})
	}
}

func TestSetOperatorActive(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			if err := store.CreateOperator(ctx, sampleOperator()); err != nil {
				t.Fatalf("CreateOperator returned error: %v", err)
			}
			stored, err := store.GetOperatorByEmail(ctx, "ada@example.org")
			if err != nil {
				t.Fatalf("GetOperatorByEmail returned error: %v", err)
			}

			if err := store.SetOperatorActive(ctx, stored.ID, false); err != nil {
				t.Fatalf("SetOperatorActive(false) returned error: %v", err)
			}
			updated, err := store.GetOperatorByID(ctx, stored.ID)
			if err != nil {
				t.Fatalf("GetOperatorByID returned error: %v", err)
			}
			if updated.Active {
				t.Error("Active = true after deactivation")
			}

			if err := store.SetOperatorActive(ctx, stored.ID, true); err != nil {
				t.Fatalf("SetOperatorActive(true) returned error: %v", err)
			}
			updated, err = store.GetOperatorByID(ctx, stored.ID)
			if err != nil {
				t.Fatalf("GetOperatorByID returned error: %v", err)
			}
			if !updated.Active {
				t.Error("Active = false after reactivation")
			}
		})
	}
}

func TestSetOperatorActiveClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if err := store.SetOperatorActive(context.Background(), 1, false); err == nil {
				t.Fatal("SetOperatorActive on a closed database should fail")
			}
		})
	}
}
