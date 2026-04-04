// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/RumenDamyanov/apache-waf-feeds/internal/config"
	"github.com/RumenDamyanov/apache-waf-feeds/internal/scheduler"
	"github.com/RumenDamyanov/apache-waf-feeds/internal/server"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	configPath := flag.String("config", "/etc/apache-waf-feeds/config.yaml", "path to config file")
	showVersion := flag.Bool("version", false, "show version and exit")
	once := flag.Bool("once", false, "fetch all feeds once and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("apache-waf-feeds %s (built %s)\n", version, buildTime)
		os.Exit(0)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	level := slog.LevelInfo
	switch cfg.General.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	if *once {
		logger.Info("running in single-fetch mode")
		sched := scheduler.New(logger)
		if err := sched.RunOnce(cfg.Feeds, cfg.General.ReloadCommand); err != nil {
			logger.Error("reload failed", "error", err)
		}
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sched := scheduler.New(logger)
	for _, f := range cfg.Feeds {
		if err := sched.Add(f); err != nil {
			logger.Error("failed to schedule feed", "name", f.Name, "error", err)
		}
	}
	sched.Start()

	if cfg.Server.Listen != "" {
		srv := server.New(cfg.Server.Listen, logger)
		go func() {
			if err := srv.ListenAndServe(); err != nil {
				logger.Error("server error", "error", err)
			}
		}()
	}

	logger.Info("apache-waf-feeds started", "version", version, "feeds", len(cfg.Feeds))

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	for {
		sig := <-sigCh
		switch sig {
		case syscall.SIGHUP:
			logger.Info("reloading config")
			newCfg, err := config.Load(*configPath)
			if err != nil {
				logger.Error("config reload failed", "error", err)
				continue
			}
			sched.Stop()
			cfg = newCfg
			sched = scheduler.New(logger)
			for _, f := range cfg.Feeds {
				if err := sched.Add(f); err != nil {
					logger.Error("failed to schedule feed", "name", f.Name, "error", err)
				}
			}
			sched.Start()
			logger.Info("config reloaded", "feeds", len(cfg.Feeds))
		default:
			logger.Info("shutting down")
			sched.Stop()
			cancel()
			return
		}
	}
	_ = ctx
}
