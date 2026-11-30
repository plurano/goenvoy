// Package gitout runs git for the repository tools in this module: no shell, a deadline, standard error kept for the error.
package gitout

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Output runs git with args in dir, stops it after timeout, and returns its standard output.
// The error names the subcommand and carries git's standard error.
func Output(ctx context.Context, dir string, timeout time.Duration, args ...string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("gitout: no git subcommand")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// #nosec G204 -- git with the callers' fixed subcommands; genericwrap refuses a -base that starts with "-", and no shell runs.
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
