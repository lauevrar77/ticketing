package ticket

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
	createResult *models.Ticket
	createErr    error
	gotIn        models.NewTicket

	getResult *models.Ticket
	getErr    error

	listResult []*models.Ticket
	listErr    error

	searchResult  []*models.Ticket
	searchErr     error
	gotSearchTerm string

	commentsResult []*models.Comment
	commentsErr    error

	updateResult *models.Ticket
	updateErr    error
	gotToken     string
	gotStatus    models.Status
	gotComment   string

	addCommentResult *models.Comment
	addCommentErr    error
	gotAddToken      string
	gotAuthor        string
	gotBody          string
}

func (s *fakeService) Create(_ context.Context, in models.NewTicket) (*models.Ticket, error) {
	s.gotIn = in
	return s.createResult, s.createErr
}

func (s *fakeService) Get(_ context.Context, _ string) (*models.Ticket, error) {
	return s.getResult, s.getErr
}

func (s *fakeService) ListTickets(_ context.Context) ([]*models.Ticket, error) {
	return s.listResult, s.listErr
}

func (s *fakeService) Search(_ context.Context, term string) ([]*models.Ticket, error) {
	s.gotSearchTerm = term
	return s.searchResult, s.searchErr
}

func (s *fakeService) ListComments(_ context.Context, _ int64) ([]*models.Comment, error) {
	return s.commentsResult, s.commentsErr
}

func (s *fakeService) AddComment(_ context.Context, token, author, body string) (*models.Comment, error) {
	s.gotAddToken = token
	s.gotAuthor = author
	s.gotBody = body
	return s.addCommentResult, s.addCommentErr
}

func (s *fakeService) UpdateTicket(_ context.Context, token string, _ string, status models.Status, comment string) (*models.Ticket, error) {
	s.gotToken = token
	s.gotStatus = status
	s.gotComment = comment
	return s.updateResult, s.updateErr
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

func TestHomeRedirects(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.Home(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets/new" {
		t.Errorf("Location = %q, want /tickets/new", location)
	}
}

func TestNewTicketRendersForm(t *testing.T) {
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(&fakeService{}, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	c.NewTicket(recorder, httptest.NewRequest(http.MethodGet, "/tickets/new", nil))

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
}

func TestNewTicketTokenError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{tokenErr: errors.New("no entropy")})
	recorder := httptest.NewRecorder()

	c.NewTicket(recorder, httptest.NewRequest(http.MethodGet, "/tickets/new", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func createForm() *http.Request {
	form := url.Values{
		"title":          {"My title"},
		"description":    {"My description"},
		"reporter_name":  {"Ada"},
		"reporter_email": {"ada@example.org"},
	}
	request := httptest.NewRequest(http.MethodPost, "/tickets", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

func TestCreateTicketSuccess(t *testing.T) {
	svc := &fakeService{createResult: &models.Ticket{PublicToken: "token"}}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.CreateTicket(recorder, createForm())

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets/token" {
		t.Errorf("Location = %q, want /tickets/token", location)
	}
	if svc.gotIn.Title != "My title" || svc.gotIn.Description != "My description" {
		t.Errorf("service received %+v", svc.gotIn)
	}
}

func TestCreateTicketValidationError(t *testing.T) {
	svc := &fakeService{createErr: services.ErrTitleRequired}
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.CreateTicket(recorder, createForm())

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
		t.Errorf("Error = %q", data.Error)
	}
}

func TestCreateTicketParseFormError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	request := httptest.NewRequest(http.MethodPost, "/tickets", strings.NewReader("bad=%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	c.CreateTicket(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestCreateTicketCSRFFailure(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{validateErr: errors.New("invalid")})
	recorder := httptest.NewRecorder()

	c.CreateTicket(recorder, createForm())

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestCreateTicketServiceError(t *testing.T) {
	c := newTestController(&fakeService{createErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.CreateTicket(recorder, createForm())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func showRequest() *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/tickets/token", nil)
	request.SetPathValue("token", "token")
	return request
}

func TestShowTicketSuccess(t *testing.T) {
	svc := &fakeService{getResult: &models.Ticket{Title: "Title"}}
	renderer := &fakeRenderer{out: "show"}
	c := newTestController(svc, renderer, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ShowTicket(recorder, showRequest())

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
	if data.PublicURL != "http://example.com/tickets/token" {
		t.Errorf("PublicURL = %q", data.PublicURL)
	}
}

func TestShowTicketSecureURL(t *testing.T) {
	svc := &fakeService{getResult: &models.Ticket{Title: "Title"}}
	renderer := &fakeRenderer{out: "show"}
	c := newTestController(svc, renderer, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest(http.MethodGet, "https://example.com/tickets/token", nil)
	request.SetPathValue("token", "token")
	c.ShowTicket(recorder, request)

	data, ok := renderer.data.(*showTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *showTicketData", renderer.data)
	}
	if data.PublicURL != "https://example.com/tickets/token" {
		t.Errorf("PublicURL = %q, want https", data.PublicURL)
	}
}

func TestShowTicketNotFound(t *testing.T) {
	c := newTestController(&fakeService{getErr: services.ErrNotFound}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ShowTicket(recorder, showRequest())

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestShowTicketServiceError(t *testing.T) {
	c := newTestController(&fakeService{getErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ShowTicket(recorder, showRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestShowTicketCommentsError(t *testing.T) {
	svc := &fakeService{getResult: &models.Ticket{ID: 1}, commentsErr: errors.New("db error")}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ShowTicket(recorder, showRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestRenderFailure(t *testing.T) {
	svc := &fakeService{getResult: &models.Ticket{ID: 1}}
	c := newTestController(svc, &fakeRenderer{err: errors.New("template broken")}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ShowTicket(recorder, showRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func addCommentRequest() *http.Request {
	form := url.Values{
		"author":  {"Alice"},
		"comment": {"un mot"},
	}
	request := httptest.NewRequest(http.MethodPost, "/tickets/token/comments", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("token", "token")
	return request
}

func TestAddCommentSuccess(t *testing.T) {
	svc := &fakeService{addCommentResult: &models.Comment{ID: 1}}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.AddComment(recorder, addCommentRequest())

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets/token" {
		t.Errorf("Location = %q, want /tickets/token", location)
	}
	if svc.gotAddToken != "token" || svc.gotAuthor != "Alice" || svc.gotBody != "un mot" {
		t.Errorf("service received %q / %q / %q", svc.gotAddToken, svc.gotAuthor, svc.gotBody)
	}
}

func TestAddCommentParseFormError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	request := httptest.NewRequest(http.MethodPost, "/tickets/token/comments", strings.NewReader("bad=%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("token", "token")
	recorder := httptest.NewRecorder()

	c.AddComment(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestAddCommentNotFound(t *testing.T) {
	c := newTestController(&fakeService{addCommentErr: services.ErrNotFound}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.AddComment(recorder, addCommentRequest())

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestAddCommentEmptyComment(t *testing.T) {
	svc := &fakeService{addCommentErr: services.ErrCommentRequired, getResult: &models.Ticket{PublicToken: "token"}}
	renderer := &fakeRenderer{out: "show"}
	c := newTestController(svc, renderer, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.AddComment(recorder, addCommentRequest())

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if renderer.name != showTicketTemplate {
		t.Errorf("template = %q, want %q", renderer.name, showTicketTemplate)
	}
	data, ok := renderer.data.(*showTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *showTicketData", renderer.data)
	}
	if data.Error != "Le commentaire est obligatoire." {
		t.Errorf("Error = %q", data.Error)
	}
}

func TestAddCommentServiceError(t *testing.T) {
	c := newTestController(&fakeService{addCommentErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.AddComment(recorder, addCommentRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestAddCommentRenderGetError(t *testing.T) {
	svc := &fakeService{addCommentErr: services.ErrCommentRequired, getErr: errors.New("db error")}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.AddComment(recorder, addCommentRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestAddCommentRenderCommentsError(t *testing.T) {
	svc := &fakeService{
		addCommentErr: services.ErrCommentRequired,
		getResult:     &models.Ticket{ID: 1},
		commentsErr:   errors.New("db error"),
	}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.AddComment(recorder, addCommentRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestListTicketsSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{listResult: []*models.Ticket{{ID: 1}}}
	renderer := &fakeRenderer{out: "list"}
	c := newTestController(svc, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	c.ListTickets(recorder, withOperator(httptest.NewRequest(http.MethodGet, "/tickets", nil), operator))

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
	if data.CSRF != "csrf-token" {
		t.Errorf("CSRF = %q, want csrf-token", data.CSRF)
	}
	if data.Query != "" {
		t.Errorf("Query = %q, want empty without a search term", data.Query)
	}
	if svc.gotSearchTerm != "" {
		t.Errorf("Search called with %q, want no search", svc.gotSearchTerm)
	}
}

func TestListTicketsSearch(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{searchResult: []*models.Ticket{{ID: 2}}}
	renderer := &fakeRenderer{out: "list"}
	c := newTestController(svc, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest(http.MethodGet, "/tickets?q=r%C3%A9seau", nil)
	c.ListTickets(recorder, withOperator(request, operator))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if svc.gotSearchTerm != "réseau" {
		t.Errorf("Search term = %q, want réseau", svc.gotSearchTerm)
	}
	data, ok := renderer.data.(*listTicketsData)
	if !ok {
		t.Fatalf("data type = %T, want *listTicketsData", renderer.data)
	}
	if data.Query != "réseau" {
		t.Errorf("Query = %q, want réseau", data.Query)
	}
	if len(data.Tickets) != 1 || data.Tickets[0].ID != 2 {
		t.Error("Tickets should be the search result")
	}
}

func TestListTicketsSearchError(t *testing.T) {
	c := newTestController(&fakeService{searchErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ListTickets(recorder, httptest.NewRequest(http.MethodGet, "/tickets?q=x", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestListTicketsTokenError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{tokenErr: errors.New("no entropy")})
	recorder := httptest.NewRecorder()

	c.ListTickets(recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestListTicketsServiceError(t *testing.T) {
	c := newTestController(&fakeService{listErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.ListTickets(recorder, httptest.NewRequest(http.MethodGet, "/tickets", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func editRequest() *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/tickets/token/edit", nil)
	request.SetPathValue("token", "token")
	return request
}

func TestEditTicketSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7}
	svc := &fakeService{getResult: &models.Ticket{PublicToken: "token"}}
	renderer := &fakeRenderer{out: "edit"}
	c := newTestController(svc, renderer, &fakeCSRF{token: "csrf-token"})
	recorder := httptest.NewRecorder()

	c.EditTicket(recorder, withOperator(editRequest(), operator))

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
	if data.Operator != operator {
		t.Error("Operator should be the context operator")
	}
}

func TestEditTicketNotFound(t *testing.T) {
	c := newTestController(&fakeService{getErr: services.ErrNotFound}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.EditTicket(recorder, editRequest())

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestEditTicketServiceError(t *testing.T) {
	c := newTestController(&fakeService{getErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.EditTicket(recorder, editRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestEditTicketTokenError(t *testing.T) {
	svc := &fakeService{getResult: &models.Ticket{PublicToken: "token"}}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{tokenErr: errors.New("no entropy")})
	recorder := httptest.NewRecorder()

	c.EditTicket(recorder, editRequest())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func updateForm() *http.Request {
	form := url.Values{
		"status":  {"in_progress"},
		"comment": {"working on it"},
	}
	request := httptest.NewRequest(http.MethodPost, "/tickets/token/edit", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("token", "token")
	return request
}

func TestUpdateTicketSuccess(t *testing.T) {
	operator := &models.Operator{ID: 7, FirstName: "Ada", LastName: "Lovelace"}
	svc := &fakeService{updateResult: &models.Ticket{PublicToken: "token"}}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, withOperator(updateForm(), operator))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/tickets/token" {
		t.Errorf("Location = %q, want /tickets/token", location)
	}
	if svc.gotToken != "token" || svc.gotStatus != models.StatusInProgress || svc.gotComment != "working on it" {
		t.Errorf("service received %q / %q / %q", svc.gotToken, svc.gotStatus, svc.gotComment)
	}
}

func TestUpdateTicketParseFormError(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{})
	request := httptest.NewRequest(http.MethodPost, "/tickets/token/edit", strings.NewReader("bad=%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("token", "token")
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestUpdateTicketCSRFFailure(t *testing.T) {
	c := newTestController(&fakeService{}, &fakeRenderer{}, &fakeCSRF{validateErr: errors.New("invalid")})
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, updateForm())

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestUpdateTicketValidationError(t *testing.T) {
	svc := &fakeService{updateErr: services.ErrInvalidStatus, getResult: &models.Ticket{PublicToken: "token"}}
	renderer := &fakeRenderer{out: "edit"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, updateForm())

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
	if data.Error != "Le statut est invalide." {
		t.Errorf("Error = %q", data.Error)
	}
}

func TestUpdateTicketNotFound(t *testing.T) {
	c := newTestController(&fakeService{updateErr: services.ErrNotFound}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, updateForm())

	if recorder.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestUpdateTicketServiceError(t *testing.T) {
	c := newTestController(&fakeService{updateErr: errors.New("db error")}, &fakeRenderer{}, &fakeCSRF{})
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, updateForm())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestCreateTicketTitleTooLongValidationError(t *testing.T) {
	svc := &fakeService{createErr: services.ErrTitleTooLong}
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.CreateTicket(recorder, createForm())

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	data, ok := renderer.data.(*newTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *newTicketData", renderer.data)
	}
	if data.Error != "Le titre est trop long." {
		t.Errorf("Error = %q", data.Error)
	}
}

func TestCreateTicketDescriptionRequiredValidationError(t *testing.T) {
	svc := &fakeService{createErr: services.ErrDescriptionRequired}
	renderer := &fakeRenderer{out: "form"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.CreateTicket(recorder, createForm())

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	data, ok := renderer.data.(*newTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *newTicketData", renderer.data)
	}
	if data.Error != "La description est obligatoire." {
		t.Errorf("Error = %q", data.Error)
	}
}

func TestUpdateTicketCommentRequiredValidationError(t *testing.T) {
	svc := &fakeService{updateErr: services.ErrCommentRequired, getResult: &models.Ticket{PublicToken: "token"}}
	renderer := &fakeRenderer{out: "edit"}
	c := newTestController(svc, renderer, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, updateForm())

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	data, ok := renderer.data.(*editTicketData)
	if !ok {
		t.Fatalf("data type = %T, want *editTicketData", renderer.data)
	}
	if data.Error != "Le commentaire est obligatoire." {
		t.Errorf("Error = %q", data.Error)
	}
}

func TestUpdateTicketValidationRenderGetError(t *testing.T) {
	svc := &fakeService{updateErr: services.ErrInvalidStatus, getErr: errors.New("db error")}
	c := newTestController(svc, &fakeRenderer{}, &fakeCSRF{value: "csrf"})
	recorder := httptest.NewRecorder()

	c.UpdateTicket(recorder, updateForm())

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}
