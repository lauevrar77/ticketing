package database

import "database/sql"

// scanner est l'interface commune à *sql.Row et *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// Store exécute les requêtes du backend choisi.
type Store struct {
	db      *sql.DB
	queries Queries
}

// New construit un Store adossé au pool de connexions et au jeu de requêtes.
func New(db *sql.DB, queries Queries) *Store {
	return &Store{db: db, queries: queries}
}
