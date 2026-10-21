package store

// Enregistrement des drivers database/sql supportés. L'import à blanc déclenche
// l'enregistrement du driver dans database/sql.
import (
	_ "github.com/jackc/pgx/v5/stdlib" // driver "pgx" (PostgreSQL)
	_ "modernc.org/sqlite"             // driver "sqlite" (pur Go, sans cgo)
)
