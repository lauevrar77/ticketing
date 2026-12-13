// Package auth contient les contrôleurs d'authentification et de session.
package auth

import (
	"context"
	"errors"
	"net/http"

	"osl.ifapme.be/controllers"
	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

const loginTemplate = "login"

const sessionCookieName = "session_token"

// Service décrit les opérations métier d'authentification utilisées par le
// contrôleur.
type Service interface {
	Login(ctx context.Context, email, password string) (string, *models.Operator, error)
	Logout(ctx context.Context, token string) error
	OperatorForSession(ctx context.Context, token string) (*models.Operator, error)
}

// Controller gère le formulaire de connexion, la déconnexion et le garde
// d'authentification.
type Controller struct {
	*controllers.Base
	service Service
}

// New construit le contrôleur d'authentification.
func New(base *controllers.Base, service Service) *Controller {
	return &Controller{Base: base, service: service}
}

type loginData struct {
	PageTitle string
	CSRF      string
	Email     string
	Error     string
}

// LoginForm affiche le formulaire de connexion. Si une session valide existe
// déjà, l'opérateur est redirigé vers la liste des tickets.
func (c *Controller) LoginForm(w http.ResponseWriter, r *http.Request) {
	if _, err := c.service.OperatorForSession(r.Context(), sessionToken(r)); err == nil {
		http.Redirect(w, r, "/tickets", http.StatusFound)
		return
	}

	token, err := c.CSRFToken(w, r)
	if err != nil {
		c.Logger().Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, loginTemplate, &loginData{
		PageTitle: "Connexion",
		CSRF:      token,
	})
}

// Login traite la soumission du formulaire de connexion.
func (c *Controller) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := c.ValidateCSRF(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	token, _, err := c.service.Login(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			c.Render(w, http.StatusUnauthorized, loginTemplate, &loginData{
				PageTitle: "Connexion",
				CSRF:      c.CSRFValue(r),
				Email:     email,
				Error:     "Email ou mot de passe incorrect.",
			})
			return
		}

		c.Logger().Error("login failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, sessionCookie(token))
	http.Redirect(w, r, "/tickets", http.StatusSeeOther)
}

// Logout supprime la session courante et redirige vers le formulaire de
// connexion.
func (c *Controller) Logout(w http.ResponseWriter, r *http.Request) {
	if err := c.ValidateCSRF(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	if err := c.service.Logout(r.Context(), sessionToken(r)); err != nil {
		c.Logger().Error("logout failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, clearSessionCookie())
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// RequireOperator n'exécute `next` que si la requête porte une session valide ;
// sinon il redirige vers le formulaire de connexion.
func (c *Controller) RequireOperator(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		operator, err := c.service.OperatorForSession(r.Context(), sessionToken(r))
		if err != nil {
			if errors.Is(err, services.ErrInvalidSession) {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			c.Logger().Error("resolve session failed", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		next(w, r.WithContext(controllers.WithOperator(r.Context(), operator)))
	}
}

// sessionToken lit le jeton de session du cookie, ou une chaîne vide.
func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// sessionCookie construit le cookie portant un jeton de session.
//
// ⚠️ Vulnérabilité volontaire : le cookie n'est PAS marqué HttpOnly, ce qui
// permet à un script injecté (XSS stockée) de le lire via document.cookie. Voir
// docs/vulnerabilities/stored-xss.
func sessionCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	}
}

// clearSessionCookie construit un cookie de session expiré.
func clearSessionCookie() *http.Cookie {
	cookie := sessionCookie("")
	cookie.MaxAge = -1
	return cookie
}
