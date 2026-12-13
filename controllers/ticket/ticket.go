// Package ticket contient les contrôleurs HTTP des tickets.
package ticket

import (
	"context"
	"errors"
	"net/http"

	"osl.ifapme.be/controllers"
	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

const (
	newTicketTemplate  = "new_ticket"
	showTicketTemplate = "show_ticket"
	listTicketTemplate = "list_tickets"
	editTicketTemplate = "edit_ticket"
)

// Service décrit les opérations métier des tickets utilisées par le contrôleur.
type Service interface {
	Create(ctx context.Context, in models.NewTicket) (*models.Ticket, error)
	Get(ctx context.Context, token string) (*models.Ticket, error)
	ListTickets(ctx context.Context) ([]*models.Ticket, error)
	Search(ctx context.Context, term string) ([]*models.Ticket, error)
	ListComments(ctx context.Context, ticketID int64) ([]*models.Comment, error)
	AddComment(ctx context.Context, token, author, body string) (*models.Comment, error)
	UpdateTicket(ctx context.Context, token, author string, status models.Status, comment string) (*models.Ticket, error)
}

// Controller gère les pages publiques et opérateur des tickets.
type Controller struct {
	*controllers.Base
	service Service
}

// New construit le contrôleur des tickets.
func New(base *controllers.Base, service Service) *Controller {
	return &Controller{Base: base, service: service}
}

type newTicketData struct {
	PageTitle     string
	CSRF          string
	Title         string
	Description   string
	ReporterName  string
	ReporterEmail string
	Error         string
}

type showTicketData struct {
	PageTitle string
	PublicURL string
	Ticket    *models.Ticket
	Comments  []*models.Comment
	Error     string
}

type listTicketsData struct {
	PageTitle string
	CSRF      string
	Operator  *models.Operator
	Tickets   []*models.Ticket
	Query     string
}

type editTicketData struct {
	PageTitle string
	CSRF      string
	Operator  *models.Operator
	Ticket    *models.Ticket
	Comment   string
	Error     string
}

// Home redirige vers le formulaire de création.
func (c *Controller) Home(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/tickets/new", http.StatusFound)
}

// NewTicket affiche le formulaire de création d'un ticket.
func (c *Controller) NewTicket(w http.ResponseWriter, r *http.Request) {
	token, err := c.CSRFToken(w, r)
	if err != nil {
		c.Logger().Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, newTicketTemplate, &newTicketData{
		PageTitle: "Créer un ticket",
		CSRF:      token,
	})
}

// CreateTicket traite la soumission du formulaire de création.
func (c *Controller) CreateTicket(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := c.ValidateCSRF(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	in := models.NewTicket{
		Title:         r.PostFormValue("title"),
		Description:   r.PostFormValue("description"),
		ReporterName:  r.PostFormValue("reporter_name"),
		ReporterEmail: r.PostFormValue("reporter_email"),
	}

	ticket, err := c.service.Create(r.Context(), in)
	if err != nil {
		if message, ok := validationMessage(err); ok {
			c.Render(w, http.StatusBadRequest, newTicketTemplate, &newTicketData{
				PageTitle:     "Créer un ticket",
				CSRF:          c.CSRFValue(r),
				Title:         in.Title,
				Description:   in.Description,
				ReporterName:  in.ReporterName,
				ReporterEmail: in.ReporterEmail,
				Error:         message,
			})
			return
		}

		c.Logger().Error("create ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/tickets/"+ticket.PublicToken, http.StatusSeeOther)
}

// ShowTicket affiche le suivi public d'un ticket via son jeton.
func (c *Controller) ShowTicket(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	ticket, err := c.service.Get(r.Context(), token)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		c.Logger().Error("get ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	comments, err := c.service.ListComments(r.Context(), ticket.ID)
	if err != nil {
		c.Logger().Error("list comments failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, showTicketTemplate, &showTicketData{
		PageTitle: ticket.Title,
		PublicURL: publicURL(r, token),
		Ticket:    ticket,
		Comments:  comments,
	})
}

// ListTickets affiche la liste de tous les tickets (opérateur connecté).
func (c *Controller) ListTickets(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := c.CSRFToken(w, r)
	if err != nil {
		c.Logger().Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	query := r.URL.Query().Get("q")

	var tickets []*models.Ticket
	if query != "" {
		tickets, err = c.service.Search(r.Context(), query)
	} else {
		tickets, err = c.service.ListTickets(r.Context())
	}
	if err != nil {
		c.Logger().Error("list tickets failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, listTicketTemplate, &listTicketsData{
		PageTitle: "Tickets",
		CSRF:      csrfToken,
		Operator:  controllers.OperatorFrom(r.Context()),
		Tickets:   tickets,
		Query:     query,
	})
}

// EditTicket affiche le formulaire de modification d'un ticket.
func (c *Controller) EditTicket(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	ticket, err := c.service.Get(r.Context(), token)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		c.Logger().Error("get ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	csrfToken, err := c.CSRFToken(w, r)
	if err != nil {
		c.Logger().Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusOK, editTicketTemplate, &editTicketData{
		PageTitle: "Modifier le ticket",
		CSRF:      csrfToken,
		Operator:  controllers.OperatorFrom(r.Context()),
		Ticket:    ticket,
	})
}

// UpdateTicket applique un changement de statut accompagné d'un commentaire.
func (c *Controller) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := c.ValidateCSRF(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	token := r.PathValue("token")
	status := models.Status(r.PostFormValue("status"))
	comment := r.PostFormValue("comment")

	_, err := c.service.UpdateTicket(r.Context(), token, controllers.OperatorName(r.Context()), status, comment)
	if err != nil {
		if message, ok := ticketUpdateMessage(err); ok {
			c.renderTicketUpdateError(w, r, token, comment, message)
			return
		}
		if errors.Is(err, services.ErrNotFound) {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		c.Logger().Error("update ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/tickets/"+token, http.StatusSeeOther)
}

// renderTicketUpdateError réaffiche le formulaire de modification avec le
// message d'erreur et la saisie conservée.
func (c *Controller) renderTicketUpdateError(w http.ResponseWriter, r *http.Request, token, comment, message string) {
	ticket, err := c.service.Get(r.Context(), token)
	if err != nil {
		c.Logger().Error("get ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusBadRequest, editTicketTemplate, &editTicketData{
		PageTitle: "Modifier le ticket",
		CSRF:      c.CSRFValue(r),
		Operator:  controllers.OperatorFrom(r.Context()),
		Ticket:    ticket,
		Comment:   comment,
		Error:     message,
	})
}

// AddComment ajoute un commentaire à un ticket identifié par son jeton.
//
// ⚠️ Vulnérabilité volontaire : cet endpoint ne vérifie NI la session NI le
// jeton CSRF, ce qui permet de commenter sans être connecté. Voir
// docs/vulnerabilities/broken-access-control.
func (c *Controller) AddComment(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	token := r.PathValue("token")
	author := r.PostFormValue("author")
	body := r.PostFormValue("comment")

	if _, err := c.service.AddComment(r.Context(), token, author, body); err != nil {
		if errors.Is(err, services.ErrCommentRequired) {
			c.renderCommentError(w, r, token, "Le commentaire est obligatoire.")
			return
		}
		if errors.Is(err, services.ErrNotFound) {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		c.Logger().Error("add comment failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/tickets/"+token, http.StatusSeeOther)
}

// renderCommentError réaffiche le suivi du ticket avec le message d'erreur du
// formulaire de commentaire.
func (c *Controller) renderCommentError(w http.ResponseWriter, r *http.Request, token, message string) {
	ticket, err := c.service.Get(r.Context(), token)
	if err != nil {
		c.Logger().Error("get ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	comments, err := c.service.ListComments(r.Context(), ticket.ID)
	if err != nil {
		c.Logger().Error("list comments failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.Render(w, http.StatusBadRequest, showTicketTemplate, &showTicketData{
		PageTitle: ticket.Title,
		PublicURL: publicURL(r, token),
		Ticket:    ticket,
		Comments:  comments,
		Error:     message,
	})
}

// validationMessage traduit une erreur de validation en message affichable.
func validationMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, services.ErrTitleRequired):
		return "Le titre est obligatoire.", true
	case errors.Is(err, services.ErrTitleTooLong):
		return "Le titre est trop long.", true
	case errors.Is(err, services.ErrDescriptionRequired):
		return "La description est obligatoire.", true
	default:
		return "", false
	}
}

// ticketUpdateMessage traduit une erreur de mise à jour en message affichable.
func ticketUpdateMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, services.ErrInvalidStatus):
		return "Le statut est invalide.", true
	case errors.Is(err, services.ErrCommentRequired):
		return "Le commentaire est obligatoire.", true
	default:
		return "", false
	}
}

// publicURL construit l'URL publique absolue d'un ticket.
func publicURL(r *http.Request, token string) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + "/tickets/" + token
}
