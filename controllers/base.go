// Package controllers contient la couche HTTP (contrôleurs). Il ne dépend que
// des modèles et des interfaces de services : jamais de l'infrastructure.
package controllers

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"

	"osl.ifapme.be/models"
)

// Renderer rend les vues HTML.
type Renderer interface {
	Render(w io.Writer, name string, data any) error
}

// CSRF protège les formulaires contre les requêtes forgées.
type CSRF interface {
	Token(w http.ResponseWriter, r *http.Request) (string, error)
	Value(r *http.Request) string
	Validate(r *http.Request) error
}

// Base regroupe les dépendances communes aux contrôleurs.
type Base struct {
	renderer Renderer
	csrf     CSRF
	logger   *slog.Logger
}

// New construit une base de contrôleur.
func New(renderer Renderer, csrf CSRF, logger *slog.Logger) *Base {
	return &Base{renderer: renderer, csrf: csrf, logger: logger}
}

// Render exécute le template nommé et écrit la réponse HTML.
func (b *Base) Render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := b.renderer.Render(&buf, name, data); err != nil {
		b.logger.Error("render template failed", "template", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

// CSRFToken renvoie le jeton CSRF de la requête, en le créant au besoin.
func (b *Base) CSRFToken(w http.ResponseWriter, r *http.Request) (string, error) {
	return b.csrf.Token(w, r)
}

// CSRFValue renvoie le jeton CSRF déjà présent dans la requête.
func (b *Base) CSRFValue(r *http.Request) string {
	return b.csrf.Value(r)
}

// ValidateCSRF vérifie le jeton CSRF soumis avec le formulaire.
func (b *Base) ValidateCSRF(r *http.Request) error {
	return b.csrf.Validate(r)
}

// Logger expose le logger du contrôleur.
func (b *Base) Logger() *slog.Logger {
	return b.logger
}

type contextKey struct{}

var operatorContextKey contextKey

// WithOperator attache l'opérateur connecté au contexte de la requête.
func WithOperator(ctx context.Context, operator *models.Operator) context.Context {
	return context.WithValue(ctx, operatorContextKey, operator)
}

// OperatorFrom extrait l'opérateur connecté du contexte, ou nil.
func OperatorFrom(ctx context.Context) *models.Operator {
	operator, _ := ctx.Value(operatorContextKey).(*models.Operator)
	return operator
}

// OperatorID renvoie l'identifiant de l'opérateur connecté, ou 0.
func OperatorID(ctx context.Context) int64 {
	if operator := OperatorFrom(ctx); operator != nil {
		return operator.ID
	}
	return 0
}

// OperatorName renvoie le nom complet de l'opérateur connecté, ou une chaîne vide.
func OperatorName(ctx context.Context) string {
	if operator := OperatorFrom(ctx); operator != nil {
		return operator.FullName()
	}
	return ""
}
