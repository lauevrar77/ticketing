// Commande ticketing : application de ticketing pédagogique (IFAPME Dinant).
package main

import (
	"io"
	"log/slog"
	"os"

	"osl.ifapme.be/infrastructure/app"
	"osl.ifapme.be/infrastructure/config"
	"osl.ifapme.be/utils"
)

const defaultConfigPath = "config.yaml"

// main délègue à run et renvoie son code de sortie.
func main() {
	os.Exit(run(os.Getenv, os.Stderr))
}

// run assemble le logger, charge la configuration et démarre l'application.
// Elle renvoie le code de sortie du programme.
func run(getenv func(string) string, stderr io.Writer) int {
	logger := slog.New(slog.NewTextHandler(stderr, nil))

	cfg, err := config.Load(utils.EnvOr(getenv, "TICKETING_CONFIG", defaultConfigPath))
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
