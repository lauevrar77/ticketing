package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"osl.ifapme.be/models"
	"osl.ifapme.be/services"
)

// CreateOperator insère un nouvel opérateur.
func (s *Store) CreateOperator(ctx context.Context, operator *models.Operator) error {
	_, err := s.db.ExecContext(ctx, s.queries.InsertOperator(),
		operator.Email,
		operator.FirstName,
		operator.LastName,
		operator.PasswordHash,
		operator.Active,
		operator.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert operator: %w", err)
	}
	return nil
}

// GetOperatorByEmail renvoie l'opérateur correspondant à l'email, ou
// services.ErrNotFound.
func (s *Store) GetOperatorByEmail(ctx context.Context, email string) (*models.Operator, error) {
	return scanOperatorOrNotFound(s.db.QueryRowContext(ctx, s.queries.SelectOperatorByEmail(), email))
}

// GetOperatorByID renvoie l'opérateur correspondant à l'identifiant, ou
// services.ErrNotFound.
func (s *Store) GetOperatorByID(ctx context.Context, id int64) (*models.Operator, error) {
	return scanOperatorOrNotFound(s.db.QueryRowContext(ctx, s.queries.SelectOperatorByID(), id))
}

// AuthenticateOperator renvoie l'opérateur dont l'email et l'empreinte de mot
// de passe correspondent, ou services.ErrNotFound.
//
// ⚠️ Vulnérabilité volontaire : la requête est construite par concaténation
// (voir les implémentations de Queries), ce qui ouvre une injection SQL.
func (s *Store) AuthenticateOperator(ctx context.Context, email, passwordHash string) (*models.Operator, error) {
	return scanOperatorOrNotFound(s.db.QueryRowContext(ctx, s.queries.AuthenticateOperator(email, passwordHash)))
}

// ListOperators renvoie tous les opérateurs, par ordre de création.
func (s *Store) ListOperators(ctx context.Context) ([]*models.Operator, error) {
	rows, err := s.db.QueryContext(ctx, s.queries.ListOperators())
	if err != nil {
		return nil, fmt.Errorf("query operators: %w", err)
	}
	defer rows.Close()

	operators := make([]*models.Operator, 0)
	for rows.Next() {
		operator, err := scanOperator(rows)
		if err != nil {
			return nil, err
		}
		operators = append(operators, operator)
	}

	return operators, nil
}

// CountOperators renvoie le nombre d'opérateurs enregistrés.
func (s *Store) CountOperators(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, s.queries.CountOperators()).Scan(&count); err != nil {
		return 0, fmt.Errorf("count operators: %w", err)
	}
	return count, nil
}

// UpdateOperatorPassword remplace l'empreinte du mot de passe d'un opérateur.
func (s *Store) UpdateOperatorPassword(ctx context.Context, id int64, passwordHash string) error {
	if _, err := s.db.ExecContext(ctx, s.queries.UpdateOperatorPassword(), passwordHash, id); err != nil {
		return fmt.Errorf("update operator password: %w", err)
	}
	return nil
}

// SetOperatorActive active ou désactive un opérateur.
func (s *Store) SetOperatorActive(ctx context.Context, id int64, active bool) error {
	if _, err := s.db.ExecContext(ctx, s.queries.SetOperatorActive(), active, id); err != nil {
		return fmt.Errorf("set operator active: %w", err)
	}
	return nil
}

// scanOperatorOrNotFound transforme sql.ErrNoRows en services.ErrNotFound.
func scanOperatorOrNotFound(row scanner) (*models.Operator, error) {
	operator, err := scanOperator(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, services.ErrNotFound
		}
		return nil, err
	}
	return operator, nil
}

// scanOperator lit une ligne d'opérateur.
func scanOperator(row scanner) (*models.Operator, error) {
	var operator models.Operator
	if err := row.Scan(
		&operator.ID,
		&operator.Email,
		&operator.FirstName,
		&operator.LastName,
		&operator.PasswordHash,
		&operator.Active,
		&operator.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &operator, nil
}
