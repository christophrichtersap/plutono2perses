package config

import (
	"flag"
	"fmt"
)

// Config holds all configuration options for the dashboard importer
type Config struct {
	Input  string
	Output string
	Name   string
	Host   string
	Port   int
	User   string
	Pass   string
}

// ParseFlags parses command line flags and returns a Config struct
func ParseFlags() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.Input, "input", "", "Input dashboard JSON file")
	flag.StringVar(&cfg.Output, "output", "", "Output file for imported dashboard")
	flag.StringVar(&cfg.Name, "name", "", "Override dashboard name")
	flag.StringVar(&cfg.Host, "host", "localhost", "Grafana host")
	flag.IntVar(&cfg.Port, "port", 13000, "Grafana port")
	flag.StringVar(&cfg.User, "user", "admin", "Grafana username")
	flag.StringVar(&cfg.Pass, "pass", "admin", "Grafana password")
	flag.Parse()

	return cfg
}

// Validate checks if required configuration is present
func (c *Config) Validate() error {
	if c.Input == "" || c.Output == "" {
		return fmt.Errorf("both -input and -output are required")
	}
	return nil
}
