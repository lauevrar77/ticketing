package account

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
	changePasswordErr error
	gotOperatorID     int64
	gotCurrent        string
	gotNew            string
}

func (s *fakeService) ChangePassword(_ context.Context, operatorID int64, current, newPassword string) error {
	s.gotOperatorID = operatorID
	s.gotCurrent = current
	s.gotNew = newPassword
	return s.changePasswordErr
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

func TestPasswordFormSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7}
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(&fakeService{}, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	c.PasswordForm(recorder, withOperator(httptest.NewRequest(http.MethodGet, "/account/password", nil), operator))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != passwordTemplate {
		t.Errorf("template = %q, want %q", renderer.name, passwordTemplate)
	}
	data, ok := renderer.data.(*passwordData)
	if !ok {
		t.Fatalf("data type = %T, want *passwordData", renderer.data)
	}
	if data.Operator != operator {
		t.Error("Operator should be the context operator")
	}
}

func TestPasswordFormTokenError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{tokenErr: errors.New("no entropy")})
	recorder := httptest.NewRecorder()

	c.PasswordForm(recorder, httptest.NewRequest(http.MethodGet, "/account/password", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func passwordForm(current, newPassword, confirm string) *http.Request {
	form := url.Values{
		"current_password": {current},
		"new_password":     {newPassword},
		"confirm_password": {confirm},
	}
	request := httptest.NewRequest(http.MethodPost, "/account/password", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

func TestChangePasswordSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ChangePassword(recorder, withOperator(passwordForm("current", "newpassword", "newpassword"), operator))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/operators" {
		t.Errorf("Location = %q, want /operators", location)
	}
	if svc.gotOperatorID != 7 || svc.gotCurrent != "current" || svc.gotNew != "newpassword" {
		t.Errorf("service received %d / %q / %q", svc.gotOperatorID, svc.gotCurrent, svc.gotNew)
	}
}

func TestChangePasswordMismatch(t *testing.T) {
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(&fakeService{}, renderer, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ChangePassword(recorder, passwordForm("current", "newpassword", "different"))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	data, ok := renderer.data.(*passwordData)
	if !ok {
		t.Fatalf("data type = %T, want *passwordData", renderer.data)
	}
	if data.Error != "Les deux mots de passe ne correspondent pas." {
		t.Errorf("Error = %q", data.Error)
	}
}

func TestChangePasswordErrors(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		message string
		want    int
	}{
		{name: "invalid current", err: services.ErrInvalidCredentials, message: "Le mot de passe actuel est incorrect.", want: http.StatusBadRequest},
		{name: "too short", err: services.ErrPasswordTooShort, message: "Le nouveau mot de passe doit contenir au moins 8 caractères.", want: http.StatusBadRequest},
		{name: "internal", err: errors.New("db error"), want: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			renderer := &fakeRenderer{out: "form"}
			c := newTestController(&fakeService{changePasswordErr: tc.err}, renderer, &fakeCSRF{})
			recorder := httptest.NewRecorder()

			c.ChangePassword(recorder, passwordForm("current", "newpassword", "newpassword"))

			if recorder.Code != tc.want {
				t.Errorf("status = %d, want %d", recorder.Code, tc.want)
			}
			if tc.message == "" {
				return
			}
			data, ok := renderer.data.(*passwordData)
			if !ok {
				t.Fatalf("data type = %T, want *passwordData", renderer.data)
			}
			if data.Error != tc.message {
				t.Errorf("Error = %q, want %q", data.Error, tc.message)
			}
		})
	}
}

func TestChangePasswordParseFormError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	request := httptest.NewRequest(http.MethodPost, "/account/password", strings.NewReader("bad=%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	c.ChangePassword(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestChangePasswordCSRFFailure(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{validateErr: errors.New("invalid")})
	recorder := httptest.NewRecorder()

	c.ChangePassword(recorder, passwordForm("current", "newpassword", "newpassword"))

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}
