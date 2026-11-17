package store

import (
	"strconv"
	"strings"
)

// Dialect identifie le backend SQL utilisé.
type Dialect int

const (
	// SQLite : base de données fichier, driver moderne "sqlite".
	SQLite Dialect = iota
	// Postgres : base PostgreSQL, driver "pgx".
	Postgres
)

// DriverName renvoie le nom du driver database/sql associé au dialecte.
func (d Dialect) DriverName() string {
	if d == Postgres {
		return "pgx"
	}
	return "sqlite"
}

// Placeholder renvoie le marqueur de paramètre pour la position donnée (1-based).
// SQLite utilise "?" et Postgres utilise "$n".
func (d Dialect) Placeholder(position int) string {
	if d == Postgres {
		return "$" + strconv.Itoa(position)
	}
	return "?"
}

// Rebind convertit une requête écrite avec des marqueurs "?" vers la syntaxe du
// dialecte. Pour SQLite, la requête est renvoyée telle quelle.
func (d Dialect) Rebind(query string) string {
	if d != Postgres {
		return query
	}

	var b strings.Builder
	position := 0
	for _, r := range query {
		if r == '?' {
			position++
			b.WriteString("$")
			b.WriteString(strconv.Itoa(position))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ColumnExistsQuery renvoie une requête comptant les colonnes de `table`
// portant le nom passé en paramètre (`?`). Sert aux migrations additives.
func (d Dialect) ColumnExistsQuery(table string) string {
	if d == Postgres {
		return "SELECT COUNT(*) FROM information_schema.columns WHERE table_name = '" + table + "' AND column_name = ?"
	}
	return "SELECT COUNT(*) FROM pragma_table_info('" + table + "') WHERE name = ?"
}

// Schema renvoie les instructions DDL créant les tables du dialecte.
func (d Dialect) Schema() []string {
	pk := "INTEGER PRIMARY KEY AUTOINCREMENT"
	if d == Postgres {
		pk = "BIGSERIAL PRIMARY KEY"
	}

	return []string{
		"CREATE TABLE IF NOT EXISTS tickets (" +
			"id " + pk + "," +
			"public_token TEXT NOT NULL UNIQUE," +
			"title TEXT NOT NULL," +
			"description TEXT NOT NULL," +
			"reporter_name TEXT NOT NULL DEFAULT ''," +
			"reporter_email TEXT NOT NULL DEFAULT ''," +
			"status TEXT NOT NULL DEFAULT 'new'," +
			"created_at TEXT NOT NULL," +
			"updated_at TEXT NOT NULL" +
			")",
		"CREATE TABLE IF NOT EXISTS ticket_comments (" +
			"id " + pk + "," +
			"ticket_id INTEGER NOT NULL REFERENCES tickets(id)," +
			"author TEXT NOT NULL," +
			"body TEXT NOT NULL," +
			"old_status TEXT NOT NULL DEFAULT ''," +
			"new_status TEXT NOT NULL DEFAULT ''," +
			"created_at TEXT NOT NULL" +
			")",
		"CREATE TABLE IF NOT EXISTS operators (" +
			"id " + pk + "," +
			"email TEXT NOT NULL UNIQUE," +
			"first_name TEXT NOT NULL DEFAULT ''," +
			"last_name TEXT NOT NULL DEFAULT ''," +
			"password_hash TEXT NOT NULL," +
			"active INTEGER NOT NULL DEFAULT 1," +
			"created_at TEXT NOT NULL" +
			")",
		"CREATE TABLE IF NOT EXISTS sessions (" +
			"token TEXT PRIMARY KEY," +
			"operator_id INTEGER NOT NULL REFERENCES operators(id)," +
			"created_at TEXT NOT NULL," +
			"expires_at TEXT NOT NULL" +
			")",
	}
}
