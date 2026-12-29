package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

// funcSource builds a single-file test with TestCases starting its body on line 8.
func funcSource(body string) string {
	return "package p\nimport (\n\t\"bytes\"\n\t\"strings\"\n\t\"testing\"\n)\nfunc TestCases(t *testing.T) {\n" + body + "\n}\n"
}

// findingLine formats the expected report line for TestCases in a_test.go.
func findingLine(line int, varName string) string {
	return findingLineIn("a_test.go", line, "TestCases", varName)
}

// findingLineIn formats the expected report line for any file, line, function and variable.
func findingLineIn(file string, line int, fnName, varName string) string {
	return file + ":" + strconv.Itoa(line) + ": " + fnName + " checks only absence on " + varName +
		"; also check what " + varName + " must hold, or that it is not empty\n"
}

// TestRunHits covers absence-only hits across variable forms and failure methods.
func TestRunHits(t *testing.T) {
	t.Parallel()
	cases := []runCase{
		{name: "error_call", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Error(\"leak\") }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "text")},
		{name: "errorf_call", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Errorf(\"leak: %s\", text) }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "text")},
		{name: "fatal_call", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "text")},
		{name: "fatalf_call", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Fatalf(\"leak: %s\", text) }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "text")},
		{name: "fail_call", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Fail() }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "text")},
		{name: "failnow_call", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.FailNow() }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "text")},
		{name: "bytes_contains", tracked: map[string]string{"a_test.go": funcSource("\traw := getBytes()\n\tif bytes.Contains(raw, []byte(\"secret\")) { t.Fatal(\"leak\") }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "raw")},
		{name: "string_conversion", tracked: map[string]string{"a_test.go": funcSource("\tmarshaled := getBytes()\n\tif strings.Contains(string(marshaled), \"secret\") { t.Fatalf(\"leak: %s\", string(marshaled)) }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "marshaled")},
		{name: "byte_slice_conversion", tracked: map[string]string{"a_test.go": funcSource("\tpayload := get()\n\tif bytes.Contains([]byte(payload), []byte(\"secret\")) { t.Error(\"leak\") }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "payload")},
		{name: "parenthesized_condition", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif (strings.Contains((text), \"secret\")) { t.Fatal(\"leak\") }")}, wantErr: "1 absence-only", wantOut: findingLine(9, "text")},
		{name: "subtest_closure", tracked: map[string]string{"a_test.go": funcSource("\tt.Run(\"sub\", func(sub *testing.T) {\n\t\tmsg := get()\n\t\tif strings.Contains(msg, \"secret\") { sub.Fatal(\"leak\") }\n\t})")}, wantErr: "1 absence-only", wantOut: findingLine(10, "msg")},
	}
	runCases(t, cases)
}

// TestRunUnacceptedComparisons covers comparisons that do not satisfy the variable check.
func TestRunUnacceptedComparisons(t *testing.T) {
	t.Parallel()
	otherFn := "package p\nimport (\n\t\"strings\"\n\t\"testing\"\n)\nfunc helper(text string) bool { return text != \"\" }\nfunc TestOther(t *testing.T) {\n\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }\n}\n"
	cases := []runCase{
		{name: "comparison_in_another_function", tracked: map[string]string{"a_test.go": otherFn}, wantErr: "1 absence-only", wantOut: findingLineIn("a_test.go", 9, "TestOther", "text")},
		{name: "negated_contains_second_arg", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif !strings.Contains(\"allow\", text) { t.Fatal(\"bad\") }\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")}, wantErr: "1 absence-only", wantOut: findingLine(10, "text")},
		{name: "has_prefix_unnegated", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if strings.HasPrefix(text, "pkg: ") { t.Fatal("prefix") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(10, "text")},
		{name: "bytes_equal_unnegated", tracked: map[string]string{"a_test.go": funcSource(`	raw := getBytes()
	if bytes.Equal(raw, want) { t.Fatal("same") }
	if bytes.Contains(raw, []byte("secret")) { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(10, "raw")},
		{name: "len_without_failing_body", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if len(text) > 0 { t.Log("ok") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(10, "text")},
		{name: "equality_without_failing_body", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if text == "" { t.Log("empty") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(10, "text")},
		{name: "equality_outside_if", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	_ = text == ""
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(10, "text")},
	}
	runCases(t, cases)
}

// TestRunPackageLevelFunctions covers function literals held in package-level variables.
func TestRunPackageLevelFunctions(t *testing.T) {
	t.Parallel()
	pkg := func(body string) map[string]string {
		return map[string]string{"a_test.go": "package p\nimport (\n\t\"strings\"\n\t\"testing\"\n)\n" + body + "\n"}
	}
	cases := []runCase{
		{name: "literal_absence_only", tracked: pkg(`var check = func(t *testing.T, text string) {
	if strings.Contains(text, "secret") { t.Error("leak") }
}`), wantErr: "1 absence-only", wantOut: findingLineIn("a_test.go", 7, "check", "text")},
		{name: "literal_in_grouped_table", tracked: pkg(`var (
	limit = 3
	checks = []func(*testing.T, string){
		func(t *testing.T, text string) { if text == "" { t.Error("empty") }; if strings.Contains(text, "secret") { t.Error("leak") } },
		func(t *testing.T, text string) { if strings.Contains(text, "secret") { t.Error("leak") } },
	}
)`), wantErr: "1 absence-only", wantOut: findingLineIn("a_test.go", 10, "checks", "text")},
		{name: "literal_with_check", tracked: pkg(`var check = func(t *testing.T, text string) {
	if text == "" { t.Error("empty") }
	if strings.Contains(text, "secret") { t.Error("leak") }
}`), wantOut: "absenceonly: 1 test file(s) without absence-only checks\n"},
	}
	runCases(t, cases)
}

// TestRunVariableIdentity covers variables that share a name but not an identity.
func TestRunVariableIdentity(t *testing.T) {
	t.Parallel()
	cases := []runCase{
		{name: "sibling_subtests", tracked: map[string]string{"a_test.go": funcSource(`	t.Run("a", func(t *testing.T) {
		text := get()
		if text == "" { t.Fatal("empty") }
		if strings.Contains(text, "secret") { t.Fatal("leak") }
	})
	t.Run("b", func(t *testing.T) {
		text := get()
		if strings.Contains(text, "secret") { t.Fatal("leak") }
	})`)}, wantErr: "1 absence-only", wantOut: findingLine(15, "text")},
		{name: "shadowing_block_checks_inner_only", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	{
		text := get()
		if text == "" { t.Fatal("empty") }
	}
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(13, "text")},
		{name: "shadowing_block_absence_in_inner", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if text == "" { t.Fatal("empty") }
	{
		text := get()
		if strings.Contains(text, "secret") { t.Fatal("leak") }
	}`)}, wantErr: "1 absence-only", wantOut: findingLine(12, "text")},
		{name: "type_switch_clauses", tracked: map[string]string{"a_test.go": funcSource(`	var src any
	switch text := src.(type) {
	case string:
		if text == "" { t.Fatal("empty") }
	case []byte:
		if bytes.Contains(text, []byte("secret")) { t.Fatal("leak") }
	}`)}, wantErr: "1 absence-only", wantOut: findingLine(13, "text")},
		{name: "unresolved_identifier_still_judged", tracked: map[string]string{"a_test.go": funcSource(`	if strings.Contains(missing, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(8, "missing")},
		{name: "check_joined_by_and_with_unrelated_operand", tracked: map[string]string{"a_test.go": funcSource(`	seen := count()
	text := get()
	if seen == 0 && !strings.Contains(text, "pkg: ") { t.Fatal("prefix") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(11, "text")},
		{name: "unrelated_operand_second", tracked: map[string]string{"a_test.go": funcSource(`	seen := count()
	text := get()
	if text == "" && seen == 0 { t.Fatal("empty") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantErr: "1 absence-only", wantOut: findingLine(11, "text")},
	}
	runCases(t, cases)
}

// TestRunAcceptedComparisons covers every accepted equality, len and negated text-check form.
func TestRunAcceptedComparisons(t *testing.T) {
	t.Parallel()
	const pass = "absenceonly: 1 test file(s) without absence-only checks\n"
	cases := []runCase{
		{name: "equal_left", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif text == \"\" { t.Fatal(\"empty\") }\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "equal_right", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif \"\" == text { t.Fatal(\"empty\") }\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "not_equal_left", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif text != \"want\" { t.Fatal(\"mismatch\") }\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "not_equal_right", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif \"want\" != text { t.Fatal(\"mismatch\") }\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "len_equal", tracked: map[string]string{"a_test.go": funcSource("\traw := getBytes()\n\tif len(raw) == 0 { t.Fatal(\"empty\") }\n\tif strings.Contains(string(raw), \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "len_not_equal", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif 0 != len(text) { t.Fatal(\"nonempty\") }\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "negated_strings_contains", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Error(\"leak\") }\n\tif !strings.Contains(text, \"REDACTED\") { t.Error(\"missing\") }")}, wantOut: pass},
		{name: "negated_bytes_contains", tracked: map[string]string{"a_test.go": funcSource("\traw := getBytes()\n\tif bytes.Contains(raw, []byte(\"secret\")) { t.Error(\"leak\") }\n\tif !bytes.Contains(raw, []byte(\"REDACTED\")) { t.Error(\"missing\") }")}, wantOut: pass},
		{name: "negated_strings_contains_string_conv", tracked: map[string]string{"a_test.go": funcSource("\traw := getBytes()\n\tif strings.Contains(string(raw), \"secret\") { t.Fatal(\"leak\") }\n\tif !strings.Contains(string(raw), \"id\") { t.Fatal(\"missing\") }")}, wantOut: pass},
		{name: "negated_bytes_contains_byte_conv", tracked: map[string]string{"a_test.go": funcSource("\tpayload := get()\n\tif bytes.Contains([]byte(payload), []byte(\"secret\")) { t.Fatal(\"leak\") }\n\tif !bytes.Contains([]byte(payload), []byte(\"ok\")) { t.Fatal(\"missing\") }")}, wantOut: pass},
		{name: "len_greater_than_zero", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if !(len(text) > 0) { t.Fatal("empty") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "len_less_than_one", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if len(text) < 1 { t.Fatal("empty") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "len_on_right_side", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if 1 > len(text) { t.Fatal("empty") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "negated_has_prefix", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if !strings.HasPrefix(text, "pkg: ") { t.Fatal("prefix") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "negated_has_suffix", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if !strings.HasSuffix(text, ".") { t.Fatal("suffix") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "negated_equal_fold_right", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if !strings.EqualFold("want", text) { t.Fatal("mismatch") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "negated_bytes_equal_left", tracked: map[string]string{"a_test.go": funcSource(`	raw := getBytes()
	if !bytes.Equal(raw, want) { t.Fatal("mismatch") }
	if bytes.Contains(raw, []byte("secret")) { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "negated_bytes_has_prefix_right", tracked: map[string]string{"a_test.go": funcSource(`	raw := getBytes()
	if !bytes.HasPrefix(want, raw) { t.Fatal("mismatch") }
	if bytes.Contains(raw, []byte("secret")) { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "negated_slices_equal", tracked: map[string]string{"a_test.go": funcSource(`	raw := getBytes()
	if !slices.Equal(raw, want) { t.Fatal("mismatch") }
	if bytes.Contains(raw, []byte("secret")) { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "check_joined_by_or", tracked: map[string]string{"a_test.go": funcSource(`	seen := count()
	text := get()
	if seen == 0 || !strings.Contains(text, "pkg: ") { t.Fatal("prefix") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "check_joined_by_and_with_related_operand", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	if len(text) > 0 && !strings.HasPrefix(text, "pkg: ") { t.Fatal("prefix") }
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "closure_over_outer_variable", tracked: map[string]string{"a_test.go": funcSource(`	text := get()
	check := func() {
		if text == "" { t.Fatal("empty") }
	}
	check()
	if strings.Contains(text, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
		{name: "unresolved_identifier_matched_by_name", tracked: map[string]string{"a_test.go": funcSource(`	if missing == "" { t.Fatal("empty") }
	if strings.Contains(missing, "secret") { t.Fatal("leak") }`)}, wantOut: pass},
	}
	runCases(t, cases)
}

// TestRunOutOfScope covers non-variable targets, compound conditions and non-failing bodies.
func TestRunOutOfScope(t *testing.T) {
	t.Parallel()
	const pass = "absenceonly: 1 test file(s) without absence-only checks\n"
	cases := []runCase{
		{name: "err_error_call", tracked: map[string]string{"a_test.go": funcSource("\tif strings.Contains(err.Error(), \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "selector_target", tracked: map[string]string{"a_test.go": funcSource("\tif strings.Contains(resp.Body, \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "string_conv_of_call", tracked: map[string]string{"a_test.go": funcSource("\tif strings.Contains(string(buf.Bytes()), \"secret\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "byte_conv_of_call", tracked: map[string]string{"a_test.go": funcSource("\tif bytes.Contains([]byte(err.Error()), []byte(\"secret\")) { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "compound_or_condition", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"a\") || strings.Contains(text, \"b\") { t.Fatal(\"leak\") }")}, wantOut: pass},
		{name: "body_without_failing_call", tracked: map[string]string{"a_test.go": funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Log(err.Error()) }")}, wantOut: pass},
	}
	runCases(t, cases)
}

// TestRunFiles covers tracked-file selection, missing test files, parse errors and CLI usage.
func TestRunFiles(t *testing.T) {
	t.Parallel()
	hit := funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")
	cases := []runCase{
		{name: "untracked_hit_ignored", tracked: map[string]string{"a_test.go": "package p\n"}, untracked: map[string]string{"b_test.go": hit}, wantOut: "absenceonly: 1 test file(s) without absence-only checks\n"},
		{name: "only_untracked_test_file", untracked: map[string]string{"a_test.go": hit}, wantErr: "no tracked test files"},
		{name: "only_non_test_go_file", tracked: map[string]string{"a.go": hit}, wantErr: "no tracked test files"},
		{name: "empty_repository", wantErr: "no tracked test files"},
		{name: "nested_test_path", tracked: map[string]string{"sub/a_test.go": hit}, wantErr: "1 absence-only", wantOut: findingLineIn("sub/a_test.go", 9, "TestCases", "text")},
		{name: "parse_error", tracked: map[string]string{"broken_test.go": "package p\nfunc"}, wantErr: "parse broken_test.go:"},
		{name: "no_cli_arguments", args: []string{}, wantErr: "usage: absenceonly -root DIR"},
		{name: "missing_root_value", args: []string{"-root"}, wantErr: "usage: absenceonly -root DIR"},
		{name: "wrong_flag", args: []string{"-dir", "."}, wantErr: "usage: absenceonly -root DIR"},
		{name: "extra_argument", args: []string{"-root", ".", "extra"}, wantErr: "usage: absenceonly -root DIR"},
		{name: "missing_directory", args: []string{"-root", filepath.Join(t.TempDir(), "missing")}, wantErr: "list test files in"},
	}
	runCases(t, cases)
}

// failWriter fails every report write.
type failWriter struct{}

// Write returns an error for every write.
func (failWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

// TestRunWriteErrors verifies report write failures propagate for findings and clean trees.
func TestRunWriteErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		source string
	}{
		{name: "finding", source: funcSource("\ttext := get()\n\tif strings.Contains(text, \"secret\") { t.Fatal(\"leak\") }")},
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
