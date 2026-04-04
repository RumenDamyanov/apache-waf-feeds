// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package scheduler

import (
	"fmt"
	"log/slog"

	"github.com/RumenDamyanov/apache-waf-feeds/internal/config"
	"github.com/RumenDamyanov/apache-waf-feeds/internal/feed"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron   *cron.Cron
	client *feed.Client
	logger *slog.Logger
}

func New(logger *slog.Logger) *Scheduler {
	return &Scheduler{
		cron:   cron.New(),
		client: feed.NewClient(logger),
		logger: logger,
	}
}

// Add registers a feed to be fetched on its schedule.
func (s *Scheduler) Add(f config.FeedConfig) error {
	fc := f // capture for closure
	_, err := s.cron.AddFunc(fc.Schedule, func() {
		if err := s.client.FetchAndWrite(fc); err != nil {
			s.logger.Error("feed fetch failed", "name", fc.Name, "error", err)
			return
		}
		s.logger.Info("feed processed", "name", fc.Name)
	})
	if err != nil {
		return fmt.Errorf("add cron job for %s: %w", f.Name, err)
	}
	return nil
}

// RunOnce fetches all given feeds immediately.
func (s *Scheduler) RunOnce(feeds []config.FeedConfig, reloadCmd string) error {
	for _, f := range feeds {
		if err := s.client.FetchAndWrite(f); err != nil {
			s.logger.Error("feed fetch failed", "name", f.Name, "error", err)
			continue
		}
		s.logger.Info("feed processed", "name", f.Name)
	}

	if reloadCmd != "" {
		return feed.ReloadApache(reloadCmd, s.logger)
	}
	return nil
}

// Start begins the cron scheduler.
func (s *Scheduler) Start() {
	s.cron.Start()
	s.logger.Info("scheduler started")
}

// Stop halts the cron scheduler.
func (s *Scheduler) Stop() {
	s.cron.Stop()
	s.logger.Info("scheduler stopped")
}
