package security

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type stubGenerator struct {
	token string
	err   error
	calls int
}

func (g *stubGenerator) Token() (string, error) {
	g.calls++
	return g.token, g.err
}

func TestCSRFTokenGeneratesAndSetsCookie(t *testing.T) {
	gen := &stubGenerator{token: "new-token"}
	csrf := NewCSRF(gen)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/tickets/new", nil)

	token, err := csrf.Token(recorder, request)
	if err != nil {
		t.Fatalf("Token returned error: %v", err)
	}
	if token != "new-token" {
		t.Errorf("token = %q, want new-token", token)
	}
	if gen.calls != 1 {
		t.Errorf("generator calls = %d, want 1", gen.calls)
	}

	cookies := recorder.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies set = %d, want 1", len(cookies))
	}
	if cookies[0].Name != csrfCookieName || cookies[0].Value != "new-token" {
		t.Errorf("cookie = %v, want csrf_token=new-token", cookies[0])
	}
	if !cookies[0].HttpOnly {
		t.Error("csrf cookie should be HttpOnly")
	}
}

func TestCSRFTokenReusesExistingCookie(t *testing.T) {
	gen := &stubGenerator{token: "should-not-be-used"}
	csrf := NewCSRF(gen)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/tickets/new", nil)
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "existing"})

	token, err := csrf.Token(recorder, request)
	if err != nil {
		t.Fatalf("Token returned error: %v", err)
	}
	if token != "existing" {
		t.Errorf("token = %q, want existing", token)
	}
	if gen.calls != 0 {
		t.Errorf("generator calls = %d, want 0", gen.calls)
	}
}

func TestCSRFTokenRegeneratesWhenCookieEmpty(t *testing.T) {
	gen := &stubGenerator{token: "fresh"}
	csrf := NewCSRF(gen)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/tickets/new", nil)
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: ""})

	token, err := csrf.Token(recorder, request)
	if err != nil {
		t.Fatalf("Token returned error: %v", err)
	}
	if token != "fresh" {
		t.Errorf("token = %q, want fresh", token)
	}
	if gen.calls != 1 {
		t.Errorf("generator calls = %d, want 1", gen.calls)
	}
}

func TestCSRFTokenGeneratorError(t *testing.T) {
	gen := &stubGenerator{err: errors.New("no entropy")}
	csrf := NewCSRF(gen)

	_, err := csrf.Token(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if err == nil {
		t.Fatal("Token should fail when the generator fails")
	}
}

func TestCSRFValue(t *testing.T) {
	csrf := NewCSRF(&stubGenerator{})

	withCookie := httptest.NewRequest(http.MethodGet, "/", nil)
	withCookie.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "abc"})
	if got := csrf.Value(withCookie); got != "abc" {
		t.Errorf("Value = %q, want abc", got)
	}

	withoutCookie := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := csrf.Value(withoutCookie); got != "" {
		t.Errorf("Value = %q, want empty", got)
	}
}

func csrfRequest(cookieValue, formValue string, addCookie bool) *http.Request {
	form := url.Values{csrfFieldName: {formValue}}
	request := httptest.NewRequest(http.MethodPost, "/tickets", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if addCookie {
		request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	}
	return request
}

func TestCSRFValidate(t *testing.T) {
	csrf := NewCSRF(&stubGenerator{token: "gen"})

	tests := []struct {
		name    string
		request *http.Request
		wantErr bool
	}{
		{name: "matching token", request: csrfRequest("abc", "abc", true), wantErr: false},
		{name: "no cookie", request: csrfRequest("", "abc", false), wantErr: true},
		{name: "empty cookie value", request: csrfRequest("", "abc", true), wantErr: true},
		{name: "missing form value", request: csrfRequest("abc", "", true), wantErr: true},
		{name: "mismatch", request: csrfRequest("abc", "xyz", true), wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := csrf.Validate(tc.request)
			if tc.wantErr && !errors.Is(err, ErrCSRF) {
				t.Errorf("error = %v, want ErrCSRF", err)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("error = %v, want nil", err)
			}
		})
	}
}
