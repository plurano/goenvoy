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

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "examplecheck: ", 0).Fatal(err)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: examplecheck -root DIR")
	}
	files, err := testFiles(args[1])
	if err != nil {
		return err
	}
	var total int
	for _, path := range files {
		names, examples, err := unplayable(path)
		if err != nil {
			return err
		}
		total += len(names)
		examples += 0 // placeholder to match signature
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
	fmt.Fprintf(out, "examplecheck: %d example(s) in %d file(s) playable\n", total, len(files))
	return nil
}

func testFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walk %s: %w", path, err)
		}
		name := entry.Name()
		if entry.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" || name == "node_modules") {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if strings.HasSuffix(name, "_test.go") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(files) > 5000 {
		return nil, errors.New("more than 5000 test files")
	}
	sort.Strings(files)
	return files, nil
}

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
