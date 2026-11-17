// Package handler contient la couche contrôleur HTTP (MVC).
package handler

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"log/slog"
	"net/http"

	"osl.ifapme.be/internal/model"
)

// Service est la dépendance métier utilisée par les contrôleurs.
type Service interface {
	Create(ctx context.Context, in model.NewTicket) (*model.Ticket, error)
	Get(ctx context.Context, token string) (*model.Ticket, error)
	ListTickets(ctx context.Context) ([]*model.Ticket, error)
	ListComments(ctx context.Context, ticketID int64) ([]*model.Comment, error)
	UpdateTicket(ctx context.Context, token, author string, status model.Status, comment string) (*model.Ticket, error)
	Login(ctx context.Context, email, password string) (string, *model.Operator, error)
	Logout(ctx context.Context, token string) error
	OperatorForSession(ctx context.Context, token string) (*model.Operator, error)
	ChangePassword(ctx context.Context, operatorID int64, current, newPassword string) error
	ListOperators(ctx context.Context) ([]*model.Operator, error)
	SetOperatorActive(ctx context.Context, actorID, targetID int64, active bool) error
	CreateOperator(ctx context.Context, in model.NewOperator) (*model.Operator, string, error)
}

// Renderer rend les vues HTML.
type Renderer interface {
	Render(w io.Writer, name string, data any) error
}

// Handler regroupe les dépendances des contrôleurs.
type Handler struct {
	service  Service
	renderer Renderer
	csrf     *CSRF
	logger   *slog.Logger
}

// New construit le handler HTTP.
func New(service Service, renderer Renderer, csrf *CSRF, logger *slog.Logger) *Handler {
	return &Handler{service: service, renderer: renderer, csrf: csrf, logger: logger}
}

// Routes assemble le routeur de l'application. `webFS` est la racine des
// ressources statiques (les URL `/static/...` correspondent aux chemins
// `<webFS>/static/...`).
func (h *Handler) Routes(webFS fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", h.Home)
	mux.HandleFunc("GET /tickets/new", h.NewTicket)
	mux.HandleFunc("POST /tickets", h.CreateTicket)
	mux.HandleFunc("GET /tickets", h.requireOperator(h.ListTickets))
	mux.HandleFunc("GET /tickets/{token}", h.ShowTicket)
	mux.HandleFunc("GET /tickets/{token}/edit", h.requireOperator(h.EditTicket))
	mux.HandleFunc("POST /tickets/{token}/edit", h.requireOperator(h.UpdateTicket))
	mux.HandleFunc("GET /login", h.LoginForm)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", h.requireOperator(h.Logout))
	mux.HandleFunc("GET /operators", h.requireOperator(h.ListOperators))
	mux.HandleFunc("GET /operators/new", h.requireOperator(h.NewOperator))
	mux.HandleFunc("POST /operators", h.requireOperator(h.CreateOperator))
	mux.HandleFunc("POST /operators/{id}/activate", h.requireOperator(h.ActivateOperator))
	mux.HandleFunc("POST /operators/{id}/deactivate", h.requireOperator(h.DeactivateOperator))
	mux.HandleFunc("GET /account/password", h.requireOperator(h.PasswordForm))
	mux.HandleFunc("POST /account/password", h.requireOperator(h.ChangePassword))
	mux.Handle("GET /static/", http.FileServerFS(webFS))
	return mux
}

func (h *Handler) render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := h.renderer.Render(&buf, name, data); err != nil {
		h.logger.Error("render template failed", "template", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}
