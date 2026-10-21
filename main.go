// Commande ticketing : application de ticketing pédagogique (IFAPME Dinant).
package main

import (
	"io"
	"log/slog"
	"os"

	"osl.ifapme.be/internal/app"
	"osl.ifapme.be/internal/config"
)

const defaultConfigPath = "config.yaml"

func main() {
	os.Exit(run(os.Getenv, os.Stderr))
}

// run assemble le logger, charge la configuration et démarre l'application.
// Elle renvoie le code de sortie du programme.
func run(getenv func(string) string, stderr io.Writer) int {
	logger := slog.New(slog.NewTextHandler(stderr, nil))

	cfg, err := config.Load(envOr(getenv, "TICKETING_CONFIG", defaultConfigPath))
	if err != nil {
		logger.Error("load config failed", "error", err)
		return 1
	}

	if err := app.Run(cfg, logger); err != nil {
		logger.Error("run failed", "error", err)
		return 1
	}

	return 0
}

// envOr renvoie la variable d'environnement `key`, ou `fallback` si elle est
// vide ou absente.
func envOr(getenv func(string) string, key, fallback string) string {
	if value := getenv(key); value != "" {
		return value
	}
	return fallback
}
