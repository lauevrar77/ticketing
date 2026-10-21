// Package random fournit la génération de jetons aléatoires non devinables
// utilisés pour les URL privées des tickets et les jetons CSRF.
package random

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// Generator produit des jetons aléatoires.
type Generator interface {
	Token() (string, error)
}

type tokenGenerator struct {
	size int
	read func([]byte) (int, error)
}

// NewTokenGenerator renvoie un générateur produisant des jetons hexadécimaux de
// `size` octets (soit 2*size caractères). La source d'aléa est crypto/rand.
func NewTokenGenerator(size int) Generator {
	return &tokenGenerator{size: size, read: rand.Read}
}

// Token génère un nouveau jeton.
func (g *tokenGenerator) Token() (string, error) {
	buf := make([]byte, g.size)
	if _, err := g.read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
