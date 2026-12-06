package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

type fakeRepository struct {
	operatorByEmail    *models.Operator
	operatorByEmailErr error
	gotEmail           string

	authOperator *models.Operator
	authErr      error
	gotAuthEmail string
	gotAuthHash  string

	operatorByID    *models.Operator
	operatorByIDErr error
	gotOperatorID   int64

	getSessionResult *models.Session
	getSessionErr    error
	gotSessionToken  string

	createSessionErr error
	gotSession       *models.Session

	deleteSessionErr error
	gotDeletedToken  string
}

func (f *fakeRepository) GetOperatorByEmail(_ context.Context, email string) (*models.Operator, error) {
	f.gotEmail = email
	return f.operatorByEmail, f.operatorByEmailErr
}

func (f *fakeRepository) AuthenticateOperator(_ context.Context, email, passwordHash string) (*models.Operator, error) {
	f.gotAuthEmail = email
	f.gotAuthHash = passwordHash
	return f.authOperator, f.authErr
}

func (f *fakeRepository) GetOperatorByID(_ context.Context, id int64) (*models.Operator, error) {
	f.gotOperatorID = id
	return f.operatorByID, f.operatorByIDErr
}

func (f *fakeRepository) GetSession(_ context.Context, token string) (*models.Session, error) {
	f.gotSessionToken = token
	return f.getSessionResult, f.getSessionErr
}

func (f *fakeRepository) CreateSession(_ context.Context, session *models.Session) error {
	f.gotSession = session
	return f.createSessionErr
}

func (f *fakeRepository) DeleteSession(_ context.Context, token string) error {
	f.gotDeletedToken = token
	return f.deleteSessionErr
}

func (f *fakeRepository) CreateOperator(_ context.Context, _ *models.Operator) error {
	return nil
}

func (f *fakeRepository) ListOperators(_ context.Context) ([]*models.Operator, error) {
	return nil, nil
}

func (f *fakeRepository) CountOperators(_ context.Context) (int, error) {
	return 0, nil
}

func (f *fakeRepository) UpdateOperatorPassword(_ context.Context, _ int64, _ string) error {
	return nil
}

func (f *fakeRepository) SetOperatorActive(_ context.Context, _ int64, _ bool) error {
	return nil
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

func newService(repo *fakeRepository, gen *fakeGenerator, hasher *fakeHasher) *Service {
	return New(repo, repo, gen, hasher, fixedNow, testSessionTTL)
}

func TestLoginSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7, Email: "op@example.org", PasswordHash: "hash", Active: true}
	repo := &fakeRepository{authOperator: operator}
	gen := &fakeGenerator{token: "session-token"}
	hasher := &fakeHasher{hashResult: "hashed-secret"}
	svc := newService(repo, gen, hasher)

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
	if hasher.gotHashed != "secret" {
		t.Errorf("hasher received %q, want secret", hasher.gotHashed)
	}
	if repo.gotAuthEmail != "op@example.org" {
		t.Errorf("repository received email %q, want trimmed", repo.gotAuthEmail)
	}
	if repo.gotAuthHash != "hashed-secret" {
		t.Errorf("repository received hash %q, want hashed-secret", repo.gotAuthHash)
	}
	if repo.gotSession == nil {
		t.Fatal("repository did not receive a session")
	}
	if repo.gotSession.OperatorID != 7 {
		t.Errorf("session operator = %d, want 7", repo.gotSession.OperatorID)
	}
	if !repo.gotSession.ExpiresAt.Equal(fixedNow().Add(testSessionTTL)) {
		t.Errorf("ExpiresAt = %v, want %v", repo.gotSession.ExpiresAt, fixedNow().Add(testSessionTTL))
	}
}

func TestLoginOperatorNotFound(t *testing.T) {
	repo := &fakeRepository{authErr: services.ErrNotFound}
	gen := &fakeGenerator{token: "unused"}
	svc := newService(repo, gen, &fakeHasher{hashResult: "h"})

	_, _, err := svc.Login(context.Background(), "missing@example.org", "secret")
	if !errors.Is(err, services.ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
	if gen.calls != 0 {
		t.Error("token should not be generated when the operator is unknown")
	}
}

func TestLoginStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{authErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginHashError(t *testing.T) {
	wantErr := errors.New("no entropy")
	repo := &fakeRepository{}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{hashErr: wantErr})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginTokenError(t *testing.T) {
	wantErr := errors.New("no entropy")
	repo := &fakeRepository{authOperator: &models.Operator{ID: 7, PasswordHash: "hash", Active: true}}
	gen := &fakeGenerator{err: wantErr}
	svc := newService(repo, gen, &fakeHasher{hashResult: "h"})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginCreateSessionError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{
		authOperator:     &models.Operator{ID: 7, PasswordHash: "hash", Active: true},
		createSessionErr: wantErr,
	}
	svc := newService(repo, &fakeGenerator{token: "tok"}, &fakeHasher{hashResult: "h"})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestLoginInactiveOperator(t *testing.T) {
	repo := &fakeRepository{authOperator: &models.Operator{ID: 7, PasswordHash: "hash", Active: false}}
	gen := &fakeGenerator{token: "unused"}
	svc := newService(repo, gen, &fakeHasher{hashResult: "h"})

	_, _, err := svc.Login(context.Background(), "op@example.org", "secret")
	if !errors.Is(err, services.ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
	if gen.calls != 0 {
		t.Error("session token should not be generated for an inactive operator")
	}
}

func TestLogoutSuccess(t *testing.T) {
	repo := &fakeRepository{}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	if err := svc.Logout(context.Background(), "session-token"); err != nil {
		t.Fatalf("Logout returned error: %v", err)
	}
	if repo.gotDeletedToken != "session-token" {
		t.Errorf("deleted token = %q, want session-token", repo.gotDeletedToken)
	}
}

func TestLogoutEmptyToken(t *testing.T) {
	repo := &fakeRepository{}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	err := svc.Logout(context.Background(), "")
	if !errors.Is(err, services.ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
	if repo.gotDeletedToken != "" {
		t.Error("repository should not be called for an empty token")
	}
}

func TestLogoutStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{deleteSessionErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	err := svc.Logout(context.Background(), "session-token")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestOperatorForSessionSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7, Email: "op@example.org", Active: true}
	repo := &fakeRepository{
		getSessionResult: &models.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByID:     operator,
	}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	got, err := svc.OperatorForSession(context.Background(), "tok")
	if err != nil {
		t.Fatalf("OperatorForSession returned error: %v", err)
	}
	if got != operator {
		t.Error("OperatorForSession should return the session operator")
	}
	if repo.gotOperatorID != 7 {
		t.Errorf("repository received operator id %d, want 7", repo.gotOperatorID)
	}
}

func TestOperatorForSessionEmptyToken(t *testing.T) {
	repo := &fakeRepository{}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "")
	if !errors.Is(err, services.ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestOperatorForSessionUnknown(t *testing.T) {
	repo := &fakeRepository{getSessionErr: services.ErrNotFound}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, services.ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestOperatorForSessionStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{getSessionErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestOperatorForSessionExpired(t *testing.T) {
	repo := &fakeRepository{
		getSessionResult: &models.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow()},
	}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, services.ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
	if repo.gotDeletedToken != "tok" {
		t.Errorf("expired session should be deleted, got %q", repo.gotDeletedToken)
	}
}

func TestOperatorForSessionExpiredDeleteError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{
		getSessionResult: &models.Session{Token: "tok", ExpiresAt: fixedNow()},
		deleteSessionErr: wantErr,
	}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestOperatorForSessionOperatorNotFound(t *testing.T) {
	repo := &fakeRepository{
		getSessionResult: &models.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByIDErr:  services.ErrNotFound,
	}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, services.ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}

func TestOperatorForSessionOperatorStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{
		getSessionResult: &models.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByIDErr:  wantErr,
	}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestOperatorForSessionInactiveOperator(t *testing.T) {
	repo := &fakeRepository{
		getSessionResult: &models.Session{Token: "tok", OperatorID: 7, ExpiresAt: fixedNow().Add(time.Hour)},
		operatorByID:     &models.Operator{ID: 7, Active: false},
	}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.OperatorForSession(context.Background(), "tok")
	if !errors.Is(err, services.ErrInvalidSession) {
		t.Errorf("error = %v, want ErrInvalidSession", err)
	}
}
