package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// TestRun checks valid references, bad references, page names, readonly guidance, and refusals.
func TestRun(t *testing.T) {
	tests := []struct {
		name      string
		tracked   map[string]string
		untracked map[string]string
		args      []string
		wantErr   string
		wantOut   []string
	}{
		{name: "clean_tree", tracked: cleanFiles(), wantOut: []string{"guiderefs: 2 file(s), 1 upstream page(s), 0 reference(s) checked"}},
		{name: "flat_placeholder", tracked: withDoc("docs/upstream/<category>-<service>.md")},
		{name: "exact_glob", tracked: withDoc("docs/upstream/*.md")},
		{name: "short_placeholder", tracked: withDoc("docs/upstream/<service>.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/<service>.md"}},
		{name: "nested_placeholder", tracked: withDoc("docs/upstream/<category>/<service>.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/<category>/<service>.md"}},
		{name: "missing_page_name", tracked: withDoc("docs/upstream/nope.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md"}},
		{name: "second_bad_token", tracked: withDoc("docs/upstream/foo.md and docs/upstream/arr-bar.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/arr-bar.md"}},
		{name: "nested_page", tracked: map[string]string{"go.mod": "module x\n", "docs/upstream/a-b/page.md": "page\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "1 finding(s)", wantOut: []string{"docs/upstream/a-b/page.md:1: upstream page is nested"}},
		{name: "page_without_module", tracked: map[string]string{"docs/upstream/no-module.md": "page\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "1 finding(s)", wantOut: []string{"docs/upstream/no-module.md:1: upstream page has no matching tracked go.mod directory"}},
		{name: "link_wrong_depth", tracked: withDoc("](../docs/upstream/foo.md)", "docs/upstream/foo.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link", "resolves to a different page"}},
		{name: "link_right_depth", tracked: withDoc("](docs/upstream/foo.md)", "docs/upstream/foo.md")},
		{name: "link_fragment", tracked: withDoc("](docs/upstream/foo.md#part)", "docs/upstream/foo.md")},
		{name: "https_good_and_bad_page", tracked: withDoc("](https://example.test/docs/upstream/foo.md) and https://example.test/docs/upstream/nope.md", "docs/upstream/foo.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md"}},
		{name: "readonly_without_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_with_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> report it.\n")},
		{name: "readonly_evidence_path", tracked: readonlyFiles("- append to `.workingdir/evidence/STATE.md` same turn.\n")},
		{name: "agents_only_duty", tracked: agentsDutyFiles()},
		{name: "changelog_ignored", tracked: changelogFiles()},
		{name: "untracked_ignored", tracked: cleanFiles(), untracked: map[string]string{"untracked.md": "docs/upstream/nope.md\n"}},
		{name: "no_pages", tracked: map[string]string{"README.md": "plain\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "no tracked docs/upstream pages"},
		{name: "no_readonly", tracked: map[string]string{"foo/go.mod": "module x\n", "docs/upstream/foo.md": "page\n"}, wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: no tracked AGENTS.readonly.md"}},
		{name: "bad_args", args: []string{"-root"}, wantErr: "usage: guiderefs -root DIR"},
		{name: "not_a_repository", args: []string{"-root", filepath.Join(t.TempDir(), "missing")}, wantErr: "list tracked files in"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := tc.args
			if args == nil {
				args = []string{"-root", repo(t, tc.tracked, tc.untracked)}
			}
			assertRun(t, args, tc.wantErr, tc.wantOut)
		})
	}
}

// changelogFiles returns a valid tree whose bad reference appears only in an ignored changelog.
func changelogFiles() map[string]string {
	files := cleanFiles()
	files["CHANGELOG.md"] = "docs/upstream/<service>.md\n"
	return files
}

// cleanFiles returns a minimal valid tracked tree.
func cleanFiles() map[string]string {
	return map[string]string{"foo/go.mod": "module x\n", "docs/upstream/foo.md": "page\n", "AGENTS.readonly.md": "guide\n"}
}

// agentsDutyFiles returns a valid readonly guide and a state duty in AGENTS.md only.
func agentsDutyFiles() map[string]string {
	files := cleanFiles()
	files["AGENTS.md"] = "append to `.workingdir/STATE.md`\n"
	return files
}

// withDoc adds a README and optional upstream page to a clean tracked tree.
func withDoc(line string, page ...string) map[string]string {
	files := cleanFiles()
	files["README.md"] = line + "\n"
	if len(page) > 0 {
		files[page[0]] = "page\n"
	}
	return files
}

// readonlyFiles returns a tracked tree with the provided readonly guide content.
func readonlyFiles(content string) map[string]string {
	files := cleanFiles()
	files["AGENTS.readonly.md"] = content
	return files
}

// git runs git with no user configuration and none of the caller's repository-location variables.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	env, err := gitout.Environ(t.Context(), dir, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	env = append(env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	cmd.Env = env
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
}

// repo creates a Git repository containing tracked and untracked fixture files.
func repo(t *testing.T, tracked, untracked map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write := func(files map[string]string) {
		for name, content := range files {
			file := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(tracked)
	if len(tracked) > 0 {
		git(t, dir, "add", "-A")
	}
	write(untracked)
	return dir
}

// assertRun checks both the returned error and each required output substring.
func assertRun(t *testing.T, args []string, wantErr string, wantOut []string) {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, &out)
	if wantErr == "" && err != nil {
		t.Fatalf("run: %v\n%s", err, out.String())
	}
	if wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr)) {
		t.Fatalf("run: got error %v, want one containing %q\n%s", err, wantErr, out.String())
	}
	for _, want := range wantOut {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}
