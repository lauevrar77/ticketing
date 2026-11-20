// Package account contient les contrôleurs HTTP du compte de l'opérateur.
package account

import (
	"context"
	"errors"
	"net/http"

	"osl.ifapme.be/controllers"
	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

const passwordTemplate = "password"

// Service décrit les opérations métier du compte opérateur.
type Service interface {
	ChangePassword(ctx context.Context, operatorID int64, current, newPassword string) error
}

// Controller gère le changement de mot de passe.
type Controller struct {
	*controllers.Base
	service Service
}

// New construit le contrôleur du compte.
func New(base *controllers.Base, service Service) *Controller {
	return &Controller{Base: base, service: service}
}

type passwordData struct {
	PageTitle string
	CSRF      string
	Operator  *models.Operator
	Error     string
}

// PasswordForm affiche le formulaire de changement de mot de passe.
func (c *Controller) PasswordForm(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := c.CSRFToken(w, r)
	if err != nil {
		c.Logger().Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, passwordTemplate, &passwordData{
		PageTitle: "Changer mon mot de passe",
		CSRF:      csrfToken,
		Operator:  controllers.OperatorFrom(r.Context()),
	})
}

// ChangePassword traite le changement de mot de passe de l'opérateur connecté.
func (c *Controller) ChangePassword(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := c.ValidateCSRF(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	current := r.PostFormValue("current_password")
	newPassword := r.PostFormValue("new_password")
	confirm := r.PostFormValue("confirm_password")

	if newPassword != confirm {
		c.renderError(w, r, "Les deux mots de passe ne correspondent pas.")
		return
	}

	err := c.service.ChangePassword(r.Context(), controllers.OperatorID(r.Context()), current, newPassword)
	if err == nil {
		http.Redirect(w, r, "/operators", http.StatusSeeOther)
		return
	}
	if errors.Is(err, services.ErrInvalidCredentials) {
		c.renderError(w, r, "Le mot de passe actuel est incorrect.")
		return
	}
	if errors.Is(err, services.ErrPasswordTooShort) {
		c.renderError(w, r, "Le nouveau mot de passe doit contenir au moins 8 caractères.")
		return
	}

	c.Logger().Error("change password failed", "error", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

// renderError réaffiche le formulaire de mot de passe avec un message d'erreur.
func (c *Controller) renderError(w http.ResponseWriter, r *http.Request, message string) {
	c.Render(w, http.StatusBadRequest, passwordTemplate, &passwordData{
		PageTitle: "Changer mon mot de passe",
		CSRF:      c.CSRFValue(r),
		Operator:  controllers.OperatorFrom(r.Context()),
		Error:     message,
	})
}
