// Copyright 2026 Rumen Damyanov <contact@rumenx.com>
// SPDX-License-Identifier: Apache-2.0

package feed

import (
	"fmt"
	"log/slog"
	"os/exec"
)

// ReloadApache executes the given command to gracefully reload Apache.
func ReloadApache(command string, logger *slog.Logger) error {
	logger.Info("reloading apache", "command", command)

	out, err := exec.Command("sh", "-c", command).CombinedOutput()
	if err != nil {
		return fmt.Errorf("reload failed: %w: %s", err, string(out))
	}

	logger.Info("apache reloaded successfully")
	return nil
}
