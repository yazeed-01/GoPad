package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const appDir = "GoPad"
const configFile = "config.json"

// Config holds platform-agnostic app configuration.
type Config struct {
	SelectedDeviceID string            `json:"selectedDeviceId"`
	Mappings         []KeyMapping     `json:"mappings"`
	MinimizeToTray   bool             `json:"minimizeToTray"`
}

// KeyMapping maps a physical key to a command.
type KeyMapping struct {
	PhysicalKey string `json:"physicalKey"`
	Action      string `json:"action"` // "run"
	Command     string `json:"command"`
}

// Path returns the config file path under UserConfigDir.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, appDir, configFile), nil
}

// Dir returns the config directory (e.g. .../GoPad).
func Dir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, appDir), nil
}

// Load reads config from the default path. Returns empty config if file does not exist.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Mappings: []KeyMapping{}}, nil
		}
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	if c.Mappings == nil {
		c.Mappings = []KeyMapping{}
	}
	return &c, nil
}

// Save writes config to the default path, creating the directory if needed.
func Save(c *Config) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	p, err := Path()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0644)
}

// MappingsMap returns mappings as key -> command for the input layer.
func (c *Config) MappingsMap() map[string]string {
	out := make(map[string]string)
	for _, m := range c.Mappings {
		if m.Action == "run" && m.Command != "" {
			out[m.PhysicalKey] = m.Command
		}
	}
	return out
}
