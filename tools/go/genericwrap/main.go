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
	"go/types"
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

// assignment records where a declared variable gets a value and, when that value is the error of
// a generic call to another package, which call.
type assignment struct {
	pos  token.Pos
	call string
}

// diffState is where parseDiff stands: the file later hunk headers belong to, and whether a +++
// line is a file header rather than hunk content.
type diffState struct {
	current  *lineSet
	inHeader bool
}

// errorFunc is a function whose last result is error: its body, and the name of that result when
// the function declares one, which a bare return passes on.
type errorFunc struct {
	body  *ast.BlockStmt
	named *ast.Ident
}

// flow holds what one function body needs to decide whether a generic call's error reaches a
// return unwrapped: per declaration its assignments and nil guards, plus the regions and returns,
// and the declaration of the named error result a bare return passes on.
type flow struct {
	info    *types.Info
	imports map[string]bool
	regions []ast.Node
	assigns map[types.Object][]assignment
	guards  map[types.Object][]*ast.IfStmt
	returns []*ast.ReturnStmt
	named   types.Object
}

// stubImporter hands the type checker an empty, complete package for each import path, so the
// check reads no source outside the file.
type stubImporter struct{}

// Import returns an empty package named the way importNames names an unrenamed import.
func (stubImporter) Import(importPath string) (*types.Package, error) {
	pkg := types.NewPackage(importPath, packageName(importPath))
	pkg.MarkComplete()
	return pkg, nil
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
	untracked, err := gitout.Output(ctx, root, gitTimeout, "ls-files", "-z", "--others", "--exclude-standard", "--", "*.go")
	if err != nil {
		return nil, fmt.Errorf("changed lines: %w", err)
	}
	for name := range strings.FieldsFuncSeq(untracked, func(r rune) bool { return r == 0 }) {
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
	state := diffState{inHeader: true}
	for i := 0; i < len(lines) && i < maxDiffLines; i++ {
		if err := state.apply(changed, lines[i]); err != nil {
			return nil, err
		}
	}
	return changed, nil
}

// apply reads one diff line: diff --git opens a file header, a +++ line inside it names the file,
// and a hunk header ends the header and marks the lines it adds. Every other line is content.
func (s *diffState) apply(changed map[string]*lineSet, line string) error {
	// Why: hunk content lines start with +, -, space or backslash, so an added line "++ x" reads "+++ x".
	switch {
	case strings.HasPrefix(line, "diff --git "):
		s.current, s.inHeader = nil, true
	case s.inHeader && strings.HasPrefix(line, "+++ "):
		return s.startFile(changed, strings.TrimPrefix(line, "+++ "))
	case strings.HasPrefix(line, "@@ "):
		s.inHeader = false
		if s.current != nil {
			return addHunk(s.current, line)
		}
	}
	return nil
}

// startFile makes the file a +++ header names the one later hunk headers mark; /dev/null names none.
func (s *diffState) startFile(changed map[string]*lineSet, header string) error {
	name, err := diffPath(header)
	if err != nil {
		return err
	}
	s.current = nil
	if name != "" {
		s.current = &lineSet{lines: map[int]bool{}}
		changed[name] = s.current
	}
	return nil
}

// diffPath returns the path in a +++ header, or "" for /dev/null.
func diffPath(header string) (string, error) {
	// Why: git ends the header with a tab when the path holds a space; a tab inside a path is quoted as \t.
	header = strings.TrimSuffix(header, "\t")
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
	info := declarations(fset, file)
	var found []finding
	for _, fn := range errorFuncs(file) {
		found = append(found, collect(fn.body, imports, info, fn.named).findings(fset)...)
	}
	return found, nil
}

// declarations type-checks file on its own and returns which declaration each identifier names.
func declarations(fset *token.FileSet, file *ast.File) *types.Info {
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: stubImporter{}, Error: func(error) {}}
	_, typeErr := conf.Check(file.Name.Name, fset, []*ast.File{file}, info)
	_ = typeErr // Why: imports are empty stubs and the package's other files are absent, so type errors are expected; only Defs and Uses are read.
	return info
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
		names[packageName(importPath)] = true
	}
	return names
}

// packageName returns the name an unrenamed import of importPath gets: its last element, or the
// element before a /vN major-version suffix.
func packageName(importPath string) string {
	name := path.Base(importPath)
	if majorVersion.MatchString(name) {
		name = path.Base(path.Dir(importPath))
	}
	return name
}

// errorFuncs returns every function declaration and literal whose last result is error, with the
// name of that result when it has one.
func errorFuncs(file *ast.File) []errorFunc {
	var funcs []errorFunc
	ast.Inspect(file, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil && returnsError(fn.Type) {
				funcs = append(funcs, errorFunc{body: fn.Body, named: namedResult(fn.Type)})
			}
		case *ast.FuncLit:
			if returnsError(fn.Type) {
				funcs = append(funcs, errorFunc{body: fn.Body, named: namedResult(fn.Type)})
			}
		}
		return true
	})
	return funcs
}

// returnsError reports whether the last result of fn is the predeclared error type.
func returnsError(fn *ast.FuncType) bool {
	if fn.Results == nil || len(fn.Results.List) == 0 {
		return false
	}
	id, ok := fn.Results.List[len(fn.Results.List)-1].Type.(*ast.Ident)
	return ok && id.Name == "error"
}

// namedResult returns the name of the last result of fn, or nil when that result is unnamed or _.
func namedResult(fn *ast.FuncType) *ast.Ident {
	names := fn.Results.List[len(fn.Results.List)-1].Names
	if len(names) == 0 || names[len(names)-1].Name == "_" {
		return nil
	}
	return names[len(names)-1]
}

// collect walks one function body, outside nested function literals (checked on their own), for
// its regions, assignments, nil guards and returns; named is the name of its error result, or nil.
func collect(body *ast.BlockStmt, imports map[string]bool, info *types.Info, named *ast.Ident) *flow {
	fl := &flow{info: info, imports: imports, assigns: map[types.Object][]assignment{}, guards: map[types.Object][]*ast.IfStmt{}}
	if named != nil {
		fl.named = info.Defs[named]
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			fl.regions = append(fl.regions, s)
		case *ast.ForStmt:
			fl.notePost(s)
		case *ast.AssignStmt:
			fl.record(s.Lhs, s.Rhs, s.Pos())
		case *ast.ValueSpec:
			fl.record(identExprs(s.Names), s.Values, s.Pos())
		case *ast.IfStmt:
			fl.noteGuard(s)
		case *ast.ReturnStmt:
			fl.returns = append(fl.returns, s)
		}
		return true
	})
	return fl
}

// identExprs returns ids as expressions.
func identExprs(ids []*ast.Ident) []ast.Expr {
	exprs := make([]ast.Expr, len(ids))
	for i, id := range ids {
		exprs[i] = id
	}
	return exprs
}

// findings returns the returns of the body that pass on a generic call's error unwrapped.
func (fl *flow) findings(fset *token.FileSet) []finding {
	var found []finding
	for _, r := range fl.returns {
		if f, ok := fl.returnFinding(fset, r); ok {
			found = append(found, f)
		}
	}
	return found
}

// notePost makes the post statement of s a region of its own: it runs only after an iteration, so
// it holds no return and an assignment in it never counts as running before one.
func (fl *flow) notePost(s *ast.ForStmt) {
	if s.Post != nil {
		fl.regions = append(fl.regions, s.Post)
	}
}

// record notes, for each identifier on the left, an assignment to its declaration and the generic
// call to another package whose error it receives: the call on its own right-hand side, or, for a
// single right-hand side, that call's error on the last identifier.
func (fl *flow) record(lhs, rhs []ast.Expr, pos token.Pos) {
	for i, expr := range lhs {
		obj := fl.object(expr)
		if obj == nil {
			continue
		}
		fl.assigns[obj] = append(fl.assigns[obj], assignment{pos: pos, call: fl.callFor(lhs, rhs, i)})
	}
}

// callFor returns the generic call whose error lhs entry i receives: the single right-hand side's
// call for the last entry, the paired right-hand side's call when both sides have the same length,
// and "" for any other entry or shape.
func (fl *flow) callFor(lhs, rhs []ast.Expr, i int) string {
	var call string
	switch {
	case len(rhs) == 1 && i == len(lhs)-1:
		call, _ = genericCall(rhs[0], fl.imports)
	case len(rhs) == len(lhs) && len(lhs) > 1:
		call, _ = genericCall(rhs[i], fl.imports)
	}
	return call
}

// object returns the declaration that expr names when expr is an identifier other than _, else nil.
func (fl *flow) object(expr ast.Expr) types.Object {
	id, ok := expr.(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	return fl.info.ObjectOf(id)
}

// noteGuard records s as a nil guard for O when s is "if O != nil { ... }" with no init and no
// else, and its body ends in a return or assigns O in one of its own statements.
func (fl *flow) noteGuard(s *ast.IfStmt) {
	if s.Init != nil || s.Else != nil {
		return
	}
	obj := fl.nonNilTest(s.Cond)
	if obj == nil || !fl.clears(s.Body, obj) {
		return
	}
	fl.guards[obj] = append(fl.guards[obj], s)
}

// nonNilTest returns the declaration O when cond is "O != nil", else nil.
func (fl *flow) nonNilTest(cond ast.Expr) types.Object {
	test, ok := cond.(*ast.BinaryExpr)
	if !ok || test.Op != token.NEQ {
		return nil
	}
	if y, ok := test.Y.(*ast.Ident); !ok || y.Name != "nil" {
		return nil
	}
	return fl.object(test.X)
}

// clears reports whether body ends in a return or assigns obj in one of its own statements.
func (fl *flow) clears(body *ast.BlockStmt, obj types.Object) bool {
	if n := len(body.List); n > 0 {
		if _, ok := body.List[n-1].(*ast.ReturnStmt); ok {
			return true
		}
	}
	for _, stmt := range body.List {
		if as, ok := stmt.(*ast.AssignStmt); ok && fl.assignsTo(as, obj) {
			return true
		}
	}
	return false
}

// assignsTo reports whether obj is among the identifiers on the left of as.
func (fl *flow) assignsTo(as *ast.AssignStmt, obj types.Object) bool {
	for _, expr := range as.Lhs {
		if fl.object(expr) == obj {
			return true
		}
	}
	return false
}

// returnFinding reports a return whose last result is a generic call to another package, or an
// identifier whose value can still be the error of such a call; a bare return passes on the
// named error result.
func (fl *flow) returnFinding(fset *token.FileSet, r *ast.ReturnStmt) (finding, bool) {
	pos := fset.Position(r.Pos())
	f := finding{path: pos.Filename, line: pos.Line, col: pos.Column}
	obj := fl.named
	if n := len(r.Results); n > 0 {
		last := r.Results[n-1]
		if call, ok := genericCall(last, fl.imports); ok {
			f.call = call
			return f, true
		}
		obj = fl.object(last)
	}
	if obj == nil {
		return finding{}, false
	}
	a, ok := fl.liveSource(obj, r.Pos())
	if !ok {
		return finding{}, false
	}
	f.call, f.via = a.call, fset.Position(a.pos).Line
	return f, true
}

// liveSource returns the latest assignment of a generic call's error to obj before pos whose value
// can still reach pos.
func (fl *flow) liveSource(obj types.Object, pos token.Pos) (assignment, bool) {
	var best assignment
	found := false
	for _, a := range fl.assigns[obj] {
		if a.call != "" && a.pos < pos && (!found || a.pos > best.pos) && fl.live(obj, a.pos, pos) {
			best, found = a, true
		}
	}
	return best, found
}

// live reports whether the value assigned to obj at from can still be obj's value at pos: no later
// assignment and no nil guard runs on every path between them.
func (fl *flow) live(obj types.Object, from, pos token.Pos) bool {
	return !fl.overwritten(obj, from, pos) && !fl.guarded(obj, from, pos)
}

// overwritten reports whether an assignment to obj after from, in a region that holds pos, runs
// before pos on every path.
func (fl *flow) overwritten(obj types.Object, from, pos token.Pos) bool {
	for _, w := range fl.assigns[obj] {
		if from < w.pos && w.pos < pos && holds(fl.regionOf(w.pos), pos) {
			return true
		}
	}
	return false
}

// guarded reports whether a nil guard for obj after from ends before pos in a region that holds pos.
func (fl *flow) guarded(obj types.Object, from, pos token.Pos) bool {
	for _, g := range fl.guards[obj] {
		if from < g.Pos() && g.End() <= pos && holds(fl.regionOf(g.Pos()), pos) {
			return true
		}
	}
	return false
}

// regionOf returns the innermost region of the body that holds pos: a block, a case or select
// clause, or a for statement's post statement.
func (fl *flow) regionOf(pos token.Pos) ast.Node {
	var best ast.Node
	for _, r := range fl.regions {
		if holds(r, pos) && (best == nil || r.Pos() > best.Pos()) {
			best = r
		}
	}
	return best
}

// holds reports whether region spans pos.
func holds(region ast.Node, pos token.Pos) bool {
	return region != nil && region.Pos() <= pos && pos < region.End()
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
