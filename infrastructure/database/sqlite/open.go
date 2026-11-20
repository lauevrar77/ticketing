package sqlite

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // pilote SQLite en Go pur
)

// Open ouvre une base SQLite située au chemin donné.
func Open(path string) (*sql.DB, error) {
	return openWith("sqlite", path, sql.Open)
}

// openWith permet d'injecter l'ouvreur dans les tests.
func openWith(driver, dsn string, openFn func(string, string) (*sql.DB, error)) (*sql.DB, error) {
	db, err := openFn(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	return db, nil
}
