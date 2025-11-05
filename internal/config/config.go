package config

import (
	"flag"
	"fmt"
)

// Config holds all configuration options for the dashboard importer
type Config struct {
	Mode   string
	Input  string
	Output string
	Name   string
	Host   string
	Port   int
	User   string
	Pass   string
	URL    string
	UID    string
}

// ParseFlags parses command line flags and returns a Config struct
func ParseFlags() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.Mode, "mode", "import", "Operation mode: import, fetch, extract")
	flag.StringVar(&cfg.Input, "input", "", "Input dashboard JSON file")
	flag.StringVar(&cfg.Output, "output", "", "Output file for imported dashboard")
	flag.StringVar(&cfg.Name, "name", "", "Override dashboard name")
	flag.StringVar(&cfg.Host, "host", "localhost", "Grafana host")
	flag.IntVar(&cfg.Port, "port", 13000, "Grafana port")
	flag.StringVar(&cfg.User, "user", "admin", "Grafana username")
	flag.StringVar(&cfg.Pass, "pass", "admin", "Grafana password")
	flag.StringVar(&cfg.URL, "url", "", "Dashboard URL for extraction")
	flag.StringVar(&cfg.UID, "uid", "", "Dashboard UID for fetching")
	flag.Parse()

	return cfg
}

// Validate checks if required configuration is present
func (c *Config) Validate() error {
	switch c.Mode {
	case "import":
		if c.Input == "" || c.Output == "" {
			return fmt.Errorf("import mode requires both -input and -output")
		}
	case "fetch":
		if c.UID == "" || c.Output == "" {
			return fmt.Errorf("fetch mode requires both -uid and -output")
		}
	case "extract":
		if c.URL == "" || c.Output == "" {
			return fmt.Errorf("extract mode requires both -url and -output")
		}
	case "cycle":
		if c.Input == "" || c.Output == "" {
			return fmt.Errorf("cycle mode requires both -input and -output")
		}
	default:
		return fmt.Errorf("invalid mode: %s (valid modes: import, fetch, extract, cycle)", c.Mode)
	}
	return nil
}
