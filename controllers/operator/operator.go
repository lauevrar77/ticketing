// Package operator contient les contrôleurs HTTP de gestion des opérateurs.
package operator

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"osl.ifapme.be/controllers"
	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

const (
	listOperatorsTemplate   = "list_operators"
	newOperatorTemplate     = "new_operator"
	createdOperatorTemplate = "created_operator"
)

// Service décrit les opérations métier de gestion des opérateurs.
type Service interface {
	ListOperators(ctx context.Context) ([]*models.Operator, error)
	CreateOperator(ctx context.Context, in models.NewOperator) (*models.Operator, string, error)
	SetOperatorActive(ctx context.Context, actorID, targetID int64, active bool) error
}

// Controller gère la liste, la création et l'activation des opérateurs.
type Controller struct {
	*controllers.Base
	service Service
}

// New construit le contrôleur des opérateurs.
func New(base *controllers.Base, service Service) *Controller {
	return &Controller{Base: base, service: service}
}

type listOperatorsData struct {
	PageTitle string
	CSRF      string
	Operator  *models.Operator
	Operators []*models.Operator
}

type newOperatorData struct {
	PageTitle string
	CSRF      string
	Operator  *models.Operator
	Email     string
	FirstName string
	LastName  string
	Error     string
}

type createdOperatorData struct {
	PageTitle string
	CSRF      string
	Operator  *models.Operator
	Created   *models.Operator
	Password  string
}

// ListOperators affiche la liste des opérateurs (opérateur connecté).
func (c *Controller) ListOperators(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := c.CSRFToken(w, r)
	if err != nil {
		c.Logger().Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	operators, err := c.service.ListOperators(r.Context())
	if err != nil {
		c.Logger().Error("list operators failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, listOperatorsTemplate, &listOperatorsData{
		PageTitle: "Opérateurs",
		CSRF:      csrfToken,
		Operator:  controllers.OperatorFrom(r.Context()),
		Operators: operators,
	})
}

// NewOperator affiche le formulaire de création d'un opérateur.
func (c *Controller) NewOperator(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := c.CSRFToken(w, r)
	if err != nil {
		c.Logger().Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, newOperatorTemplate, &newOperatorData{
		PageTitle: "Nouvel opérateur",
		CSRF:      csrfToken,
		Operator:  controllers.OperatorFrom(r.Context()),
	})
}

// CreateOperator crée un opérateur et affiche son mot de passe initial.
func (c *Controller) CreateOperator(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := c.ValidateCSRF(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	in := models.NewOperator{
		Email:     r.PostFormValue("email"),
		FirstName: r.PostFormValue("first_name"),
		LastName:  r.PostFormValue("last_name"),
	}

	created, password, err := c.service.CreateOperator(r.Context(), in)
	if err != nil {
		if message, ok := validationMessage(err); ok {
			c.Render(w, http.StatusBadRequest, newOperatorTemplate, &newOperatorData{
				PageTitle: "Nouvel opérateur",
				CSRF:      c.CSRFValue(r),
				Operator:  controllers.OperatorFrom(r.Context()),
				Email:     in.Email,
				FirstName: in.FirstName,
				LastName:  in.LastName,
				Error:     message,
			})
			return
		}

		c.Logger().Error("create operator failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusCreated, createdOperatorTemplate, &createdOperatorData{
		PageTitle: "Opérateur créé",
		CSRF:      c.CSRFValue(r),
		Operator:  controllers.OperatorFrom(r.Context()),
		Created:   created,
		Password:  password,
	})
}

// ActivateOperator réactive un opérateur.
func (c *Controller) ActivateOperator(w http.ResponseWriter, r *http.Request) {
	c.setOperatorActive(w, r, true)
}

// DeactivateOperator désactive un opérateur.
func (c *Controller) DeactivateOperator(w http.ResponseWriter, r *http.Request) {
	c.setOperatorActive(w, r, false)
}

// setOperatorActive valide la requête CSRF puis active ou désactive un opérateur.
func (c *Controller) setOperatorActive(w http.ResponseWriter, r *http.Request, active bool) {
	if err := c.ValidateCSRF(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	targetID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	err = c.service.SetOperatorActive(r.Context(), controllers.OperatorID(r.Context()), targetID, active)
	if err == nil {
		http.Redirect(w, r, "/operators", http.StatusSeeOther)
		return
	}
	if errors.Is(err, services.ErrSelfDeactivation) {
		http.Error(w, "self deactivation forbidden", http.StatusBadRequest)
		return
	}
	if errors.Is(err, services.ErrNotFound) {
		http.Error(w, "operator not found", http.StatusNotFound)
		return
	}

	c.Logger().Error("set operator active failed", "error", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

// validationMessage traduit une erreur de validation en message affichable.
func validationMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, services.ErrEmailRequired):
		return "L'email est obligatoire.", true
	case errors.Is(err, services.ErrEmailTaken):
		return "Cet email est déjà utilisé.", true
	default:
		return "", false
	}
}
