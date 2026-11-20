package operator

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"osl.ifapme.be/controllers"
	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

type fakeService struct {
	operatorsResult []*models.Operator
	operatorsErr    error

	createOperatorResult   *models.Operator
	createOperatorPassword string
	createOperatorErr      error
	gotNewOperator         models.NewOperator

	setActiveErr error
	gotActorID   int64
	gotTargetID  int64
	gotActive    bool
}

func (s *fakeService) ListOperators(_ context.Context) ([]*models.Operator, error) {
	return s.operatorsResult, s.operatorsErr
}

func (s *fakeService) CreateOperator(_ context.Context, in models.NewOperator) (*models.Operator, string, error) {
	s.gotNewOperator = in
	return s.createOperatorResult, s.createOperatorPassword, s.createOperatorErr
}

func (s *fakeService) SetOperatorActive(_ context.Context, actorID, targetID int64, active bool) error {
	s.gotActorID = actorID
	s.gotTargetID = targetID
	s.gotActive = active
	return s.setActiveErr
}

type fakeRenderer struct {
	out  string
	err  error
	name string
	data any
}

func (r *fakeRenderer) Render(w io.Writer, name string, data any) error {
	r.name = name
	r.data = data
	if r.err != nil {
		return r.err
	}
	_, _ = io.WriteString(w, r.out)
	return nil
}

type fakeCSRF struct {
	token       string
	tokenErr    error
	value       string
	validateErr error
}

func (c *fakeCSRF) Token(http.ResponseWriter, *http.Request) (string, error) {
	return c.token, c.tokenErr
}

func (c *fakeCSRF) Value(*http.Request) string { return c.value }

func (c *fakeCSRF) Validate(*http.Request) error { return c.validateErr }

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestController(svc Service, renderer *fakeRenderer, csrf *fakeCSRF) *Controller {
	return New(controllers.New(renderer, csrf, testLogger()), svc)
}

func withOperator(r *http.Request, operator *models.Operator) *http.Request {
	return r.WithContext(controllers.WithOperator(r.Context(), operator))
}

func TestListOperatorsSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{operatorsResult: []*models.Operator{{ID: 1}}}
	renderer := &fakeRenderer{out: "list"}
	c := newTestController(svc, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	c.ListOperators(recorder, withOperator(httptest.NewRequest(http.MethodGet, "/operators", nil), operator))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != listOperatorsTemplate {
		t.Errorf("template = %q, want %q", renderer.name, listOperatorsTemplate)
	}
	data, ok := renderer.data.(*listOperatorsData)
	if !ok {
		t.Fatalf("data type = %T, want *listOperatorsData", renderer.data)
	}
	if data.Operator != operator {
		t.Error("Operator should be the context operator")
	}
	if data.CSRF != "csrf-token" {
		t.Errorf("CSRF = %q, want csrf-token", data.CSRF)
	}
}

func TestListOperatorsTokenError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{tokenErr: errors.New("no entropy")})
	recorder := httptest.NewRecorder()

	c.ListOperators(recorder, httptest.NewRequest(http.MethodGet, "/operators", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestListOperatorsServiceError(t *testing.T) {
	c := newTestController(&fakeService{operatorsErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ListOperators(recorder, httptest.NewRequest(http.MethodGet, "/operators", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestNewOperatorFormSuccess(t *testing.T) {
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(&fakeService{}, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	c.NewOperator(recorder, httptest.NewRequest(http.MethodGet, "/operators/new", nil))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != newOperatorTemplate {
		t.Errorf("template = %q, want %q", renderer.name, newOperatorTemplate)
	}
}

func TestNewOperatorTokenError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{tokenErr: errors.New("no entropy")})
	recorder := httptest.NewRecorder()

	c.NewOperator(recorder, httptest.NewRequest(http.MethodGet, "/operators/new", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func newOperatorForm() *http.Request {
	form := url.Values{
		"email":      {"ada@example.org"},
		"first_name": {"Ada"},
		"last_name":  {"Lovelace"},
	}
	request := httptest.NewRequest(http.MethodPost, "/operators", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

func TestCreateOperatorSuccess(t *testing.T) {
	svc := &fakeService{
		createOperatorResult:   &models.Operator{ID: 1},
		createOperatorPassword: "generated",
	}
	renderer := &fakeRenderer{out: "created"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.CreateOperator(recorder, newOperatorForm())

	if recorder.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if renderer.name != createdOperatorTemplate {
		t.Errorf("template = %q, want %q", renderer.name, createdOperatorTemplate)
	}
	data, ok := renderer.data.(*createdOperatorData)
	if !ok {
		t.Fatalf("data type = %T, want *createdOperatorData", renderer.data)
	}
	if data.Password != "generated" {
		t.Errorf("Password = %q, want generated", data.Password)
	}
	if svc.gotNewOperator.Email != "ada@example.org" {
		t.Errorf("service received %+v", svc.gotNewOperator)
	}
}

func TestCreateOperatorValidationError(t *testing.T) {
	svc := &fakeService{createOperatorErr: services.ErrEmailTaken}
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.CreateOperator(recorder, newOperatorForm())

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	data, ok := renderer.data.(*newOperatorData)
	if !ok {
		t.Fatalf("data type = %T, want *newOperatorData", renderer.data)
	}
	if data.Error != "Cet email est déjà utilisé." {
		t.Errorf("Error = %q", data.Error)
	}
}

func TestCreateOperatorParseFormError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	request := httptest.NewRequest(http.MethodPost, "/operators", strings.NewReader("bad=%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	c.CreateOperator(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestCreateOperatorCSRFFailure(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{validateErr: errors.New("invalid")})
	recorder := httptest.NewRecorder()

	c.CreateOperator(recorder, newOperatorForm())

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestCreateOperatorServiceError(t *testing.T) {
	c := newTestController(&fakeService{createOperatorErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.CreateOperator(recorder, newOperatorForm())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func activeRequest(id string) *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/operators/"+id+"/activate", nil)
	request.SetPathValue("id", id)
	return request
}

func TestActivateOperatorSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ActivateOperator(recorder, withOperator(activeRequest("1"), operator))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if svc.gotActorID != 7 || svc.gotTargetID != 1 || !svc.gotActive {
		t.Errorf("service received %d / %d / %v", svc.gotActorID, svc.gotTargetID, svc.gotActive)
	}
}

func TestDeactivateOperatorSuccess(t *testing.T) {
	svc := &fakeService{}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.DeactivateOperator(recorder, activeRequest("1"))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if svc.gotActive {
		t.Error("expected deactivation")
	}
}

func TestSetOperatorActiveBadID(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.DeactivateOperator(recorder, activeRequest("not-a-number"))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestSetOperatorActiveCSRFFailure(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{validateErr: errors.New("invalid")})
	recorder := httptest.NewRecorder()

	c.DeactivateOperator(recorder, activeRequest("1"))

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestSetOperatorActiveErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "self", err: services.ErrSelfDeactivation, want: http.StatusBadRequest},
		{name: "not found", err: services.ErrNotFound, want: http.StatusNotFound},
		{name: "internal", err: errors.New("db error"), want: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newTestController(&fakeService{setActiveErr: tc.err}, &fakeRenderer{}, &fakeCSRF{})
			recorder := httptest.NewRecorder()

			c.DeactivateOperator(recorder, activeRequest("1"))

			if recorder.Code != tc.want {
				t.Errorf("status = %d, want %d", recorder.Code, tc.want)
			}
		})
	}
}

func TestCreateOperatorEmailRequiredValidationError(t *testing.T) {
	svc := &fakeService{createOperatorErr: services.ErrEmailRequired}
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.CreateOperator(recorder, newOperatorForm())

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	data, ok := renderer.data.(*newOperatorData)
	if !ok {
		t.Fatalf("data type = %T, want *newOperatorData", renderer.data)
	}
	if data.Error != "L'email est obligatoire." {
		t.Errorf("Error = %q", data.Error)
	}
}
