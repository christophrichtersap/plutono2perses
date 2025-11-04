package main

import (
	"log"

	"github.com/plutono/dashboard-importer/internal/config"
	"github.com/plutono/dashboard-importer/internal/importer"
)

func main() {
	// Parse configuration from flags
	cfg := config.ParseFlags()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}

	// Create and run importer
	imp := importer.New(cfg)
	if err := imp.ImportDashboard(); err != nil {
		log.Fatal(err)
	}
}
