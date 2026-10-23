package model

import "time"

// Session est une session authentifiée d'un opérateur, identifiée par un jeton
// opaque non devinable.
type Session struct {
	Token      string
	OperatorID int64
	CreatedAt  time.Time
	ExpiresAt  time.Time
}

// Expired indique si la session est expirée à l'instant `now`.
func (s *Session) Expired(now time.Time) bool {
	return !now.Before(s.ExpiresAt)
}
