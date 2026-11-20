package utils

import "testing"

func TestEnvOrReturnsValueWhenSet(t *testing.T) {
	getenv := func(key string) string {
		if key == "TICKETING_CONFIG" {
			return "/custom/config.yaml"
		}
		return ""
	}

	if got := EnvOr(getenv, "TICKETING_CONFIG", "fallback"); got != "/custom/config.yaml" {
		t.Errorf("EnvOr = %q, want /custom/config.yaml", got)
	}
}

func TestEnvOrFallsBack(t *testing.T) {
	getenv := func(string) string { return "" }

	if got := EnvOr(getenv, "TICKETING_CONFIG", "config.yaml"); got != "config.yaml" {
		t.Errorf("EnvOr = %q, want config.yaml", got)
	}
}
