package security

import (
	"crypto/rand"
	"errors"
	"strings"
	"testing"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("no entropy") }

func testHasher() *Hasher {
	return &Hasher{iterations: 1000, keyLength: 32, rand: rand.Reader}
}

func TestNewHasherUsesDefaults(t *testing.T) {
	h := NewHasher()

	if h.iterations != defaultIterations {
		t.Errorf("iterations = %d, want %d", h.iterations, defaultIterations)
	}
	if h.keyLength != defaultKeyLength {
		t.Errorf("keyLength = %d, want %d", h.keyLength, defaultKeyLength)
	}
	if h.rand == nil {
		t.Error("rand reader should be set")
	}
}

func TestHashAndVerifyRoundTrip(t *testing.T) {
	h := testHasher()

	encoded, err := h.Hash("s3cret")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}

	if !strings.HasPrefix(encoded, algorithm+"$1000$") {
		t.Errorf("encoded = %q, want prefix %q", encoded, algorithm+"$1000$")
	}
	if !h.Verify(encoded, "s3cret") {
		t.Error("Verify should accept the correct password")
	}
	if h.Verify(encoded, "wrong") {
		t.Error("Verify should reject a wrong password")
	}
}

func TestHashProducesDistinctSalts(t *testing.T) {
	h := testHasher()

	first, err := h.Hash("same")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	second, err := h.Hash("same")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}

	if first == second {
		t.Error("two hashes of the same password should differ (random salt)")
	}
}

func TestHashSaltError(t *testing.T) {
	h := &Hasher{iterations: 1000, keyLength: 32, rand: failingReader{}}

	_, err := h.Hash("s3cret")
	if err == nil || !strings.Contains(err.Error(), "generate salt") {
		t.Errorf("error = %v, want generate salt error", err)
	}
}

func TestHashDeriveError(t *testing.T) {
	h := &Hasher{iterations: 1000, keyLength: 0, rand: rand.Reader}

	_, err := h.Hash("s3cret")
	if err == nil || !strings.Contains(err.Error(), "derive key") {
		t.Errorf("error = %v, want derive key error", err)
	}
}

func TestVerifyMalformedHash(t *testing.T) {
	h := testHasher()

	valid, err := h.Hash("s3cret")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	parts := strings.Split(valid, "$")

	tests := []struct {
		name    string
		encoded string
	}{
		{name: "too few parts", encoded: strings.Join(parts[:3], "$")},
		{name: "too many parts", encoded: valid + "$extra"},
		{name: "wrong algorithm", encoded: "scrypt$1000$" + parts[2] + "$" + parts[3]},
		{name: "bad iterations", encoded: algorithm + "$notanumber$" + parts[2] + "$" + parts[3]},
		{name: "bad salt", encoded: algorithm + "$1000$!!!$" + parts[3]},
		{name: "bad key", encoded: algorithm + "$1000$" + parts[2] + "$!!!"},
		{name: "empty key", encoded: algorithm + "$1000$" + parts[2] + "$"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if h.Verify(tc.encoded, "s3cret") {
				t.Errorf("Verify(%q) = true, want false", tc.encoded)
			}
		})
	}
}
