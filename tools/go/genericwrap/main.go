// Command genericwrap reports changed return statements that pass on, unwrapped, the error of a
// call with explicit type arguments to another package, such as arr.GetOne[T](...).
//
// wrapcheck v2.13.0 checks a call only when its function is a selector (wrapcheck/wrapcheck.go
// line 300), so it never reports pkg.F[T](...) and tools/wrapcheck-new.sh runs this command
// beside it.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"log"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/tools/go/cfg"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds each git call; maxDiffLines, maxFiles and maxSourceBytes bound what a run reads.
const (
	gitTimeout   = 60 * time.Second
	maxDiffLines = 1_000_000
	maxFiles     = 10_000
	// maxSourceBytes bounds the bytes read from one Go source file.
	maxSourceBytes = 4 << 20
	// maxReportBytes bounds the bytes read from one golangci-lint JSON report.
	maxReportBytes = 64 << 20
	// maxWrapcheckFiles bounds the number of -wrapcheck flags accepted in one run.
	maxWrapcheckFiles = 400
	// maxWrapcheckIssues bounds the total wrapcheck issues read across all reports in one run.
	maxWrapcheckIssues = 100_000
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

// touches reports whether a line of sp changed.
func (s *lineSet) touches(sp span) bool {
	for line := sp.first; line <= sp.last; line++ {
		if s.has(line) {
			return true
		}
	}
	return false
}

// span is the first and last line of a statement.
type span struct {
	first, last int
}

// contains reports whether line lies within sp.
func (sp span) contains(line int) bool {
	return sp.first <= line && line <= sp.last
}

// finding is one return statement that passes on a generic call's error unwrapped; spans holds
// the lines of the return, of the assignment that stored the error, of each copy that passed it on,
// of each guard header that governs it and of each deferred function literal registered before it
// that uses the named error result, and a change to any of them makes the finding a changed one.
type finding struct {
	path  string
	line  int
	col   int
	call  string
	via   int
	spans []span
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

// deferral is a zero-argument function literal that a defer statement in the function body runs
// after returns it precedes, paired with the pseudo-variable reaching removes once the defer runs,
// the pseudo-variable reaching sets when the defer runs, whether the literal contains a defer, and
// whether the literal reads or writes the named error result.
type deferral struct {
	lit    *ast.FuncLit
	mark   types.Object
	reg    types.Object
	nested bool
	uses   bool
}

// guard is the header of a control statement or switch or select clause and the AST subtree it governs.
type guard struct {
	from, to token.Pos
	node     ast.Node
}

// flow holds what one function body needs to follow a matched call's error to its returns: the
// body, the call matcher, the conditions and nil tagged-switch cases its control-flow graph tests,
// the select receives its case bodies run, the control headers that guard its paths, the
// zero-argument function literals its defer statements register, the end of each assignment and
// variable declaration by its position, the statement counts that bound the fixed-point iteration,
// and the declaration of the named error result.
type flow struct {
	info    *types.Info
	source  func(ast.Expr) (string, bool)
	body    *ast.BlockStmt
	conds   map[ast.Expr]bool
	tagNil  map[ast.Expr]types.Object
	comms   map[ast.Stmt]bool
	ends    map[token.Pos]token.Pos
	guards  []guard
	defers  []deferral
	deferAt map[*ast.DeferStmt]int
	names   int
	stmts   int
	facts   int
	named   types.Object
}

// site is how a variable came to hold a generic call's error: the assignment that stored the
// error, and a copy that passed it on, or token.NoPos for none. A copy keeps the sites of the
// variable it reads and adds its own, so the sites of one stored error name every copy between
// the assignment and the variable.
type site struct {
	stored, copied token.Pos
}

// sources maps each variable to the generic calls to another package whose error it may hold,
// keyed by the site of each.
type sources map[types.Object]map[site]string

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

// options holds the parsed command-line flags for one genericwrap run.
type options struct {
	base    string
	root    string
	reports []string
}

// reportPos is the source position of one golangci-lint JSON issue.
type reportPos struct {
	Filename string `json:"Filename"`
	Line     int    `json:"Line"`
	Column   int    `json:"Column"`
}

// reportIssue is the subset of one golangci-lint JSON issue that genericwrap reads.
type reportIssue struct {
	FromLinter string    `json:"FromLinter"`
	Text       string    `json:"Text"`
	Pos        reportPos `json:"Pos"`
}

// reportMeta is the subset of the golangci-lint JSON Report object that genericwrap reads.
type reportMeta struct {
	Error string `json:"Error"`
}

// keptIssue is one wrapcheck issue whose return statement or reaching error flow changed.
type keptIssue struct {
	path string
	line int
	col  int
	text string
}

// String formats the issue with its repository-relative path and wrapcheck suffix.
func (k keptIssue) String() string {
	return fmt.Sprintf("%s:%d:%d: %s (wrapcheck)", k.path, k.line, k.col, k.text)
}

// issueFilter filters golangci-lint wrapcheck JSON reports to issues on changed error flows.
type issueFilter struct {
	realRoot string
	changed  map[string]*lineSet
	flows    map[string][]finding
	seen     int
}

// run checks the Go files changed since -base in the repository at -C, filters any -wrapcheck
// reports to changed error flows, and prints each finding.
func run(ctx context.Context, args []string, output io.Writer) error {
	opts, err := parseOptions(args)
	if err != nil {
		return err
	}
	changed, err := changedLines(ctx, opts.root, opts.base)
	if err != nil {
		return err
	}
	found, err := checkFiles(opts.root, changed)
	if err != nil {
		return err
	}
	var issues []string
	if len(opts.reports) > 0 {
		issues, err = wrapcheckIssues(opts.root, changed, opts.reports)
		if err != nil {
			return err
		}
	}
	if err := printFindings(output, found, issues); err != nil {
		return err
	}
	if total := len(found) + len(issues); total > 0 {
		return fmt.Errorf("%w: %d", errFindings, total)
	}
	return nil
}

// parseOptions parses args and validates flag bounds and revision syntax.
func parseOptions(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("genericwrap", flag.ContinueOnError)
	flags.StringVar(&opts.base, "base", "origin/main", "revision to compare the working tree against")
	flags.StringVar(&opts.root, "C", ".", "repository root")
	flags.Func("wrapcheck", "golangci-lint wrapcheck JSON report to filter (repeatable)", func(file string) error {
		if len(opts.reports) >= maxWrapcheckFiles {
			return fmt.Errorf("more than %d -wrapcheck files", maxWrapcheckFiles)
		}
		opts.reports = append(opts.reports, file)
		return nil
	})
	if err := flags.Parse(args); err != nil {
		return options{}, fmt.Errorf("genericwrap flags: %w", err)
	}
	if flags.NArg() != 0 {
		return options{}, fmt.Errorf("unexpected arguments %q", flags.Args())
	}
	if strings.HasPrefix(opts.base, "-") {
		return options{}, fmt.Errorf("-base %q: want a revision, not an option", opts.base)
	}
	return opts, nil
}

// printFindings writes genericwrap findings followed by filtered wrapcheck issue lines to output.
func printFindings(output io.Writer, found []finding, issues []string) error {
	for _, f := range found {
		if _, err := fmt.Fprintln(output, f); err != nil {
			return fmt.Errorf("write finding: %w", err)
		}
	}
	for _, line := range issues {
		if _, err := fmt.Fprintln(output, line); err != nil {
			return fmt.Errorf("write finding: %w", err)
		}
	}
	return nil
}

// wrapcheckIssues reads the golangci-lint JSON reports in files and returns the formatted wrapcheck
// issues whose return statement or reaching error flow touches a changed line in changed.
func wrapcheckIssues(root string, changed map[string]*lineSet, files []string) ([]string, error) {
	if len(files) > maxWrapcheckFiles {
		return nil, fmt.Errorf("more than %d -wrapcheck files", maxWrapcheckFiles)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve root %s: %w", root, err)
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve root %s: %w", root, err)
	}
	filter := &issueFilter{
		realRoot: realRoot,
		changed:  changed,
		flows:    map[string][]finding{},
	}
	var kept []keptIssue
	for _, file := range files {
		more, err := filter.readFile(file)
		if err != nil {
			return nil, err
		}
		kept = append(kept, more...)
	}
	slices.SortFunc(kept, compareIssues)
	lines := make([]string, len(kept))
	for i, k := range kept {
		lines[i] = k.String()
	}
	return lines, nil
}

// readFile parses one report file and keeps the validated wrapcheck issues on changed error flows.
func (f *issueFilter) readFile(file string) ([]keptIssue, error) {
	issues, err := parseReport(file)
	if err != nil {
		return nil, err
	}
	f.seen += len(issues)
	if f.seen > maxWrapcheckIssues {
		return nil, fmt.Errorf("wrapcheck issues exceed %d", maxWrapcheckIssues)
	}
	var kept []keptIssue
	for _, issue := range issues {
		item, keep, err := f.keepIssue(file, issue)
		if err != nil {
			return nil, err
		}
		if keep {
			kept = append(kept, item)
		}
	}
	return kept, nil
}

// parseReport reads and validates the top-level structure of one golangci-lint JSON report.
func parseReport(file string) ([]reportIssue, error) {
	data, err := readBounded(file, maxReportBytes)
	if err != nil {
		return nil, fmt.Errorf("wrapcheck report %s: %w", file, err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, fmt.Errorf("decode wrapcheck report %s: %w", file, err)
	}
	rawIssues, hasIssues := top["Issues"]
	rawReport, hasReport := top["Report"]
	if !hasIssues || !hasReport {
		return nil, fmt.Errorf("wrapcheck report %s: want Issues and Report keys", file)
	}
	var meta reportMeta
	if err := json.Unmarshal(rawReport, &meta); err != nil {
		return nil, fmt.Errorf("decode wrapcheck report %s Report: %w", file, err)
	}
	if meta.Error != "" {
		return nil, fmt.Errorf("wrapcheck report %s: %s", file, meta.Error)
	}
	var issues []reportIssue
	if err := json.Unmarshal(rawIssues, &issues); err != nil {
		return nil, fmt.Errorf("decode wrapcheck report %s Issues: %w", file, err)
	}
	return issues, nil
}

// keepIssue validates issue from report and reports whether its return or reaching flow changed.
func (f *issueFilter) keepIssue(report string, issue reportIssue) (keptIssue, bool, error) {
	if issue.FromLinter != "wrapcheck" {
		return keptIssue{}, false, fmt.Errorf("wrapcheck report %s: unexpected linter %q: %s", report, issue.FromLinter, issue.Text)
	}
	if issue.Pos.Line < 1 || issue.Pos.Column < 0 {
		return keptIssue{}, false, fmt.Errorf("wrapcheck report %s: invalid position %d:%d", report, issue.Pos.Line, issue.Pos.Column)
	}
	name, err := repoPath(f.realRoot, issue.Pos.Filename)
	if err != nil {
		return keptIssue{}, false, fmt.Errorf("wrapcheck report %s: %w", report, err)
	}
	set, ok := f.changed[name]
	if !ok || !checked(name) {
		return keptIssue{}, false, nil
	}
	keep, err := f.touchesFlow(name, set, issue.Pos.Line)
	if err != nil {
		return keptIssue{}, false, err
	}
	if !keep {
		return keptIssue{}, false, nil
	}
	return keptIssue{path: name, line: issue.Pos.Line, col: issue.Pos.Column, text: issue.Text}, true, nil
}

// repoPath resolves filename against realRoot and returns its slash-separated repository-relative path.
func repoPath(realRoot, filename string) (string, error) {
	if !filepath.IsAbs(filename) {
		return "", fmt.Errorf("issue path %q: want an absolute path", filename)
	}
	resolved, err := filepath.EvalSymlinks(filename)
	if err != nil {
		return "", fmt.Errorf("resolve issue path %s: %w", filename, err)
	}
	rel, err := filepath.Rel(realRoot, resolved)
	if err != nil {
		return "", fmt.Errorf("issue path %s outside the repository: %w", filename, err)
	}
	slash := filepath.ToSlash(rel)
	if slash == ".." || strings.HasPrefix(slash, "../") || filepath.IsAbs(rel) || strings.HasPrefix(slash, "/") {
		return "", fmt.Errorf("issue path %s is outside the repository", filename)
	}
	return slash, nil
}

// touchesFlow reports whether line in name changed directly or lies on a return whose error flow
// touches a changed line in set.
func (f *issueFilter) touchesFlow(name string, set *lineSet, line int) (bool, error) {
	if set.has(line) {
		return true, nil
	}
	inFile, err := f.fileFlows(name)
	if err != nil {
		return false, err
	}
	// Why: wrapcheck mode counts every call as an origin, so an issue may be kept for a changed line of another origin on the same return, which keeps more issues, never fewer.
	for _, fl := range inFile {
		if fl.spans[0].contains(line) && slices.ContainsFunc(fl.spans, set.touches) {
			return true, nil
		}
	}
	return false, nil
}

// fileFlows returns the cached wrapcheck-mode findings for name, reading and parsing it once.
func (f *issueFilter) fileFlows(name string) ([]finding, error) {
	if cached, ok := f.flows[name]; ok {
		return cached, nil
	}
	src, err := readBounded(filepath.Join(f.realRoot, filepath.FromSlash(name)), maxSourceBytes)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	found, err := fileFindings(name, src, true)
	if err != nil {
		return nil, err
	}
	f.flows[name] = found
	return found, nil
}

// compareIssues orders kept wrapcheck issues by path, line, column and message text.
func compareIssues(a, b keptIssue) int {
	return cmp.Or(
		strings.Compare(a.path, b.path),
		cmp.Compare(a.line, b.line),
		cmp.Compare(a.col, b.col),
		strings.Compare(a.text, b.text),
	)
}

// changedLines returns the lines added since the merge base of base and HEAD, per Go file,
// counting uncommitted edits and untracked files.
func changedLines(ctx context.Context, root, base string) (map[string]*lineSet, error) {
	mergeBase, err := gitout.Output(ctx, root, gitTimeout, "merge-base", base, "HEAD")
	if err != nil {
		return nil, fmt.Errorf("changed lines: %w", err)
	}
	// Why: a textconv driver would rewrite the lines the diff reports (tools/wrapcheck-new.sh passes the same flag).
	diff, err := gitout.Output(ctx, root, gitTimeout, "diff", "-U0", "--no-color", "--no-ext-diff", "--no-textconv", "--diff-filter=d",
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

// changedFindings reads and parses one regular file below root and keeps each finding that has a
// line of its spans that set marks as changed.
func changedFindings(root, name string, set *lineSet) ([]finding, error) {
	src, err := readBounded(filepath.Join(root, filepath.FromSlash(name)), maxSourceBytes)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	inFile, err := fileFindings(name, src, false)
	if err != nil {
		return nil, err
	}
	var found []finding
	for _, f := range inFile {
		if slices.ContainsFunc(f.spans, set.touches) {
			found = append(found, f)
		}
	}
	return found, nil
}

// readBounded reads the regular file at name when its size is at most limit bytes.
func readBounded(name string, limit int64) ([]byte, error) {
	fi, err := os.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", name, err)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: mode %s is not a regular file", name, fi.Mode())
	}
	if fi.Size() > limit {
		return nil, fmt.Errorf("%s: size %d exceeds %d bytes", name, fi.Size(), limit)
	}
	f, err := os.Open(name) // #nosec G304 -- name comes from git diff of the repository at root
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	src, readErr := io.ReadAll(io.LimitReader(f, limit+1))
	closeErr := f.Close()
	if readErr != nil {
		return nil, fmt.Errorf("read %s: %w", name, readErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close %s: %w", name, closeErr)
	}
	if int64(len(src)) > limit {
		return nil, fmt.Errorf("%s: size exceeds %d bytes", name, limit)
	}
	return src, nil
}

// checked reports whether name is a Go source file the check covers: tests and testdata stay out.
func checked(name string) bool {
	if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
		return false
	}
	return !slices.Contains(strings.Split(path.Dir(name), "/"), "testdata")
}

// fileFindings returns every return in src that passes on a matched call's error unwrapped: any
// call when wrapcheck is true, else a generic call to an imported package; it fails when src does
// not parse or when the iteration for one of its functions does not settle.
func fileFindings(name string, src []byte, wrapcheck bool) ([]finding, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	source := anyCall
	if !wrapcheck {
		source = genericSource(importNames(file))
	}
	info := declarations(fset, file)
	var found []finding
	for _, fn := range errorFuncs(file, info) {
		more, err := collect(fn.body, source, info, fn.named).findings(fset)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", name, err)
		}
		found = append(found, more...)
	}
	return found, nil
}

// declarations type-checks file on its own and returns identifier declarations and expression types.
func declarations(fset *token.FileSet, file *ast.File) *types.Info {
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	conf := types.Config{Importer: stubImporter{}, Error: func(error) {}}
	_, typeErr := conf.Check(file.Name.Name, fset, []*ast.File{file}, info)
	_ = typeErr // Why: imports are empty stubs and the package's other files are absent, so type errors are expected; only Types, Defs and Uses are read.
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

// errorFuncs returns every function declaration and literal whose last result may hold an error
// interface value, with the name of that result when it has one.
func errorFuncs(file *ast.File, info *types.Info) []errorFunc {
	var funcs []errorFunc
	ast.Inspect(file, func(n ast.Node) bool {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if fn.Body != nil && returnsError(fn.Type, info) {
				funcs = append(funcs, errorFunc{body: fn.Body, named: namedResult(fn.Type)})
			}
		case *ast.FuncLit:
			if returnsError(fn.Type, info) {
				funcs = append(funcs, errorFunc{body: fn.Body, named: namedResult(fn.Type)})
			}
		}
		return true
	})
	return funcs
}

// returnsError reports whether the last result of fn is an interface that implements error, or an
// unresolved type that could be one.
func returnsError(fn *ast.FuncType, info *types.Info) bool {
	if fn.Results == nil || len(fn.Results.List) == 0 {
		return false
	}
	t := info.TypeOf(fn.Results.List[len(fn.Results.List)-1].Type)
	// Why: fail closed, the stub hides imported types.
	if t == nil || t.Underlying() == types.Typ[types.Invalid] {
		return true
	}
	errIface, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	return ok && types.IsInterface(t) && types.Implements(t, errIface)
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
// the conditions of its if, for and tagless switch statements, the nil cases of its tagged
// switches, the receives of its select cases, its control headers, its deferred literals and the
// end of each assignment, and counts its statements to bound the iteration; source matches tracked
// calls and named is the error result, or nil.
func collect(body *ast.BlockStmt, source func(ast.Expr) (string, bool), info *types.Info, named *ast.Ident) *flow {
	fl := &flow{
		info: info, source: source, body: body,
		conds: map[ast.Expr]bool{}, tagNil: map[ast.Expr]types.Object{},
		comms: map[ast.Stmt]bool{}, ends: map[token.Pos]token.Pos{},
		deferAt: map[*ast.DeferStmt]int{},
	}
	if named != nil {
		fl.named = info.Defs[named]
	}
	ast.Inspect(body, fl.inspectNode)
	// Why: a fact is a variable, the assignment that stored its error and the copy that passed it on, or none.
	fl.facts = (fl.names + 1) * (fl.stmts + 1) * (fl.stmts + 1)
	return fl
}

// inspectNode records one AST node of the function body for collect and stops at nested function
// literals.
func (fl *flow) inspectNode(n ast.Node) bool {
	if _, ok := n.(*ast.FuncLit); ok {
		return false
	}
	fl.noteGuard(n)
	// Why: a for statement without a condition and a default select case store a nil key, which no graph node matches.
	switch s := n.(type) {
	case *ast.IfStmt:
		fl.conds[s.Cond] = true
	case *ast.ForStmt:
		fl.conds[s.Cond] = true
	case *ast.SwitchStmt:
		fl.noteCases(s)
	case *ast.CommClause:
		fl.comms[s.Comm] = true
	case *ast.DeferStmt:
		fl.noteDefer(s)
	case *ast.AssignStmt:
		fl.names, fl.stmts = fl.names+len(s.Lhs), fl.stmts+1
		fl.ends[s.Pos()] = s.End()
	case *ast.ValueSpec:
		fl.names, fl.stmts = fl.names+len(s.Names), fl.stmts+1
		fl.ends[s.Pos()] = s.End()
	}
	return true
}

// noteGuard records n in fl.guards when n is a control statement or a switch or select clause.
func (fl *flow) noteGuard(n ast.Node) {
	switch s := n.(type) {
	case *ast.IfStmt:
		fl.guards = append(fl.guards, guard{from: s.Pos(), to: s.Body.Lbrace, node: s})
	case *ast.ForStmt:
		fl.guards = append(fl.guards, guard{from: s.Pos(), to: s.Body.Lbrace, node: s})
	case *ast.RangeStmt:
		fl.guards = append(fl.guards, guard{from: s.Pos(), to: s.Body.Lbrace, node: s})
	case *ast.SwitchStmt:
		fl.guards = append(fl.guards, guard{from: s.Pos(), to: s.Body.Lbrace, node: s})
	case *ast.TypeSwitchStmt:
		fl.guards = append(fl.guards, guard{from: s.Pos(), to: s.Body.Lbrace, node: s})
	case *ast.CaseClause:
		fl.guards = append(fl.guards, guard{from: s.Case, to: s.Colon, node: s})
	case *ast.CommClause:
		fl.guards = append(fl.guards, guard{from: s.Case, to: s.Colon, node: s})
	}
}

// noteCases records the case expressions of s when it has no tag, or the nil case expressions of a
// tagged switch whose tag names a variable.
func (fl *flow) noteCases(s *ast.SwitchStmt) {
	for _, stmt := range s.Body.List {
		if clause, ok := stmt.(*ast.CaseClause); ok {
			fl.noteClause(s.Tag, clause.List)
		}
	}
}

// noteClause records exprs in conds when tag is nil, or records each nil expression in tagNil when
// tag names a variable.
func (fl *flow) noteClause(tag ast.Expr, exprs []ast.Expr) {
	for _, expr := range exprs {
		switch {
		case tag == nil:
			fl.conds[expr] = true
		case isNil(expr):
			if obj := fl.object(tag); obj != nil {
				fl.tagNil[expr] = obj
			}
		}
	}
}

// noteDefer records s when the function has a named error result and s calls a zero-argument
// function literal, counting its two registration pseudo-variables toward the iteration bound.
func (fl *flow) noteDefer(s *ast.DeferStmt) {
	if fl.named == nil || len(s.Call.Args) != 0 {
		return
	}
	lit, ok := ast.Unparen(s.Call.Fun).(*ast.FuncLit)
	if !ok {
		return
	}
	mark := types.NewVar(s.Pos(), nil, "defer", nil)
	reg := types.NewVar(s.Pos(), nil, "deferred", nil)
	fl.deferAt[s] = len(fl.defers)
	fl.defers = append(fl.defers, deferral{
		lit:    lit,
		mark:   mark,
		reg:    reg,
		nested: hasDefer(lit.Body),
		uses:   usesObject(lit.Body, fl.info, fl.named),
	})
	fl.names += 2
	fl.stmts++
}

// hasDefer reports whether body contains a defer statement at any depth.
func hasDefer(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.DeferStmt); ok {
			found = true
		}
		return !found
	})
	return found
}

// usesObject reports whether an identifier in body refers to obj at any depth.
func usesObject(body *ast.BlockStmt, info *types.Info, obj types.Object) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && obj != nil && info.Uses[id] == obj {
			found = true
		}
		return !found
	})
	return found
}

// identExprs returns ids as expressions.
func identExprs(ids []*ast.Ident) []ast.Expr {
	exprs := make([]ast.Expr, len(ids))
	for i, id := range ids {
		exprs[i] = id
	}
	return exprs
}

// findings returns the returns of the body that pass on a generic call's error unwrapped, one per
// assignment of such an error held after any registered defers run (joining before and after states
// when a defer is registered on only some paths or contains a nested defer), with any registered
// deferred literals that use the named error result added to each finding's spans, ordered by
// position; it fails when an iteration in reaching does not settle.
func (fl *flow) findings(fset *token.FileSet) ([]finding, error) {
	g := cfg.New(fl.body, fl.mayReturn)
	in, err := fl.reaching(g, fl.unregistered())
	if err != nil {
		return nil, err
	}
	var found []finding
	for _, b := range g.Blocks {
		if len(b.Nodes) == 0 {
			continue
		}
		// Why: cfg ends the block of every return, written or implicit, with that return.
		r, ok := b.Nodes[len(b.Nodes)-1].(*ast.ReturnStmt)
		if !ok {
			continue
		}
		at := fl.transfer(b, in[b.Index])
		held, err := fl.afterDefers(at, fl.held(r, at))
		if err != nil {
			return nil, fmt.Errorf("after defers: %w", err)
		}
		found = append(found, withSpans(fl.returnFindings(fset, r, held), fl.deferSpans(fset, at))...)
	}
	slices.SortFunc(found, compareFindings)
	return found, nil
}

// unregistered returns an entry state with the mark of every deferral in fl, each removed once its
// defer statement runs.
func (fl *flow) unregistered() sources {
	seed := make(sources, len(fl.defers))
	for _, d := range fl.defers {
		seed[d.mark] = map[site]string{{stored: d.mark.Pos()}: "defer"}
	}
	return seed
}

// mayReturn reports whether call can return: any call but one to the predeclared panic.
func (fl *flow) mayReturn(call *ast.CallExpr) bool {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || id.Name != "panic" {
		return true
	}
	_, builtin := fl.info.Uses[id].(*types.Builtin)
	return !builtin
}

// reaching returns, per block of g, the generic-call errors each variable may hold on entry given
// seed on the entry block: a round-robin iteration to the least fixed point, in which every pass
// but the last adds a fact to some block. A block holds at most fl.facts facts, so the iteration
// settles within len(g.Blocks)*fl.facts + 1 passes; it fails after len(g.Blocks)*fl.facts + 2.
func (fl *flow) reaching(g *cfg.CFG, seed sources) ([]sources, error) {
	in := make([]sources, len(g.Blocks))
	for i := range in {
		in[i] = sources{}
	}
	merge(in[0], seed)
	limit := len(g.Blocks)*fl.facts + 2
	for range limit {
		if !fl.propagate(g, in) {
			return in, nil
		}
	}
	return nil, fmt.Errorf("no fixed point after %d passes", limit)
}

// propagate runs one pass over the blocks of g, adding to the entry state of each successor what
// leaves the block along that edge, and reports whether any entry state grew.
func (fl *flow) propagate(g *cfg.CFG, in []sources) bool {
	grew := false
	for _, b := range g.Blocks {
		out := fl.transfer(b, in[b.Index])
		for k, succ := range b.Succs {
			if merge(in[succ.Index], fl.edge(b, k, out)) {
				grew = true
			}
		}
	}
	return grew
}

// transfer returns the state at the end of b given start, its entry state; the body of a select
// case first runs the receive of its case, and the body of a range loop first assigns its key and
// value.
func (fl *flow) transfer(b *cfg.Block, start sources) sources {
	cur := maps.Clone(start)
	switch s := b.Stmt.(type) {
	case *ast.CommClause:
		if recv, ok := s.Comm.(*ast.AssignStmt); ok && b.Kind == cfg.KindSelectCaseBody {
			fl.assign(cur, recv.Lhs, recv.Rhs, recv.Pos())
		}
	case *ast.RangeStmt:
		if b.Kind == cfg.KindRangeBody {
			// Why: each iteration gives the key and value an element of the range, never a generic call's error.
			delete(cur, fl.object(s.Key))
			delete(cur, fl.object(s.Value))
		}
	}
	for _, n := range b.Nodes {
		fl.step(cur, n)
	}
	return cur
}

// step applies node n of a block to cur: an assignment (except a select receive, which its case
// body runs), a variable declaration, or a defer statement that registers a tracked literal.
func (fl *flow) step(cur sources, n ast.Node) {
	switch s := n.(type) {
	case *ast.AssignStmt:
		if !fl.comms[s] {
			fl.assign(cur, s.Lhs, s.Rhs, s.Pos())
		}
	case *ast.ValueSpec:
		fl.assign(cur, identExprs(s.Names), s.Values, s.Pos())
	case *ast.DeferStmt:
		if i, ok := fl.deferAt[s]; ok {
			d := fl.defers[i]
			delete(cur, d.mark)
			cur[d.reg] = map[site]string{{stored: s.Pos()}: "defer"}
		}
	}
}

// assign applies "lhs = rhs" at pos to cur as one parallel assignment: each variable on the left
// holds what assigned gives it, read from the state before the assignment.
func (fl *flow) assign(cur sources, lhs, rhs []ast.Expr, pos token.Pos) {
	pre := maps.Clone(cur)
	for i, expr := range lhs {
		obj := fl.object(expr)
		if obj == nil {
			continue
		}
		if held := fl.assigned(pre, lhs, rhs, i, pos); len(held) > 0 {
			cur[obj] = held
		} else {
			delete(cur, obj)
		}
	}
}

// assigned returns the errors lhs entry i holds after "lhs = rhs" at pos, given pre, the state
// before it: the generic call callFor pairs with the entry, else, when both sides have the same
// length, what the paired variable on the right held, copied at pos, else nothing.
func (fl *flow) assigned(pre sources, lhs, rhs []ast.Expr, i int, pos token.Pos) map[site]string {
	if call := fl.callFor(lhs, rhs, i); call != "" {
		return map[site]string{{stored: pos}: call}
	}
	if len(rhs) == len(lhs) {
		if from := fl.object(rhs[i]); from != nil {
			return copied(pre[from], pos)
		}
	}
	return nil
}

// copied returns what a variable holds after a copy at pos from a variable that held the sites in
// held: each of those sites, and one per stored error with pos as its copy.
func copied(held map[site]string, pos token.Pos) map[site]string {
	if len(held) == 0 {
		return nil
	}
	out := make(map[site]string, 2*len(held))
	for s, call := range held {
		out[s] = call
		out[site{stored: s.stored, copied: pos}] = call
	}
	return out
}

// callFor returns the matched call whose error lhs entry i receives: the single right-hand side's
// call for the last entry, the paired right-hand side's call when both sides have the same length,
// and "" for any other entry or shape.
func (fl *flow) callFor(lhs, rhs []ast.Expr, i int) string {
	var call string
	switch {
	case len(rhs) == 1 && i == len(lhs)-1:
		call, _ = fl.source(rhs[0])
	case len(rhs) == len(lhs) && len(lhs) > 1:
		call, _ = fl.source(rhs[i])
	}
	return call
}

// object returns the declaration that expr names when expr, inside any parentheses, is an
// identifier other than _, else nil.
func (fl *flow) object(expr ast.Expr) types.Object {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	return fl.info.ObjectOf(id)
}

// edge returns what leaves b along successor k, given out, the state at its end: when b ends in a
// condition or a tagged-switch case that finds a variable nil, the variable holds no error on the
// edge where it is nil.
func (fl *flow) edge(b *cfg.Block, k int, out sources) sources {
	if len(b.Succs) != 2 || len(b.Nodes) == 0 {
		return out
	}
	cond, ok := b.Nodes[len(b.Nodes)-1].(ast.Expr)
	if !ok {
		return out
	}
	obj, nilEdge := fl.tested(cond)
	if obj == nil || k != nilEdge {
		return out
	}
	cut := maps.Clone(out)
	delete(cut, obj)
	return cut
}

// tested returns the variable cond finds nil and the successor on which it is nil: 0 for a nil
// case of a switch on the variable, else what nilTest gives for a condition of fl.conds; nil when
// cond tests no variable against nil.
func (fl *flow) tested(cond ast.Expr) (types.Object, int) {
	if obj := fl.tagNil[cond]; obj != nil {
		return obj, 0
	}
	if fl.conds[cond] {
		return fl.nilTest(cond)
	}
	return nil, 0
}

// nilTest returns the variable cond compares with nil and the successor on which it is nil: 1 for
// "O != nil", 0 for "O == nil", either way round and inside any parentheses; else nil.
func (fl *flow) nilTest(cond ast.Expr) (types.Object, int) {
	test, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || (test.Op != token.NEQ && test.Op != token.EQL) {
		return nil, 0
	}
	var operand ast.Expr
	switch {
	case isNil(test.Y):
		operand = test.X
	case isNil(test.X):
		operand = test.Y
	default:
		return nil, 0
	}
	nilEdge := 0
	if test.Op == token.NEQ {
		nilEdge = 1
	}
	return fl.object(operand), nilEdge
}

// isNil reports whether expr, inside any parentheses, is the identifier nil.
func isNil(expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && id.Name == "nil"
}

// held returns the matched-call errors the function's error result holds once r runs in state at:
// r's own matched call when its last expression is one, what the named error result held on a bare
// return, or what the last returned variable held.
func (fl *flow) held(r *ast.ReturnStmt, at sources) map[site]string {
	if n := len(r.Results); n > 0 {
		last := r.Results[n-1]
		if call, ok := fl.source(last); ok {
			return map[site]string{{stored: r.Pos()}: call}
		}
		return at[fl.object(last)]
	}
	if fl.named == nil {
		return nil
	}
	return at[fl.named]
}

// afterDefers applies each deferral registered on at least one path in at, in reverse source order,
// to a copy of at in which the named error result holds held, joining the states before and after a
// deferral registered on only some paths or containing a nested defer, and returns what the named
// error result holds afterward, or held unchanged when there is no named error result or registered
// deferral.
func (fl *flow) afterDefers(at sources, held map[site]string) (map[site]string, error) {
	if fl.named == nil || !fl.anyRegistered(at) {
		return held, nil
	}
	state := maps.Clone(at)
	if len(held) > 0 {
		state[fl.named] = maps.Clone(held)
	} else {
		delete(state, fl.named)
	}
	for i := len(fl.defers) - 1; i >= 0; i-- {
		var err error
		state, err = fl.applyDefer(fl.defers[i], at, state)
		if err != nil {
			return nil, err
		}
	}
	return state[fl.named], nil
}

// applyDefer applies d to state at a return reached in at: it skips d when no path registered it,
// replaces state when every path registered it without a nested defer, and joins the result of d
// with state when only some paths registered it or d contains a nested defer.
func (fl *flow) applyDefer(d deferral, at, state sources) (sources, error) {
	if _, ok := at[d.reg]; !ok {
		return state, nil
	}
	after, err := fl.deferred(d.lit, state)
	if err != nil {
		return nil, err
	}
	_, partial := at[d.mark]
	if partial || d.nested {
		merge(after, state)
	}
	return after, nil
}

// anyRegistered reports whether any deferral in fl is registered on at least one path in at.
func (fl *flow) anyRegistered(at sources) bool {
	for _, d := range fl.defers {
		if _, ok := at[d.reg]; ok {
			return true
		}
	}
	return false
}

// deferred runs the reaching-definitions pass over lit starting from state and merges the states
// at every return of lit.
func (fl *flow) deferred(lit *ast.FuncLit, state sources) (sources, error) {
	sub := collect(lit.Body, fl.source, fl.info, nil)
	maps.Copy(fl.ends, sub.ends)
	sub.facts = (fl.names + sub.names + 1) * (fl.stmts + sub.stmts + 2) * (fl.stmts + sub.stmts + 2)
	g := cfg.New(lit.Body, sub.mayReturn)
	in, err := sub.reaching(g, state)
	if err != nil {
		return nil, fmt.Errorf("deferred literal: %w", err)
	}
	out := sources{}
	for _, b := range g.Blocks {
		if len(b.Nodes) == 0 {
			continue
		}
		if _, ok := b.Nodes[len(b.Nodes)-1].(*ast.ReturnStmt); ok {
			merge(out, sub.transfer(b, in[b.Index]))
		}
	}
	return out, nil
}

// returnFindings reports r once per origin in held: via 0 when the origin is r itself, else via
// the assignment line and with the lines of that assignment, of any copies between them and of
// each guard header that governs whether the error reaches r.
func (fl *flow) returnFindings(fset *token.FileSet, r *ast.ReturnStmt, held map[site]string) []finding {
	if len(held) == 0 {
		return nil
	}
	pos := fset.Position(r.Pos())
	returned := lines(fset, r.Pos(), r.End())
	type origin struct {
		stored token.Pos
		call   string
	}
	byOrigin := make(map[origin]*finding, len(held))
	for s, call := range held {
		key := origin{stored: s.stored, call: call}
		f, ok := byOrigin[key]
		if !ok {
			f = &finding{path: pos.Filename, line: pos.Line, col: pos.Column, call: call, spans: []span{returned}}
			if s.stored != r.Pos() {
				f.via = fset.Position(s.stored).Line
				f.spans = append(f.spans, fl.statement(fset, s.stored))
			}
			f.spans = append(f.spans, fl.guardSpans(fset, s.stored, r)...)
			byOrigin[key] = f
		}
		if s.copied.IsValid() {
			f.spans = append(f.spans, fl.statement(fset, s.copied))
		}
	}
	found := make([]finding, 0, len(byOrigin))
	for _, f := range byOrigin {
		found = append(found, *f)
	}
	return found
}

// guardSpans returns the header line spans of guards in fl between stored and r or enclosing r.
func (fl *flow) guardSpans(fset *token.FileSet, stored token.Pos, r *ast.ReturnStmt) []span {
	var spans []span
	for _, g := range fl.guards {
		between := g.from >= stored && g.from < r.Pos()
		enclosing := g.node.Pos() <= r.Pos() && r.End() <= g.node.End()
		if between || enclosing {
			spans = append(spans, lines(fset, g.from, g.to))
		}
	}
	return spans
}

// deferSpans returns the line spans of deferred literals in fl that use the named error result and
// are registered on at least one path in at.
func (fl *flow) deferSpans(fset *token.FileSet, at sources) []span {
	var spans []span
	for _, d := range fl.defers {
		if _, ok := at[d.reg]; ok && d.uses {
			spans = append(spans, lines(fset, d.lit.Pos(), d.lit.End()))
		}
	}
	return spans
}

// withSpans appends extra to the spans of each finding in found and returns found.
func withSpans(found []finding, extra []span) []finding {
	for i := range found {
		found[i].spans = append(found[i].spans, extra...)
	}
	return found
}

// statement returns the lines of the assignment or variable declaration at pos.
func (fl *flow) statement(fset *token.FileSet, pos token.Pos) span {
	return lines(fset, pos, fl.ends[pos])
}

// lines returns the lines from pos to end, at least the line of pos.
func lines(fset *token.FileSet, pos, end token.Pos) span {
	first := fset.Position(pos).Line
	return span{first: first, last: max(first, fset.Position(end).Line)}
}

// merge adds to dst each source in src that dst lacks and reports whether dst grew; dst gets its
// own copy of a variable's sources, so a later merge into it never changes another state.
func merge(dst, src sources) bool {
	grew := false
	for obj, held := range src {
		into, ok := dst[obj]
		if !ok {
			dst[obj] = maps.Clone(held)
			grew = true
			continue
		}
		for s, call := range held {
			if _, ok := into[s]; !ok {
				into[s] = call
				grew = true
			}
		}
	}
	return grew
}

// compareFindings orders findings by line, column, assignment line and call.
func compareFindings(a, b finding) int {
	return cmp.Or(cmp.Compare(a.line, b.line), cmp.Compare(a.col, b.col), cmp.Compare(a.via, b.via), strings.Compare(a.call, b.call))
}

// genericCall returns "pkg.Func" when expr calls a function of an imported package with explicit
// type arguments; parentheses around the call, its callee or the function do not change the result.
func genericCall(expr ast.Expr, imports map[string]bool) (string, bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return "", false
	}
	var fun ast.Expr
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	default:
		return "", false
	}
	sel, ok := ast.Unparen(fun).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || !imports[pkg.Name] {
		return "", false
	}
	return pkg.Name + "." + sel.Sel.Name, true
}

// genericSource returns a call matcher for generic calls to the imported packages in imports.
func genericSource(imports map[string]bool) func(ast.Expr) (string, bool) {
	return func(e ast.Expr) (string, bool) {
		return genericCall(e, imports)
	}
}

// anyCall returns the callee text of expr when expr, inside any parentheses, is a call expression.
func anyCall(expr ast.Expr) (string, bool) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return "", false
	}
	return types.ExprString(call.Fun), true
}
