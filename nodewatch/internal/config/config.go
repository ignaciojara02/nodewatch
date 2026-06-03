// Package config loads and validates the nodewatch configuration from YAML.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Duration is a thin wrapper around time.Duration so the YAML config can use
// human-friendly strings like "10s" or "1m" instead of raw nanoseconds.
type Duration time.Duration

// UnmarshalYAML parses a duration string (e.g. "5s") into a Duration.
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	parsed, err := time.ParseDuration(value.Value)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", value.Value, err)
	}
	*d = Duration(parsed)
	return nil
}

// Std returns the underlying time.Duration.
func (d Duration) Std() time.Duration { return time.Duration(d) }

// Target describes a single endpoint nodewatch should probe.
type Target struct {
	Name      string   `yaml:"name"`
	Type      string   `yaml:"type"` // "http" or "jsonrpc"
	URL       string   `yaml:"url"`
	RPCMethod string   `yaml:"rpc_method"` // only used when type == "jsonrpc"
	Interval  Duration `yaml:"interval"`
	Timeout   Duration `yaml:"timeout"`
}

// Config is the top-level configuration.
type Config struct {
	ListenAddr string   `yaml:"listen_addr"`
	Targets    []Target `yaml:"targets"`
}

// Load reads, parses and validates the config file, applying defaults.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if c.ListenAddr == "" {
		c.ListenAddr = ":2112"
	}
	if len(c.Targets) == 0 {
		return nil, fmt.Errorf("config has no targets")
	}

	for i := range c.Targets {
		t := &c.Targets[i]
		if t.Name == "" || t.URL == "" {
			return nil, fmt.Errorf("target %d: name and url are required", i)
		}
		if t.Type == "" {
			t.Type = "http"
		}
		if t.Interval == 0 {
			t.Interval = Duration(10 * time.Second)
		}
		if t.Timeout == 0 {
			t.Timeout = Duration(5 * time.Second)
		}
	}

	return &c, nil
}
