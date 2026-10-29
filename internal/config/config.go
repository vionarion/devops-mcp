// Package config loads the server's allowlist configuration: which
// systemd units, backup paths and HTTP hosts tools are permitted to touch.
// Anything not listed is refused with a clear error, by design.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the on-disk allowlist configuration.
type Config struct {
	Units       []string `yaml:"units"`
	BackupPaths []string `yaml:"backup_paths"`
	HTTPHosts   []string `yaml:"http_hosts"`
}

// Load reads and parses a YAML config file from path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: path comes from the operator's -config flag
	if err != nil {
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	return &c, nil
}

// AllowsUnit reports whether name is in the unit allowlist.
func (c *Config) AllowsUnit(name string) bool {
	return contains(c.Units, name)
}

// AllowsBackupPath reports whether path is in the backup path allowlist.
func (c *Config) AllowsBackupPath(path string) bool {
	return contains(c.BackupPaths, path)
}

// AllowsHost reports whether host is in the HTTP host allowlist.
func (c *Config) AllowsHost(host string) bool {
	return contains(c.HTTPHosts, host)
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
