// Package config finds the API key and URL: environment first, then the saved login.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	APIKey string `json:"apiKey"`
	APIURL string `json:"apiUrl,omitempty"`
}

func path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "solarium", "credentials.json"), nil
}

// Load returns the effective configuration. SOLARIUM_API_KEY and
// SOLARIUM_API_URL override the saved login (CI uses the environment).
func Load() Config {
	var c Config
	if p, err := path(); err == nil {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &c)
		}
	}
	if v := os.Getenv("SOLARIUM_API_KEY"); v != "" {
		c.APIKey = v
	}
	if v := os.Getenv("SOLARIUM_API_URL"); v != "" {
		c.APIURL = v
	}
	return c
}

// Save writes the login to a 0600 file in the user config directory.
func Save(c Config) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.Marshal(c)
	return os.WriteFile(p, b, 0o600)
}

func Remove() error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
