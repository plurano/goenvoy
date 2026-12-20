package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runCase describes a tracked fixture and the command's exact expected report.
type runCase struct {
	name      string
	tracked   map[string]string
	untracked map[string]string
	args      []string
	wantErr   string
	wantOut   string
}

// tableSource builds a table whose first row begins on line 3.
func tableSource(rows string) string {
	return "package p\nvar cases = []struct{name string}{\n" + rows + "\n}\n"
}

// callSource builds a function whose first statement begins on line 3.
func callSource(statements string) string {
	return "package p\nfunc TestCases(t *T) {\n" + statements + "\n}\n"
}

// TestRunTables covers decoded names, table boundaries, keyed rows and unsupported fields.
func TestRunTables(t *testing.T) {
	t.Parallel()
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	cases := []runCase{
		{name: "repeated_name", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "repeated_Name", tracked: map[string]string{"a_test.go": strings.ReplaceAll(tableSource("{name: \"a\"},\n{name: \"a\"},"), "name", "Name")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "quoted_and_raw", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: `a`},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "escaped_value", tracked: map[string]string{"a_test.go": tableSource("{name: \"\\x61\"},\n{name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "empty_name", tracked: map[string]string{"a_test.go": tableSource("{name: \"\"},\n{name: ``},")}, wantErr: "1 repeated", wantOut: "a_test.go:4: subtest name \"\" repeats line 3\n"},
		{name: "three_occurrences", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: \"a\"},\n{name: \"a\"},")}, wantErr: "2 repeated", wantOut: repeat + "a_test.go:5: subtest name \"a\" repeats line 3\n"},
		{name: "map_rows", tracked: map[string]string{"a_test.go": "package p\nvar cases = map[int]Case{\n0: {name: \"a\"},\n1: {name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "indexed_rows", tracked: map[string]string{"a_test.go": tableSource("0: {name: \"a\"},\n1: {name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "separate_tables", tracked: map[string]string{"a_test.go": "package p\nvar x = []Case{{name: \"a\"}}\nvar y = []Case{{name: \"a\"}}\n"}, wantOut: pass},
		{name: "distinct_names", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: \"b\"},")}, wantOut: pass},
		{name: "single_row", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},")}, wantOut: pass},
		{name: "empty_table", tracked: map[string]string{"a_test.go": tableSource("")}, wantOut: pass},
		{name: "positional_fields", tracked: map[string]string{"a_test.go": tableSource("{\"a\"},\n{\"a\"},")}, wantOut: pass},
		{name: "computed_fields", tracked: map[string]string{"a_test.go": tableSource("{name: prefix + \"a\"},\n{name: prefix + \"a\"},")}, wantOut: pass},
		{name: "other_field", tracked: map[string]string{"a_test.go": tableSource("{label: \"a\"},\n{label: \"a\"},")}, wantOut: pass},
		{name: "non_string_fields", tracked: map[string]string{"a_test.go": tableSource("{name: 1},\n{name: 1},")}, wantOut: pass},
		{name: "non_literal_rows", tracked: map[string]string{"a_test.go": tableSource(strings.Repeat("row,", 2))}, wantOut: pass},
		{name: "map_string_keys", tracked: map[string]string{"a_test.go": "package p\nvar x = []map[string]string{{\"name\": \"a\"}, {\"name\": \"a\"}}\n"}, wantOut: pass},
	}
	runCases(t, cases)
}

// TestRunCalls covers direct sibling calls, receiver boundaries and excluded call forms.
func TestRunCalls(t *testing.T) {
	t.Parallel()
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	cases := []runCase{
		{name: "sibling_calls", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nt.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "raw_call_name", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nt.Run(`a`, fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "different_receivers", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nu.Run(\"a\", fn)")}, wantOut: pass},
		{name: "different_blocks", tracked: map[string]string{"a_test.go": callSource("{ t.Run(\"a\", fn) }\n{ t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "nested_block", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\n{ t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "distinct_call_names", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nt.Run(\"b\", fn)")}, wantOut: pass},
		{name: "computed_call_names", tracked: map[string]string{"a_test.go": callSource("t.Run(name, fn)\nt.Run(name, fn)")}, wantOut: pass},
		{name: "no_arguments", tracked: map[string]string{"a_test.go": callSource(strings.Repeat("t.Run()\n", 2))}, wantOut: pass},
		{name: "other_method", tracked: map[string]string{"a_test.go": callSource(strings.Repeat("t.Log(\"a\")\n", 2))}, wantOut: pass},
		{name: "free_function", tracked: map[string]string{"a_test.go": callSource("Run(\"a\", fn)\nRun(\"a\", fn)")}, wantOut: pass},
		{name: "non_identifier_receiver", tracked: map[string]string{"a_test.go": callSource("suite.t.Run(\"a\", fn)\nsuite.t.Run(\"a\", fn)")}, wantOut: pass},
		{name: "assignment_calls", tracked: map[string]string{"a_test.go": callSource("_ = t.Run(\"a\", fn)\n_ = t.Run(\"a\", fn)")}, wantOut: pass},
		{name: "go_and_defer_calls", tracked: map[string]string{"a_test.go": callSource("go t.Run(\"a\", fn)\ndefer t.Run(\"a\", fn)")}, wantOut: pass},
		{name: "physical_lines", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\n//line other.go:200\nt.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: "a_test.go:5: subtest name \"a\" repeats line 3\n"},
	}
	runCases(t, cases)
}

// TestRunFiles covers tracked-file selection, parse failures and command usage.
func TestRunFiles(t *testing.T) {
	t.Parallel()
	repeated := tableSource("{name: \"a\"},\n{name: \"a\"},")
	cases := []runCase{
		{name: "untracked_repeat", tracked: map[string]string{"a_test.go": "package p\n"}, untracked: map[string]string{"b_test.go": repeated}, wantOut: "subtestnames: 1 test file(s) without repeated names\n"},
		{name: "only_untracked_repeat", untracked: map[string]string{"a_test.go": repeated}, wantErr: "no tracked test files"},
		{name: "non_test_repeat", tracked: map[string]string{"a.go": repeated}, wantErr: "no tracked test files"},
		{name: "nested_test_path", tracked: map[string]string{"sub/a_test.go": repeated}, wantErr: "1 repeated", wantOut: "sub/a_test.go:4: subtest name \"a\" repeats line 3\n"},
		{name: "separate_files", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},"), "b_test.go": tableSource("{name: \"a\"},")}, wantOut: "subtestnames: 2 test file(s) without repeated names\n"},
		{name: "multiple_files", tracked: map[string]string{"a_test.go": repeated, "b_test.go": repeated}, wantErr: "2 repeated", wantOut: "a_test.go:4: subtest name \"a\" repeats line 3\nb_test.go:4: subtest name \"a\" repeats line 3\n"},
		{name: "parse_error", tracked: map[string]string{"broken_test.go": "package p\nfunc"}, wantErr: "parse broken_test.go:"},
		{name: "empty_repository", wantErr: "no tracked test files"},
		{name: "no_arguments", args: []string{}, wantErr: "usage: subtestnames -root DIR"},
		{name: "missing_root", args: []string{"-root"}, wantErr: "usage: subtestnames -root DIR"},
		{name: "wrong_flag", args: []string{"-dir", "."}, wantErr: "usage: subtestnames -root DIR"},
		{name: "extra_argument", args: []string{"-root", ".", "extra"}, wantErr: "usage: subtestnames -root DIR"},
		{name: "missing_directory", args: []string{"-root", filepath.Join(t.TempDir(), "missing")}, wantErr: "list test files in"},
	}
	runCases(t, cases)
}

// runCases checks each fixture's exact output and expected error substring.
func runCases(t *testing.T, cases []runCase) {
	t.Helper()
	for _, tc := range cases {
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

// assertRun checks the command's error and exact output.
func assertRun(t *testing.T, args []string, wantErr, wantOut string) {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, &out)
	switch {
	case wantErr == "" && err != nil:
		t.Fatalf("run: %v", err)
	case wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr)):
		t.Fatalf("run error = %v, want %q", err, wantErr)
	}
	if got := out.String(); got != wantOut {
		t.Errorf("output = %q, want %q", got, wantOut)
	}
}

// git runs fixture commands without inherited Git variables or user/system configuration.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(entry), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// repo creates tracked and untracked files in an isolated temporary Git repository.
func repo(t *testing.T, tracked, untracked map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	writeFiles(t, dir, tracked)
	if len(tracked) > 0 {
		git(t, dir, "add", "-A")
	}
	writeFiles(t, dir, untracked)
	return dir
}

// writeFiles writes fixture content beneath dir.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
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

// failWriter fails every report write.
type failWriter struct{}

// Write returns an error for every write.
func (failWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

// TestRunWriteErrors verifies report failures propagate for findings and clean trees.
func TestRunWriteErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		source string
	}{
		{name: "finding", source: tableSource("{name: \"a\"},\n{name: \"a\"},")},
		{name: "clean", source: "package p\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := repo(t, map[string]string{"a_test.go": tc.source}, nil)
			err := run(t.Context(), []string{"-root", dir}, failWriter{})
			if err == nil || !strings.Contains(err.Error(), "write report: closed") {
				t.Fatalf("run error = %v, want write report error", err)
			}
		})
	}
}
