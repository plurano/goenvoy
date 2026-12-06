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

// waitDelay is how long run waits for git's output pipes to close after git is stopped, so a helper
// process git started that keeps them open cannot hold the caller.
const waitDelay = 2 * time.Second

// maxStderr is how many bytes of git's trimmed standard error an error carries.
const maxStderr = 512

// Output runs git with args in dir, stops it after timeout, and returns its standard output.
// The caller's repository-location variables (git rev-parse --local-env-vars, less the two config
// ones git keeps) are dropped, so dir alone selects the repository.
// The error names the subcommand and carries git's trimmed standard error, cut to maxStderr bytes.
func Output(ctx context.Context, dir string, timeout time.Duration, args ...string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("gitout: no git subcommand")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	env, err := environ(ctx, dir)
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return run(ctx, dir, env, args...)
}

// Environ returns the environment Output runs git under in dir: this process's environment less the
// caller's repository-location variables, with git stopped after timeout.
func Environ(ctx context.Context, dir string, timeout time.Duration) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return environ(ctx, dir)
}

// environ returns this process's environment less the names git rev-parse --local-env-vars prints in
// dir, keeping the two config names git keeps.
func environ(ctx context.Context, dir string) ([]string, error) {
	local, err := run(ctx, dir, nil, "rev-parse", "--local-env-vars")
	if err != nil {
		return nil, fmt.Errorf("local env vars: %w", err)
	}
	return keepEnv(os.Environ(), strings.Fields(local)), nil
}

// run runs git with args in dir under env (this process's environment when env is nil) and returns
// its standard output; the error names the subcommand and carries stderrText of git's standard error.
func run(ctx context.Context, dir string, env []string, args ...string) (string, error) {
	// #nosec G204 -- git with the callers' fixed subcommands; genericwrap refuses a -base that starts with "-", and no shell runs.
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	cmd.WaitDelay = waitDelay
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, stderrText(stderr.String()))
	}
	return string(out), nil
}

// stderrText returns text without surrounding space, cut to its first maxStderr bytes.
func stderrText(text string) string {
	text = strings.TrimSpace(text)
	return text[:min(len(text), maxStderr)]
}

// keepEnv returns the entries of environ whose name (the text before the first =) is not in local,
// keeping the two config names git keeps. Names match without regard to case, as Windows reads them.
func keepEnv(environ, local []string) []string {
	drop := make(map[string]bool, len(local))
	for _, name := range local {
		upper := strings.ToUpper(name)
		drop[upper] = upper != keptParameters && upper != keptCount
	}
	kept := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		if !drop[strings.ToUpper(name)] {
			kept = append(kept, entry)
		}
	}
	return kept
}
