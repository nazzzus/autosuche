package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	appDirName     = ".autosuche"
	configFile     = "config.json"
	searchesFile   = "searches.json"
	dirPermission  = 0700
	filePermission = 0600
)

// Config holds the application configuration.
type Config struct {
	DefaultSource string `json:"default_source"`
	DefaultLimit  int    `json:"default_limit"`
	CSVPath       string `json:"csv_path,omitempty"`
	ColorEnabled  bool   `json:"color_enabled"`
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		DefaultSource: "mock",
		DefaultLimit:  20,
		ColorEnabled:  true,
	}
}

// SavedSearch represents a reusable named search query.
type SavedSearch struct {
	Name  string `json:"name"`
	Query string `json:"query"`
}

// configDir returns the path to the app config directory.
func configDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home-Verzeichnis nicht gefunden: %w", err)
	}
	return filepath.Join(home, appDirName), nil
}

// ensureDir creates the config directory if it doesn't exist.
func ensureDir() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, dirPermission); err != nil {
		return "", fmt.Errorf("konfigurationsverzeichnis konnte nicht erstellt werden: %w", err)
	}
	return dir, nil
}

// Load reads the config from disk, returning defaults if not found.
func Load() Config {
	dir, err := configDir()
	if err != nil {
		return DefaultConfig()
	}

	data, err := os.ReadFile(filepath.Join(dir, configFile))
	if err != nil {
		return DefaultConfig()
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig()
	}
	return cfg
}

// Save writes the config to disk.
func Save(cfg Config) error {
	dir, err := ensureDir()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("konfiguration konnte nicht serialisiert werden: %w", err)
	}

	return os.WriteFile(filepath.Join(dir, configFile), data, filePermission)
}

// LoadSearches reads saved searches from disk.
func LoadSearches() ([]SavedSearch, error) {
	dir, err := configDir()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filepath.Join(dir, searchesFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var searches []SavedSearch
	if err := json.Unmarshal(data, &searches); err != nil {
		return nil, err
	}
	return searches, nil
}

// SaveSearch stores a named search for later reuse.
func SaveSearch(name, query string) error {
	searches, err := LoadSearches()
	if err != nil {
		searches = nil
	}

	// Replace existing or append
	found := false
	for i, s := range searches {
		if s.Name == name {
			searches[i].Query = query
			found = true
			break
		}
	}
	if !found {
		searches = append(searches, SavedSearch{Name: name, Query: query})
	}

	dir, err := ensureDir()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(searches, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, searchesFile), data, filePermission)
}

// DeleteSearch removes a saved search by name.
func DeleteSearch(name string) error {
	searches, err := LoadSearches()
	if err != nil {
		return err
	}

	var updated []SavedSearch
	for _, s := range searches {
		if s.Name != name {
			updated = append(updated, s)
		}
	}

	dir, err := ensureDir()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(updated, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, searchesFile), data, filePermission)
}
