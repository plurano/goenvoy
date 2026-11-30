// Command genericwrap reports changed return statements that pass on, unwrapped, the error of a
// call with explicit type arguments to another package, such as arr.GetOne[T](...).
//
// wrapcheck v2.13.0 checks a call only when its function is a selector (wrapcheck/wrapcheck.go
// line 300), so it never reports pkg.F[T](...) and tools/wrapcheck-new.sh runs this command
// beside it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

const (
	gitTimeout   = 60 * time.Second
	maxDiffLines = 1_000_000
	maxFiles     = 10_000
)

// errFindings marks a run that completed and reported at least one return.
var errFindings = errors.New("genericwrap: unwrapped error returns on changed lines")

// majorVersion matches the /vN suffix of a module import path.
var majorVersion = regexp.MustCompile(`^v[0-9]+$`)

// lineSet holds the changed lines of one file; all marks a file git does not track yet.
type lineSet struct {
	all   bool
	lines map[int]bool
}

// has reports whether line changed.
func (s *lineSet) has(line int) bool {
	return s.all || s.lines[line]
}

// finding is one return statement that passes on a generic call's error unwrapped.
type finding struct {
	path string
	line int
	col  int
	call string
	via  int
}

// String formats the finding like a compiler diagnostic.
func (f finding) String() string {
	where := ""
	if f.via > 0 {
		where = fmt.Sprintf(" (assigned on line %d)", f.via)
	}
	return fmt.Sprintf("%s:%d:%d: error from %s[...]%s returned unwrapped; wrap it with fmt.Errorf(\"<module>: <op>: %%w\", err)",
		f.path, f.line, f.col, f.call, where)
}

// assignment records where an identifier gets a value and, when that value is the error of a
// generic call to another package, which call.
type assignment struct {
	pos  token.Pos
	call string
}

// main runs the check and exits 1 on findings, 2 on any other error.
func main() {
	err := run(context.Background(), os.Args[1:], os.Stdout)
	if errors.Is(err, errFindings) {
		log.New(os.Stderr, "", 0).Print(err)
		os.Exit(1)
	}
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		log.New(os.Stderr, "genericwrap: ", 0).Print(err)
		os.Exit(2)
	}
}

// run checks the Go files changed since -base in the repository at -C and prints each finding.
func run(ctx context.Context, args []string, output io.Writer) error {
	flags := flag.NewFlagSet("genericwrap", flag.ContinueOnError)
	base := flags.String("base", "origin/main", "revision to compare the working tree against")
	root := flags.String("C", ".", "repository root")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("genericwrap flags: %w", err)
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments %q", flags.Args())
	}
	if strings.HasPrefix(*base, "-") {
		return fmt.Errorf("-base %q: want a revision, not an option", *base)
	}
	changed, err := changedLines(ctx, *root, *base)
	if err != nil {
		return err
	}
	found, err := checkFiles(*root, changed)
	if err != nil {
		return err
	}
	for _, f := range found {
		if _, err := fmt.Fprintln(output, f); err != nil {
			return fmt.Errorf("write finding: %w", err)
		}
	}
	if len(found) > 0 {
		return fmt.Errorf("%w: %d", errFindings, len(found))
	}
	return nil
}

// changedLines returns the lines added since the merge base of base and HEAD, per Go file,
// counting uncommitted edits and untracked files.
func changedLines(ctx context.Context, root, base string) (map[string]*lineSet, error) {
	mergeBase, err := gitout.Output(ctx, root, gitTimeout, "merge-base", base, "HEAD")
	if err != nil {
		return nil, fmt.Errorf("changed lines: %w", err)
	}
	diff, err := gitout.Output(ctx, root, gitTimeout, "diff", "-U0", "--no-color", "--no-ext-diff", "--diff-filter=d",
		"--src-prefix=a/", "--dst-prefix=b/", strings.TrimSpace(mergeBase), "--", "*.go")
	if err != nil {
		return nil, fmt.Errorf("changed lines: %w", err)
	}
	changed, err := parseDiff(diff)
	if err != nil {
		return nil, err
	}
	untracked, err := gitout.Output(ctx, root, gitTimeout, "ls-files", "--others", "--exclude-standard", "--", "*.go")
	if err != nil {
		return nil, fmt.Errorf("changed lines: %w", err)
	}
	for name := range strings.FieldsFuncSeq(untracked, func(r rune) bool { return r == '\n' }) {
		changed[name] = &lineSet{all: true}
	}
	return changed, nil
}

// parseDiff reads git diff -U0 output and returns the added line numbers per file.
func parseDiff(diff string) (map[string]*lineSet, error) {
	lines := strings.Split(diff, "\n")
	if len(lines) > maxDiffLines {
		return nil, fmt.Errorf("diff exceeds %d lines", maxDiffLines)
	}
	changed := map[string]*lineSet{}
	var current *lineSet
	for i := 0; i < len(lines) && i < maxDiffLines; i++ {
		next, err := diffLine(changed, current, lines[i])
		if err != nil {
			return nil, err
		}
		current = next
	}
	return changed, nil
}

// diffLine applies one diff line: a +++ header starts a file in changed, a hunk header marks
// the lines it adds to current. It returns the file that later hunk headers belong to.
func diffLine(changed map[string]*lineSet, current *lineSet, line string) (*lineSet, error) {
	if header, ok := strings.CutPrefix(line, "+++ "); ok {
		name, err := diffPath(header)
		if err != nil || name == "" {
			return nil, err
		}
		set := &lineSet{lines: map[int]bool{}}
		changed[name] = set
		return set, nil
	}
	if strings.HasPrefix(line, "@@ ") && current != nil {
		return current, addHunk(current, line)
	}
	return current, nil
}

// diffPath returns the path in a +++ header, or "" for /dev/null.
func diffPath(header string) (string, error) {
	if header == "/dev/null" {
		return "", nil
	}
	if strings.HasPrefix(header, `"`) {
		unquoted, err := strconv.Unquote(header)
		if err != nil {
			return "", fmt.Errorf("diff header %q: %w", header, err)
		}
		header = unquoted
	}
	name, ok := strings.CutPrefix(header, "b/")
	if !ok {
		return "", fmt.Errorf("diff header %q: want the b/ prefix", header)
	}
	return name, nil
}

// addHunk marks the lines a "@@ -a,b +c,d @@" header adds.
func addHunk(set *lineSet, header string) error {
	fields := strings.Fields(header)
	if len(fields) < 3 || !strings.HasPrefix(fields[2], "+") {
		return fmt.Errorf("hunk header %q: want +start[,count]", header)
	}
	startText, countText, hasCount := strings.Cut(fields[2][1:], ",")
	start, err := strconv.Atoi(startText)
	if err != nil {
		return fmt.Errorf("hunk header %q: %w", header, err)
	}
	count := 1
	if hasCount {
		if count, err = strconv.Atoi(countText); err != nil {
			return fmt.Errorf("hunk header %q: %w", header, err)
		}
	}
	if count < 0 || count > maxDiffLines {
		return fmt.Errorf("hunk header %q: count out of range", header)
	}
	for line := start; line < start+count; line++ {
		set.lines[line] = true
	}
	return nil
}

// checkFiles parses each changed non-test Go file and keeps the findings on changed lines.
func checkFiles(root string, changed map[string]*lineSet) ([]finding, error) {
	names := checkedNames(changed)
	if len(names) > maxFiles {
		return nil, fmt.Errorf("changed Go files exceed %d", maxFiles)
	}
	var found []finding
	for _, name := range names {
		inFile, err := changedFindings(root, name, changed[name])
		if err != nil {
			return nil, err
		}
		found = append(found, inFile...)
	}
	return found, nil
}

// checkedNames returns the names in changed that the check covers, sorted.
func checkedNames(changed map[string]*lineSet) []string {
	var names []string
	for name := range changed {
		if checked(name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// changedFindings reads and parses one file below root and keeps its findings on lines that set
// marks as changed.
func changedFindings(root, name string, set *lineSet) ([]finding, error) {
	src, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name))) // #nosec G304 -- name comes from git diff of the repository at root
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	inFile, err := fileFindings(name, src)
	if err != nil {
		return nil, err
	}
	var found []finding
	for _, f := range inFile {
		if set.has(f.line) || (f.via > 0 && set.has(f.via)) {
			found = append(found, f)
		}
	}
	return found, nil
}

// checked reports whether name is a Go source file the check covers: tests and testdata stay out.
func checked(name string) bool {
	if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
		return false
	}
	return !slices.Contains(strings.Split(path.Dir(name), "/"), "testdata")
}

// fileFindings returns every return in src that passes on a generic call's error unwrapped.
func fileFindings(name string, src []byte) ([]finding, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	imports := importNames(file)
	var found []finding
	for _, body := range errorFuncBodies(file) {
		found = append(found, bodyFindings(fset, body, imports)...)
	}
	return found, nil
}

// importNames returns the names under which file refers to its imported packages.
func importNames(file *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, spec := range file.Imports {
		if spec.Name != nil {
			names[spec.Name.Name] = spec.Name.Name != "_" && spec.Name.Name != "."
			continue
		}
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(importPath)
		if majorVersion.MatchString(name) {
			name = path.Base(path.Dir(importPath))
		}
		names[name] = true
	}
	return names
}

// errorFuncBodies returns the body of every function declaration and literal whose last result is error.
func errorFuncBodies(file *ast.File) []*ast.BlockStmt {
	var bodies []*ast.BlockStmt
	ast.Inspect(file, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil && returnsError(fn.Type) {
				bodies = append(bodies, fn.Body)
			}
		case *ast.FuncLit:
			if returnsError(fn.Type) {
				bodies = append(bodies, fn.Body)
			}
		}
		return true
	})
	return bodies
}

// returnsError reports whether the last result of fn is the predeclared error type.
func returnsError(fn *ast.FuncType) bool {
	if fn.Results == nil || len(fn.Results.List) == 0 {
		return false
	}
	id, ok := fn.Results.List[len(fn.Results.List)-1].Type.(*ast.Ident)
	return ok && id.Name == "error"
}

// bodyFindings checks the returns of one function body; nested function literals are checked on their own.
func bodyFindings(fset *token.FileSet, body *ast.BlockStmt, imports map[string]bool) []finding {
	assigned := map[string][]assignment{}
	var returns []*ast.ReturnStmt
	ast.Inspect(body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			record(assigned, s.Lhs, s.Rhs, s.Pos(), imports)
		case *ast.ValueSpec:
			lhs := make([]ast.Expr, len(s.Names))
			for i, id := range s.Names {
				lhs[i] = id
			}
			record(assigned, lhs, s.Values, s.Pos(), imports)
		case *ast.ReturnStmt:
			returns = append(returns, s)
		}
		return true
	})
	var found []finding
	for _, r := range returns {
		if f, ok := returnFinding(fset, r, assigned, imports); ok {
			found = append(found, f)
		}
	}
	return found
}

// record notes, for each identifier on the left, where it is assigned and whether the last one
// receives the error of a generic call to another package.
func record(assigned map[string][]assignment, lhs, rhs []ast.Expr, pos token.Pos, imports map[string]bool) {
	call := ""
	if len(rhs) == 1 {
		call, _ = genericCall(rhs[0], imports)
	}
	for i, expr := range lhs {
		id, ok := expr.(*ast.Ident)
		if !ok || id.Name == "_" {
			continue
		}
		a := assignment{pos: pos}
		if i == len(lhs)-1 {
			a.call = call
		}
		assigned[id.Name] = append(assigned[id.Name], a)
	}
}

// returnFinding reports a return whose last result is a generic call to another package, or an
// identifier whose latest earlier assignment received that call's error.
func returnFinding(fset *token.FileSet, r *ast.ReturnStmt, assigned map[string][]assignment, imports map[string]bool) (finding, bool) {
	if len(r.Results) == 0 {
		return finding{}, false
	}
	pos := fset.Position(r.Pos())
	f := finding{path: pos.Filename, line: pos.Line, col: pos.Column}
	last := r.Results[len(r.Results)-1]
	if call, ok := genericCall(last, imports); ok {
		f.call = call
		return f, true
	}
	id, ok := last.(*ast.Ident)
	if !ok {
		return finding{}, false
	}
	a, ok := latestBefore(assigned[id.Name], r.Pos())
	if !ok || a.call == "" {
		return finding{}, false
	}
	f.call, f.via = a.call, fset.Position(a.pos).Line
	return f, true
}

// latestBefore returns the assignment that starts last before pos.
func latestBefore(list []assignment, pos token.Pos) (assignment, bool) {
	var best assignment
	found := false
	for _, a := range list {
		if a.pos < pos && (!found || a.pos > best.pos) {
			best, found = a, true
		}
	}
	return best, found
}

// genericCall returns "pkg.Func" when expr calls a function of an imported package with explicit type arguments.
func genericCall(expr ast.Expr, imports map[string]bool) (string, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return "", false
	}
	var fun ast.Expr
	switch f := call.Fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	default:
		return "", false
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || !imports[pkg.Name] {
		return "", false
	}
	return pkg.Name + "." + sel.Sel.Name, true
}
