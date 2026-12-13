// Package sqlite fournit le backend SQLite : ouverture de la base, requêtes
// concrètes et schéma.
package sqlite

import "osl.ifapme.be/infrastructure/database"

// Queries contient le SQL concret de SQLite. Les placeholders sont « ? ».
type Queries struct{}

// InsertTicket insère un ticket.
func (Queries) InsertTicket() string {
	return `INSERT INTO tickets
		(public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
}

// SelectTicketByToken sélectionne un ticket par son jeton public.
func (Queries) SelectTicketByToken() string {
	return `SELECT
		id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at
		FROM tickets WHERE public_token = ?`
}

// ListTickets liste tous les tickets, du plus récent au plus ancien.
func (Queries) ListTickets() string {
	return `SELECT
		id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at
		FROM tickets ORDER BY created_at DESC, id DESC`
}

// SearchTickets recherche les tickets dont le titre contient le terme.
//
// ⚠️ Vulnérabilité volontaire : le terme est concaténé au SQL au lieu d'être
// paramétré, ce qui ouvre une injection SQL (UNION SELECT) dont le résultat est
// affiché dans la liste des tickets. Voir docs/vulnerabilities/union-injection.
func (Queries) SearchTickets(term string) string {
	return `SELECT
		id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at
		FROM tickets WHERE title LIKE '%` + term + `%' ORDER BY created_at DESC, id DESC`
}

// UpdateTicketStatus met à jour le statut et la date de modification d'un ticket.
func (Queries) UpdateTicketStatus() string {
	return `UPDATE tickets SET status = ?, updated_at = ? WHERE id = ?`
}

// InsertComment insère un commentaire.
func (Queries) InsertComment() string {
	return `INSERT INTO ticket_comments
		(ticket_id, author, body, old_status, new_status, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`
}

// ListComments liste les commentaires d'un ticket, du plus ancien au plus récent.
func (Queries) ListComments() string {
	return `SELECT
		id, ticket_id, author, body, old_status, new_status, created_at
		FROM ticket_comments WHERE ticket_id = ? ORDER BY created_at ASC, id ASC`
}

// InsertOperator insère un opérateur.
func (Queries) InsertOperator() string {
	return `INSERT INTO operators
		(email, first_name, last_name, password_hash, active, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`
}

// SelectOperatorByEmail sélectionne un opérateur par email.
func (Queries) SelectOperatorByEmail() string {
	return `SELECT
		id, email, first_name, last_name, password_hash, active, created_at
		FROM operators WHERE email = ?`
}

// AuthenticateOperator sélectionne un opérateur par email et empreinte de mot
// de passe.
//
// ⚠️ Vulnérabilité volontaire : la requête est construite par concaténation
// au lieu d'être paramétrée, ce qui ouvre une injection SQL. Voir
// docs/vulnerabilities/sql-injection.
func (Queries) AuthenticateOperator(email, passwordHash string) string {
	return `SELECT
		id, email, first_name, last_name, password_hash, active, created_at
		FROM operators WHERE email = '` + email + `' AND password_hash = '` + passwordHash + `'`
}

// SelectOperatorByID sélectionne un opérateur par identifiant.
func (Queries) SelectOperatorByID() string {
	return `SELECT
		id, email, first_name, last_name, password_hash, active, created_at
		FROM operators WHERE id = ?`
}

// ListOperators liste tous les opérateurs.
func (Queries) ListOperators() string {
	return `SELECT
		id, email, first_name, last_name, password_hash, active, created_at
		FROM operators ORDER BY id ASC`
}

// CountOperators compte les opérateurs.
func (Queries) CountOperators() string {
	return `SELECT COUNT(*) FROM operators`
}

// UpdateOperatorPassword met à jour le hachage du mot de passe.
func (Queries) UpdateOperatorPassword() string {
	return `UPDATE operators SET password_hash = ? WHERE id = ?`
}

// SetOperatorActive active ou désactive un opérateur.
func (Queries) SetOperatorActive() string {
	return `UPDATE operators SET active = ? WHERE id = ?`
}

// InsertSession insère une session.
func (Queries) InsertSession() string {
	return `INSERT INTO sessions (token, operator_id, created_at, expires_at)
		VALUES (?, ?, ?, ?)`
}

// SelectSession sélectionne une session par son jeton.
func (Queries) SelectSession() string {
	return `SELECT token, operator_id, created_at, expires_at FROM sessions WHERE token = ?`
}

// DeleteSession supprime une session.
func (Queries) DeleteSession() string {
	return `DELETE FROM sessions WHERE token = ?`
}

// ColumnExists renvoie une requête qui compte la colonne donnée dans une table.
func (Queries) ColumnExists(table string) string {
	return "SELECT COUNT(*) FROM pragma_table_info('" + table + "') WHERE name = ?"
}

// ColumnAdditions contient les colonnes ajoutées aux schémas existants.
func (Queries) ColumnAdditions() []database.ColumnAddition {
	return []database.ColumnAddition{
		{
			Table:      "operators",
			Column:     "active",
			Definition: "ALTER TABLE operators ADD COLUMN active BOOLEAN NOT NULL DEFAULT TRUE",
		},
	}
}

// Schema renvoie le DDL de SQLite.
func (Queries) Schema() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS tickets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			public_token TEXT NOT NULL UNIQUE,
			title TEXT NOT NULL,
			description TEXT NOT NULL,
			reporter_name TEXT NOT NULL DEFAULT '',
			reporter_email TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'new',
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS ticket_comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ticket_id INTEGER NOT NULL REFERENCES tickets(id),
			author TEXT NOT NULL,
			body TEXT NOT NULL,
			old_status TEXT NOT NULL DEFAULT '',
			new_status TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS operators (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL UNIQUE,
			first_name TEXT NOT NULL DEFAULT '',
			last_name TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL,
			active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at DATETIME NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token TEXT PRIMARY KEY,
			operator_id INTEGER NOT NULL REFERENCES operators(id),
			created_at DATETIME NOT NULL,
			expires_at DATETIME NOT NULL
		)`,
	}
}
