package handler

import (
	"errors"
	"net/http"
	"strconv"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/service"
	"osl.ifapme.be/internal/store"
)

const (
	listOperatorsTemplate   = "list_operators"
	newOperatorTemplate     = "new_operator"
	createdOperatorTemplate = "created_operator"
	passwordTemplate        = "password"
)

type listOperatorsData struct {
	PageTitle string
	CSRF      string
	Operator  *model.Operator
	Operators []*model.Operator
}

type newOperatorData struct {
	PageTitle string
	CSRF      string
	Operator  *model.Operator
	Error     string
	Email     string
	FirstName string
	LastName  string
}

type createdOperatorData struct {
	PageTitle string
	CSRF      string
	Operator  *model.Operator
	Created   *model.Operator
	Password  string
}

type passwordData struct {
	PageTitle string
	CSRF      string
	Operator  *model.Operator
	Error     string
}

// ListOperators affiche la liste des opérateurs (opérateurs connectés).
func (h *Handler) ListOperators(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := h.csrf.Token(w, r)
	if err != nil {
		h.logger.Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	operators, err := h.service.ListOperators(r.Context())
	if err != nil {
		h.logger.Error("list operators failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, listOperatorsTemplate, &listOperatorsData{
		PageTitle: "Opérateurs",
		CSRF:      csrfToken,
		Operator:  operatorFrom(r),
		Operators: operators,
	})
}

// NewOperator affiche le formulaire de création d'un opérateur.
func (h *Handler) NewOperator(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := h.csrf.Token(w, r)
	if err != nil {
		h.logger.Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, newOperatorTemplate, &newOperatorData{
		PageTitle: "Nouvel opérateur",
		CSRF:      csrfToken,
		Operator:  operatorFrom(r),
	})
}

// CreateOperator crée un opérateur avec un mot de passe généré, affiché une
// seule fois.
func (h *Handler) CreateOperator(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.csrf.Validate(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	in := model.NewOperator{
		Email:     r.PostFormValue("email"),
		FirstName: r.PostFormValue("first_name"),
		LastName:  r.PostFormValue("last_name"),
	}

	operator, password, err := h.service.CreateOperator(r.Context(), in)
	if err != nil {
		if message, ok := operatorValidationMessage(err); ok {
			h.render(w, http.StatusBadRequest, newOperatorTemplate, &newOperatorData{
				PageTitle: "Nouvel opérateur",
				CSRF:      h.csrf.Value(r),
				Operator:  operatorFrom(r),
				Error:     message,
				Email:     in.Email,
				FirstName: in.FirstName,
				LastName:  in.LastName,
			})
			return
		}

		h.logger.Error("create operator failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusCreated, createdOperatorTemplate, &createdOperatorData{
		PageTitle: "Opérateur créé",
		CSRF:      h.csrf.Value(r),
		Operator:  operatorFrom(r),
		Created:   operator,
		Password:  password,
	})
}

// ActivateOperator réactive un opérateur.
func (h *Handler) ActivateOperator(w http.ResponseWriter, r *http.Request) {
	h.setOperatorActive(w, r, true)
}

// DeactivateOperator désactive un opérateur.
func (h *Handler) DeactivateOperator(w http.ResponseWriter, r *http.Request) {
	h.setOperatorActive(w, r, false)
}

func (h *Handler) setOperatorActive(w http.ResponseWriter, r *http.Request, active bool) {
	if err := h.csrf.Validate(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	targetID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	err = h.service.SetOperatorActive(r.Context(), operatorID(r), targetID, active)
	if err == nil {
		http.Redirect(w, r, "/operators", http.StatusSeeOther)
		return
	}
	if errors.Is(err, service.ErrSelfDeactivation) {
		http.Error(w, "self deactivation forbidden", http.StatusBadRequest)
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "operator not found", http.StatusNotFound)
		return
	}

	h.logger.Error("set operator active failed", "error", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

// PasswordForm affiche le formulaire de changement de mot de passe.
func (h *Handler) PasswordForm(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := h.csrf.Token(w, r)
	if err != nil {
		h.logger.Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, passwordTemplate, &passwordData{
		PageTitle: "Changer mon mot de passe",
		CSRF:      csrfToken,
		Operator:  operatorFrom(r),
	})
}

// ChangePassword traite le changement de mot de passe de l'opérateur connecté.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.csrf.Validate(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	current := r.PostFormValue("current_password")
	newPassword := r.PostFormValue("new_password")
	confirm := r.PostFormValue("confirm_password")

	if newPassword != confirm {
		h.renderPasswordError(w, r, "Les deux mots de passe ne correspondent pas.")
		return
	}

	err := h.service.ChangePassword(r.Context(), operatorID(r), current, newPassword)
	if err == nil {
		http.Redirect(w, r, "/operators", http.StatusSeeOther)
		return
	}
	if errors.Is(err, service.ErrInvalidCredentials) {
		h.renderPasswordError(w, r, "Le mot de passe actuel est incorrect.")
		return
	}
	if errors.Is(err, service.ErrPasswordTooShort) {
		h.renderPasswordError(w, r, "Le nouveau mot de passe doit contenir au moins 8 caractères.")
		return
	}

	h.logger.Error("change password failed", "error", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func (h *Handler) renderPasswordError(w http.ResponseWriter, r *http.Request, message string) {
	h.render(w, http.StatusBadRequest, passwordTemplate, &passwordData{
		PageTitle: "Changer mon mot de passe",
		CSRF:      h.csrf.Value(r),
		Operator:  operatorFrom(r),
		Error:     message,
	})
}

func operatorValidationMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, service.ErrEmailRequired):
		return "L'email est obligatoire.", true
	case errors.Is(err, service.ErrEmailTaken):
		return "Cet email est déjà utilisé.", true
	default:
		return "", false
	}
}
