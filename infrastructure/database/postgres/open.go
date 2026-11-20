package postgres

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // pilote PostgreSQL
)

// Open ouvre une base PostgreSQL à partir d'un DSN.
func Open(dsn string) (*sql.DB, error) {
	return openWith("pgx", dsn, sql.Open)
}

// openWith permet d'injecter l'ouvreur dans les tests.
func openWith(driver, dsn string, openFn func(string, string) (*sql.DB, error)) (*sql.DB, error) {
	db, err := openFn(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	return db, nil
}
