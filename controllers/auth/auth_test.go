package auth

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
	loginToken      string
	loginOperator   *models.Operator
	loginErr        error
	gotEmail        string
	gotPassword     string
	sessionOperator *models.Operator
	sessionErr      error
	gotSessionToken string
	logoutErr       error
	gotLogoutToken  string
}

func (s *fakeService) Login(_ context.Context, email, password string) (string, *models.Operator, error) {
	s.gotEmail = email
	s.gotPassword = password
	return s.loginToken, s.loginOperator, s.loginErr
}

func (s *fakeService) Logout(_ context.Context, token string) error {
	s.gotLogoutToken = token
	return s.logoutErr
}

func (s *fakeService) OperatorForSession(_ context.Context, token string) (*models.Operator, error) {
	s.gotSessionToken = token
	return s.sessionOperator, s.sessionErr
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

func TestLoginFormRendersWhenLoggedOut(t *testing.T) {
	svc := &fakeService{sessionErr: services.ErrInvalidSession}
	renderer := &fakeRenderer{out: "login"}
	c := newTestController(svc, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	c.LoginForm(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != loginTemplate {
		t.Errorf("template = %q, want %q", renderer.name, loginTemplate)
	}
	data, ok := renderer.data.(*loginData)
	if !ok {
		t.Fatalf("data type = %T, want *loginData", renderer.data)
	}
	if data.CSRF != "csrf-token" {
		t.Errorf("CSRF = %q, want csrf-token", data.CSRF)
	}
}

func TestLoginFormRedirectsWhenLoggedIn(t *testing.T) {
	svc := &fakeService{sessionOperator: &models.Operator{ID: 1}}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.LoginForm(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))

	if recorder.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets" {
		t.Errorf("Location = %q, want /tickets", location)
	}
}

func TestLoginFormTokenError(t *testing.T) {
	svc := &fakeService{sessionErr: services.ErrInvalidSession}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{tokenErr: errors.New("no entropy")})
	recorder := httptest.NewRecorder()

	c.LoginForm(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func loginRequest() *http.Request {
	form := url.Values{
		"email":    {"op@example.org"},
		"password": {"secret"},
	}
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

func TestLoginSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{loginToken: "session-token", loginOperator: operator}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.Login(recorder, loginRequest())

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets" {
		t.Errorf("Location = %q, want /tickets", location)
	}
	if svc.gotEmail != "op@example.org" || svc.gotPassword != "secret" {
		t.Errorf("service received %q / %q", svc.gotEmail, svc.gotPassword)
	}
	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}
	if cookies[0].Name != sessionCookieName || cookies[0].Value != "session-token" {
		t.Errorf("cookie = %v, want session token", cookies[0])
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	svc := &fakeService{loginErr: services.ErrInvalidCredentials}
	renderer := &fakeRenderer{out: "login"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.Login(recorder, loginRequest())

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
	data, ok := renderer.data.(*loginData)
	if !ok {
		t.Fatalf("data type = %T, want *loginData", renderer.data)
	}
	if data.Error != "Email ou mot de passe incorrect." {
		t.Errorf("Error = %q, want credentials message", data.Error)
	}
	if data.CSRF != "csrf" {
		t.Errorf("CSRF = %q, want csrf", data.CSRF)
	}
}

func TestLoginParseFormError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("bad=%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	c.Login(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestLoginCSRFFailure(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{validateErr: errors.New("invalid")})
	recorder := httptest.NewRecorder()

	c.Login(recorder, loginRequest())

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestLoginServiceError(t *testing.T) {
	c := newTestController(&fakeService{loginErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.Login(recorder, loginRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func logoutRequest() *http.Request {
	request := httptest.NewRequest(http.MethodPost, "/logout", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	return request
}

func TestLogoutSuccess(t *testing.T) {
	svc := &fakeService{}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.Logout(recorder, logoutRequest())

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/login" {
		t.Errorf("Location = %q, want /login", location)
	}
	if svc.gotLogoutToken != "session-token" {
		t.Errorf("logout token = %q, want session-token", svc.gotLogoutToken)
	}
	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge != -1 {
		t.Errorf("cookies = %v, want cleared session cookie", cookies)
	}
}

func TestLogoutCSRFFailure(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{validateErr: errors.New("invalid")})
	recorder := httptest.NewRecorder()

	c.Logout(recorder, logoutRequest())

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestLogoutServiceError(t *testing.T) {
	c := newTestController(&fakeService{logoutErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.Logout(recorder, logoutRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestRequireOperatorRedirectsWhenInvalid(t *testing.T) {
	svc := &fakeService{sessionErr: services.ErrInvalidSession}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	called := false

	recorder := httptest.NewRecorder()
	c.RequireOperator(func(http.ResponseWriter, *http.Request) { called = true })(
		recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil),
	)

	if called {
		t.Error("next should not run without a valid session")
	}
	if recorder.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if location := recorder.Header().Get("Location"); location != "/login" {
		t.Errorf("Location = %q, want /login", location)
	}
}

func TestRequireOperatorPassesOperator(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{sessionOperator: operator}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})

	var got *models.Operator
	handler := c.RequireOperator(func(_ http.ResponseWriter, r *http.Request) {
		got = controllers.OperatorFrom(r.Context())
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/tickets", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	handler(recorder, request)

	if got != operator {
		t.Errorf("operator = %v, want the session operator", got)
	}
	if svc.gotSessionToken != "session-token" {
		t.Errorf("session token = %q, want session-token", svc.gotSessionToken)
	}
}

func TestRequireOperatorInternalError(t *testing.T) {
	svc := &fakeService{sessionErr: errors.New("db error")}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})

	recorder := httptest.NewRecorder()
	c.RequireOperator(func(http.ResponseWriter, *http.Request) {})(
		recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil),
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestSessionToken(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "abc"})
	if got := sessionToken(request); got != "abc" {
		t.Errorf("sessionToken = %q, want abc", got)
	}

	if got := sessionToken(httptest.NewRequest(http.MethodGet, "/", nil)); got != "" {
		t.Errorf("sessionToken = %q, want empty", got)
	}
}

func TestSessionCookie(t *testing.T) {
	cookie := sessionCookie("token")
	if cookie.Name != sessionCookieName || cookie.Value != "token" {
		t.Errorf("cookie = %v, want session token", cookie)
	}
	if cookie.HttpOnly {
		t.Error("session cookie must not be HttpOnly (intentional stored XSS lab)")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", cookie.SameSite)
	}

	cleared := clearSessionCookie()
	if cleared.Value != "" || cleared.MaxAge != -1 {
		t.Errorf("cleared cookie = %v, want empty with MaxAge -1", cleared)
	}
}
