package gitout

import (
	"context"
	"path/filepath"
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
	} {
		if got := keepEnv(tc.environ, tc.local); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
