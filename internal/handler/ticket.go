package handler

import (
	"errors"
	"net/http"

	"osl.ifapme.be/internal/model"
	"osl.ifapme.be/internal/service"
	"osl.ifapme.be/internal/store"
)

const (
	newTicketTemplate  = "new_ticket"
	showTicketTemplate = "show_ticket"
	listTicketTemplate = "list_tickets"
	editTicketTemplate = "edit_ticket"
)

type newTicketData struct {
	PageTitle     string
	CSRF          string
	Error         string
	Title         string
	Description   string
	ReporterName  string
	ReporterEmail string
}

type showTicketData struct {
	PageTitle string
	PublicURL string
	Ticket    *model.Ticket
	Comments  []*model.Comment
}

type listTicketsData struct {
	PageTitle string
	CSRF      string
	Operator  *model.Operator
	Tickets   []*model.Ticket
}

type editTicketData struct {
	PageTitle string
	CSRF      string
	Operator  *model.Operator
	Ticket    *model.Ticket
	Error     string
	Comment   string
}

// Home redirige vers le formulaire de création.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/tickets/new", http.StatusFound)
}

// NewTicket affiche le formulaire de création d'un ticket.
func (h *Handler) NewTicket(w http.ResponseWriter, r *http.Request) {
	token, err := h.csrf.Token(w, r)
	if err != nil {
		h.logger.Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, newTicketTemplate, &newTicketData{
		PageTitle: "Créer un ticket",
		CSRF:      token,
	})
}

// CreateTicket traite la soumission du formulaire de création.
func (h *Handler) CreateTicket(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.csrf.Validate(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	in := model.NewTicket{
		Title:         r.PostFormValue("title"),
		Description:   r.PostFormValue("description"),
		ReporterName:  r.PostFormValue("reporter_name"),
		ReporterEmail: r.PostFormValue("reporter_email"),
	}

	ticket, err := h.service.Create(r.Context(), in)
	if err != nil {
		if message, ok := validationMessage(err); ok {
			h.render(w, http.StatusBadRequest, newTicketTemplate, &newTicketData{
				PageTitle:     "Créer un ticket",
				CSRF:          h.csrf.Value(r),
				Error:         message,
				Title:         in.Title,
				Description:   in.Description,
				ReporterName:  in.ReporterName,
				ReporterEmail: in.ReporterEmail,
			})
			return
		}

		h.logger.Error("create ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/tickets/"+ticket.PublicToken, http.StatusSeeOther)
}

// ShowTicket affiche le suivi public d'un ticket via son jeton.
func (h *Handler) ShowTicket(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	ticket, err := h.service.Get(r.Context(), token)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		h.logger.Error("get ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	comments, err := h.service.ListComments(r.Context(), ticket.ID)
	if err != nil {
		h.logger.Error("list comments failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, showTicketTemplate, &showTicketData{
		PageTitle: ticket.Title,
		PublicURL: publicURL(r, token),
		Ticket:    ticket,
		Comments:  comments,
	})
}

func validationMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, service.ErrTitleRequired):
		return "Le titre est obligatoire.", true
	case errors.Is(err, service.ErrTitleTooLong):
		return "Le titre est trop long.", true
	case errors.Is(err, service.ErrDescriptionRequired):
		return "La description est obligatoire.", true
	default:
		return "", false
	}
}

func publicURL(r *http.Request, token string) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + "/tickets/" + token
}

// ListTickets affiche la liste de tous les tickets (opérateurs connectés).
func (h *Handler) ListTickets(w http.ResponseWriter, r *http.Request) {
	csrfToken, err := h.csrf.Token(w, r)
	if err != nil {
		h.logger.Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	tickets, err := h.service.ListTickets(r.Context())
	if err != nil {
		h.logger.Error("list tickets failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, listTicketTemplate, &listTicketsData{
		PageTitle: "Tickets",
		CSRF:      csrfToken,
		Operator:  operatorFrom(r),
		Tickets:   tickets,
	})
}

// EditTicket affiche le formulaire de modification d'un ticket.
func (h *Handler) EditTicket(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	ticket, err := h.service.Get(r.Context(), token)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		h.logger.Error("get ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	csrfToken, err := h.csrf.Token(w, r)
	if err != nil {
		h.logger.Error("generate csrf token failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, editTicketTemplate, &editTicketData{
		PageTitle: "Modifier le ticket",
		CSRF:      csrfToken,
		Operator:  operatorFrom(r),
		Ticket:    ticket,
	})
}

// UpdateTicket applique un changement de statut accompagné d'un commentaire.
func (h *Handler) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := h.csrf.Validate(r); err != nil {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}

	token := r.PathValue("token")
	status := model.Status(r.PostFormValue("status"))
	comment := r.PostFormValue("comment")

	_, err := h.service.UpdateTicket(r.Context(), token, operatorName(r), status, comment)
	if err != nil {
		if message, ok := ticketUpdateMessage(err); ok {
			h.renderTicketUpdateError(w, r, token, comment, message)
			return
		}
		if errors.Is(err, store.ErrNotFound) {
			http.Error(w, "ticket not found", http.StatusNotFound)
			return
		}
		h.logger.Error("update ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/tickets/"+token, http.StatusSeeOther)
}

// renderTicketUpdateError réaffiche le formulaire de modification avec le
// message d'erreur et la saisie conservée.
func (h *Handler) renderTicketUpdateError(w http.ResponseWriter, r *http.Request, token, comment, message string) {
	ticket, err := h.service.Get(r.Context(), token)
	if err != nil {
		h.logger.Error("get ticket failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusBadRequest, editTicketTemplate, &editTicketData{
		PageTitle: "Modifier le ticket",
		CSRF:      h.csrf.Value(r),
		Operator:  operatorFrom(r),
		Ticket:    ticket,
		Error:     message,
		Comment:   comment,
	})
}

// operatorName renvoie le nom de l'opérateur placé dans le contexte, ou une
// chaîne vide.
func operatorName(r *http.Request) string {
	if operator := operatorFrom(r); operator != nil {
		return operator.FullName()
	}
	return ""
}

// ticketUpdateMessage traduit une erreur de validation de mise à jour en
// message affichable.
func ticketUpdateMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, service.ErrInvalidStatus):
		return "Le statut est invalide.", true
	case errors.Is(err, service.ErrCommentRequired):
		return "Le commentaire est obligatoire.", true
	default:
		return "", false
	}
}
