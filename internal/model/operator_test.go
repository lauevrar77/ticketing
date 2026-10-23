package model

import (
	"testing"
	"time"
)

func TestOperatorFullName(t *testing.T) {
	tests := []struct {
		name string
		op   Operator
		want string
	}{
		{name: "first and last", op: Operator{FirstName: "Ada", LastName: "Lovelace"}, want: "Ada Lovelace"},
		{name: "first only", op: Operator{FirstName: "Ada"}, want: "Ada"},
		{name: "last only", op: Operator{LastName: "Lovelace"}, want: "Lovelace"},
		{name: "empty", op: Operator{}, want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.op.FullName(); got != tc.want {
				t.Errorf("FullName = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSessionExpired(t *testing.T) {
	now := time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)

	before := &Session{ExpiresAt: now.Add(time.Minute)}
	if before.Expired(now) {
		t.Error("session expiring in the future should not be expired")
	}

	at := &Session{ExpiresAt: now}
	if !at.Expired(now) {
		t.Error("session expiring exactly now should be expired")
	}

	after := &Session{ExpiresAt: now.Add(-time.Minute)}
	if !after.Expired(now) {
		t.Error("session expired in the past should be expired")
	}
}
