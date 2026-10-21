package handler

import (
	"crypto/subtle"
	"errors"
	"net/http"

	"osl.ifapme.be/internal/random"
)

// ErrCSRF est renvoyé lorsqu'un jeton CSRF est absent ou invalide.
var ErrCSRF = errors.New("invalid csrf token")

const (
	csrfCookieName = "csrf_token"
	csrfFieldName  = "csrf_token"
)

// CSRF protège les formulaires contre les requêtes forgées.
type CSRF struct {
	tokens random.Generator
}

// NewCSRF construit le gestionnaire CSRF.
func NewCSRF(tokens random.Generator) *CSRF {
	return &CSRF{tokens: tokens}
}

// Token renvoie le jeton CSRF de la requête, en le créant et le déposant en
// cookie si nécessaire.
func (c *CSRF) Token(w http.ResponseWriter, r *http.Request) (string, error) {
	if cookie, err := r.Cookie(csrfCookieName); err == nil && cookie.Value != "" {
		return cookie.Value, nil
	}

	token, err := c.tokens.Token()
	if err != nil {
		return "", err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	return token, nil
}

// Value renvoie la valeur du cookie CSRF de la requête, ou une chaîne vide si
// le cookie est absent. Utilisé pour réafficher un formulaire après validation.
func (c *CSRF) Value(r *http.Request) string {
	cookie, err := r.Cookie(csrfCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// Validate vérifie que le jeton envoyé dans le formulaire correspond au cookie.
func (c *CSRF) Validate(r *http.Request) error {
	cookie, err := r.Cookie(csrfCookieName)
	if err != nil {
		return ErrCSRF
	}
	if cookie.Value == "" {
		return ErrCSRF
	}

	formValue := r.FormValue(csrfFieldName)
	if subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(formValue)) != 1 {
		return ErrCSRF
	}

	return nil
}
