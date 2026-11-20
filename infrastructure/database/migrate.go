package database

import (
	"context"
	"database/sql"
	"fmt"
)

// Migrate applique le schéma du backend puis les ajouts de colonnes.
func Migrate(ctx context.Context, db *sql.DB, queries Queries) error {
	for _, statement := range queries.Schema() {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply migration: %w", err)
		}
	}

	for _, addition := range queries.ColumnAdditions() {
		if err := applyColumnAddition(ctx, db, queries, addition); err != nil {
			return err
		}
	}

	return nil
}

// applyColumnAddition ajoute une colonne si elle n'existe pas déjà.
func applyColumnAddition(ctx context.Context, db *sql.DB, queries Queries, addition ColumnAddition) error {
	exists, err := columnExists(ctx, db, queries, addition.Table, addition.Column)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	if _, err := db.ExecContext(ctx, addition.Definition); err != nil {
		return fmt.Errorf("add column %s.%s: %w", addition.Table, addition.Column, err)
	}
	return nil
}

// columnExists indique si une colonne existe dans une table.
func columnExists(ctx context.Context, db *sql.DB, queries Queries, table, column string) (bool, error) {
	var count int
	if err := db.QueryRowContext(ctx, queries.ColumnExists(table), column).Scan(&count); err != nil {
		return false, fmt.Errorf("check column %s.%s: %w", table, column, err)
	}
	return count > 0, nil
}
