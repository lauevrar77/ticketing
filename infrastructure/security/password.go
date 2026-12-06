// Package security regroupe les primitives de sécurité : hachage des mots de
// passe, génération de jetons et protection CSRF.
//
// ⚠️ Vulnérabilité volontaire : le hachage des mots de passe est un SHA-256
// NON salé (rapide et déterministe). Voir docs/vulnerabilities/unsalted-hashing.
package security

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// Hasher hache et vérifie les mots de passe.
//
// Le hachage est un SHA-256 non salé : deux appels avec le même mot de passe
// produisent la même empreinte, ce qui rend la comparaison possible directement
// en SQL (et la valeur vulnérable au brute force hors ligne).
type Hasher struct{}

// NewHasher renvoie un hacheur SHA-256 non salé.
func NewHasher() *Hasher {
	return &Hasher{}
}

// Hash renvoie l'empreinte SHA-256 du mot de passe, encodée en hexadécimal.
func (h *Hasher) Hash(plain string) (string, error) {
	return digest(plain), nil
}

// Verify compare l'empreinte du mot de passe en clair à l'empreinte encodée.
func (h *Hasher) Verify(encoded, plain string) bool {
	return subtle.ConstantTimeCompare([]byte(encoded), []byte(digest(plain))) == 1
}

// digest calcule l'empreinte SHA-256 hexadécimale d'une chaîne.
func digest(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
