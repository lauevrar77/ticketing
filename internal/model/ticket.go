// Package model contient les entités métier de l'application.
package model

import "time"

// Status représente l'état d'un ticket.
type Status string

const (
	// StatusNew : ticket nouvellement créé, pas encore pris en charge.
	StatusNew Status = "new"
	// StatusInProgress : ticket en cours de traitement par un technicien.
	StatusInProgress Status = "in_progress"
	// StatusResolved : problème résolu.
	StatusResolved Status = "resolved"
	// StatusClosed : ticket fermé.
	StatusClosed Status = "closed"
)

// Valid indique si le statut est l'un des statuts connus.
func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusResolved, StatusClosed:
		return true
	default:
		return false
	}
}

// Ticket est un ticket du système.
type Ticket struct {
	ID            int64
	PublicToken   string
	Title         string
	Description   string
	ReporterName  string
	ReporterEmail string
	Status        Status
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewTicket contient les données saisies par un usager lors de la création.
type NewTicket struct {
	Title         string
	Description   string
	ReporterName  string
	ReporterEmail string
}
