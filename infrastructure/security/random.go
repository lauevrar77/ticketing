package security

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// Generator produit des jetons aléatoires non devinables.
type Generator interface {
	Token() (string, error)
}

// NewTokenGenerator renvoie un générateur de jetons de la taille donnée.
func NewTokenGenerator(size int) Generator {
	return &tokenGenerator{size: size, read: rand.Read}
}

type tokenGenerator struct {
	size int
	read func([]byte) (int, error)
}

// Token renvoie un jeton encodé en hexadécimal.
func (g *tokenGenerator) Token() (string, error) {
	buf := make([]byte, g.size)
	if _, err := g.read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
