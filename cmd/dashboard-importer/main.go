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

	// Create and run importer based on mode
	imp := importer.New(cfg)

	switch cfg.Mode {
	case "import":
		if err := imp.ImportDashboard(); err != nil {
			log.Fatal(err)
		}
	case "fetch":
		if err := imp.FetchDashboard(); err != nil {
			log.Fatal(err)
		}
	case "extract":
		if err := imp.ExtractDashboard(); err != nil {
			log.Fatal(err)
		}
	case "cycle":
		if err := imp.CycleDashboard(); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("Unknown mode: %s", cfg.Mode)
	}
}
