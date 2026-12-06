package security

import "testing"

func TestNewHasher(t *testing.T) {
	h := NewHasher()
	if h == nil {
		t.Fatal("NewHasher returned nil")
	}
}

func TestHashAndVerifyRoundTrip(t *testing.T) {
	h := NewHasher()

	encoded, err := h.Hash("s3cret")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	if len(encoded) != 64 {
		t.Errorf("Hash length = %d, want 64 (SHA-256 hex)", len(encoded))
	}
	if !h.Verify(encoded, "s3cret") {
		t.Error("Verify should accept the correct password")
	}
	if h.Verify(encoded, "wrong") {
		t.Error("Verify should reject a wrong password")
	}
}

func TestHashIsDeterministic(t *testing.T) {
	h := NewHasher()

	first, err := h.Hash("same")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	second, err := h.Hash("same")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}

	if first != second {
		t.Errorf("hashes differ: %q vs %q (unsalted SHA-256 must be deterministic)", first, second)
	}
}

func TestHashKnownValue(t *testing.T) {
	h := NewHasher()

	got, err := h.Hash("password")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	const want = "5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8"
	if got != want {
		t.Errorf("Hash(%q) = %q, want %q", "password", got, want)
	}
}

func TestVerifyRejectsForeignHash(t *testing.T) {
	h := NewHasher()

	if h.Verify("", "s3cret") {
		t.Error("Verify with an empty hash should be false")
	}
	if h.Verify("deadbeef", "s3cret") {
		t.Error("Verify with a foreign hash should be false")
	}
}
