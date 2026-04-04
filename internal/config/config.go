// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	General GeneralConfig `yaml:"general"`
	Server  ServerConfig  `yaml:"server"`
	Feeds   []FeedConfig  `yaml:"feeds"`
}

type GeneralConfig struct {
	LogLevel      string `yaml:"log_level"`
	ReloadCommand string `yaml:"reload_command"`
}

type ServerConfig struct {
	Listen string `yaml:"listen"`
}

type FeedConfig struct {
	Name     string `yaml:"name"`
	URL      string `yaml:"url"`
	Output   string `yaml:"output"`
	Schedule string `yaml:"schedule"`
	Format   string `yaml:"format"`
	Append   bool   `yaml:"append"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	expanded := os.ExpandEnv(string(data))

	cfg := &Config{
		General: GeneralConfig{
			LogLevel:      "info",
			ReloadCommand: "apachectl graceful",
		},
	}

	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return cfg, cfg.Validate()
}

func (c *Config) Validate() error {
	if len(c.Feeds) == 0 {
		return fmt.Errorf("at least one feed is required")
	}

	seen := make(map[string]bool)
	for i, f := range c.Feeds {
		if f.Name == "" {
			return fmt.Errorf("feed[%d].name is required", i)
		}
		if seen[f.Name] {
			return fmt.Errorf("duplicate feed name: %s", f.Name)
		}
		seen[f.Name] = true

		if f.URL == "" {
			return fmt.Errorf("feed[%d].url is required", i)
		}
		if f.Output == "" {
			return fmt.Errorf("feed[%d].output is required", i)
		}
		if f.Schedule == "" {
			return fmt.Errorf("feed[%d].schedule is required", i)
		}
	}
	return nil
}
