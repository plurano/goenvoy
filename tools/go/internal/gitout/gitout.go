// Package gitout runs git for the repository tools in this module: no shell, a deadline, standard error kept for the error.
package gitout

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// keptParameters and keptCount are the two names git rev-parse --local-env-vars prints that git
// still passes to a git it runs in another repository (git v2.56.1 run-command.c sanitize_repo_env).
const (
	keptParameters = "GIT_CONFIG_PARAMETERS"
	keptCount      = "GIT_CONFIG_COUNT"
)

// Output runs git with args in dir, stops it after timeout, and returns its standard output.
// The caller's repository-location variables (git rev-parse --local-env-vars, less the two config
// ones git keeps) are dropped, so dir alone selects the repository.
// The error names the subcommand and carries git's standard error.
func Output(ctx context.Context, dir string, timeout time.Duration, args ...string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("gitout: no git subcommand")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	env, err := childEnv(ctx, dir)
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	// #nosec G204 -- git with the callers' fixed subcommands; genericwrap refuses a -base that starts with "-", and no shell runs.
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// childEnv returns this process's environment without the names git rev-parse --local-env-vars
// prints, except the two config names git keeps.
func childEnv(ctx context.Context, dir string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--local-env-vars")
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gitout: local env vars: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return keepEnv(os.Environ(), strings.Fields(string(out))), nil
}

// keepEnv returns the entries of environ whose name (the text before the first =) is not in local,
// keeping the two config names git keeps.
func keepEnv(environ, local []string) []string {
	drop := make(map[string]bool, len(local))
	for _, name := range local {
		drop[name] = name != keptParameters && name != keptCount
	}
	kept := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		if !drop[name] {
			kept = append(kept, entry)
		}
	}
	return kept
}
