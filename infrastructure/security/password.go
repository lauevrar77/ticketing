// Package security regroupe les primitives de sécurité : hachage des mots de
// passe, génération de jetons et protection CSRF.
package security

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	// algorithm identifie la fonction de dérivation utilisée dans l'encodage.
	algorithm = "pbkdf2_sha256"

	// defaultIterations est le nombre d'itérations par défaut.
	defaultIterations = 100000

	// defaultKeyLength est la longueur de la clé dérivée, en octets.
	defaultKeyLength = 32

	// saltLength est la longueur du sel aléatoire, en octets.
	saltLength = 16
)

// Hasher hache et vérifie les mots de passe. Les paramètres (itérations,
// longueur de clé, source d'aléa) sont injectables pour les tests.
type Hasher struct {
	iterations int
	keyLength  int
	rand       io.Reader
}

// NewHasher renvoie un hachage configuré avec les paramètres par défaut.
func NewHasher() *Hasher {
	return &Hasher{iterations: defaultIterations, keyLength: defaultKeyLength, rand: rand.Reader}
}

// Hash dérive et encode le mot de passe sous la forme
// `pbkdf2_sha256$<iterations>$<salt-b64>$<key-b64>`.
func (h *Hasher) Hash(plain string) (string, error) {
	salt := make([]byte, saltLength)
	if _, err := io.ReadFull(h.rand, salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	key, err := deriveKey(plain, salt, h.iterations, h.keyLength)
	if err != nil {
		return "", fmt.Errorf("derive key: %w", err)
	}

	return encode(salt, h.iterations, key), nil
}

// Verify indique si le mot de passe en clair correspond au hachage encodé.
// Toute anomalie de format renvoie false, jamais une erreur.
func (h *Hasher) Verify(encoded, plain string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 {
		return false
	}
	if parts[0] != algorithm {
		return false
	}

	iterations, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}

	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}

	got, err := deriveKey(plain, salt, iterations, len(want))
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(got, want) == 1
}

// deriveKey appelle PBKDF2-HMAC-SHA256.
func deriveKey(plain string, salt []byte, iterations, keyLength int) ([]byte, error) {
	return pbkdf2.Key(sha256.New, plain, salt, iterations, keyLength)
}

// encode assemble la représentation textuelle d'un hachage.
func encode(salt []byte, iterations int, key []byte) string {
	return strings.Join([]string{
		algorithm,
		strconv.Itoa(iterations),
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	}, "$")
}
