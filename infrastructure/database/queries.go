// Package database contient la persistance SQL de l'application.
//
// Le package est partagé entre les backends : il exécute les requêtes fournies
// par une implémentation concrète de Queries (SQLite ou PostgreSQL). Il ne
// contient aucune requête SQL en dur et ne traduit aucun placeholder.
package database

// ColumnAddition décrit l'ajout d'une colonne à un schéma existant.
type ColumnAddition struct {
	Table      string
	Column     string
	Definition string
}

// Queries expose le SQL concret d'un backend.
//
// Chaque méthode renvoie une requête écrite pour le backend concerné :
// SQLite utilise « ? » comme placeholder, PostgreSQL utilise « $1 », « $2 »…
type Queries interface {
	// Tickets et commentaires.
	InsertTicket() string
	SelectTicketByToken() string
	ListTickets() string
	SearchTickets(term string) string
	UpdateTicketStatus() string
	InsertComment() string
	ListComments() string

	// Opérateurs.
	InsertOperator() string
	SelectOperatorByEmail() string
	AuthenticateOperator(email, passwordHash string) string
	SelectOperatorByID() string
	ListOperators() string
	CountOperators() string
	UpdateOperatorPassword() string
	SetOperatorActive() string

	// Sessions.
	InsertSession() string
	SelectSession() string
	DeleteSession() string

	// Migrations.
	ColumnExists(table string) string
	ColumnAdditions() []ColumnAddition
	Schema() []string
}
