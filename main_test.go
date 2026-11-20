package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"osl.ifapme.be/utils"
)

func TestEnvOrReturnsValueWhenSet(t *testing.T) {
	getenv := func(key string) string {
		if key == "TICKETING_CONFIG" {
			return "/custom/config.yaml"
		}
		return ""
	}

	if got := utils.EnvOr(getenv, "TICKETING_CONFIG", "fallback"); got != "/custom/config.yaml" {
		t.Errorf("envOr = %q, want /custom/config.yaml", got)
	}
}

func TestEnvOrFallsBack(t *testing.T) {
	getenv := func(string) string { return "" }

	if got := utils.EnvOr(getenv, "TICKETING_CONFIG", "config.yaml"); got != "config.yaml" {
		t.Errorf("envOr = %q, want config.yaml", got)
	}
}

func TestRunFailsWhenConfigMissing(t *testing.T) {
	getenv := func(key string) string {
		if key == "TICKETING_CONFIG" {
			return filepath.Join(t.TempDir(), "missing.yaml")
		}
		return ""
	}

	if code := run(getenv, io.Discard); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}

func TestRunFailsWhenServeFails(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	content := "server:\n  addr: \"localhost\"\ndatabase:\n  driver: sqlite\n  sqlite:\n    path: " +
		filepath.Join(t.TempDir(), "main-test.db") + "\n"
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	getenv := func(key string) string {
		if key == "TICKETING_CONFIG" {
			return configPath
		}
		return ""
	}

	if code := run(getenv, io.Discard); code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
}
