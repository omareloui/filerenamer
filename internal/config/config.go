package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds user configuration for the file renamer
type Config struct {
	Prefixes []string `json:"prefixes"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		Prefixes: []string{
			"A24",
			"Universal",
			"Warner Bros",
			"Paramount",
			"Disney",
			"Sony",
			"Lionsgate",
			"Fox Searchlight",
			"Focus Features",
			"Miramax",
			"Netflix",
			"Amazon",
			"HBO",
			"Apple TV+",
			"Criterion",
		},
	}
}

// ConfigPath returns the path to the config file
func ConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "filerenamer.json"
	}
	return filepath.Join(home, ".config", "filerenamer", "config.json")
}

// Load loads the config from disk, or returns the default if not found
func Load() *Config {
	path := ConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig()
	}
	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		return DefaultConfig()
	}
	return cfg
}

// Save persists the config to disk
func (c *Config) Save() error {
	path := ConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
