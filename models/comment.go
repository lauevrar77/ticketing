package models

import "time"

// Comment trace une intervention sur un ticket : un commentaire, éventuellement
// accompagné d'un changement de statut.
type Comment struct {
	ID        int64
	TicketID  int64
	Author    string
	Body      string
	OldStatus Status
	NewStatus Status
	CreatedAt time.Time
}
