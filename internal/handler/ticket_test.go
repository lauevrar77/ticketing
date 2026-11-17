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

	listResult []*model.Ticket
	listErr    error

	commentsResult []*model.Comment
	commentsErr    error

	updateResult *model.Ticket
	updateErr    error
	gotToken     string
	gotAuthor    string
	gotStatus    model.Status
	gotComment   string

	loginToken    string
	loginOperator *model.Operator
	loginErr      error
	gotEmail      string
	gotPassword   string

	logoutErr      error
	gotLogoutToken string

	sessionOperator *model.Operator
	sessionErr      error
	gotSessionToken string

	changePasswordErr  error
	gotPasswordID      int64
	gotCurrentPassword string
	gotNewPassword     string

	operatorsResult []*model.Operator
	operatorsErr    error

	setActiveErr error
	gotActorID   int64
	gotTargetID  int64
	gotActive    bool

	createOperatorResult   *model.Operator
	createOperatorPassword string
	createOperatorErr      error
	gotNewOperator         model.NewOperator
}

func (f *fakeService) Create(_ context.Context, in model.NewTicket) (*model.Ticket, error) {
	f.gotIn = in
	return f.createResult, f.createErr
}

func (f *fakeService) Get(_ context.Context, _ string) (*model.Ticket, error) {
	return f.getResult, f.getErr
}

func (f *fakeService) ListTickets(_ context.Context) ([]*model.Ticket, error) {
	return f.listResult, f.listErr
}

func (f *fakeService) ListComments(_ context.Context, _ int64) ([]*model.Comment, error) {
	return f.commentsResult, f.commentsErr
}

func (f *fakeService) UpdateTicket(_ context.Context, token, author string, status model.Status, comment string) (*model.Ticket, error) {
	f.gotToken = token
	f.gotAuthor = author
	f.gotStatus = status
	f.gotComment = comment
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	return f.updateResult, nil
}

func (f *fakeService) Login(_ context.Context, email, password string) (string, *model.Operator, error) {
	f.gotEmail = email
	f.gotPassword = password
	return f.loginToken, f.loginOperator, f.loginErr
}

func (f *fakeService) Logout(_ context.Context, token string) error {
	f.gotLogoutToken = token
	return f.logoutErr
}

func (f *fakeService) OperatorForSession(_ context.Context, token string) (*model.Operator, error) {
	f.gotSessionToken = token
	return f.sessionOperator, f.sessionErr
}

func (f *fakeService) ChangePassword(_ context.Context, operatorID int64, current, newPassword string) error {
	f.gotPasswordID = operatorID
	f.gotCurrentPassword = current
	f.gotNewPassword = newPassword
	return f.changePasswordErr
}

func (f *fakeService) ListOperators(_ context.Context) ([]*model.Operator, error) {
	return f.operatorsResult, f.operatorsErr
}

func (f *fakeService) SetOperatorActive(_ context.Context, actorID, targetID int64, active bool) error {
	f.gotActorID = actorID
	f.gotTargetID = targetID
	f.gotActive = active
	return f.setActiveErr
}

func (f *fakeService) CreateOperator(_ context.Context, in model.NewOperator) (*model.Operator, string, error) {
	f.gotNewOperator = in
	return f.createOperatorResult, f.createOperatorPassword, f.createOperatorErr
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

func TestShowTicketWithComments(t *testing.T) {
	comments := []*model.Comment{{ID: 1, Author: "Ada", Body: "Pris en charge"}}
	svc := &fakeService{
		getResult:      &model.Ticket{ID: 7, PublicToken: "tok", Title: "T"},
		commentsResult: comments,
	}
	renderer := &fakeRenderer{out: "ticket"}
	h := newTestHandler(svc, renderer, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "/tickets/tok", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.ShowTicket(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	data, ok := renderer.data.(*showTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *showTicketData", renderer.data)
	}
	if len(data.Comments) != 1 || data.Comments[0] != comments[0] {
		t.Errorf("Comments = %v, want the ticket comments", data.Comments)
	}
}

func TestShowTicketCommentsError(t *testing.T) {
	svc := &fakeService{getResult: &model.Ticket{ID: 7}, commentsErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "/tickets/tok", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.ShowTicket(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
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

func TestListTicketsSuccess(t *testing.T) {
	operator := &model.Operator{ID: 1, FirstName: "Ada", LastName: "Lovelace"}
	svc := &fakeService{listResult: []*model.Ticket{{PublicToken: "a", Title: "A"}}}
	renderer := &fakeRenderer{out: "list"}
	h := newTestHandler(svc, renderer, &stubGenerator{token: "csrf-token"})

	request := withOperator(httptest.NewRequest(http.MethodGet, "/tickets", nil), operator)
	recorder := httptest.NewRecorder()

	h.ListTickets(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != listTicketTemplate {
		t.Errorf("template = %q, want %q", renderer.name, listTicketTemplate)
	}
	data, ok := renderer.data.(*listTicketsData)
	if !ok {
		t.Fatalf("data type = %T, want *listTicketsData", renderer.data)
	}
	if data.Operator != operator {
		t.Error("Operator should be the context operator")
	}
	if len(data.Tickets) != 1 {
		t.Errorf("Tickets length = %d, want 1", len(data.Tickets))
	}
	if data.CSRF != "csrf-token" {
		t.Errorf("CSRF = %q, want csrf-token", data.CSRF)
	}
}

func TestListTicketsTokenError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{err: errors.New("boom")})
	recorder := httptest.NewRecorder()

	h.ListTickets(recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestListTicketsServiceError(t *testing.T) {
	svc := &fakeService{listErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.ListTickets(recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestEditTicketSuccess(t *testing.T) {
	operator := &model.Operator{ID: 1}
	svc := &fakeService{getResult: &model.Ticket{PublicToken: "tok", Title: "T", Status: model.StatusNew}}
	renderer := &fakeRenderer{out: "edit"}
	h := newTestHandler(svc, renderer, &stubGenerator{token: "csrf-token"})

	request := withOperator(httptest.NewRequest(http.MethodGet, "/tickets/tok/edit", nil), operator)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.EditTicket(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != editTicketTemplate {
		t.Errorf("template = %q, want %q", renderer.name, editTicketTemplate)
	}
	data, ok := renderer.data.(*editTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *editTicketData", renderer.data)
	}
	if data.Ticket == nil || data.Ticket.PublicToken != "tok" {
		t.Error("Ticket should be the requested ticket")
	}
	if data.Operator != operator {
		t.Error("Operator should be the context operator")
	}
}

func TestEditTicketNotFound(t *testing.T) {
	svc := &fakeService{getErr: store.ErrNotFound}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "/tickets/missing/edit", nil)
	request.SetPathValue("token", "missing")
	recorder := httptest.NewRecorder()

	h.EditTicket(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestEditTicketInternalError(t *testing.T) {
	svc := &fakeService{getErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	request := httptest.NewRequest(http.MethodGet, "/tickets/tok/edit", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.EditTicket(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestEditTicketTokenError(t *testing.T) {
	svc := &fakeService{getResult: &model.Ticket{PublicToken: "tok"}}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{err: errors.New("boom")})

	request := httptest.NewRequest(http.MethodGet, "/tickets/tok/edit", nil)
	request.SetPathValue("token", "tok")
	recorder := httptest.NewRecorder()

	h.EditTicket(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func updateForm(cookieValue, status, comment string) *http.Request {
	form := url.Values{
		csrfFieldName: {cookieValue},
		"status":      {status},
		"comment":     {comment},
	}
	request := httptest.NewRequest(http.MethodPost, "/tickets/tok/edit", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	request.SetPathValue("token", "tok")
	return request
}

func TestUpdateTicketSuccess(t *testing.T) {
	operator := &model.Operator{FirstName: "Ada", LastName: "Lovelace"}
	svc := &fakeService{updateResult: &model.Ticket{PublicToken: "tok"}}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	request := withOperator(updateForm("csrf", "resolved", "Corrigé"), operator)
	recorder := httptest.NewRecorder()

	h.UpdateTicket(recorder, request)

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets/tok" {
		t.Errorf("Location = %q, want /tickets/tok", location)
	}
	if svc.gotToken != "tok" {
		t.Errorf("token = %q, want tok", svc.gotToken)
	}
	if svc.gotAuthor != "Ada Lovelace" {
		t.Errorf("author = %q, want Ada Lovelace", svc.gotAuthor)
	}
	if svc.gotStatus != model.StatusResolved {
		t.Errorf("status = %q, want resolved", svc.gotStatus)
	}
	if svc.gotComment != "Corrigé" {
		t.Errorf("comment = %q, want Corrigé", svc.gotComment)
	}
}

func TestUpdateTicketParseFormError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	request := httptest.NewRequest(http.MethodPost, "/tickets/tok/edit", strings.NewReader("%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	h.UpdateTicket(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestUpdateTicketCSRFFailure(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	form := url.Values{csrfFieldName: {"other"}, "status": {"resolved"}, "comment": {"ok"}}
	request := httptest.NewRequest(http.MethodPost, "/tickets/tok/edit", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf"})
	request.SetPathValue("token", "tok")

	recorder := httptest.NewRecorder()
	h.UpdateTicket(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestUpdateTicketValidationRerenders(t *testing.T) {
	tests := []struct {
		name    string
		update  error
		message string
	}{
		{name: "invalid status", update: service.ErrInvalidStatus, message: "Le statut est invalide."},
		{name: "empty comment", update: service.ErrCommentRequired, message: "Le commentaire est obligatoire."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeService{
				updateErr: tc.update,
				getResult: &model.Ticket{PublicToken: "tok", Title: "T"},
			}
			renderer := &fakeRenderer{out: "edit"}
			h := newTestHandler(svc, renderer, &stubGenerator{token: "csrf-token"})

			recorder := httptest.NewRecorder()
			h.UpdateTicket(recorder, updateForm("csrf", "bogus", ""))

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			if renderer.name != editTicketTemplate {
				t.Errorf("template = %q, want %q", renderer.name, editTicketTemplate)
			}
			data, ok := renderer.data.(*editTicketData)
			if !ok {
				t.Fatalf("data type = %T, want *editTicketData", renderer.data)
			}
			if data.Error != tc.message {
				t.Errorf("Error = %q, want %q", data.Error, tc.message)
			}
		})
	}
}

func TestUpdateTicketRerenderGetError(t *testing.T) {
	svc := &fakeService{updateErr: service.ErrInvalidStatus, getErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.UpdateTicket(recorder, updateForm("csrf", "bogus", ""))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestUpdateTicketNotFound(t *testing.T) {
	svc := &fakeService{updateErr: store.ErrNotFound}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.UpdateTicket(recorder, updateForm("csrf", "resolved", "ok"))

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestUpdateTicketInternalError(t *testing.T) {
	svc := &fakeService{updateErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.UpdateTicket(recorder, updateForm("csrf", "resolved", "ok"))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
