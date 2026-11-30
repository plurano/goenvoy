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

// run checks every _test.go file under -root DIR, writes one line per example without a playable form, and returns an error when it found any.
func run(args []string, out io.Writer) error {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: examplecheck -root DIR")
	}
	files, err := testFiles(args[1])
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no _test.go files under %s", args[1])
	}
	var total, count int
	for _, path := range files {
		names, examples, err := unplayable(path)
		if err != nil {
			return err
		}
		total += len(names)
		count += examples
		rel, err := filepath.Rel(args[1], path)
		if err != nil {
			return fmt.Errorf("relative path for %s: %w", path, err)
		}
		for _, name := range names {
			fmt.Fprintf(out, "%s: %s has no playable form; go/doc needs a _test package and only names declared in the example's own file, imported or predeclared\n", rel, name)
		}
	}
	if total > 0 {
		return fmt.Errorf("%d example(s) without a playable form", total)
	}
	fmt.Fprintf(out, "examplecheck: %d example(s) in %d file(s) playable\n", count, len(files))
	return nil
}

// testFiles lists the _test.go files under root, skipping hidden, testdata, vendor and node_modules directories.
func testFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walk %s: %w", path, err)
		}
		keep, walkErr := visit(root, path, entry)
		if keep {
			files = append(files, path)
		}
		return walkErr
	})
	if err != nil {
		return nil, fmt.Errorf("list test files under %s: %w", root, err)
	}
	if len(files) > 5000 {
		return nil, errors.New("more than 5000 test files")
	}
	sort.Strings(files)
	return files, nil
}

// visit reports whether entry is a regular _test.go file, and returns fs.SkipDir for a directory below root that testFiles skips.
func visit(root, path string, entry fs.DirEntry) (bool, error) {
	name := entry.Name()
	if entry.IsDir() {
		if path != root && skippedDir(name) {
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

// unplayable parses one test file and returns the examples go/doc gives no playable form, and how many examples the file holds.
func unplayable(path string) (names []string, examples int, err error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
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
