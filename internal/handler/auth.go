package handler

import (
	"context"
	"errors"
	"net/http"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/service"
)

const loginTemplate = "login"

const (
	sessionCookieName = "session_token"
)

// contextKey est un type privé pour la clé de contexte de l'opérateur.
type contextKey struct{}

// operatorContextKey porte l'opérateur authentifié dans le contexte.
var operatorContextKey contextKey

type loginData struct {
	PageTitle string
	CSRF      string
	Email     string
	Error     string
}

// LoginForm affiche le formulaire de connexion. Si une session valide existe
// déjà, l'opérateur est redirigé vers la liste des tickets.
func (h *Handler) LoginForm(w http.ResponseWriter, r *http.Request) {
	if _, err := h.service.OperatorForSession(r.Context(), sessionToken(r)); err == nil {
		http.Redirect(w, r, "/tickets", http.StatusFound)
		return
	}

	token, err := h.csrf.Token(w, r)
	if err != nil {
		h.logger.Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, loginTemplate, &loginData{
		PageTitle: "Connexion",
		CSRF:      token,
	})
}

// Login traite la soumission du formulaire de connexion.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.csrf.Validate(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	email := r.PostFormValue("email")
	password := r.PostFormValue("password")

	token, _, err := h.service.Login(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			h.render(w, http.StatusUnauthorized, loginTemplate, &loginData{
				PageTitle: "Connexion",
				CSRF:      h.csrf.Value(r),
				Email:     email,
				Error:     "Email ou mot de passe incorrect.",
			})
			return
		}

		h.logger.Error("login failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, sessionCookie(token))
	http.Redirect(w, r, "/tickets", http.StatusSeeOther)
}

// Logout supprime la session courante et redirige vers le formulaire de
// connexion.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.csrf.Validate(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	if err := h.service.Logout(r.Context(), sessionToken(r)); err != nil {
		h.logger.Error("logout failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, clearSessionCookie())
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// requireOperator n'exécute `next` que si la requête porte une session valide ;
// sinon il redirige vers le formulaire de connexion.
func (h *Handler) requireOperator(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		operator, err := h.service.OperatorForSession(r.Context(), sessionToken(r))
		if err != nil {
			if errors.Is(err, service.ErrInvalidSession) {
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}
			h.logger.Error("resolve session failed", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		next(w, r.WithContext(context.WithValue(r.Context(), operatorContextKey, operator)))
	}
}

// operatorFrom renvoie l'opérateur placé dans le contexte par requireOperator.
func operatorFrom(r *http.Request) *model.Operator {
	operator, _ := r.Context().Value(operatorContextKey).(*model.Operator)
	return operator
}

// operatorID renvoie l'identifiant de l'opérateur placé dans le contexte, ou 0.
func operatorID(r *http.Request) int64 {
	if operator := operatorFrom(r); operator != nil {
		return operator.ID
	}
	return 0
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
func sessionCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

// clearSessionCookie construit un cookie de session expiré.
func clearSessionCookie() *http.Cookie {
	cookie := sessionCookie("")
	cookie.MaxAge = -1
	return cookie
}
