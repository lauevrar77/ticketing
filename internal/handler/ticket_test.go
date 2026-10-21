package handler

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
	"testing/fstest"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/service"
	"osl.ifapme.be/internal/store"
)

type fakeService struct {
	createResult *model.Ticket
	createErr    error
	gotIn        model.NewTicket

	getResult *model.Ticket
	getErr    error
}

func (f *fakeService) Create(_ context.Context, in model.NewTicket) (*model.Ticket, error) {
	f.gotIn = in
	return f.createResult, f.createErr
}

func (f *fakeService) Get(_ context.Context, _ string) (*model.Ticket, error) {
	return f.getResult, f.getErr
}

type fakeRenderer struct {
	name string
	data any
	out  string
	err  error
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

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestHandler(svc Service, renderer Renderer, gen *stubGenerator) *Handler {
	return New(svc, renderer, NewCSRF(gen), testLogger())
}

func TestHomeRedirects(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.Home(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets/new" {
		t.Errorf("Location = %q, want /tickets/new", location)
	}
}

func TestNewTicketRendersForm(t *testing.T) {
	renderer := &fakeRenderer{out: "<form></form>"}
	h := newTestHandler(&fakeService{}, renderer, &stubGenerator{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	h.NewTicket(recorder, httptest.NewRequest(http.MethodGet, "/tickets/new", nil))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != newTicketTemplate {
		t.Errorf("template = %q, want %q", renderer.name, newTicketTemplate)
	}
	data, ok := renderer.data.(*newTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *newTicketData", renderer.data)
	}
	if data.CSRF != "csrf-token" {
		t.Errorf("CSRF = %q, want csrf-token", data.CSRF)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
}

func TestNewTicketTokenError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{err: errors.New("boom")})
	recorder := httptest.NewRecorder()

	h.NewTicket(recorder, httptest.NewRequest(http.MethodGet, "/tickets/new", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestCreateTicketParseFormError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	request := httptest.NewRequest(http.MethodPost, "/tickets", strings.NewReader("%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	h.CreateTicket(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestCreateTicketCSRFFailure(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	request := csrfRequest("", "abc", false)
	recorder := httptest.NewRecorder()

	h.CreateTicket(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func createForm(cookieValue, title, description string) *http.Request {
	form := url.Values{
		csrfFieldName: {cookieValue},
		"title":       {title},
		"description": {description},
	}
	request := httptest.NewRequest(http.MethodPost, "/tickets", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	return request
}

func TestCreateTicketSuccess(t *testing.T) {
	svc := &fakeService{createResult: &model.Ticket{PublicToken: "tok-123"}}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.CreateTicket(recorder, createForm("csrf", "Mon titre", "Ma description"))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets/tok-123" {
		t.Errorf("Location = %q, want /tickets/tok-123", location)
	}
	if svc.gotIn.Title != "Mon titre" {
		t.Errorf("service received title %q, want Mon titre", svc.gotIn.Title)
	}
	if svc.gotIn.Description != "Ma description" {
		t.Errorf("service received description %q, want Ma description", svc.gotIn.Description)
	}
}

func TestCreateTicketValidationErrorRerendersForm(t *testing.T) {
	svc := &fakeService{createErr: service.ErrTitleRequired}
	renderer := &fakeRenderer{out: "form"}
	h := newTestHandler(svc, renderer, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.CreateTicket(recorder, createForm("csrf", "", "Ma description"))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if renderer.name != newTicketTemplate {
		t.Errorf("template = %q, want %q", renderer.name, newTicketTemplate)
	}
	data, ok := renderer.data.(*newTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *newTicketData", renderer.data)
	}
	if data.Error != "Le titre est obligatoire." {
		t.Errorf("Error = %q, want title required message", data.Error)
	}
	if data.CSRF != "csrf" {
		t.Errorf("CSRF = %q, want csrf", data.CSRF)
	}
}

func TestCreateTicketValidationMessageForEachError(t *testing.T) {
	svc := &fakeService{}
	renderer := &fakeRenderer{}
	h := newTestHandler(svc, renderer, &stubGenerator{})

	cases := []struct {
		createErr error
		want      string
	}{
		{service.ErrTitleTooLong, "Le titre est trop long."},
		{service.ErrDescriptionRequired, "La description est obligatoire."},
	}

	for _, tc := range cases {
		svc.createErr = tc.createErr
		recorder := httptest.NewRecorder()
		h.CreateTicket(recorder, createForm("csrf", "t", "d"))

		data, ok := renderer.data.(*newTicketData)
		if !ok {
			t.Fatalf("data type = %T, want *newTicketData", renderer.data)
		}
		if data.Error != tc.want {
			t.Errorf("Error = %q, want %q", data.Error, tc.want)
		}
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
		}
	}
}

func TestCreateTicketInternalError(t *testing.T) {
	svc := &fakeService{createErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.CreateTicket(recorder, createForm("csrf", "t", "d"))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestShowTicketSuccess(t *testing.T) {
	svc := &fakeService{getResult: &model.Ticket{Title: "Titre", Status: model.StatusNew}}
	renderer := &fakeRenderer{out: "ticket"}
	h := newTestHandler(svc, renderer, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "http://example.com/tickets/tok", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.ShowTicket(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != showTicketTemplate {
		t.Errorf("template = %q, want %q", renderer.name, showTicketTemplate)
	}
	data, ok := renderer.data.(*showTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *showTicketData", renderer.data)
	}
	if data.PublicURL != "http://example.com/tickets/tok" {
		t.Errorf("PublicURL = %q, want http://example.com/tickets/tok", data.PublicURL)
	}
}

func TestShowTicketSecureURL(t *testing.T) {
	svc := &fakeService{getResult: &model.Ticket{Title: "T"}}
	renderer := &fakeRenderer{}
	h := newTestHandler(svc, renderer, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "https://secure.example/tickets/tok", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.ShowTicket(recorder, request)

	data, ok := renderer.data.(*showTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *showTicketData", renderer.data)
	}
	if data.PublicURL != "https://secure.example/tickets/tok" {
		t.Errorf("PublicURL = %q, want https scheme", data.PublicURL)
	}
}

func TestShowTicketNotFound(t *testing.T) {
	svc := &fakeService{getErr: store.ErrNotFound}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "/tickets/missing", nil)
	request.SetPathValue("token", "missing")
	recorder := httptest.NewRecorder()

	h.ShowTicket(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestShowTicketInternalError(t *testing.T) {
	svc := &fakeService{getErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "/tickets/tok", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.ShowTicket(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestRenderFailureReturnsInternalError(t *testing.T) {
	svc := &fakeService{getResult: &model.Ticket{Title: "T"}}
	h := newTestHandler(svc, &fakeRenderer{err: errors.New("template broken")}, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "/tickets/tok", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.ShowTicket(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestRoutes(t *testing.T) {
	fsys := fstest.MapFS{
		"static/app.js": &fstest.MapFile{Data: []byte("console.log('x')")},
	}
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	router := h.Routes(fsys)

	homeRecorder := httptest.NewRecorder()
	router.ServeHTTP(homeRecorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if homeRecorder.Code != http.StatusFound {
		t.Errorf("GET / status = %d, want %d", homeRecorder.Code, http.StatusFound)
	}

	staticRecorder := httptest.NewRecorder()
	router.ServeHTTP(staticRecorder, httptest.NewRequest(http.MethodGet, "/static/app.js", nil))
	if staticRecorder.Code != http.StatusOK {
		t.Errorf("GET /static/app.js status = %d, want %d", staticRecorder.Code, http.StatusOK)
	}
	if body := staticRecorder.Body.String(); body != "console.log('x')" {
		t.Errorf("static body = %q", body)
	}
}
