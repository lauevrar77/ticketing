package models

import "time"

// Session représente une session authentifiée d'un opérateur.
type Session struct {
	Token      string
	OperatorID int64
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// Expired indique si la session est expirée à l'instant donné.
func (s *Session) Expired(now time.Time) bool {
	return !now.Before(s.ExpiresAt)
}
