package security

import (
	"errors"
	"testing"
)

func TestNewTokenGeneratorProducesExpectedLength(t *testing.T) {
	g := NewTokenGenerator(8)

	token, err := g.Token()
	if err != nil {
		t.Fatalf("Token returned error: %v", err)
	}
	if len(token) != 16 {
		t.Errorf("token length = %d, want 16", len(token))
	}
}

func TestTokenEncodesBytesAsHex(t *testing.T) {
	g := &tokenGenerator{
		size: 4,
		read: func(b []byte) (int, error) {
			for i := range b {
				b[i] = byte(i)
			}
			return len(b), nil
		},
	}

	token, err := g.Token()
	if err != nil {
		t.Fatalf("Token returned error: %v", err)
	}
	if token != "00010203" {
		t.Errorf("token = %q, want %q", token, "00010203")
	}
}

func TestTokenPropagatesReadError(t *testing.T) {
	g := &tokenGenerator{
		size: 8,
		read: func([]byte) (int, error) {
			return 0, errors.New("entropy source down")
		},
	}

	token, err := g.Token()
	if err == nil {
		t.Fatal("Token should fail when the reader fails")
	}
	if token != "" {
		t.Errorf("token = %q, want empty on error", token)
	}
}
