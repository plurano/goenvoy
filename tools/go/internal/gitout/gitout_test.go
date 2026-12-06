package gitout

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestOutput checks standard output in a repository, the error outside one, and the argument and deadline bounds.
func TestOutput(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	if _, err := Output(t.Context(), repo, 10*time.Second, "init", "-q", "--template="); err != nil {
		t.Fatal(err)
	}
	got, err := Output(t.Context(), repo, 10*time.Second, "rev-parse", "--is-inside-work-tree")
	if err != nil || got != "true\n" {
		t.Errorf("inside a repository: got %q, %v; want \"true\\n\"", got, err)
	}
	expired, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		dir  string
		args []string
		want string
	}{
		{name: "git fails", ctx: t.Context(), dir: repo, args: []string{"rev-parse", "--verify", "no-such-ref"}, want: "git rev-parse: "},
		{name: "no subcommand", ctx: t.Context(), dir: repo, want: "no git subcommand"},
		{name: "context done", ctx: expired, dir: repo, args: []string{"status"}, want: "git status: "},
	} {
		if _, err := Output(tc.ctx, tc.dir, 10*time.Second, tc.args...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want an error containing %q", tc.name, err, tc.want)
		}
	}
}

// TestOutputIgnoresCallerRepository checks that GIT_DIR, GIT_WORK_TREE and GIT_INDEX_FILE naming a
// second repository leave dir in charge of which repository git reads.
func TestOutputIgnoresCallerRepository(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	for _, repo := range []string{a, b} {
		if _, err := Output(t.Context(), repo, 10*time.Second, "init", "-q", "--template="); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_DIR", filepath.Join(b, ".git"))
	t.Setenv("GIT_WORK_TREE", b)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(b, ".git", "index"))
	got, err := Output(t.Context(), a, 10*time.Second, "rev-parse", "--absolute-git-dir")
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(a, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(strings.TrimSuffix(got, "\n"))
	if err != nil || resolved != want || !strings.HasSuffix(got, "\n") {
		t.Errorf("got %q (%v), want %q plus a newline", got, err, want)
	}
}

// TestEnviron checks that Environ drops the repository-location names a calling hook sets, keeps
// every other entry, and fails once its context is done.
func TestEnviron(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	if _, err := Output(t.Context(), b, 10*time.Second, "init", "-q", "--template="); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", filepath.Join(b, ".git"))
	t.Setenv("GIT_INDEX_FILE", filepath.Join(b, ".git", "index"))
	t.Setenv("GOENVOY_GITOUT_KEPT", "1")
	env, err := Environ(t.Context(), a, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range env {
		if strings.HasPrefix(entry, "GIT_DIR=") || strings.HasPrefix(entry, "GIT_INDEX_FILE=") {
			t.Errorf("kept %q", entry)
		}
	}
	if !slices.Contains(env, "GOENVOY_GITOUT_KEPT=1") {
		t.Error("dropped GOENVOY_GITOUT_KEPT=1")
	}
	expired, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Environ(expired, a, 10*time.Second); err == nil || !strings.Contains(err.Error(), "local env vars") {
		t.Errorf("done context: got %v, want a local env vars error", err)
	}
}

// TestOutputStopsWaitingForHeldPipes checks that a helper process git started, which keeps git's
// output pipes open past the deadline, holds Output no longer than the deadline plus waitDelay.
func TestOutputStopsWaitingForHeldPipes(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the alias needs a POSIX shell and sleep")
	}
	dir := t.TempDir()
	if _, err := Output(t.Context(), dir, 10*time.Second, "init", "-q", "--template="); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	start := time.Now()
	_, err := Output(ctx, dir, time.Minute, "-c", "alias.hang=!sleep 30 & sleep 30", "hang")
	elapsed := time.Since(start)
	if err == nil {
		t.Error("got no error, want the deadline's error")
	}
	// Why: an alias that fails at once also returns an error; only an expired deadline proves Output waited out the held pipes.
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Errorf("Output returned after %v with %v, before its 1s deadline expired", elapsed, err)
	}
	if limit := time.Second + waitDelay + 5*time.Second; elapsed >= limit {
		t.Errorf("Output returned after %v, want under %v", elapsed, limit)
	}
}

// TestKeepEnv checks which environment entries survive the names git rev-parse --local-env-vars prints.
func TestKeepEnv(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		environ []string
		local   []string
		want    []string
	}{
		{"drops local names, keeps config count", []string{"GIT_DIR=/b/.git", "GIT_WORK_TREE=/b", "HOME=/h", keptCount + "=1", "NOEQUALS"}, []string{"GIT_DIR", "GIT_WORK_TREE", keptCount}, []string{"HOME=/h", keptCount + "=1", "NOEQUALS"}},
		{"keeps config parameters", []string{keptParameters + "=x", "GIT_DIR=/b/.git"}, []string{keptParameters, "GIT_DIR"}, []string{keptParameters + "=x"}},
		{"empty local", []string{"GIT_DIR=/b/.git", "HOME=/h"}, nil, []string{"GIT_DIR=/b/.git", "HOME=/h"}},
		{"empty environ", nil, []string{"GIT_DIR"}, []string{}},
		{"shared prefix only", []string{"GIT_DIRX=1"}, []string{"GIT_DIR"}, []string{"GIT_DIRX=1"}},
		{"drops local names in another case", []string{"git_dir=/b/.git", "Git_Work_Tree=/b", "HOME=/h"}, []string{"GIT_DIR", "GIT_WORK_TREE"}, []string{"HOME=/h"}},
		{"keeps config count in another case", []string{strings.ToLower(keptCount) + "=1"}, []string{keptCount}, []string{strings.ToLower(keptCount) + "=1"}},
		{"matches local names in another case", []string{"GIT_DIR=/b/.git", keptCount + "=1"}, []string{"git_dir", strings.ToLower(keptCount)}, []string{keptCount + "=1"}},
	} {
		if got := keepEnv(tc.environ, tc.local); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestStderrText checks trimming and the maxStderr cut at, below and above the cap.
func TestStderrText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, in, want string
	}{
		{"empty", "", ""},
		{"trimmed", "  fatal: bad\n", "fatal: bad"},
		{"below cap", strings.Repeat("a", maxStderr-1), strings.Repeat("a", maxStderr-1)},
		{"at cap", strings.Repeat("a", maxStderr), strings.Repeat("a", maxStderr)},
		{"one over cap", strings.Repeat("a", maxStderr+1), strings.Repeat("a", maxStderr)},
		{"trimmed before cut", " " + strings.Repeat("b", maxStderr+1) + "\n", strings.Repeat("b", maxStderr)},
	} {
		if got := stderrText(tc.in); got != tc.want {
			t.Errorf("%s: got %d bytes %.20q, want %d bytes %.20q", tc.name, len(got), got, len(tc.want), tc.want)
		}
	}
}
