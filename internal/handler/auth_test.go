package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/service"
)

// withOperator place un opérateur dans le contexte de la requête, comme le fait
// le middleware requireOperator.
func withOperator(r *http.Request, operator *model.Operator) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), operatorContextKey, operator))
}

func TestLoginFormRendersWhenLoggedOut(t *testing.T) {
	svc := &fakeService{sessionErr: service.ErrInvalidSession}
	renderer := &fakeRenderer{out: "login"}
	h := newTestHandler(svc, renderer, &stubGenerator{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	h.LoginForm(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))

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
	svc := &fakeService{sessionOperator: &model.Operator{ID: 1}}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.LoginForm(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))

	if recorder.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets" {
		t.Errorf("Location = %q, want /tickets", location)
	}
}

func TestLoginFormTokenError(t *testing.T) {
	svc := &fakeService{sessionErr: service.ErrInvalidSession}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{err: errors.New("boom")})
	recorder := httptest.NewRecorder()

	h.LoginForm(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func loginRequest(cookieValue, email, password string) *http.Request {
	form := url.Values{
		csrfFieldName: {cookieValue},
		"email":       {email},
		"password":    {password},
	}
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	return request
}

func TestLoginSuccess(t *testing.T) {
	operator := &model.Operator{ID: 3, Email: "op@example.org"}
	svc := &fakeService{loginToken: "session-token", loginOperator: operator}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.Login(recorder, loginRequest("csrf", "op@example.org", "secret"))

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
		t.Fatalf("cookies set = %d, want 1", len(cookies))
	}
	if cookies[0].Name != sessionCookieName || cookies[0].Value != "session-token" {
		t.Errorf("cookie = %v, want session_token=session-token", cookies[0])
	}
	if !cookies[0].HttpOnly {
		t.Error("session cookie should be HttpOnly")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	svc := &fakeService{loginErr: service.ErrInvalidCredentials}
	renderer := &fakeRenderer{out: "login"}
	h := newTestHandler(svc, renderer, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.Login(recorder, loginRequest("csrf", "op@example.org", "wrong"))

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
	if data.Email != "op@example.org" {
		t.Errorf("Email = %q, want preserved input", data.Email)
	}
}

func TestLoginInternalError(t *testing.T) {
	svc := &fakeService{loginErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.Login(recorder, loginRequest("csrf", "op@example.org", "secret"))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestLoginParseFormError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	h.Login(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestLoginCSRFFailure(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})

	// Le formulaire porte un jeton sans cookie correspondant.
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("csrf_token=other"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf"})
	recorder := httptest.NewRecorder()

	h.Login(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func logoutRequest(cookieValue, sessionValue string) *http.Request {
	form := url.Values{csrfFieldName: {cookieValue}}
	request := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	if sessionValue != "" {
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sessionValue})
	}
	return request
}

func TestLogoutSuccess(t *testing.T) {
	svc := &fakeService{}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.Logout(recorder, logoutRequest("csrf", "session-token"))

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
	if len(cookies) != 1 {
		t.Fatalf("cookies set = %d, want 1", len(cookies))
	}
	if cookies[0].Name != sessionCookieName || cookies[0].MaxAge != -1 {
		t.Errorf("cookie = %v, want cleared session cookie", cookies[0])
	}
}

func TestLogoutCSRFFailure(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})

	request := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader("csrf_token=other"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf"})
	recorder := httptest.NewRecorder()

	h.Logout(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestLogoutServiceError(t *testing.T) {
	svc := &fakeService{logoutErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.Logout(recorder, logoutRequest("csrf", "session-token"))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestRequireOperatorRedirectsWhenInvalid(t *testing.T) {
	svc := &fakeService{sessionErr: service.ErrInvalidSession}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	called := false
	next := func(http.ResponseWriter, *http.Request) { called = true }

	recorder := httptest.NewRecorder()
	h.requireOperator(next)(recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil))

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
	operator := &model.Operator{ID: 5}
	svc := &fakeService{sessionOperator: operator}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	var got *model.Operator
	next := func(_ http.ResponseWriter, r *http.Request) { got = operatorFrom(r) }

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/tickets", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "session-token"})
	h.requireOperator(next)(recorder, request)

	if got != operator {
		t.Errorf("operator = %v, want the session operator", got)
	}
	if svc.gotSessionToken != "session-token" {
		t.Errorf("session token = %q, want session-token", svc.gotSessionToken)
	}
}

func TestRequireOperatorInternalError(t *testing.T) {
	svc := &fakeService{sessionErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.requireOperator(func(http.ResponseWriter, *http.Request) {})(recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestRoutesGuardsOperatorPages(t *testing.T) {
	fsys := fstest.MapFS{
		"static/app.js": &fstest.MapFile{Data: []byte("console.log('x')")},
	}
	svc := &fakeService{sessionErr: service.ErrInvalidSession}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	router := h.Routes(fsys)

	for _, path := range []string{"/tickets", "/tickets/tok/edit"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusFound {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusFound)
		}
		if location := recorder.Header().Get("Location"); location != "/login" {
			t.Errorf("GET %s Location = %q, want /login", path, location)
		}
	}
}

func TestOperatorName(t *testing.T) {
	operator := &model.Operator{FirstName: "Ada", LastName: "Lovelace"}
	request := withOperator(httptest.NewRequest(http.MethodGet, "/", nil), operator)
	if got := operatorName(request); got != "Ada Lovelace" {
		t.Errorf("operatorName = %q, want Ada Lovelace", got)
	}

	if got := operatorName(httptest.NewRequest(http.MethodGet, "/", nil)); got != "" {
		t.Errorf("operatorName = %q, want empty when no operator", got)
	}
}

func TestOperatorFromWithoutValue(t *testing.T) {
	if got := operatorFrom(httptest.NewRequest(http.MethodGet, "/", nil)); got != nil {
		t.Errorf("operatorFrom = %v, want nil", got)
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
