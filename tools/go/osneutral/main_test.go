package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// git runs git in dir with no user configuration and none of the caller's repository-location variables.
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
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// repo creates a git repository holding tracked and untracked files and returns its directory.
func repo(t *testing.T, tracked, untracked map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write := func(files map[string]string) {
		for name, content := range files {
			path := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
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

const (
	plain    = "package p\n"
	linuxTag = "//go:build linux\n\npackage p\n"
)

// TestRun covers neutral trees, every way a file can depend on GOOS or GOARCH, and the refusals.
func TestRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		tracked   map[string]string
		untracked map[string]string
		args      []string
		wantErr   string
		wantOut   []string
	}{
		{name: "neutral", tracked: map[string]string{"a.go": plain, "sub/b_test.go": plain}, wantOut: []string{"osneutral: 2 Go file(s) build the same"}},
		{name: "os_suffix", tracked: map[string]string{"a_windows.go": plain}, wantErr: "1 file(s)", wantOut: []string{"a_windows.go: builds on windows/amd64 but not on linux/amd64, darwin/arm64"}},
		{name: "arch_suffix", tracked: map[string]string{"a_arm64.go": plain}, wantErr: "1 file(s)", wantOut: []string{"a_arm64.go: builds on darwin/arm64 but not on linux/amd64, windows/amd64"}},
		{name: "os_arch_suffix", tracked: map[string]string{"a_linux_amd64.go": plain}, wantErr: "1 file(s)", wantOut: []string{"a_linux_amd64.go: builds on linux/amd64 but not on darwin/arm64, windows/amd64"}},
		{name: "test_suffix", tracked: map[string]string{"sub/a_darwin_test.go": plain}, wantErr: "1 file(s)", wantOut: []string{"sub/a_darwin_test.go: builds on darwin/arm64 but"}},
		{name: "goos_constraint", tracked: map[string]string{"a.go": linuxTag}, wantErr: "1 file(s)", wantOut: []string{"a.go: builds on linux/amd64 but not on darwin/arm64, windows/amd64"}},
		{name: "unix_constraint", tracked: map[string]string{"a.go": "//go:build unix\n\npackage p\n"}, wantErr: "1 file(s)", wantOut: []string{"a.go: builds on linux/amd64, darwin/arm64 but not on windows/amd64"}},
		{name: "negated_constraint", tracked: map[string]string{"a.go": "//go:build !windows\n\npackage p\n"}, wantErr: "1 file(s)", wantOut: []string{"a.go: builds on linux/amd64, darwin/arm64 but not on windows/amd64"}},
		{name: "goarch_constraint", tracked: map[string]string{"a.go": "//go:build amd64\n\npackage p\n"}, wantErr: "1 file(s)", wantOut: []string{"a.go: builds on linux/amd64, windows/amd64 but not on darwin/arm64"}},
		{name: "arm64_feature_tag", tracked: map[string]string{"a.go": "//go:build arm64.v8.0\n\npackage p\n"}, wantErr: "1 file(s)", wantOut: []string{"a.go: builds on darwin/arm64 but not on linux/amd64, windows/amd64"}},
		{name: "amd64_feature_tag", tracked: map[string]string{"a.go": "//go:build amd64.v1\n\npackage p\n"}, wantErr: "1 file(s)", wantOut: []string{"a.go: builds on linux/amd64, windows/amd64 but not on darwin/arm64"}},
		{name: "higher_feature_level", tracked: map[string]string{"a.go": "//go:build amd64.v3 || arm64.v9.0\n\npackage p\n"}, wantOut: []string{"osneutral: 1 Go file(s)"}},
		{name: "cgo_and_goos", tracked: map[string]string{"a.go": "//go:build cgo && windows\n\npackage p\n"}, wantErr: "1 file(s)", wantOut: []string{"a.go: builds on windows/amd64 but not on linux/amd64, darwin/arm64 (cgo on)"}},
		{name: "cgo_only", tracked: map[string]string{"a.go": "//go:build cgo\n\npackage p\n", "b.go": "//go:build !cgo\n\npackage p\n"}, wantOut: []string{"osneutral: 2 Go file(s)"}},
		{name: "cgo_import_os_suffix", tracked: map[string]string{"a_windows.go": "package p\n\nimport \"C\"\n"}, wantErr: "1 file(s)", wantOut: []string{"a_windows.go: builds on windows/amd64 but not on linux/amd64, darwin/arm64 (cgo off)"}},
		{name: "two_findings", tracked: map[string]string{"a_windows.go": plain, "b.go": linuxTag, "c.go": plain}, wantErr: "2 file(s) build differently", wantOut: []string{"a_windows.go:", "b.go:"}},
		{name: "custom_tag", tracked: map[string]string{"a.go": "//go:build gate\n\npackage p\n", "b.go": "//go:build !gate\n\npackage p\n", "_c.go": plain}, wantOut: []string{"osneutral: 3 Go file(s)"}},
		{name: "every_target_off", tracked: map[string]string{"a.go": "//go:build ignore\n\npackage p\n", "b_plan9.go": plain}, wantOut: []string{"osneutral: 2 Go file(s)"}},
		{name: "untracked_ignored", tracked: map[string]string{"a.go": plain}, untracked: map[string]string{"b_windows.go": plain}, wantOut: []string{"osneutral: 1 Go file(s)"}},
		{name: "no_files", tracked: map[string]string{"README": "x\n"}, wantErr: "no tracked Go files"},
		{name: "bad_header", tracked: map[string]string{"a.go": "//go:build linux &&\n\npackage p\n"}, wantErr: "match a.go on linux/amd64"},
		{name: "usage", args: []string{"-root"}, wantErr: "usage: osneutral -root DIR"},
		{name: "not_a_repository", args: []string{"-root", filepath.Join(t.TempDir(), "missing")}, wantErr: "list Go files in"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := tc.args
			if args == nil {
				args = []string{"-root", repo(t, tc.tracked, tc.untracked)}
			}
			assertRun(t, args, tc.wantErr, tc.wantOut)
		})
	}
}

// assertRun runs osneutral with args and checks its error against wantErr ("" = none) and its output against every wantOut substring.
func assertRun(t *testing.T, args []string, wantErr string, wantOut []string) {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, &out)
	switch {
	case wantErr == "" && err != nil:
		t.Fatalf("run: %v\n%s", err, out.String())
	case wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr)):
		t.Fatalf("run: got error %v, want one containing %q\n%s", err, wantErr, out.String())
	}
	for _, want := range wantOut {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

// failWriter fails every write.
type failWriter struct{}

// Write returns an error.
func (failWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

// TestRunWriteErrors checks that a failed report write is returned for a finding and for the pass line.
func TestRunWriteErrors(t *testing.T) {
	t.Parallel()
	for name, tracked := range map[string]map[string]string{
		"finding": {"a_windows.go": plain},
		"pass":    {"a.go": plain},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := run(t.Context(), []string{"-root", repo(t, tracked, nil)}, failWriter{})
			if err == nil || !strings.Contains(err.Error(), "write report: closed") {
				t.Fatalf("got %v, want write report error", err)
			}
		})
	}
}

// TestToolTags checks that the host architecture's feature tags are swapped for the target's and other tool tags stay.
func TestToolTags(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		host     []string
		hostArch string
		features []string
		want     string
	}{
		{name: "amd64_host", host: []string{"goexperiment.x", "amd64.v1", "amd64.v2"}, hostArch: "amd64", features: []string{"arm64.v8.0"}, want: "goexperiment.x arm64.v8.0"},
		{name: "arm64_host", host: []string{"arm64.v8.0", "arm64.v8.1"}, hostArch: "arm64", features: []string{"amd64.v1"}, want: "amd64.v1"},
		{name: "same_arch", host: []string{"amd64.v3", "amd64.v1"}, hostArch: "amd64", features: []string{"amd64.v1"}, want: "amd64.v1"},
		{name: "no_tags", hostArch: "riscv64", features: []string{"amd64.v1"}, want: "amd64.v1"},
		{name: "prefix_only", host: []string{"amd64x.v1", "amd64"}, hostArch: "amd64", want: "amd64x.v1 amd64"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := strings.Join(toolTags(tc.host, tc.hostArch, tc.features), " "); got != tc.want {
				t.Errorf("toolTags = %q, want %q", got, tc.want)
			}
		})
	}
}
