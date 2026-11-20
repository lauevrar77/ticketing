package controllers

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"osl.ifapme.be/models"
)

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

func (c *fakeCSRF) Value(*http.Request) string {
	return c.value
}

func (c *fakeCSRF) Validate(*http.Request) error {
	return c.validateErr
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestRenderSuccess(t *testing.T) {
	renderer := &fakeRenderer{out: "page"}
	base := New(renderer, &fakeCSRF{}, testLogger())
	recorder := httptest.NewRecorder()

	base.Render(recorder, http.StatusCreated, "ticket", "data")

	if recorder.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", contentType)
	}
	if recorder.Body.String() != "page" {
		t.Errorf("body = %q, want page", recorder.Body.String())
	}
	if renderer.name != "ticket" || renderer.data != "data" {
		t.Errorf("renderer called with %q / %v", renderer.name, renderer.data)
	}
}

func TestRenderFailure(t *testing.T) {
	renderer := &fakeRenderer{err: errors.New("template broken")}
	base := New(renderer, &fakeCSRF{}, testLogger())
	recorder := httptest.NewRecorder()

	base.Render(recorder, http.StatusOK, "ticket", nil)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestCSRFAccessors(t *testing.T) {
	csrf := &fakeCSRF{token: "token", value: "value", validateErr: errors.New("invalid")}
	base := New(&fakeRenderer{}, csrf, testLogger())
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	token, err := base.CSRFToken(recorder, request)
	if err != nil || token != "token" {
		t.Errorf("CSRFToken = %q / %v, want token / nil", token, err)
	}
	if value := base.CSRFValue(request); value != "value" {
		t.Errorf("CSRFValue = %q, want value", value)
	}
	if err := base.ValidateCSRF(request); err == nil {
		t.Error("ValidateCSRF should return the configured error")
	}
	if base.Logger() == nil {
		t.Error("Logger should not be nil")
	}
}

func TestContextHelpers(t *testing.T) {
	operator := &models.Operator{ID: 7, FirstName: "Ada", LastName: "Lovelace"}
	ctx := WithOperator(context.Background(), operator)

	if got := OperatorFrom(ctx); got != operator {
		t.Errorf("OperatorFrom = %v, want the operator", got)
	}
	if got := OperatorID(ctx); got != 7 {
		t.Errorf("OperatorID = %d, want 7", got)
	}
	if got := OperatorName(ctx); got != "Ada Lovelace" {
		t.Errorf("OperatorName = %q, want Ada Lovelace", got)
	}

	if got := OperatorFrom(context.Background()); got != nil {
		t.Errorf("OperatorFrom without operator = %v, want nil", got)
	}
	if got := OperatorID(context.Background()); got != 0 {
		t.Errorf("OperatorID without operator = %d, want 0", got)
	}
	if got := OperatorName(context.Background()); got != "" {
		t.Errorf("OperatorName without operator = %q, want empty", got)
	}
}
