package ticket

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

type fakeRepository struct {
	created   *models.Ticket
	createErr error

	getResult *models.Ticket
	getErr    error
	gotToken  string

	listResult []*models.Ticket
	listErr    error

	searchResult  []*models.Ticket
	searchErr     error
	gotSearchTerm string

	updateErr         error
	gotUpdateTicketID int64
	gotComment        *models.Comment

	createCommentErr  error
	gotCreatedComment *models.Comment

	commentsResult      []*models.Comment
	commentsErr         error
	gotCommentsTicketID int64
}

func (f *fakeRepository) CreateTicket(_ context.Context, ticket *models.Ticket) error {
	f.created = ticket
	return f.createErr
}

func (f *fakeRepository) GetTicketByToken(_ context.Context, token string) (*models.Ticket, error) {
	f.gotToken = token
	return f.getResult, f.getErr
}

func (f *fakeRepository) ListTickets(_ context.Context) ([]*models.Ticket, error) {
	return f.listResult, f.listErr
}

func (f *fakeRepository) SearchTickets(_ context.Context, term string) ([]*models.Ticket, error) {
	f.gotSearchTerm = term
	return f.searchResult, f.searchErr
}

func (f *fakeRepository) UpdateTicketWithComment(_ context.Context, ticketID int64, comment *models.Comment) error {
	f.gotUpdateTicketID = ticketID
	f.gotComment = comment
	return f.updateErr
}

func (f *fakeRepository) CreateComment(_ context.Context, comment *models.Comment) error {
	f.gotCreatedComment = comment
	return f.createCommentErr
}

func (f *fakeRepository) ListComments(_ context.Context, ticketID int64) ([]*models.Comment, error) {
	f.gotCommentsTicketID = ticketID
	return f.commentsResult, f.commentsErr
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

func newService(repo *fakeRepository, gen *fakeGenerator) *Service {
	return New(repo, gen, fixedNow)
}

func TestCreateSuccess(t *testing.T) {
	repo := &fakeRepository{}
	gen := &fakeGenerator{token: "generated-token"}
	svc := newService(repo, gen)

	ticket, err := svc.Create(context.Background(), models.NewTicket{
		Title:         "  Bug réseau  ",
		Description:   "  Le réseau est tombé  ",
		ReporterName:  "  Alice  ",
		ReporterEmail: "  alice@example.org  ",
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if gen.calls != 1 {
		t.Errorf("generator calls = %d, want 1", gen.calls)
	}
	if repo.created == nil {
		t.Fatal("repository did not receive the ticket")
	}
	if ticket != repo.created {
		t.Error("returned ticket should be the persisted ticket")
	}
	if ticket.PublicToken != "generated-token" {
		t.Errorf("PublicToken = %q, want generated-token", ticket.PublicToken)
	}
	if ticket.Title != "Bug réseau" {
		t.Errorf("Title = %q, want trimmed", ticket.Title)
	}
	if ticket.Description != "Le réseau est tombé" {
		t.Errorf("Description = %q, want trimmed", ticket.Description)
	}
	if ticket.ReporterName != "Alice" {
		t.Errorf("ReporterName = %q, want trimmed", ticket.ReporterName)
	}
	if ticket.ReporterEmail != "alice@example.org" {
		t.Errorf("ReporterEmail = %q, want trimmed", ticket.ReporterEmail)
	}
	if ticket.Status != models.StatusNew {
		t.Errorf("Status = %q, want %q", ticket.Status, models.StatusNew)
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
		in   models.NewTicket
		want error
	}{
		{
			name: "empty title",
			in:   models.NewTicket{Title: "", Description: "desc"},
			want: services.ErrTitleRequired,
		},
		{
			name: "whitespace title",
			in:   models.NewTicket{Title: "   ", Description: "desc"},
			want: services.ErrTitleRequired,
		},
		{
			name: "title too long",
			in:   models.NewTicket{Title: strings.Repeat("a", MaxTitleLength+1), Description: "desc"},
			want: services.ErrTitleTooLong,
		},
		{
			name: "empty description",
			in:   models.NewTicket{Title: "title", Description: "  "},
			want: services.ErrDescriptionRequired,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepository{}
			gen := &fakeGenerator{token: "unused"}
			svc := newService(repo, gen)

			_, err := svc.Create(context.Background(), tc.in)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if gen.calls != 0 {
				t.Error("generator should not be called on validation error")
			}
			if repo.created != nil {
				t.Error("repository should not be called on validation error")
			}
		})
	}
}

func TestCreateAcceptsTitleAtMaxLength(t *testing.T) {
	repo := &fakeRepository{}
	gen := &fakeGenerator{token: "tok"}
	svc := newService(repo, gen)

	title := strings.Repeat("a", MaxTitleLength)
	if _, err := svc.Create(context.Background(), models.NewTicket{Title: title, Description: "desc"}); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
}

func TestCreateTokenGenerationError(t *testing.T) {
	wantErr := errors.New("no entropy")
	repo := &fakeRepository{}
	gen := &fakeGenerator{err: wantErr}
	svc := newService(repo, gen)

	_, err := svc.Create(context.Background(), models.NewTicket{Title: "title", Description: "desc"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{createErr: wantErr}
	gen := &fakeGenerator{token: "tok"}
	svc := newService(repo, gen)

	_, err := svc.Create(context.Background(), models.NewTicket{Title: "title", Description: "desc"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestGetSuccess(t *testing.T) {
	stored := &models.Ticket{PublicToken: "tok", Title: "Title"}
	repo := &fakeRepository{getResult: stored}
	svc := newService(repo, &fakeGenerator{})

	got, err := svc.Get(context.Background(), "tok")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if got != stored {
		t.Error("Get should return the stored ticket")
	}
	if repo.gotToken != "tok" {
		t.Errorf("repository received token %q, want tok", repo.gotToken)
	}
}

func TestGetEmptyToken(t *testing.T) {
	repo := &fakeRepository{}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.Get(context.Background(), "")
	if !errors.Is(err, services.ErrInvalidToken) {
		t.Errorf("error = %v, want ErrInvalidToken", err)
	}
	if repo.gotToken != "" {
		t.Error("repository should not be called for an empty token")
	}
}

func TestGetStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{getErr: wantErr}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.Get(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want %v", err, wantErr)
	}
}

func TestListTicketsSuccess(t *testing.T) {
	want := []*models.Ticket{{PublicToken: "a"}}
	repo := &fakeRepository{listResult: want}
	svc := newService(repo, &fakeGenerator{})

	got, err := svc.ListTickets(context.Background())
	if err != nil {
		t.Fatalf("ListTickets returned error: %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Error("ListTickets should return the repository result")
	}
}

func TestListTicketsStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{listErr: wantErr}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.ListTickets(context.Background())
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestAddCommentSuccess(t *testing.T) {
	repo := &fakeRepository{getResult: &models.Ticket{ID: 42, PublicToken: "token"}}
	svc := newService(repo, &fakeGenerator{})

	comment, err := svc.AddComment(context.Background(), "token", "  Alice  ", "  hello  ")
	if err != nil {
		t.Fatalf("AddComment returned error: %v", err)
	}
	if repo.gotCreatedComment == nil {
		t.Fatal("repository did not receive a comment")
	}
	if comment != repo.gotCreatedComment {
		t.Error("returned comment should be the persisted comment")
	}
	if comment.TicketID != 42 {
		t.Errorf("TicketID = %d, want 42", comment.TicketID)
	}
	if comment.Author != "Alice" {
		t.Errorf("Author = %q, want trimmed Alice", comment.Author)
	}
	if comment.Body != "hello" {
		t.Errorf("Body = %q, want trimmed hello", comment.Body)
	}
	if !comment.CreatedAt.Equal(fixedNow()) {
		t.Errorf("CreatedAt = %v, want %v", comment.CreatedAt, fixedNow())
	}
}

func TestAddCommentTicketNotFound(t *testing.T) {
	repo := &fakeRepository{getErr: services.ErrNotFound}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.AddComment(context.Background(), "missing", "Alice", "hello")
	if !errors.Is(err, services.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestAddCommentEmptyBody(t *testing.T) {
	repo := &fakeRepository{getResult: &models.Ticket{ID: 42}}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.AddComment(context.Background(), "token", "Alice", "   ")
	if !errors.Is(err, services.ErrCommentRequired) {
		t.Errorf("error = %v, want ErrCommentRequired", err)
	}
}

func TestAddCommentStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{getResult: &models.Ticket{ID: 42}, createCommentErr: wantErr}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.AddComment(context.Background(), "token", "Alice", "hello")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestListCommentsSuccess(t *testing.T) {
	want := []*models.Comment{{ID: 1, Body: "hello"}}
	repo := &fakeRepository{commentsResult: want}
	svc := newService(repo, &fakeGenerator{})

	got, err := svc.ListComments(context.Background(), 42)
	if err != nil {
		t.Fatalf("ListComments returned error: %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Error("ListComments should return the repository result")
	}
	if repo.gotCommentsTicketID != 42 {
		t.Errorf("repository received ticket id %d, want 42", repo.gotCommentsTicketID)
	}
}

func TestListCommentsStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{commentsErr: wantErr}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.ListComments(context.Background(), 42)
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestUpdateTicketSuccess(t *testing.T) {
	stored := &models.Ticket{ID: 7, PublicToken: "tok", Status: models.StatusNew}
	repo := &fakeRepository{getResult: stored}
	svc := newService(repo, &fakeGenerator{})

	ticket, err := svc.UpdateTicket(context.Background(), "tok", "Alice", models.StatusInProgress, "  En cours  ")
	if err != nil {
		t.Fatalf("UpdateTicket returned error: %v", err)
	}

	if repo.gotUpdateTicketID != 7 {
		t.Errorf("repository received ticket id %d, want 7", repo.gotUpdateTicketID)
	}
	if repo.gotComment == nil {
		t.Fatal("repository did not receive a comment")
	}
	if repo.gotComment.Author != "Alice" {
		t.Errorf("Author = %q, want Alice", repo.gotComment.Author)
	}
	if repo.gotComment.Body != "En cours" {
		t.Errorf("Body = %q, want trimmed", repo.gotComment.Body)
	}
	if repo.gotComment.OldStatus != models.StatusNew {
		t.Errorf("OldStatus = %q, want %q", repo.gotComment.OldStatus, models.StatusNew)
	}
	if repo.gotComment.NewStatus != models.StatusInProgress {
		t.Errorf("NewStatus = %q, want %q", repo.gotComment.NewStatus, models.StatusInProgress)
	}
	if !repo.gotComment.CreatedAt.Equal(fixedNow()) {
		t.Errorf("CreatedAt = %v, want %v", repo.gotComment.CreatedAt, fixedNow())
	}
	if ticket.Status != models.StatusInProgress {
		t.Errorf("ticket status = %q, want %q", ticket.Status, models.StatusInProgress)
	}
	if !ticket.UpdatedAt.Equal(fixedNow()) {
		t.Errorf("ticket UpdatedAt = %v, want %v", ticket.UpdatedAt, fixedNow())
	}
}

func TestUpdateTicketGetError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{getErr: wantErr}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", models.StatusInProgress, "body")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want %v", err, wantErr)
	}
}

func TestUpdateTicketInvalidStatus(t *testing.T) {
	repo := &fakeRepository{getResult: &models.Ticket{ID: 7, Status: models.StatusNew}}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", models.Status("bogus"), "body")
	if !errors.Is(err, services.ErrInvalidStatus) {
		t.Errorf("error = %v, want ErrInvalidStatus", err)
	}
}

func TestUpdateTicketEmptyComment(t *testing.T) {
	repo := &fakeRepository{getResult: &models.Ticket{ID: 7, Status: models.StatusNew}}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", models.StatusInProgress, "   ")
	if !errors.Is(err, services.ErrCommentRequired) {
		t.Errorf("error = %v, want ErrCommentRequired", err)
	}
}

func TestUpdateTicketStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{getResult: &models.Ticket{ID: 7, Status: models.StatusNew}, updateErr: wantErr}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", models.StatusInProgress, "body")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestSearchSuccess(t *testing.T) {
	want := []*models.Ticket{{PublicToken: "a"}}
	repo := &fakeRepository{searchResult: want}
	svc := newService(repo, &fakeGenerator{})

	got, err := svc.Search(context.Background(), "réseau")
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	if repo.gotSearchTerm != "réseau" {
		t.Errorf("repository received term %q, want réseau", repo.gotSearchTerm)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Error("Search should return the repository result")
	}
}

func TestSearchStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{searchErr: wantErr}
	svc := newService(repo, &fakeGenerator{})

	_, err := svc.Search(context.Background(), "x")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}
