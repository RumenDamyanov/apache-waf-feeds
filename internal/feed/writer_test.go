// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteIPs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.list")

	err := WriteIPs(path, []string{"10.0.0.1", "10.0.0.2"}, "# header\n", false)
	if err != nil {
		t.Fatalf("WriteIPs: %v", err)
	}

	data, _ := os.ReadFile(path)
	content := string(data)
	if !strings.Contains(content, "# header") {
		t.Error("expected header in output")
	}
	if !strings.Contains(content, "10.0.0.1") || !strings.Contains(content, "10.0.0.2") {
		t.Error("expected IPs in output")
	}
}

func TestWriteIPsAppend(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.list")

	// Write initial
	WriteIPs(path, []string{"10.0.0.1"}, "# initial\n", false)
	// Append
	err := WriteIPs(path, []string{"10.0.0.2"}, "# updated\n", true)
	if err != nil {
		t.Fatalf("WriteIPs append: %v", err)
	}

	data, _ := os.ReadFile(path)
	content := string(data)
	if !strings.Contains(content, "10.0.0.1") {
		t.Error("expected existing IP preserved")
	}
	if !strings.Contains(content, "10.0.0.2") {
		t.Error("expected new IP added")
	}
}

func TestWriteIPsDedup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.list")

	WriteIPs(path, []string{"10.0.0.1"}, "", false)
	WriteIPs(path, []string{"10.0.0.1", "10.0.0.2"}, "", true)

	data, _ := os.ReadFile(path)
	if strings.Count(string(data), "10.0.0.1") != 1 {
		t.Error("expected deduplication")
	}
}

func TestWriteIPsOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.list")

	WriteIPs(path, []string{"10.0.0.1"}, "", false)
	WriteIPs(path, []string{"10.0.0.2"}, "", false)

	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "10.0.0.1") {
		t.Error("expected old data overwritten")
	}
	if !strings.Contains(string(data), "10.0.0.2") {
		t.Error("expected new IP present")
	}
}
