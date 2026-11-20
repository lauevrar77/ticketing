package models

import (
	"testing"
	"time"
)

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
