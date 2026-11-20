package services

import "errors"

// Erreurs métier exposées aux couches supérieures.
var (
	// ErrNotFound signale qu'un enregistrement demandé n'existe pas.
	ErrNotFound = errors.New("not found")

	// ErrTitleRequired signale un titre vide.
	ErrTitleRequired = errors.New("title is required")
	// ErrTitleTooLong signale un titre trop long.
	ErrTitleTooLong = errors.New("title is too long")
	// ErrDescriptionRequired signale une description vide.
	ErrDescriptionRequired = errors.New("description is required")
	// ErrInvalidToken signale un jeton de ticket vide.
	ErrInvalidToken = errors.New("invalid token")

	// ErrInvalidCredentials signale un email ou un mot de passe incorrect.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidSession signale une session absente, inconnue ou expirée.
	ErrInvalidSession = errors.New("invalid session")

	// ErrInvalidStatus signale un statut de ticket inconnu.
	ErrInvalidStatus = errors.New("invalid status")
	// ErrCommentRequired signale un commentaire vide.
	ErrCommentRequired = errors.New("comment is required")

	// ErrEmailRequired signale un email d'opérateur vide.
	ErrEmailRequired = errors.New("email is required")
	// ErrEmailTaken signale un email déjà utilisé.
	ErrEmailTaken = errors.New("email is already taken")
	// ErrPasswordTooShort signale un mot de passe trop court.
	ErrPasswordTooShort = errors.New("password is too short")
	// ErrSelfDeactivation signale une tentative de désactivation de son propre compte.
	ErrSelfDeactivation = errors.New("cannot deactivate yourself")
)
