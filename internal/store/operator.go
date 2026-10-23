package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"osl.ifapme.be/internal/model"
)

const insertOperatorSQL = `INSERT INTO operators
	(email, first_name, last_name, password_hash, created_at)
	VALUES (?, ?, ?, ?, ?)`

// CreateOperator insère un nouvel opérateur.
func (s *SQLStore) CreateOperator(ctx context.Context, o *model.Operator) error {
	_, err := s.db.ExecContext(ctx, s.dialect.Rebind(insertOperatorSQL),
		o.Email,
		o.FirstName,
		o.LastName,
		o.PasswordHash,
		o.CreatedAt.Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert operator: %w", err)
	}
	return nil
}

const selectOperatorByEmailSQL = `SELECT
	id, email, first_name, last_name, password_hash, created_at
	FROM operators WHERE email = ?`

const selectOperatorByIDSQL = `SELECT
	id, email, first_name, last_name, password_hash, created_at
	FROM operators WHERE id = ?`

// GetOperatorByEmail renvoie l'opérateur correspondant à l'email, ou ErrNotFound.
func (s *SQLStore) GetOperatorByEmail(ctx context.Context, email string) (*model.Operator, error) {
	return s.getOperator(ctx, s.dialect.Rebind(selectOperatorByEmailSQL), email)
}

// GetOperatorByID renvoie l'opérateur correspondant à l'identifiant, ou ErrNotFound.
func (s *SQLStore) GetOperatorByID(ctx context.Context, id int64) (*model.Operator, error) {
	return s.getOperator(ctx, s.dialect.Rebind(selectOperatorByIDSQL), id)
}

func (s *SQLStore) getOperator(ctx context.Context, query string, arg any) (*model.Operator, error) {
	operator, err := scanOperator(s.db.QueryRowContext(ctx, query, arg))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return operator, nil
}

const countOperatorsSQL = `SELECT COUNT(*) FROM operators`

// CountOperators renvoie le nombre d'opérateurs enregistrés.
func (s *SQLStore) CountOperators(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, countOperatorsSQL).Scan(&count); err != nil {
		return 0, fmt.Errorf("count operators: %w", err)
	}
	return count, nil
}

// scanOperator lit une ligne d'opérateur et convertit sa date de création.
func scanOperator(row scanner) (*model.Operator, error) {
	var (
		o         model.Operator
		createdAt string
	)
	if err := row.Scan(
		&o.ID,
		&o.Email,
		&o.FirstName,
		&o.LastName,
		&o.PasswordHash,
		&createdAt,
	); err != nil {
		return nil, err
	}

	parsedCreated, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse operator created_at: %w", err)
	}
	o.CreatedAt = parsedCreated

	return &o, nil
}
