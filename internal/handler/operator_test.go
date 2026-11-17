package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/service"
	"osl.ifapme.be/internal/store"
)

func TestOperatorID(t *testing.T) {
	operator := &model.Operator{ID: 42}
	request := withOperator(httptest.NewRequest(http.MethodGet, "/", nil), operator)
	if got := operatorID(request); got != 42 {
		t.Errorf("operatorID = %d, want 42", got)
	}

	if got := operatorID(httptest.NewRequest(http.MethodGet, "/", nil)); got != 0 {
		t.Errorf("operatorID = %d, want 0 when no operator", got)
	}
}

func TestListOperatorsSuccess(t *testing.T) {
	operator := &model.Operator{ID: 1}
	svc := &fakeService{operatorsResult: []*model.Operator{{ID: 1}, {ID: 2}}}
	renderer := &fakeRenderer{out: "operators"}
	h := newTestHandler(svc, renderer, &stubGenerator{token: "csrf-token"})

	request := withOperator(httptest.NewRequest(http.MethodGet, "/operators", nil), operator)
	recorder := httptest.NewRecorder()
	h.ListOperators(recorder, request)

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
	if len(data.Operators) != 2 {
		t.Errorf("Operators length = %d, want 2", len(data.Operators))
	}
	if data.Operator != operator {
		t.Error("Operator should be the context operator")
	}
	if data.CSRF != "csrf-token" {
		t.Errorf("CSRF = %q, want csrf-token", data.CSRF)
	}
}

func TestListOperatorsTokenError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{err: errors.New("boom")})
	recorder := httptest.NewRecorder()
	h.ListOperators(recorder, httptest.NewRequest(http.MethodGet, "/operators", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestListOperatorsServiceError(t *testing.T) {
	svc := &fakeService{operatorsErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()
	h.ListOperators(recorder, httptest.NewRequest(http.MethodGet, "/operators", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestNewOperatorFormSuccess(t *testing.T) {
	svc := &fakeService{}
	renderer := &fakeRenderer{out: "form"}
	h := newTestHandler(svc, renderer, &stubGenerator{token: "csrf-token"})

	recorder := httptest.NewRecorder()
	h.NewOperator(recorder, httptest.NewRequest(http.MethodGet, "/operators/new", nil))

	if recorder.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if renderer.name != newOperatorTemplate {
		t.Errorf("template = %q, want %q", renderer.name, newOperatorTemplate)
	}
	data, ok := renderer.data.(*newOperatorData)
	if !ok {
		t.Fatalf("data type = %T, want *newOperatorData", renderer.data)
	}
	if data.CSRF != "csrf-token" {
		t.Errorf("CSRF = %q, want csrf-token", data.CSRF)
	}
}

func TestNewOperatorFormTokenError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{err: errors.New("boom")})
	recorder := httptest.NewRecorder()
	h.NewOperator(recorder, httptest.NewRequest(http.MethodGet, "/operators/new", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func newOperatorForm(cookieValue, email, firstName, lastName string) *http.Request {
	form := url.Values{
		csrfFieldName: {cookieValue},
		"email":       {email},
		"first_name":  {firstName},
		"last_name":   {lastName},
	}
	request := httptest.NewRequest(http.MethodPost, "/operators", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	return request
}

func TestCreateOperatorSuccess(t *testing.T) {
	created := &model.Operator{ID: 9, Email: "ada@example.org", Active: true}
	svc := &fakeService{createOperatorResult: created, createOperatorPassword: "generated-pw"}
	renderer := &fakeRenderer{out: "created"}
	h := newTestHandler(svc, renderer, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.CreateOperator(recorder, newOperatorForm("csrf", "ada@example.org", "Ada", "Lovelace"))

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
	if data.Created != created {
		t.Error("Created should be the created operator")
	}
	if data.Password != "generated-pw" {
		t.Errorf("Password = %q, want generated-pw", data.Password)
	}
	if svc.gotNewOperator.Email != "ada@example.org" || svc.gotNewOperator.FirstName != "Ada" {
		t.Errorf("service received %+v", svc.gotNewOperator)
	}
}

func TestCreateOperatorValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		svcErr  error
		message string
	}{
		{name: "email required", svcErr: service.ErrEmailRequired, message: "L'email est obligatoire."},
		{name: "email taken", svcErr: service.ErrEmailTaken, message: "Cet email est déjà utilisé."},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeService{createOperatorErr: tc.svcErr}
			renderer := &fakeRenderer{out: "form"}
			h := newTestHandler(svc, renderer, &stubGenerator{})

			recorder := httptest.NewRecorder()
			h.CreateOperator(recorder, newOperatorForm("csrf", "ada@example.org", "Ada", "Lovelace"))

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
			data, ok := renderer.data.(*newOperatorData)
			if !ok {
				t.Fatalf("data type = %T, want *newOperatorData", renderer.data)
			}
			if data.Error != tc.message {
				t.Errorf("Error = %q, want %q", data.Error, tc.message)
			}
		})
	}
}

func TestCreateOperatorParseFormError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	request := httptest.NewRequest(http.MethodPost, "/operators", strings.NewReader("%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	h.CreateOperator(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestCreateOperatorCSRFFailure(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	form := url.Values{csrfFieldName: {"other"}, "email": {"ada@example.org"}}
	request := httptest.NewRequest(http.MethodPost, "/operators", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf"})
	recorder := httptest.NewRecorder()

	h.CreateOperator(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}

func TestCreateOperatorInternalError(t *testing.T) {
	svc := &fakeService{createOperatorErr: errors.New("db down")}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.CreateOperator(recorder, newOperatorForm("csrf", "ada@example.org", "Ada", "Lovelace"))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func activeForm(cookieValue, id string) *http.Request {
	form := url.Values{csrfFieldName: {cookieValue}}
	request := httptest.NewRequest(http.MethodPost, "/operators/"+id+"/deactivate", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	request.SetPathValue("id", id)
	return request
}

func TestActivateOperatorSuccess(t *testing.T) {
	operator := &model.Operator{ID: 1}
	svc := &fakeService{}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.ActivateOperator(recorder, withOperator(activeForm("csrf", "5"), operator))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/operators" {
		t.Errorf("Location = %q, want /operators", location)
	}
	if svc.gotActorID != 1 || svc.gotTargetID != 5 || !svc.gotActive {
		t.Errorf("service received actor %d target %d active %v", svc.gotActorID, svc.gotTargetID, svc.gotActive)
	}
}

func TestDeactivateOperatorSuccess(t *testing.T) {
	svc := &fakeService{}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.DeactivateOperator(recorder, activeForm("csrf", "5"))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if svc.gotTargetID != 5 || svc.gotActive {
		t.Errorf("service received target %d active %v, want 5 / false", svc.gotTargetID, svc.gotActive)
	}
}

func TestSetOperatorActiveBadID(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	recorder := httptest.NewRecorder()

	h.DeactivateOperator(recorder, activeForm("csrf", "not-a-number"))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestSetOperatorActiveCSRFFailure(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	form := url.Values{csrfFieldName: {"other"}}
	request := httptest.NewRequest(http.MethodPost, "/operators/5/deactivate", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf"})
	request.SetPathValue("id", "5")

	recorder := httptest.NewRecorder()
	h.DeactivateOperator(recorder, request)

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
		{name: "self deactivation", err: service.ErrSelfDeactivation, want: http.StatusBadRequest},
		{name: "not found", err: store.ErrNotFound, want: http.StatusNotFound},
		{name: "internal", err: errors.New("db down"), want: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeService{setActiveErr: tc.err}
			h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

			recorder := httptest.NewRecorder()
			h.DeactivateOperator(recorder, activeForm("csrf", "5"))

			if recorder.Code != tc.want {
				t.Errorf("status = %d, want %d", recorder.Code, tc.want)
			}
		})
	}
}

func TestPasswordFormSuccess(t *testing.T) {
	operator := &model.Operator{ID: 1}
	renderer := &fakeRenderer{out: "form"}
	h := newTestHandler(&fakeService{}, renderer, &stubGenerator{token: "csrf-token"})

	request := withOperator(httptest.NewRequest(http.MethodGet, "/account/password", nil), operator)
	recorder := httptest.NewRecorder()
	h.PasswordForm(recorder, request)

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
	if data.CSRF != "csrf-token" || data.Operator != operator {
		t.Error("form data should carry CSRF and the operator")
	}
}

func TestPasswordFormTokenError(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{err: errors.New("boom")})
	recorder := httptest.NewRecorder()

	h.PasswordForm(recorder, httptest.NewRequest(http.MethodGet, "/account/password", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func passwordForm(cookieValue, current, newPassword, confirm string) *http.Request {
	form := url.Values{
		csrfFieldName:      {cookieValue},
		"current_password": {current},
		"new_password":     {newPassword},
		"confirm_password": {confirm},
	}
	request := httptest.NewRequest(http.MethodPost, "/account/password", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: cookieValue})
	return request
}

func TestChangePasswordSuccess(t *testing.T) {
	operator := &model.Operator{ID: 1}
	svc := &fakeService{}
	h := newTestHandler(svc, &fakeRenderer{}, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.ChangePassword(recorder, withOperator(passwordForm("csrf", "current", "newpassword", "newpassword"), operator))

	if recorder.Code != http.StatusSeeOther {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusSeeOther)
	}
	if location := recorder.Header().Get("Location"); location != "/operators" {
		t.Errorf("Location = %q, want /operators", location)
	}
	if svc.gotPasswordID != 1 || svc.gotCurrentPassword != "current" || svc.gotNewPassword != "newpassword" {
		t.Errorf("service received id %d current %q new %q", svc.gotPasswordID, svc.gotCurrentPassword, svc.gotNewPassword)
	}
}

func TestChangePasswordMismatch(t *testing.T) {
	renderer := &fakeRenderer{out: "form"}
	h := newTestHandler(&fakeService{}, renderer, &stubGenerator{})

	recorder := httptest.NewRecorder()
	h.ChangePassword(recorder, passwordForm("csrf", "current", "newpassword", "different"))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	data, ok := renderer.data.(*passwordData)
	if !ok {
		t.Fatalf("data type = %T, want *passwordData", renderer.data)
	}
	if data.Error != "Les deux mots de passe ne correspondent pas." {
		t.Errorf("Error = %q, want mismatch message", data.Error)
	}
}

func TestChangePasswordErrors(t *testing.T) {
	tests := []struct {
		name    string
		svcErr  error
		message string
		want    int
	}{
		{name: "invalid current", svcErr: service.ErrInvalidCredentials, message: "Le mot de passe actuel est incorrect.", want: http.StatusBadRequest},
		{name: "too short", svcErr: service.ErrPasswordTooShort, message: "Le nouveau mot de passe doit contenir au moins 8 caractères.", want: http.StatusBadRequest},
		{name: "internal", svcErr: errors.New("db down"), want: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &fakeService{changePasswordErr: tc.svcErr}
			renderer := &fakeRenderer{out: "form"}
			h := newTestHandler(svc, renderer, &stubGenerator{})

			recorder := httptest.NewRecorder()
			h.ChangePassword(recorder, passwordForm("csrf", "current", "newpassword", "newpassword"))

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
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	request := httptest.NewRequest(http.MethodPost, "/account/password", strings.NewReader("%zz"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	h.ChangePassword(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestChangePasswordCSRFFailure(t *testing.T) {
	h := newTestHandler(&fakeService{}, &fakeRenderer{}, &stubGenerator{})
	form := url.Values{
		csrfFieldName:      {"other"},
		"current_password": {"current"},
		"new_password":     {"newpassword"},
		"confirm_password": {"newpassword"},
	}
	request := httptest.NewRequest(http.MethodPost, "/account/password", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "csrf"})

	recorder := httptest.NewRecorder()
	h.ChangePassword(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}
