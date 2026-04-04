// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WriteIPs writes IP addresses to a file with a header.
// If append is true, existing entries are preserved and de-duplicated.
func WriteIPs(path string, ips []string, header string, appendMode bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	existing := make(map[string]struct{})
	if appendMode {
		if prev, err := readExisting(path); err == nil {
			for _, ip := range prev {
				existing[ip] = struct{}{}
			}
		}
	}

	// Merge: existing + new, deduplicated
	var merged []string
	seen := make(map[string]struct{})

	if appendMode {
		// Keep existing order first
		if prev, err := readExisting(path); err == nil {
			for _, ip := range prev {
				if _, ok := seen[ip]; !ok {
					seen[ip] = struct{}{}
					merged = append(merged, ip)
				}
			}
		}
	}
	for _, ip := range ips {
		if _, ok := seen[ip]; !ok {
			seen[ip] = struct{}{}
			merged = append(merged, ip)
		}
	}

	// Atomic write via temp file + rename
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}

	w := bufio.NewWriter(f)
	if header != "" {
		w.WriteString(header)
	}
	for _, ip := range merged {
		fmt.Fprintln(w, ip)
	}

	if err := w.Flush(); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("flush: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("close: %w", err)
	}

	return os.Rename(tmp, path)
}

func readExisting(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var ips []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ips = append(ips, line)
	}
	return ips, scanner.Err()
}
