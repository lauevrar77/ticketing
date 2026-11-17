package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/store"
)

type fakeStore struct {
	// tickets
	created   *model.Ticket
	createErr error

	getResult *model.Ticket
	getErr    error
	gotToken  string

	listResult []*model.Ticket
	listErr    error

	updateErr         error
	gotUpdateTicketID int64
	gotComment        *model.Comment

	commentsResult      []*model.Comment
	commentsErr         error
	gotCommentsTicketID int64

	// operators
	operatorByEmail    *model.Operator
	operatorByEmailErr error
	gotEmail           string

	operatorByID    *model.Operator
	operatorByIDErr error
	gotOperatorID   int64

	countResult int
	countErr    error

	operatorsResult []*model.Operator
	operatorsErr    error

	createdOperator   *model.Operator
	createOperatorErr error

	updatePasswordErr error
	gotPasswordID     int64
	gotPasswordHash   string

	setActiveErr  error
	gotActiveID   int64
	gotActiveFlag bool

	// sessions
	gotSession       *model.Session
	createSessionErr error

	getSessionResult *model.Session
	getSessionErr    error

	deleteSessionErr error
	gotDeletedToken  string
}

func (f *fakeStore) CreateTicket(_ context.Context, t *model.Ticket) error {
	f.created = t
	return f.createErr
}

func (f *fakeStore) GetTicketByToken(_ context.Context, token string) (*model.Ticket, error) {
	f.gotToken = token
	return f.getResult, f.getErr
}

func (f *fakeStore) ListTickets(_ context.Context) ([]*model.Ticket, error) {
	return f.listResult, f.listErr
}

func (f *fakeStore) UpdateTicketWithComment(_ context.Context, ticketID int64, c *model.Comment) error {
	f.gotUpdateTicketID = ticketID
	f.gotComment = c
	return f.updateErr
}

func (f *fakeStore) ListComments(_ context.Context, ticketID int64) ([]*model.Comment, error) {
	f.gotCommentsTicketID = ticketID
	return f.commentsResult, f.commentsErr
}

func (f *fakeStore) CreateOperator(_ context.Context, o *model.Operator) error {
	f.createdOperator = o
	return f.createOperatorErr
}

func (f *fakeStore) GetOperatorByEmail(_ context.Context, email string) (*model.Operator, error) {
	f.gotEmail = email
	return f.operatorByEmail, f.operatorByEmailErr
}

func (f *fakeStore) GetOperatorByID(_ context.Context, id int64) (*model.Operator, error) {
	f.gotOperatorID = id
	return f.operatorByID, f.operatorByIDErr
}

func (f *fakeStore) CountOperators(_ context.Context) (int, error) {
	return f.countResult, f.countErr
}

func (f *fakeStore) ListOperators(_ context.Context) ([]*model.Operator, error) {
	return f.operatorsResult, f.operatorsErr
}

func (f *fakeStore) UpdateOperatorPassword(_ context.Context, id int64, passwordHash string) error {
	f.gotPasswordID = id
	f.gotPasswordHash = passwordHash
	return f.updatePasswordErr
}

func (f *fakeStore) SetOperatorActive(_ context.Context, id int64, active bool) error {
	f.gotActiveID = id
	f.gotActiveFlag = active
	return f.setActiveErr
}

func (f *fakeStore) CreateSession(_ context.Context, s *model.Session) error {
	f.gotSession = s
	return f.createSessionErr
}

func (f *fakeStore) GetSession(_ context.Context, token string) (*model.Session, error) {
	f.gotToken = token
	return f.getSessionResult, f.getSessionErr
}

func (f *fakeStore) DeleteSession(_ context.Context, token string) error {
	f.gotDeletedToken = token
	return f.deleteSessionErr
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

type fakeHasher struct {
	hashResult string
	hashErr    error
	gotHashed  string
	hashCalls  int

	verifyResult bool
	gotEncoded   string
	gotPlain     string
}

func (h *fakeHasher) Hash(plain string) (string, error) {
	h.hashCalls++
	h.gotHashed = plain
	return h.hashResult, h.hashErr
}

func (h *fakeHasher) Verify(encoded, plain string) bool {
	h.gotEncoded = encoded
	h.gotPlain = plain
	return h.verifyResult
}

func fixedNow() time.Time {
	return time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
}

const testSessionTTL = 24 * time.Hour

func newService(t *testing.T, st *fakeStore, gen *fakeGenerator) *Service {
	t.Helper()
	return newServiceWith(t, st, gen, &fakeHasher{})
}

func newServiceWith(t *testing.T, st *fakeStore, gen *fakeGenerator, hasher PasswordHasher) *Service {
	t.Helper()
	return New(st, gen, hasher, fixedNow, testSessionTTL)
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

func TestListTicketsSuccess(t *testing.T) {
	want := []*model.Ticket{{PublicToken: "a"}, {PublicToken: "b"}}
	st := &fakeStore{listResult: want}
	svc := newService(t, st, &fakeGenerator{})

	got, err := svc.ListTickets(context.Background())
	if err != nil {
		t.Fatalf("ListTickets returned error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0] != want[0] {
		t.Error("ListTickets should return the store result")
	}
}

func TestListTicketsStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{listErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.ListTickets(context.Background())
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestListCommentsSuccess(t *testing.T) {
	want := []*model.Comment{{ID: 1, Body: "ok"}}
	st := &fakeStore{commentsResult: want}
	svc := newService(t, st, &fakeGenerator{})

	got, err := svc.ListComments(context.Background(), 42)
	if err != nil {
		t.Fatalf("ListComments returned error: %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Error("ListComments should return the store result")
	}
	if st.gotCommentsTicketID != 42 {
		t.Errorf("store received ticket id %d, want 42", st.gotCommentsTicketID)
	}
}

func TestListCommentsStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{commentsErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.ListComments(context.Background(), 1)
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestUpdateTicketSuccess(t *testing.T) {
	stored := &model.Ticket{ID: 42, PublicToken: "tok", Title: "T", Status: model.StatusNew}
	st := &fakeStore{getResult: stored}
	svc := newService(t, st, &fakeGenerator{})

	ticket, err := svc.UpdateTicket(context.Background(), "tok", "Alice", model.StatusResolved, "  Corrigé  ")
	if err != nil {
		t.Fatalf("UpdateTicket returned error: %v", err)
	}

	if st.gotUpdateTicketID != 42 {
		t.Errorf("store received ticket id %d, want 42", st.gotUpdateTicketID)
	}
	if st.gotComment == nil {
		t.Fatal("store did not receive a comment")
	}
	if st.gotComment.Author != "Alice" {
		t.Errorf("Author = %q, want Alice", st.gotComment.Author)
	}
	if st.gotComment.Body != "Corrigé" {
		t.Errorf("Body = %q, want trimmed Corrigé", st.gotComment.Body)
	}
	if st.gotComment.OldStatus != model.StatusNew {
		t.Errorf("OldStatus = %q, want %q", st.gotComment.OldStatus, model.StatusNew)
	}
	if st.gotComment.NewStatus != model.StatusResolved {
		t.Errorf("NewStatus = %q, want %q", st.gotComment.NewStatus, model.StatusResolved)
	}
	if !st.gotComment.CreatedAt.Equal(fixedNow()) {
		t.Errorf("CreatedAt = %v, want %v", st.gotComment.CreatedAt, fixedNow())
	}
	if ticket.Status != model.StatusResolved {
		t.Errorf("returned status = %q, want %q", ticket.Status, model.StatusResolved)
	}
	if !ticket.UpdatedAt.Equal(fixedNow()) {
		t.Errorf("returned UpdatedAt = %v, want %v", ticket.UpdatedAt, fixedNow())
	}
}

func TestUpdateTicketGetError(t *testing.T) {
	st := &fakeStore{getErr: store.ErrNotFound}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", model.StatusResolved, "ok")
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestUpdateTicketInvalidStatus(t *testing.T) {
	st := &fakeStore{getResult: &model.Ticket{ID: 1, Status: model.StatusNew}}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", model.Status("bogus"), "ok")
	if !errors.Is(err, ErrInvalidStatus) {
		t.Errorf("error = %v, want ErrInvalidStatus", err)
	}
	if st.gotComment != nil {
		t.Error("store should not be called with an invalid status")
	}
}

func TestUpdateTicketEmptyComment(t *testing.T) {
	st := &fakeStore{getResult: &model.Ticket{ID: 1, Status: model.StatusNew}}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", model.StatusResolved, "   ")
	if !errors.Is(err, ErrCommentRequired) {
		t.Errorf("error = %v, want ErrCommentRequired", err)
	}
	if st.gotComment != nil {
		t.Error("store should not be called with an empty comment")
	}
}

func TestUpdateTicketStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{getResult: &model.Ticket{ID: 1, Status: model.StatusNew}, updateErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.UpdateTicket(context.Background(), "tok", "Alice", model.StatusResolved, "ok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginSuccess(t *testing.T) {
	operator := &model.Operator{ID: 7, Email: "op@example.org", PasswordHash: "hash", Active: true}
	st := &fakeStore{operatorByEmail: operator}
	gen := &fakeGenerator{token: "session-token"}
	hasher := &fakeHasher{verifyResult: true}
	svc := newServiceWith(t, st, gen, hasher)

	token, got, err := svc.Login(context.Background(), "  op@example.org  ", "secret")
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if token != "session-token" {
		t.Errorf("token = %q, want session-token", token)
	}
	if got != operator {
		t.Error("Login should return the authenticated operator")
	}
	if st.gotEmail != "op@example.org" {
		t.Errorf("store received email %q, want trimmed", st.gotEmail)
	}
	if hasher.gotEncoded != "hash" || hasher.gotPlain != "secret" {
		t.Errorf("hasher received %q / %q, want hash / secret", hasher.gotEncoded, hasher.gotPlain)
	}
	if st.gotSession == nil {
		t.Fatal("store did not receive a session")
	}
	if st.gotSession.OperatorID != 7 || st.gotSession.Token != "session-token" {
		t.Errorf("session = %+v, want operator 7 / token session-token", st.gotSession)
	}
	if !st.gotSession.ExpiresAt.Equal(fixedNow().Add(testSessionTTL)) {
		t.Errorf("ExpiresAt = %v, want %v", st.gotSession.ExpiresAt, fixedNow().Add(testSessionTTL))
	}
}

func TestLoginOperatorNotFound(t *testing.T) {
	st := &fakeStore{operatorByEmailErr: store.ErrNotFound}
	gen := &fakeGenerator{token: "unused"}
	svc := newServiceWith(t, st, gen, &fakeHasher{verifyResult: true})

	_, _, err := svc.Login(context.Background(), "missing@example.org", "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
	if gen.calls != 0 {
		t.Error("token should not be generated when the operator is unknown")
	}
}

func TestLoginStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByEmailErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	operator := &model.Operator{ID: 7, PasswordHash: "hash", Active: true}
	st := &fakeStore{operatorByEmail: operator}
	gen := &fakeGenerator{token: "unused"}
	svc := newServiceWith(t, st, gen, &fakeHasher{verifyResult: false})

	_, _, err := svc.Login(context.Background(), "op@example.org", "wrong")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
	if gen.calls != 0 {
		t.Error("session token should not be generated on bad credentials")
	}
	if st.gotSession != nil {
		t.Error("no session should be created on bad credentials")
	}
}

func TestLoginTokenError(t *testing.T) {
	wantErr := errors.New("no entropy")
	st := &fakeStore{operatorByEmail: &model.Operator{ID: 7, PasswordHash: "hash", Active: true}}
	gen := &fakeGenerator{err: wantErr}
	svc := newServiceWith(t, st, gen, &fakeHasher{verifyResult: true})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginCreateSessionError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByEmail: &model.Operator{ID: 7, PasswordHash: "hash", Active: true}, createSessionErr: wantErr}
	svc := newServiceWith(t, st, &fakeGenerator{token: "tok"}, &fakeHasher{verifyResult: true})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLogoutSuccess(t *testing.T) {
	st := &fakeStore{}
	svc := newService(t, st, &fakeGenerator{})

	if err := svc.Logout(context.Background(), "session-token"); err != nil {
		t.Fatalf("Logout returned error: %v", err)
	}
	if st.gotDeletedToken != "session-token" {
		t.Errorf("deleted token = %q, want session-token", st.gotDeletedToken)
	}
}

func TestLogoutEmptyToken(t *testing.T) {
	st := &fakeStore{}
	svc := newService(t, st, &fakeGenerator{})

	err := svc.Logout(context.Background(), "")
	if !errors.Is(err, ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
	if st.gotDeletedToken != "" {
		t.Error("store should not be called for an empty token")
	}
}

func TestLogoutStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{deleteSessionErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	err := svc.Logout(context.Background(), "session-token")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestOperatorForSessionSuccess(t *testing.T) {
	operator := &model.Operator{ID: 7, Email: "op@example.org", Active: true}
	st := &fakeStore{
		getSessionResult: &model.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByID:     operator,
	}
	svc := newService(t, st, &fakeGenerator{})

	got, err := svc.OperatorForSession(context.Background(), "tok")
	if err != nil {
		t.Fatalf("OperatorForSession returned error: %v", err)
	}
	if got != operator {
		t.Error("OperatorForSession should return the session operator")
	}
	if st.gotOperatorID != 7 {
		t.Errorf("store received operator id %d, want 7", st.gotOperatorID)
	}
}

func TestOperatorForSessionEmptyToken(t *testing.T) {
	st := &fakeStore{}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "")
	if !errors.Is(err, ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestOperatorForSessionUnknown(t *testing.T) {
	st := &fakeStore{getSessionErr: store.ErrNotFound}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestOperatorForSessionStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{getSessionErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestOperatorForSessionExpired(t *testing.T) {
	st := &fakeStore{
		getSessionResult: &model.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow()},
	}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
	if st.gotDeletedToken != "tok" {
		t.Errorf("expired session should be deleted, got %q", st.gotDeletedToken)
	}
}

func TestOperatorForSessionExpiredDeleteError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{
		getSessionResult: &model.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow()},
		deleteSessionErr: wantErr,
	}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestOperatorForSessionOperatorNotFound(t *testing.T) {
	st := &fakeStore{
		getSessionResult: &model.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByIDErr:  store.ErrNotFound,
	}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestOperatorForSessionOperatorStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{
		getSessionResult: &model.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByIDErr:  wantErr,
	}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginInactiveOperator(t *testing.T) {
	st := &fakeStore{operatorByEmail: &model.Operator{ID: 7, PasswordHash: "hash", Active: false}}
	gen := &fakeGenerator{token: "unused"}
	svc := newServiceWith(t, st, gen, &fakeHasher{verifyResult: true})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
	if gen.calls != 0 {
		t.Error("no session should be created for an inactive operator")
	}
}

func TestOperatorForSessionInactiveOperator(t *testing.T) {
	st := &fakeStore{
		getSessionResult: &model.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByID:     &model.Operator{ID: 7, Active: false},
	}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestChangePasswordSuccess(t *testing.T) {
	st := &fakeStore{operatorByID: &model.Operator{ID: 7, PasswordHash: "oldhash"}}
	hasher := &fakeHasher{verifyResult: true, hashResult: "newhash"}
	svc := newServiceWith(t, st, &fakeGenerator{}, hasher)

	// Exactement MinPasswordLength caractères : la borne basse est acceptée.
	if err := svc.ChangePassword(context.Background(), 7, "current", "12345678"); err != nil {
		t.Fatalf("ChangePassword returned error: %v", err)
	}
	if hasher.gotEncoded != "oldhash" || hasher.gotPlain != "current" {
		t.Errorf("verify received %q / %q, want oldhash / current", hasher.gotEncoded, hasher.gotPlain)
	}
	if hasher.gotHashed != "12345678" {
		t.Errorf("hash received %q, want 12345678", hasher.gotHashed)
	}
	if st.gotPasswordID != 7 || st.gotPasswordHash != "newhash" {
		t.Errorf("store received id %d hash %q, want 7 / newhash", st.gotPasswordID, st.gotPasswordHash)
	}
}

func TestChangePasswordGetError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByIDErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	err := svc.ChangePassword(context.Background(), 7, "current", "newpassword")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestChangePasswordWrongCurrent(t *testing.T) {
	st := &fakeStore{operatorByID: &model.Operator{ID: 7, PasswordHash: "oldhash"}}
	svc := newServiceWith(t, st, &fakeGenerator{}, &fakeHasher{verifyResult: false})

	err := svc.ChangePassword(context.Background(), 7, "wrong", "newpassword")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
	if st.gotPasswordID != 0 {
		t.Error("password should not be updated when the current one is wrong")
	}
}

func TestChangePasswordTooShort(t *testing.T) {
	st := &fakeStore{operatorByID: &model.Operator{ID: 7, PasswordHash: "oldhash"}}
	hasher := &fakeHasher{verifyResult: true, hashResult: "unused"}
	svc := newServiceWith(t, st, &fakeGenerator{}, hasher)

	err := svc.ChangePassword(context.Background(), 7, "current", "short")
	if !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("error = %v, want ErrPasswordTooShort", err)
	}
	if hasher.hashCalls != 0 {
		t.Error("the new password should not be hashed when it is too short")
	}
}

func TestChangePasswordHashError(t *testing.T) {
	wantErr := errors.New("no entropy")
	st := &fakeStore{operatorByID: &model.Operator{ID: 7, PasswordHash: "oldhash"}}
	hasher := &fakeHasher{verifyResult: true, hashErr: wantErr}
	svc := newServiceWith(t, st, &fakeGenerator{}, hasher)

	err := svc.ChangePassword(context.Background(), 7, "current", "newpassword")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestChangePasswordStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByID: &model.Operator{ID: 7, PasswordHash: "oldhash"}, updatePasswordErr: wantErr}
	hasher := &fakeHasher{verifyResult: true, hashResult: "newhash"}
	svc := newServiceWith(t, st, &fakeGenerator{}, hasher)

	err := svc.ChangePassword(context.Background(), 7, "current", "newpassword")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestListOperatorsSuccess(t *testing.T) {
	want := []*model.Operator{{ID: 1}, {ID: 2}}
	st := &fakeStore{operatorsResult: want}
	svc := newService(t, st, &fakeGenerator{})

	got, err := svc.ListOperators(context.Background())
	if err != nil {
		t.Fatalf("ListOperators returned error: %v", err)
	}
	if len(got) != 2 || got[0] != want[0] {
		t.Error("ListOperators should return the store result")
	}
}

func TestListOperatorsStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorsErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, err := svc.ListOperators(context.Background())
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestSetOperatorActiveDeactivateOther(t *testing.T) {
	st := &fakeStore{operatorByID: &model.Operator{ID: 5, Active: true}}
	svc := newService(t, st, &fakeGenerator{})

	if err := svc.SetOperatorActive(context.Background(), 1, 5, false); err != nil {
		t.Fatalf("SetOperatorActive returned error: %v", err)
	}
	if st.gotActiveID != 5 || st.gotActiveFlag {
		t.Errorf("store received id %d active %v, want 5 / false", st.gotActiveID, st.gotActiveFlag)
	}
}

func TestSetOperatorActiveActivate(t *testing.T) {
	st := &fakeStore{operatorByID: &model.Operator{ID: 5, Active: false}}
	svc := newService(t, st, &fakeGenerator{})

	if err := svc.SetOperatorActive(context.Background(), 1, 5, true); err != nil {
		t.Fatalf("SetOperatorActive returned error: %v", err)
	}
	if st.gotActiveID != 5 || !st.gotActiveFlag {
		t.Errorf("store received id %d active %v, want 5 / true", st.gotActiveID, st.gotActiveFlag)
	}
}

func TestSetOperatorActiveSelfDeactivation(t *testing.T) {
	st := &fakeStore{}
	svc := newService(t, st, &fakeGenerator{})

	err := svc.SetOperatorActive(context.Background(), 5, 5, false)
	if !errors.Is(err, ErrSelfDeactivation) {
		t.Errorf("error = %v, want ErrSelfDeactivation", err)
	}
	if st.gotActiveID != 0 {
		t.Error("store should not be called when self-deactivating")
	}
}

func TestSetOperatorActiveNotFound(t *testing.T) {
	st := &fakeStore{operatorByIDErr: store.ErrNotFound}
	svc := newService(t, st, &fakeGenerator{})

	err := svc.SetOperatorActive(context.Background(), 1, 5, true)
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestSetOperatorActiveGetError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByIDErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	err := svc.SetOperatorActive(context.Background(), 1, 5, true)
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestSetOperatorActiveStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByID: &model.Operator{ID: 5}, setActiveErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	err := svc.SetOperatorActive(context.Background(), 1, 5, true)
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorSuccess(t *testing.T) {
	st := &fakeStore{operatorByEmailErr: store.ErrNotFound}
	gen := &fakeGenerator{token: "generated-password"}
	hasher := &fakeHasher{hashResult: "hashed"}
	svc := newServiceWith(t, st, gen, hasher)

	operator, password, err := svc.CreateOperator(context.Background(), model.NewOperator{
		Email:     "  ada@example.org  ",
		FirstName: "  Ada  ",
		LastName:  "  Lovelace  ",
	})
	if err != nil {
		t.Fatalf("CreateOperator returned error: %v", err)
	}
	if password != "generated-password" {
		t.Errorf("password = %q, want generated-password", password)
	}
	if operator.Active != true {
		t.Error("created operator should be active")
	}
	if operator.Email != "ada@example.org" || operator.FirstName != "Ada" || operator.LastName != "Lovelace" {
		t.Errorf("operator = %+v, want trimmed fields", operator)
	}
	if operator.PasswordHash != "hashed" {
		t.Errorf("PasswordHash = %q, want hashed", operator.PasswordHash)
	}
	if !operator.CreatedAt.Equal(fixedNow()) {
		t.Errorf("CreatedAt = %v, want %v", operator.CreatedAt, fixedNow())
	}
	if st.createdOperator != operator {
		t.Error("store should receive the created operator")
	}
	if hasher.gotHashed != "generated-password" {
		t.Errorf("hasher received %q, want generated-password", hasher.gotHashed)
	}
}

func TestCreateOperatorEmailRequired(t *testing.T) {
	st := &fakeStore{}
	gen := &fakeGenerator{token: "unused"}
	svc := newServiceWith(t, st, gen, &fakeHasher{})

	_, _, err := svc.CreateOperator(context.Background(), model.NewOperator{Email: "   "})
	if !errors.Is(err, ErrEmailRequired) {
		t.Errorf("error = %v, want ErrEmailRequired", err)
	}
	if gen.calls != 0 {
		t.Error("no password should be generated without an email")
	}
}

func TestCreateOperatorEmailTaken(t *testing.T) {
	st := &fakeStore{operatorByEmail: &model.Operator{ID: 1, Email: "ada@example.org"}}
	svc := newService(t, st, &fakeGenerator{})

	_, _, err := svc.CreateOperator(context.Background(), model.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, ErrEmailTaken) {
		t.Errorf("error = %v, want ErrEmailTaken", err)
	}
}

func TestCreateOperatorLookupError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByEmailErr: wantErr}
	svc := newService(t, st, &fakeGenerator{})

	_, _, err := svc.CreateOperator(context.Background(), model.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorTokenError(t *testing.T) {
	wantErr := errors.New("no entropy")
	st := &fakeStore{operatorByEmailErr: store.ErrNotFound}
	gen := &fakeGenerator{err: wantErr}
	svc := newServiceWith(t, st, gen, &fakeHasher{})

	_, _, err := svc.CreateOperator(context.Background(), model.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorHashError(t *testing.T) {
	wantErr := errors.New("no entropy")
	st := &fakeStore{operatorByEmailErr: store.ErrNotFound}
	hasher := &fakeHasher{hashErr: wantErr}
	svc := newServiceWith(t, st, &fakeGenerator{token: "pw"}, hasher)

	_, _, err := svc.CreateOperator(context.Background(), model.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorStoreError(t *testing.T) {
	wantErr := errors.New("db down")
	st := &fakeStore{operatorByEmailErr: store.ErrNotFound, createOperatorErr: wantErr}
	hasher := &fakeHasher{hashResult: "hashed"}
	svc := newServiceWith(t, st, &fakeGenerator{token: "pw"}, hasher)

	_, _, err := svc.CreateOperator(context.Background(), model.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}
