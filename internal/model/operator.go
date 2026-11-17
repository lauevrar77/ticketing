package model

import (
	"strings"
	"time"
)

// Operator est un membre de l'équipe support. Il peut se connecter avec son
// email et un mot de passe, consulter la liste des tickets et les modifier.
type Operator struct {
	ID           int64
	Email        string
	FirstName    string
	LastName     string
	PasswordHash string
	Active       bool
	CreatedAt    time.Time
}

// FullName renvoie le nom complet de l'opérateur, prêt à être affiché.
func (o *Operator) FullName() string {
	return strings.TrimSpace(o.FirstName + " " + o.LastName)
}

// NewOperator contient les données saisies pour créer un opérateur. Le mot de
// passe n'y figure pas : il est généré par le service.
type NewOperator struct {
	Email     string
	FirstName string
	LastName  string
}
