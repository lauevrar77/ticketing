// Package services définit les ports (interfaces) et les erreurs métier
// partagées par les services applicatifs.
//
// Les services ne dépendent jamais de l'infrastructure : ils déclarent ce dont
// ils ont besoin sous forme d'interfaces, et l'infrastructure les implémente.
package services

import (
	"context"

	"osl.ifapme.be/models"
)

// TicketRepository décrit la persistance des tickets et de leurs commentaires.
type TicketRepository interface {
	CreateTicket(ctx context.Context, ticket *models.Ticket) error
	GetTicketByToken(ctx context.Context, token string) (*models.Ticket, error)
	ListTickets(ctx context.Context) ([]*models.Ticket, error)
	SearchTickets(ctx context.Context, term string) ([]*models.Ticket, error)
	UpdateTicketWithComment(ctx context.Context, ticketID int64, comment *models.Comment) error
	CreateComment(ctx context.Context, comment *models.Comment) error
	ListComments(ctx context.Context, ticketID int64) ([]*models.Comment, error)
}

// OperatorRepository décrit la persistance des opérateurs.
type OperatorRepository interface {
	CreateOperator(ctx context.Context, operator *models.Operator) error
	GetOperatorByEmail(ctx context.Context, email string) (*models.Operator, error)
	AuthenticateOperator(ctx context.Context, email, passwordHash string) (*models.Operator, error)
	GetOperatorByID(ctx context.Context, id int64) (*models.Operator, error)
	ListOperators(ctx context.Context) ([]*models.Operator, error)
	CountOperators(ctx context.Context) (int, error)
	UpdateOperatorPassword(ctx context.Context, id int64, passwordHash string) error
	SetOperatorActive(ctx context.Context, id int64, active bool) error
}

// SessionRepository décrit la persistance des sessions.
type SessionRepository interface {
	CreateSession(ctx context.Context, session *models.Session) error
	GetSession(ctx context.Context, token string) (*models.Session, error)
	DeleteSession(ctx context.Context, token string) error
}

// PasswordHasher hache et vérifie les mots de passe des opérateurs.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

// TokenGenerator produit des jetons aléatoires non devinables.
type TokenGenerator interface {
	Token() (string, error)
}
