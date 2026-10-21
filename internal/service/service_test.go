package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"osl.ifapme.be/internal/model"
)

type fakeStore struct {
	created   *model.Ticket
	createErr error

	getResult *model.Ticket
	getErr    error
	gotToken  string
}

func (f *fakeStore) CreateTicket(_ context.Context, t *model.Ticket) error {
	f.created = t
	return f.createErr
}

func (f *fakeStore) GetTicketByToken(_ context.Context, token string) (*model.Ticket, error) {
	f.gotToken = token
	return f.getResult, f.getErr
}

type fakeGenerator struct {
	token string
	err   error
	calls int
}

func (g *fakeGenerator) Token() (string, error) {
	g.calls++
	return g.token, g.err
}

func fixedNow() time.Time {
	return time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
}

func newService(t *testing.T, st *fakeStore, gen *fakeGenerator) *Service {
	t.Helper()
	return New(st, gen, fixedNow)
}

func TestCreateSuccess(t *testing.T) {
	st := &fakeStore{}
	gen := &fakeGenerator{token: "generated-token"}
	svc := newService(t, st, gen)

	ticket, err := svc.Create(context.Background(), model.NewTicket{
		Title:         "  Bug réseau  ",
		Description:   "  Le wifi ne marche pas  ",
		ReporterName:  "  Alice  ",
		ReporterEmail: "  alice@example.org  ",
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if gen.calls != 1 {
		t.Errorf("generator calls = %d, want 1", gen.calls)
	}
	if st.created == nil {
		t.Fatal("store did not receive the ticket")
	}
	if ticket != st.created {
		t.Error("returned ticket should be the one persisted")
	}
	if ticket.PublicToken != "generated-token" {
		t.Errorf("PublicToken = %q, want generated-token", ticket.PublicToken)
	}
	if ticket.Title != "Bug réseau" {
		t.Errorf("Title = %q, want trimmed", ticket.Title)
	}
	if ticket.Description != "Le wifi ne marche pas" {
		t.Errorf("Description = %q, want trimmed", ticket.Description)
	}
	if ticket.ReporterName != "Alice" {
		t.Errorf("ReporterName = %q, want trimmed", ticket.ReporterName)
	}
	if ticket.ReporterEmail != "alice@example.org" {
		t.Errorf("ReporterEmail = %q, want trimmed", ticket.ReporterEmail)
	}
	if ticket.Status != model.StatusNew {
		t.Errorf("Status = %q, want %q", ticket.Status, model.StatusNew)
	}
	if !ticket.CreatedAt.Equal(fixedNow()) {
		t.Errorf("CreatedAt = %v, want %v", ticket.CreatedAt, fixedNow())
	}
	if !ticket.UpdatedAt.Equal(fixedNow()) {
		t.Errorf("UpdatedAt = %v, want %v", ticket.UpdatedAt, fixedNow())
	}
}

func TestCreateValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		in   model.NewTicket
		want error
	}{
		{
			name: "empty title",
			in:   model.NewTicket{Title: "", Description: "desc"},
			want: ErrTitleRequired,
		},
		{
			name: "whitespace title",
			in:   model.NewTicket{Title: "   ", Description: "desc"},
			want: ErrTitleRequired,
		},
		{
			name: "title too long",
			in:   model.NewTicket{Title: strings.Repeat("a", MaxTitleLength+1), Description: "desc"},
			want: ErrTitleTooLong,
		},
		{
			name: "empty description",
			in:   model.NewTicket{Title: "ok", Description: "   "},
			want: ErrDescriptionRequired,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st := &fakeStore{}
			gen := &fakeGenerator{token: "unused"}
			svc := newService(t, st, gen)

			_, err := svc.Create(context.Background(), tc.in)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if gen.calls != 0 {
				t.Error("generator should not be called on validation error")
			}
			if st.created != nil {
				t.Error("store should not be called on validation error")
			}
		})
	}
}

func TestCreateAcceptsTitleAtMaxLength(t *testing.T) {
	st := &fakeStore{}
	gen := &fakeGenerator{token: "tok"}
	svc := newService(t, st, gen)

	title := strings.Repeat("a", MaxTitleLength)
	if _, err := svc.Create(context.Background(), model.NewTicket{Title: title, Description: "desc"}); err != nil {
		t.Fatalf("Create with max-length title returned error: %v", err)
	}
}

func TestCreateTokenGenerationError(t *testing.T) {
	wantErr := errors.New("no entropy")
	st := &fakeStore{}
	gen := &fakeGenerator{err: wantErr}
	svc := newService(t, st, gen)

	_, err := svc.Create(context.Background(), model.NewTicket{Title: "ok", Description: "desc"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{createErr: wantErr}
	gen := &fakeGenerator{token: "tok"}
	svc := newService(t, st, gen)

	_, err := svc.Create(context.Background(), model.NewTicket{Title: "ok", Description: "desc"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestGetSuccess(t *testing.T) {
	stored := &model.Ticket{PublicToken: "tok", Title: "T"}
	st := &fakeStore{getResult: stored}
	svc := newService(t, st, &fakeGenerator{})

	got, err := svc.Get(context.Background(), "tok")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got != stored {
		t.Error("Get should return the stored ticket")
	}
	if st.gotToken != "tok" {
		t.Errorf("store received token %q, want tok", st.gotToken)
	}
}

func TestGetEmptyToken(t *testing.T) {
	st := &fakeStore{}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.Get(context.Background(), "")
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("error = %v, want ErrInvalidToken", err)
	}
	if st.gotToken != "" {
		t.Error("store should not be called for an empty token")
	}
}

func TestGetStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{getErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.Get(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want %v", err, wantErr)
	}
}
