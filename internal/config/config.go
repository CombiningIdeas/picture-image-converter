package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds application settings
type Config struct {
	CurrentLanguage string `json:"current_language"`
}

// defaultConfig provides fallback settings when config file is missing
var defaultConfig = Config{
	CurrentLanguage: "en",
}

// getConfigPath returns the path to language.json in the executable directory
func getConfigPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}

	dir := filepath.Dir(exe)

	return filepath.Join(dir, "language.json"), nil
}

// Load reads settings from language.json; if missing, creates a default config
func Load() (*Config, error) {
	path, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	// If config file does not exist, create it with default values
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return nil, err
		}
		if err := Save(&defaultConfig); err != nil {
			return nil, err
		}
		return &defaultConfig, nil
	}

	// Read and unmarshal the existing config
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Save writes settings to language.json
func Save(cfg *Config) error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}

	// Ensure the target directory exists
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	// Marshal and write the config file
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
