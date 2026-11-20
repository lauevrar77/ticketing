package models

import (
	"strings"
	"time"
)

// Operator représente un membre du support. Il peut se connecter, consulter les
// tickets et les modifier.
type Operator struct {
	ID           int64
	Email        string
	FirstName    string
	LastName     string
	PasswordHash string
	Active       bool
	CreatedAt    time.Time
}

// FullName renvoie le nom complet, sans espaces superflus.
func (o *Operator) FullName() string {
	return strings.TrimSpace(o.FirstName + " " + o.LastName)
}

// NewOperator porte les champs saisis pour créer un opérateur. Le mot de passe
// n'y figure pas : il est généré par le service.
type NewOperator struct {
	Email     string
	FirstName string
	LastName  string
}
