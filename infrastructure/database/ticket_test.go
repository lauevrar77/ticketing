package database_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

func TestCreateAndGetTicketRoundTrip(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			want := sampleTicket()
			if err := store.CreateTicket(ctx, want); err != nil {
				t.Fatalf("CreateTicket returned error: %v", err)
			}

			got, err := store.GetTicketByToken(ctx, want.PublicToken)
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
			if got.Status != want.Status {
				t.Errorf("Status = %q, want %q", got.Status, want.Status)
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
		})
	}
}

func TestGetTicketByTokenNotFound(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			_, err := store.GetTicketByToken(context.Background(), "missing")
			if !errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestCreateTicketClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if err := store.CreateTicket(context.Background(), sampleTicket()); err == nil {
				t.Fatal("CreateTicket on a closed database should fail")
			}
		})
	}
}

func TestGetTicketByTokenClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			_, err := store.GetTicketByToken(context.Background(), "token")
			if err == nil {
				t.Fatal("GetTicketByToken on a closed database should fail")
			}
			if errors.Is(err, services.ErrNotFound) {
				t.Errorf("error = %v, should not be ErrNotFound", err)
			}
		})
	}
}

func TestListTicketsOrdersNewestFirst(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			older := sampleTicket()
			older.PublicToken = "older"
			older.CreatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			older.UpdatedAt = older.CreatedAt

			newer := sampleTicket()
			newer.PublicToken = "newer"
			newer.CreatedAt = time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
			newer.UpdatedAt = newer.CreatedAt

			if err := store.CreateTicket(ctx, older); err != nil {
				t.Fatalf("CreateTicket older: %v", err)
			}
			if err := store.CreateTicket(ctx, newer); err != nil {
				t.Fatalf("CreateTicket newer: %v", err)
			}

			tickets, err := store.ListTickets(ctx)
			if err != nil {
				t.Fatalf("ListTickets returned error: %v", err)
			}
			if len(tickets) != 2 {
				t.Fatalf("len(tickets) = %d, want 2", len(tickets))
			}
			if tickets[0].PublicToken != "newer" {
				t.Errorf("first ticket = %q, want newer", tickets[0].PublicToken)
			}
		})
	}
}

func TestListTicketsEmpty(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			tickets, err := store.ListTickets(context.Background())
			if err != nil {
				t.Fatalf("ListTickets returned error: %v", err)
			}
			if len(tickets) != 0 {
				t.Errorf("len(tickets) = %d, want 0", len(tickets))
			}
		})
	}
}

func TestListTicketsClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if _, err := store.ListTickets(context.Background()); err == nil {
				t.Fatal("ListTickets on a closed database should fail")
			}
		})
	}
}

func TestSearchTicketsMatchesTitle(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			matching := sampleTicket()
			matching.PublicToken = "matching"
			matching.Title = "Écran cassé"

			other := sampleTicket()
			other.PublicToken = "other"
			other.Title = "Clavier manquant"

			if err := store.CreateTicket(ctx, matching); err != nil {
				t.Fatalf("CreateTicket matching: %v", err)
			}
			if err := store.CreateTicket(ctx, other); err != nil {
				t.Fatalf("CreateTicket other: %v", err)
			}

			tickets, err := store.SearchTickets(ctx, "cassé")
			if err != nil {
				t.Fatalf("SearchTickets returned error: %v", err)
			}
			if len(tickets) != 1 {
				t.Fatalf("len(tickets) = %d, want 1", len(tickets))
			}
			if tickets[0].PublicToken != "matching" {
				t.Errorf("ticket = %q, want matching", tickets[0].PublicToken)
			}
		})
	}
}

func TestSearchTicketsNoMatch(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			if err := store.CreateTicket(ctx, sampleTicket()); err != nil {
				t.Fatalf("CreateTicket returned error: %v", err)
			}

			tickets, err := store.SearchTickets(ctx, "introuvable")
			if err != nil {
				t.Fatalf("SearchTickets returned error: %v", err)
			}
			if len(tickets) != 0 {
				t.Errorf("len(tickets) = %d, want 0", len(tickets))
			}
		})
	}
}

func TestSearchTicketsClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if _, err := store.SearchTickets(context.Background(), "x"); err == nil {
				t.Fatal("SearchTickets on a closed database should fail")
			}
		})
	}
}

func TestUpdateTicketWithCommentSuccess(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			ticket := sampleTicket()
			if err := store.CreateTicket(ctx, ticket); err != nil {
				t.Fatalf("CreateTicket returned error: %v", err)
			}
			stored, err := store.GetTicketByToken(ctx, ticket.PublicToken)
			if err != nil {
				t.Fatalf("GetTicketByToken returned error: %v", err)
			}

			now := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
			comment := &models.Comment{
				TicketID:  stored.ID,
				Author:    "Ada Lovelace",
				Body:      "Pris en charge",
				OldStatus: models.StatusNew,
				NewStatus: models.StatusInProgress,
				CreatedAt: now,
			}
			if err := store.UpdateTicketWithComment(ctx, stored.ID, comment); err != nil {
				t.Fatalf("UpdateTicketWithComment returned error: %v", err)
			}

			updated, err := store.GetTicketByToken(ctx, ticket.PublicToken)
			if err != nil {
				t.Fatalf("GetTicketByToken returned error: %v", err)
			}
			if updated.Status != models.StatusInProgress {
				t.Errorf("Status = %q, want %q", updated.Status, models.StatusInProgress)
			}
			if !updated.UpdatedAt.Equal(now) {
				t.Errorf("UpdatedAt = %v, want %v", updated.UpdatedAt, now)
			}

			comments, err := store.ListComments(ctx, stored.ID)
			if err != nil {
				t.Fatalf("ListComments returned error: %v", err)
			}
			if len(comments) != 1 {
				t.Fatalf("len(comments) = %d, want 1", len(comments))
			}
			if comments[0].Body != "Pris en charge" {
				t.Errorf("Body = %q", comments[0].Body)
			}
			if !comments[0].CreatedAt.Equal(now) {
				t.Errorf("CreatedAt = %v, want %v", comments[0].CreatedAt, now)
			}
		})
	}
}

func TestCreateCommentSuccess(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			ticket := sampleTicket()
			if err := store.CreateTicket(ctx, ticket); err != nil {
				t.Fatalf("CreateTicket returned error: %v", err)
			}
			stored, err := store.GetTicketByToken(ctx, ticket.PublicToken)
			if err != nil {
				t.Fatalf("GetTicketByToken returned error: %v", err)
			}

			now := time.Date(2026, 4, 5, 6, 7, 8, 0, time.UTC)
			comment := &models.Comment{
				TicketID:  stored.ID,
				Author:    "Anonyme",
				Body:      "Commentaire public",
				CreatedAt: now,
			}
			if err := store.CreateComment(ctx, comment); err != nil {
				t.Fatalf("CreateComment returned error: %v", err)
			}

			comments, err := store.ListComments(ctx, stored.ID)
			if err != nil {
				t.Fatalf("ListComments returned error: %v", err)
			}
			if len(comments) != 1 {
				t.Fatalf("len(comments) = %d, want 1", len(comments))
			}
			if comments[0].Body != "Commentaire public" {
				t.Errorf("Body = %q", comments[0].Body)
			}
			if comments[0].Author != "Anonyme" {
				t.Errorf("Author = %q", comments[0].Author)
			}
			if !comments[0].CreatedAt.Equal(now) {
				t.Errorf("CreatedAt = %v, want %v", comments[0].CreatedAt, now)
			}
		})
	}
}

func TestCreateCommentClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if err := store.CreateComment(context.Background(), &models.Comment{}); err == nil {
				t.Fatal("CreateComment on a closed database should fail")
			}
		})
	}
}

func TestCreateCommentInsertError(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			ctx := context.Background()
			if _, err := db.ExecContext(ctx, "DROP TABLE ticket_comments"); err != nil {
				t.Fatalf("drop ticket_comments: %v", err)
			}

			if err := store.CreateComment(ctx, &models.Comment{}); err == nil {
				t.Fatal("CreateComment should fail when the comments table is missing")
			}
		})
	}
}

func TestUpdateTicketWithCommentUpdateError(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			err := store.UpdateTicketWithComment(context.Background(), 1, &models.Comment{})
			if err == nil {
				t.Fatal("UpdateTicketWithComment on a closed database should fail")
			}
		})
	}
}

func TestUpdateTicketWithCommentInsertError(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			ctx := context.Background()

			if _, err := db.ExecContext(ctx, "DROP TABLE ticket_comments"); err != nil {
				t.Fatalf("drop table: %v", err)
			}

			err := store.UpdateTicketWithComment(ctx, 1, &models.Comment{})
			if err == nil {
				t.Fatal("UpdateTicketWithComment should fail when comments table is missing")
			}
		})
	}
}

func TestListCommentsOrdersOldestFirst(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)
			ctx := context.Background()

			ticket := sampleTicket()
			if err := store.CreateTicket(ctx, ticket); err != nil {
				t.Fatalf("CreateTicket returned error: %v", err)
			}
			stored, err := store.GetTicketByToken(ctx, ticket.PublicToken)
			if err != nil {
				t.Fatalf("GetTicketByToken returned error: %v", err)
			}

			first := &models.Comment{
				TicketID: stored.ID, Author: "Ada", Body: "first",
				OldStatus: models.StatusNew, NewStatus: models.StatusInProgress,
				CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			}
			second := &models.Comment{
				TicketID: stored.ID, Author: "Ada", Body: "second",
				OldStatus: models.StatusInProgress, NewStatus: models.StatusResolved,
				CreatedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			}
			if err := store.UpdateTicketWithComment(ctx, stored.ID, first); err != nil {
				t.Fatalf("insert first comment: %v", err)
			}
			if err := store.UpdateTicketWithComment(ctx, stored.ID, second); err != nil {
				t.Fatalf("insert second comment: %v", err)
			}

			comments, err := store.ListComments(ctx, stored.ID)
			if err != nil {
				t.Fatalf("ListComments returned error: %v", err)
			}
			if len(comments) != 2 {
				t.Fatalf("len(comments) = %d, want 2", len(comments))
			}
			if comments[0].Body != "first" || comments[1].Body != "second" {
				t.Errorf("comments order = %q, %q", comments[0].Body, comments[1].Body)
			}
		})
	}
}

func TestListCommentsEmpty(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, _ := b.newStore(t)

			comments, err := store.ListComments(context.Background(), 1)
			if err != nil {
				t.Fatalf("ListComments returned error: %v", err)
			}
			if len(comments) != 0 {
				t.Errorf("len(comments) = %d, want 0", len(comments))
			}
		})
	}
}

func TestListCommentsClosedDatabase(t *testing.T) {
	for _, b := range allBackends() {
		t.Run(b.name, func(t *testing.T) {
			store, db := b.newStore(t)
			_ = db.Close()

			if _, err := store.ListComments(context.Background(), 1); err == nil {
				t.Fatal("ListComments on a closed database should fail")
			}
		})
	}
}
