// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/RumenDamyanov/apache-waf-feeds/internal/config"
)

type Client struct {
	httpClient *http.Client
	logger     *slog.Logger
}

func NewClient(logger *slog.Logger) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     logger,
	}
}

// FetchAndWrite downloads the feed, parses IPs, and writes to the output file.
func (c *Client) FetchAndWrite(f config.FeedConfig) error {
	c.logger.Info("fetching feed", "name", f.Name, "url", f.URL)

	req, err := http.NewRequest("GET", f.URL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "apache-waf-feeds/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	ips, err := c.parse(resp.Body, f.Format)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}

	c.logger.Info("feed fetched", "name", f.Name, "entries", len(ips))

	header := fmt.Sprintf("# Managed by apache-waf-feeds — %s\n# Source: %s\n# Updated: %s\n",
		f.Name, f.URL, time.Now().UTC().Format(time.RFC3339))

	return WriteIPs(f.Output, ips, header, f.Append)
}

func (c *Client) parse(r io.Reader, format string) ([]string, error) {
	switch format {
	case "spamhaus":
		return parseSpamhaus(r)
	default:
		return parsePlain(r)
	}
}

func parsePlain(r io.Reader) ([]string, error) {
	var ips []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 0 && isValidIP(fields[0]) {
			ips = append(ips, fields[0])
		}
	}
	return ips, scanner.Err()
}

func parseSpamhaus(r io.Reader) ([]string, error) {
	var ips []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ";", 2)
		cidr := strings.TrimSpace(parts[0])
		if isValidIP(cidr) {
			ips = append(ips, cidr)
		}
	}
	return ips, scanner.Err()
}

func isValidIP(s string) bool {
	if net.ParseIP(s) != nil {
		return true
	}
	_, _, err := net.ParseCIDR(s)
	return err == nil
}
