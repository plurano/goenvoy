package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFiles creates each named file under dir with its content.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

const playable = `package demo_test

import "fmt"

func ExampleHello() {
	type greeting struct{ Text string }
	fmt.Println(greeting{Text: "hi"}.Text)
	// Output: hi
}
`

// Why: the PR 405 review case; the example uses a type declared in another test file of the package.
const helperType = `package demo_test

import "fmt"

func ExampleCandidates() {
	fmt.Println(candidate{Path: "/a"}.Path)
	// Output: /a
}
`

const internalPackage = `package demo

import "fmt"

func ExampleInternal() {
	fmt.Println("hi")
	// Output: hi
}
`

const noExamples = `package demo_test

import "testing"

func TestNothing(t *testing.T) {}
`

// TestRun checks the report and result for playable, unplayable and skipped examples.
func TestRun(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		files   map[string]string
		wantErr string
		want    string
	}{
		{name: "playable example", files: map[string]string{"a_test.go": playable}, want: "examplecheck: 1 example(s) in 1 file(s) playable"},
		{name: "type from another test file", files: map[string]string{"a_test.go": helperType}, wantErr: "1 example(s) without a playable form", want: "a_test.go: ExampleCandidates has no playable form"},
		{name: "internal test package", files: map[string]string{"a_test.go": internalPackage}, wantErr: "1 example(s) without a playable form", want: "a_test.go: ExampleInternal has no playable form"},
		{name: "no examples", files: map[string]string{"a_test.go": noExamples}, want: "examplecheck: 0 example(s) in 1 file(s) playable"},
		{name: "skipped directories", files: map[string]string{"testdata/a_test.go": helperType, ".git/b_test.go": helperType, "vendor/c_test.go": helperType, "node_modules/d_test.go": helperType, "e_test.go": playable}, want: "examplecheck: 1 example(s) in 1 file(s) playable"},
		{name: "two findings in two files", files: map[string]string{"a_test.go": helperType, "sub/b_test.go": internalPackage, "c_test.go": playable}, wantErr: "2 example(s) without a playable form", want: filepath.Join("sub", "b_test.go") + ": ExampleInternal has no playable form"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeFiles(t, dir, tc.files)
			var out bytes.Buffer
			err := run([]string{"-root", dir}, &out)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("run err = %v, want %q; out:\n%s", err, tc.wantErr, out.String())
			}
			if !strings.Contains(out.String(), tc.want) {
				t.Fatalf("out = %q; want it to contain %q", out.String(), tc.want)
			}
		})
	}
}

// TestRunErrors checks that bad arguments, a missing root, a root without test files and a parse error fail.
func TestRunErrors(t *testing.T) {
	t.Parallel()
	broken := t.TempDir()
	writeFiles(t, broken, map[string]string{"bad_test.go": "package demo_test\n\nfunc ExampleBroken( {\n"})
	empty := t.TempDir()
	writeFiles(t, empty, map[string]string{"a.go": helperType})
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{name: "no arguments", args: nil, want: "usage: examplecheck -root DIR"},
		{name: "wrong flag", args: []string{"-dir", broken}, want: "usage: examplecheck -root DIR"},
		{name: "extra argument", args: []string{"-root", broken, "x"}, want: "usage: examplecheck -root DIR"},
		{name: "missing root", args: []string{"-root", filepath.Join(broken, "absent")}, want: "open "},
		{name: "no test files", args: []string{"-root", empty}, want: "no _test.go files under "},
		{name: "parse error", args: []string{"-root", broken}, want: "parse "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			err := run(tc.args, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("run(%q) err = %v; want it to contain %q", tc.args, err, tc.want)
			}
		})
	}
}

// errDiskFull stands in for the error a full disk returns from a write.
var errDiskFull = errors.New("disk full")

// failWriter fails every write with errDiskFull.
type failWriter struct{}

// Write returns errDiskFull and writes nothing.
func (failWriter) Write([]byte) (int, error) { return 0, errDiskFull }

// TestRunWriteErrors checks that a failed write of a finding line or of the summary line fails the run with the write error wrapped.
func TestRunWriteErrors(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{name: "summary line", files: map[string]string{"a_test.go": playable}},
		{name: "finding line", files: map[string]string{"a_test.go": helperType}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeFiles(t, dir, tc.files)
			err := run([]string{"-root", dir}, failWriter{})
			if !errors.Is(err, errDiskFull) || !strings.Contains(err.Error(), "write report: ") {
				t.Fatalf("run err = %v; want a write report error wrapping %v", err, errDiskFull)
			}
		})
	}
}
