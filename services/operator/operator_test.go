package operator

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

	operatorByID    *models.Operator
	operatorByIDErr error
	gotOperatorID   int64

	operatorsResult []*models.Operator
	operatorsErr    error

	createdOperator   *models.Operator
	createOperatorErr error

	updatePasswordErr error
	gotPasswordID     int64
	gotPasswordHash   string

	setActiveErr error
	gotActiveID  int64
	gotActive    bool
}

func (f *fakeRepository) GetOperatorByEmail(_ context.Context, email string) (*models.Operator, error) {
	f.gotEmail = email
	return f.operatorByEmail, f.operatorByEmailErr
}

func (f *fakeRepository) AuthenticateOperator(_ context.Context, _, _ string) (*models.Operator, error) {
	return nil, nil
}

func (f *fakeRepository) GetOperatorByID(_ context.Context, id int64) (*models.Operator, error) {
	f.gotOperatorID = id
	return f.operatorByID, f.operatorByIDErr
}

func (f *fakeRepository) ListOperators(_ context.Context) ([]*models.Operator, error) {
	return f.operatorsResult, f.operatorsErr
}

func (f *fakeRepository) CreateOperator(_ context.Context, operator *models.Operator) error {
	f.createdOperator = operator
	return f.createOperatorErr
}

func (f *fakeRepository) UpdateOperatorPassword(_ context.Context, id int64, passwordHash string) error {
	f.gotPasswordID = id
	f.gotPasswordHash = passwordHash
	return f.updatePasswordErr
}

func (f *fakeRepository) SetOperatorActive(_ context.Context, id int64, active bool) error {
	f.gotActiveID = id
	f.gotActive = active
	return f.setActiveErr
}

func (f *fakeRepository) CountOperators(_ context.Context) (int, error) {
	return len(f.operatorsResult), f.operatorsErr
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

func newService(repo *fakeRepository, gen *fakeGenerator, hasher *fakeHasher) *Service {
	return New(repo, gen, hasher, fixedNow)
}

func TestChangePasswordSuccess(t *testing.T) {
	repo := &fakeRepository{operatorByID: &models.Operator{ID: 7, PasswordHash: "oldhash"}}
	hasher := &fakeHasher{verifyResult: true, hashResult: "newhash"}
	svc := newService(repo, &fakeGenerator{}, hasher)

	if err := svc.ChangePassword(context.Background(), 7, "current", "12345678"); err != nil {
		t.Fatalf("ChangePassword returned error: %v", err)
	}
	if hasher.gotEncoded != "oldhash" || hasher.gotPlain != "current" {
		t.Errorf("verify received %q / %q, want oldhash / current", hasher.gotEncoded, hasher.gotPlain)
	}
	if hasher.gotHashed != "12345678" {
		t.Errorf("hash received %q, want 12345678", hasher.gotHashed)
	}
	if repo.gotPasswordID != 7 || repo.gotPasswordHash != "newhash" {
		t.Errorf("repository received id %d hash %q, want 7 / newhash", repo.gotPasswordID, repo.gotPasswordHash)
	}
}

func TestChangePasswordGetError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{operatorByIDErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	err := svc.ChangePassword(context.Background(), 7, "current", "newpassword")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestChangePasswordWrongCurrent(t *testing.T) {
	repo := &fakeRepository{operatorByID: &models.Operator{ID: 7, PasswordHash: "oldhash"}}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{verifyResult: false})

	err := svc.ChangePassword(context.Background(), 7, "wrong", "newpassword")
	if !errors.Is(err, services.ErrInvalidCredentials) {
		t.Errorf("error = %v, want ErrInvalidCredentials", err)
	}
	if repo.gotPasswordID != 0 {
		t.Error("password should not be updated when the current password is wrong")
	}
}

func TestChangePasswordTooShort(t *testing.T) {
	repo := &fakeRepository{operatorByID: &models.Operator{ID: 7, PasswordHash: "oldhash"}}
	hasher := &fakeHasher{verifyResult: true, hashResult: "unused"}
	svc := newService(repo, &fakeGenerator{}, hasher)

	err := svc.ChangePassword(context.Background(), 7, "current", "short")
	if !errors.Is(err, services.ErrPasswordTooShort) {
		t.Errorf("error = %v, want ErrPasswordTooShort", err)
	}
	if hasher.hashCalls != 0 {
		t.Error("the new password should not be hashed when it is too short")
	}
}

func TestChangePasswordHashError(t *testing.T) {
	wantErr := errors.New("no entropy")
	repo := &fakeRepository{operatorByID: &models.Operator{ID: 7, PasswordHash: "oldhash"}}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{verifyResult: true, hashErr: wantErr})

	err := svc.ChangePassword(context.Background(), 7, "current", "newpassword")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestChangePasswordStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{
		operatorByID:      &models.Operator{ID: 7, PasswordHash: "oldhash"},
		updatePasswordErr: wantErr,
	}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{verifyResult: true, hashResult: "newhash"})

	err := svc.ChangePassword(context.Background(), 7, "current", "newpassword")
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestListOperatorsSuccess(t *testing.T) {
	want := []*models.Operator{{ID: 1}}
	repo := &fakeRepository{operatorsResult: want}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	got, err := svc.ListOperators(context.Background())
	if err != nil {
		t.Fatalf("ListOperators returned error: %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Error("ListOperators should return the repository result")
	}
}

func TestListOperatorsStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{operatorsErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, err := svc.ListOperators(context.Background())
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestSetOperatorActiveDeactivateOther(t *testing.T) {
	repo := &fakeRepository{operatorByID: &models.Operator{ID: 7}}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	if err := svc.SetOperatorActive(context.Background(), 1, 7, false); err != nil {
		t.Fatalf("SetOperatorActive returned error: %v", err)
	}
	if repo.gotActiveID != 7 || repo.gotActive {
		t.Errorf("repository received id %d active %v, want 7 / false", repo.gotActiveID, repo.gotActive)
	}
}

func TestSetOperatorActiveActivate(t *testing.T) {
	repo := &fakeRepository{operatorByID: &models.Operator{ID: 7}}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	if err := svc.SetOperatorActive(context.Background(), 1, 7, true); err != nil {
		t.Fatalf("SetOperatorActive returned error: %v", err)
	}
	if repo.gotActiveID != 7 || !repo.gotActive {
		t.Errorf("repository received id %d active %v, want 7 / true", repo.gotActiveID, repo.gotActive)
	}
}

func TestSetOperatorActiveSelfDeactivation(t *testing.T) {
	repo := &fakeRepository{}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	err := svc.SetOperatorActive(context.Background(), 7, 7, false)
	if !errors.Is(err, services.ErrSelfDeactivation) {
		t.Errorf("error = %v, want ErrSelfDeactivation", err)
	}
	if repo.gotActiveID != 0 {
		t.Error("repository should not be called on self deactivation")
	}
}

func TestSetOperatorActiveNotFound(t *testing.T) {
	repo := &fakeRepository{operatorByIDErr: services.ErrNotFound}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	err := svc.SetOperatorActive(context.Background(), 1, 7, true)
	if !errors.Is(err, services.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestSetOperatorActiveGetError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{operatorByIDErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	err := svc.SetOperatorActive(context.Background(), 1, 7, true)
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestSetOperatorActiveStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{operatorByID: &models.Operator{ID: 7}, setActiveErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	err := svc.SetOperatorActive(context.Background(), 1, 7, true)
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorSuccess(t *testing.T) {
	repo := &fakeRepository{operatorByEmailErr: services.ErrNotFound}
	gen := &fakeGenerator{token: "generated-password"}
	hasher := &fakeHasher{hashResult: "hashed"}
	svc := newService(repo, gen, hasher)

	operator, password, err := svc.CreateOperator(context.Background(), models.NewOperator{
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
	if !operator.Active {
		t.Error("created operator should be active")
	}
	if operator.Email != "ada@example.org" || operator.FirstName != "Ada" || operator.LastName != "Lovelace" {
		t.Errorf("operator fields not trimmed: %+v", operator)
	}
	if !operator.CreatedAt.Equal(fixedNow()) {
		t.Errorf("CreatedAt = %v, want %v", operator.CreatedAt, fixedNow())
	}
	if repo.createdOperator != operator {
		t.Error("repository did not receive the created operator")
	}
	if hasher.gotHashed != "generated-password" {
		t.Errorf("hasher received %q, want generated-password", hasher.gotHashed)
	}
}

func TestCreateOperatorEmailRequired(t *testing.T) {
	repo := &fakeRepository{}
	gen := &fakeGenerator{token: "unused"}
	svc := newService(repo, gen, &fakeHasher{})

	_, _, err := svc.CreateOperator(context.Background(), models.NewOperator{Email: "   "})
	if !errors.Is(err, services.ErrEmailRequired) {
		t.Errorf("error = %v, want ErrEmailRequired", err)
	}
	if gen.calls != 0 {
		t.Error("no password should be generated without an email")
	}
}

func TestCreateOperatorEmailTaken(t *testing.T) {
	repo := &fakeRepository{operatorByEmail: &models.Operator{ID: 1, Email: "ada@example.org"}}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, _, err := svc.CreateOperator(context.Background(), models.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, services.ErrEmailTaken) {
		t.Errorf("error = %v, want ErrEmailTaken", err)
	}
}

func TestCreateOperatorLookupError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{operatorByEmailErr: wantErr}
	svc := newService(repo, &fakeGenerator{}, &fakeHasher{})

	_, _, err := svc.CreateOperator(context.Background(), models.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorTokenError(t *testing.T) {
	wantErr := errors.New("no entropy")
	repo := &fakeRepository{operatorByEmailErr: services.ErrNotFound}
	svc := newService(repo, &fakeGenerator{err: wantErr}, &fakeHasher{})

	_, _, err := svc.CreateOperator(context.Background(), models.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorHashError(t *testing.T) {
	wantErr := errors.New("no entropy")
	repo := &fakeRepository{operatorByEmailErr: services.ErrNotFound}
	svc := newService(repo, &fakeGenerator{token: "pw"}, &fakeHasher{hashErr: wantErr})

	_, _, err := svc.CreateOperator(context.Background(), models.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateOperatorStoreError(t *testing.T) {
	wantErr := errors.New("db error")
	repo := &fakeRepository{operatorByEmailErr: services.ErrNotFound, createOperatorErr: wantErr}
	svc := newService(repo, &fakeGenerator{token: "pw"}, &fakeHasher{hashResult: "hashed"})

	_, _, err := svc.CreateOperator(context.Background(), models.NewOperator{Email: "ada@example.org"})
	if !errors.Is(err, wantErr) {
		t.Errorf("error = %v, want wrapped %v", err, wantErr)
	}
}
