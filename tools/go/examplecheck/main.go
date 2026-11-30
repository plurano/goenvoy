// Command examplecheck reports godoc examples that go/doc cannot turn into a playable program.
package main

import (
	"errors"
	"fmt"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// main runs examplecheck on the command-line arguments and exits 1 on any finding or error.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "examplecheck: ", 0).Fatal(err)
	}
}

// run opens -root DIR, checks every _test.go file under it, and returns an error when it found an example without a playable form.
func run(args []string, out io.Writer) (err error) {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: examplecheck -root DIR")
	}
	// Why: os.Root keeps every walk and read inside DIR, symlinks included (gosec G703).
	root, err := os.OpenRoot(args[1])
	if err != nil {
		return fmt.Errorf("open %s: %w", args[1], err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", args[1], closeErr)
		}
	}()
	return check(root.FS(), args[1], out)
}

// check writes one line per example in fsys without a playable form and returns an error when it found any; dir names fsys in messages.
func check(fsys fs.FS, dir string, out io.Writer) error {
	files, err := testFiles(fsys)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no _test.go files under %s", dir)
	}
	var total, count int
	for _, path := range files {
		names, examples, err := unplayable(fsys, path)
		if err != nil {
			return err
		}
		total += len(names)
		count += examples
		if err := report(out, path, names); err != nil {
			return err
		}
	}
	if total > 0 {
		return fmt.Errorf("%d example(s) without a playable form", total)
	}
	if _, err := fmt.Fprintf(out, "examplecheck: %d example(s) in %d file(s) playable\n", count, len(files)); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// report writes one line to out for each example in names that path declares without a playable form.
func report(out io.Writer, path string, names []string) error {
	for _, name := range names {
		if _, err := fmt.Fprintf(out, "%s: %s has no playable form; go/doc needs a _test package and only names declared in the example's own file, imported or predeclared\n", filepath.FromSlash(path), name); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	return nil
}

// maxEntries bounds the directory entries testFiles visits; the repository root holds about 1,200 outside the skipped directories.
const maxEntries = 100000

// maxTestFiles bounds the _test.go files testFiles returns.
const maxTestFiles = 5000

// errTooLarge marks a tree that passes maxEntries or maxTestFiles.
var errTooLarge = errors.New("tree too large")

// walker collects the _test.go files of one walk and counts the entries it visits.
type walker struct {
	files   []string
	entries int
}

// step is the fs.WalkDirFunc of testFiles: it keeps path when it names a test file and stops the walk as soon as a bound is passed.
func (w *walker) step(path string, entry fs.DirEntry, err error) error {
	if err != nil {
		return fmt.Errorf("walk %s: %w", path, err)
	}
	w.entries++
	if w.entries > maxEntries {
		return fmt.Errorf("%w: more than %d directory entries", errTooLarge, maxEntries)
	}
	keep, walkErr := visit(path, entry)
	if !keep {
		return walkErr
	}
	if len(w.files) == maxTestFiles {
		return fmt.Errorf("%w: more than %d test files", errTooLarge, maxTestFiles)
	}
	w.files = append(w.files, path)
	return nil
}

// testFiles lists the _test.go files in fsys, skipping hidden, testdata, vendor and node_modules directories, and fails once the walk passes maxEntries or maxTestFiles.
func testFiles(fsys fs.FS) ([]string, error) {
	var w walker
	if err := fs.WalkDir(fsys, ".", w.step); err != nil {
		return nil, fmt.Errorf("list test files: %w", err)
	}
	sort.Strings(w.files)
	return w.files, nil
}

// visit reports whether entry is a regular _test.go file, and returns fs.SkipDir for a directory below the root that testFiles skips.
func visit(path string, entry fs.DirEntry) (bool, error) {
	name := entry.Name()
	if entry.IsDir() {
		if path != "." && skippedDir(name) {
			return false, fs.SkipDir
		}
		return false, nil
	}
	return entry.Type().IsRegular() && strings.HasSuffix(name, "_test.go"), nil
}

// skippedDir reports whether testFiles skips a directory with this name: hidden, testdata, vendor or node_modules.
func skippedDir(name string) bool {
	return strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" || name == "node_modules"
}

// unplayable reads and parses one test file in fsys and returns the examples go/doc gives no playable form, and how many examples the file holds.
func unplayable(fsys fs.FS, path string) (names []string, examples int, err error) {
	src, err := fs.ReadFile(fsys, path)
	if err != nil {
		err = fmt.Errorf("read %s: %w", path, err)
		return
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		err = fmt.Errorf("parse %s: %w", path, err)
		return
	}
	for _, ex := range doc.Examples(file) {
		examples++
		if ex.Play == nil {
			names = append(names, "Example"+ex.Name)
		}
	}
	return
}
