// Package models contient les entités métier de l'application.
//
// Les modèles ne dépendent d'aucun package applicatif : ils ne connaissent ni
// la base de données, ni le HTTP, ni les templates. Ils restent ainsi au centre
// de l'architecture, sans dépendance sortante.
package models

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

// Valid indique si le statut est un statut connu.
func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusResolved, StatusClosed:
		return true
	default:
		return false
	}
}

// Ticket représente une demande d'assistance.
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

// NewTicket porte les champs saisis par un usager lors de la création.
type NewTicket struct {
	Title         string
	Description   string
	ReporterName  string
	ReporterEmail string
}
