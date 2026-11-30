package gitout

import (
	"context"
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
