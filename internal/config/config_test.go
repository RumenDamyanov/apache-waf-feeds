// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := `
general:
  log_level: debug
  reload_command: "echo reload"
server:
  listen: ":8081"
feeds:
  - name: test-feed
    url: "https://example.com/feed.txt"
    output: /tmp/test.txt
    schedule: "0 * * * *"
`
	os.WriteFile(path, []byte(data), 0644)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.General.LogLevel != "debug" {
		t.Errorf("log_level = %q", cfg.General.LogLevel)
	}
	if len(cfg.Feeds) != 1 {
		t.Fatalf("feeds = %d", len(cfg.Feeds))
	}
	if cfg.Feeds[0].Name != "test-feed" {
		t.Errorf("feed name = %q", cfg.Feeds[0].Name)
	}
}

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := `
feeds:
  - name: f1
    url: "https://example.com/f.txt"
    output: /tmp/f.txt
    schedule: "0 * * * *"
`
	os.WriteFile(path, []byte(data), 0644)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.General.ReloadCommand != "apachectl graceful" {
		t.Errorf("default reload_command = %q", cfg.General.ReloadCommand)
	}
}

func TestLoadNoFeeds(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte("general:\n  log_level: info\n"), 0644)
	_, err := Load(path)
	if err == nil {
		t.Error("expected error for no feeds")
	}
}

func TestLoadDuplicateFeed(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := `
feeds:
  - name: dup
    url: "https://example.com/1.txt"
    output: /tmp/1.txt
    schedule: "0 * * * *"
  - name: dup
    url: "https://example.com/2.txt"
    output: /tmp/2.txt
    schedule: "0 * * * *"
`
	os.WriteFile(path, []byte(data), 0644)
	_, err := Load(path)
	if err == nil {
		t.Error("expected error for duplicate feed name")
	}
}

func TestLoadMissingURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := `
feeds:
  - name: bad
    output: /tmp/bad.txt
    schedule: "0 * * * *"
`
	os.WriteFile(path, []byte(data), 0644)
	_, err := Load(path)
	if err == nil {
		t.Error("expected error for missing URL")
	}
}

func TestLoadEnvExpansion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("FEED_URL", "https://env.example.com/feed.txt")
	data := `
feeds:
  - name: env-test
    url: "$FEED_URL"
    output: /tmp/env.txt
    schedule: "0 * * * *"
`
	os.WriteFile(path, []byte(data), 0644)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Feeds[0].URL != "https://env.example.com/feed.txt" {
		t.Errorf("url = %q", cfg.Feeds[0].URL)
	}
}
