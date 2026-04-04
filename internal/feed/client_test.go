// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RumenDamyanov/apache-waf-feeds/internal/config"
)

func TestParsePlain(t *testing.T) {
	input := `# comment
192.168.1.1
10.0.0.0/8
; another comment
invalid-line
2001:db8::1

203.0.113.0/24`

	ips, err := parsePlain(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 4 {
		t.Fatalf("expected 4 IPs, got %d: %v", len(ips), ips)
	}
}

func TestParseSpamhaus(t *testing.T) {
	input := `; Spamhaus DROP list
; http://www.spamhaus.org
1.0.0.0/8 ; SBL000001
2.0.0.0/8 ; SBL000002
invalid ; stuff`

	ips, err := parseSpamhaus(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ips) != 2 {
		t.Fatalf("expected 2 IPs, got %d: %v", len(ips), ips)
	}
}

func TestFetchAndWrite(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ua := r.Header.Get("User-Agent"); ua != "apache-waf-feeds/1.0" {
			t.Errorf("unexpected User-Agent: %s", ua)
		}
		w.Write([]byte("10.0.0.1\n10.0.0.2\n"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	out := filepath.Join(dir, "test.list")

	c := NewClient(slog.Default())
	err := c.FetchAndWrite(config.FeedConfig{
		Name:   "test",
		URL:    srv.URL,
		Output: out,
		Format: "plain",
	})
	if err != nil {
		t.Fatalf("FetchAndWrite: %v", err)
	}

	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "10.0.0.1") {
		t.Error("expected output to contain 10.0.0.1")
	}
}

func TestFetchAndWriteHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient(slog.Default())
	err := c.FetchAndWrite(config.FeedConfig{
		Name:   "test",
		URL:    srv.URL,
		Output: "/tmp/test.list",
		Format: "plain",
	})
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}

func TestIsValidIP(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"192.168.1.1", true},
		{"10.0.0.0/8", true},
		{"2001:db8::1", true},
		{"invalid", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := isValidIP(tt.input); got != tt.want {
			t.Errorf("isValidIP(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
