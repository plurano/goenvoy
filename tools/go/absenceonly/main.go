// Command absenceonly reports tracked Go test functions that check only that a
// variable does not contain a substring or subslice, without also checking what
// that variable must hold or that it is not empty.
//
// A variable counts as checked when the function has an if statement whose body
// fails (Error, Errorf, Fatal, Fatalf, Fail or FailNow) and whose condition holds
// one of these positive checks on it:
//
//   - v == x or v != x, where v may be written string(v) or []byte(v);
//   - any comparison (==, !=, <, <=, >, >=) with len(v) on either side;
//   - a negated strings.Contains or bytes.Contains with v as first argument;
//   - a negated strings or bytes HasPrefix, HasSuffix or EqualFold, bytes.Equal
//     or slices.Equal with v as either argument.
//
// Operands joined by || count alone. Operands joined by && count only when every
// other operand also mentions v, so "seen == 0 && !strings.Contains(v, p)" does
// not check v. A comparison outside such an if, or in an if whose body only logs,
// does not count. The order of statements is not followed: a check counts even
// when v is assigned again before the Contains.
//
// Variables are told apart by identity, not by name: the file is type-checked
// with every import left unresolved and type errors ignored, which still
// resolves local variables. Sibling subtests, shadowing declarations and
// type-switch clauses each own their variable; a closure using the same
// variable shares it. An identifier that does not resolve is still judged and is
// matched by name.
package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds the git ls-files call.
const gitTimeout = 30 * time.Second

// maxFiles bounds the number of tracked test files checked in one run.
const maxFiles = 20000

// maxNodes bounds each parsed tree and all subsequent traversals over its nodes.
const maxNodes = 1000000

// checker reports findings in one file using physical source lines.
type checker struct {
	fset     *token.FileSet
	path     string
	out      io.Writer
	info     *types.Info
	findings int
}

// varKey identifies a variable by its type-checker object, or by name when the identifier did not resolve.
type varKey struct {
	obj  types.Object
	name string
}

// failImporter leaves every import unresolved.
type failImporter struct{}

// Import always fails so that only identifiers declared in the file resolve.
func (failImporter) Import(string) (*types.Package, error) {
	return nil, errors.New("imports are not resolved")
}

// typeInfo type-checks file with unresolved imports and records local identifier objects.
func typeInfo(fset *token.FileSet, file *ast.File) (*types.Info, error) {
	info := &types.Info{
		Defs:      make(map[*ast.Ident]types.Object),
		Uses:      make(map[*ast.Ident]types.Object),
		Implicits: make(map[ast.Node]types.Object),
	}
	conf := types.Config{Importer: failImporter{}, Error: func(error) {}}
	_, err := conf.Check(file.Name.Name, fset, []*ast.File{file}, info)
	// Why: type errors are expected with unresolved imports; the recorded local objects are all that is needed.
	if _, ok := errors.AsType[types.Error](err); err != nil && !ok {
		return nil, fmt.Errorf("resolve variables: %w", err)
	}
	return info, nil
}

// key returns the variable identity of id: its object, or its name when unresolved.
func (c *checker) key(id *ast.Ident) varKey {
	if obj := c.info.Uses[id]; obj != nil {
		return varKey{obj: obj}
	}
	if obj := c.info.Defs[id]; obj != nil {
		return varKey{obj: obj}
	}
	return varKey{name: id.Name}
}

// main runs absenceonly and exits 1 on any finding or error.
func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "absenceonly: ", 0).Fatal(err)
	}
}

// run checks tracked test files under -root DIR and returns an error on any finding.
func run(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: absenceonly -root DIR")
	}
	files, err := trackedTestFiles(ctx, args[1])
	if err != nil {
		return err
	}
	// Why: os.Root confines reads to DIR, including symlink targets.
	root, err := os.OpenRoot(args[1])
	if err != nil {
		return fmt.Errorf("open %s: %w", args[1], err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", args[1], closeErr)
		}
	}()
	return check(root, files, out)
}

// trackedTestFiles lists slash-separated test paths relative to dir.
func trackedTestFiles(ctx context.Context, dir string) ([]string, error) {
	body, err := gitout.Output(ctx, dir, gitTimeout, "ls-files", "-z", "--", "*_test.go")
	if err != nil {
		return nil, fmt.Errorf("list test files in %s: %w", dir, err)
	}
	body = strings.TrimSuffix(body, "\x00")
	if body == "" {
		return nil, fmt.Errorf("no tracked test files under %s", dir)
	}
	files := strings.Split(body, "\x00")
	if len(files) > maxFiles {
		return nil, fmt.Errorf("%d tracked test files under %s, more than %d", len(files), dir, maxFiles)
	}
	return files, nil
}

// check reports every absence-only check in files and returns an error when any were found.
func check(root *os.Root, files []string, out io.Writer) error {
	var findings int
	for _, path := range files {
		c := checker{fset: token.NewFileSet(), path: path, out: out}
		if err := c.checkFile(root); err != nil {
			return err
		}
		findings += c.findings
	}
	if findings > 0 {
		return fmt.Errorf("%d absence-only check(s)", findings)
	}
	if _, err := fmt.Fprintf(out, "absenceonly: %d test file(s) without absence-only checks\n", len(files)); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// checkFile parses one confined test file and checks each top-level declaration independently.
func (c *checker) checkFile(root *os.Root) error {
	src, err := root.ReadFile(c.path)
	if err != nil {
		return fmt.Errorf("read %s: %w", c.path, err)
	}
	file, err := parser.ParseFile(c.fset, c.path, src, parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("parse %s: %w", c.path, err)
	}
	if err := boundNodes(file); err != nil {
		return fmt.Errorf("check %s: %w", c.path, err)
	}
	if c.info, err = typeInfo(c.fset, file); err != nil {
		return fmt.Errorf("check %s: %w", c.path, err)
	}
	for _, decl := range file.Decls {
		if err := c.checkDecl(decl); err != nil {
			return err
		}
	}
	return nil
}

// checkDecl checks a function body, or each value of a package-level declaration, which may hold function literals.
func (c *checker) checkDecl(decl ast.Decl) error {
	if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
		return c.checkScope(fn.Name.Name, fn.Body)
	}
	gen, ok := decl.(*ast.GenDecl)
	if !ok {
		return nil
	}
	for _, spec := range gen.Specs {
		value, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		if err := c.checkScope(value.Names[0].Name, value); err != nil {
			return err
		}
	}
	return nil
}

// boundNodes rejects trees larger than maxNodes before scanning any child lists.
func boundNodes(file *ast.File) error {
	var count int
	for range ast.Preorder(file) {
		count++
		if count > maxNodes {
			return fmt.Errorf("more than %d syntax nodes", maxNodes)
		}
	}
	return nil
}

// checkScope reports absence-only checks inside scope, declared as name, whose variable scope never otherwise checks.
func (c *checker) checkScope(name string, scope ast.Node) error {
	compared := c.comparedVars(scope)
	for node := range ast.Preorder(scope) {
		stmt, ok := node.(*ast.IfStmt)
		if !ok {
			continue
		}
		id := containsVar(stmt.Cond)
		if id == nil || compared[c.key(id)] || !bodyFails(stmt.Body) {
			continue
		}
		if err := c.report(stmt.Pos(), name, id.Name); err != nil {
			return err
		}
	}
	return nil
}

// report writes one finding line naming file, physical line, function, variable and fix text.
func (c *checker) report(pos token.Pos, fnName, varName string) error {
	line := c.fset.PositionFor(pos, false).Line
	_, err := fmt.Fprintf(
		c.out,
		"%s:%d: %s checks only absence on %s; also check what %s must hold, or that it is not empty\n",
		c.path,
		line,
		fnName,
		varName,
		varName,
	)
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	c.findings++
	return nil
}

// comparedVars collects variables with a positive check in the condition of an if whose body fails.
func (c *checker) comparedVars(scope ast.Node) map[varKey]bool {
	compared := make(map[varKey]bool)
	for node := range ast.Preorder(scope) {
		stmt, ok := node.(*ast.IfStmt)
		if !ok || !bodyFails(stmt.Body) {
			continue
		}
		for _, id := range c.positiveVars(stmt.Cond) {
			compared[c.key(id)] = true
		}
	}
	return compared
}

// positiveVars returns the variables cond checks positively: each || operand counts alone.
func (c *checker) positiveVars(cond ast.Expr) []*ast.Ident {
	var found []*ast.Ident
	for _, leaf := range flatten(cond, token.LOR) {
		if bin, ok := leaf.(*ast.BinaryExpr); ok && bin.Op == token.LAND {
			found = append(found, c.conjunctionVars(bin)...)
			continue
		}
		found = append(found, atomVars(leaf)...)
	}
	return found
}

// conjunctionVars returns the variables checked in an && chain that every other operand also mentions.
func (c *checker) conjunctionVars(chain *ast.BinaryExpr) []*ast.Ident {
	var found []*ast.Ident
	operands := flatten(chain, token.LAND)
	for i, operand := range operands {
		for _, leaf := range flatten(operand, token.LOR) {
			for _, id := range atomVars(leaf) {
				if c.othersMention(operands, i, c.key(id)) {
					found = append(found, id)
				}
			}
		}
	}
	return found
}

// othersMention reports whether every operand except operands[skip] mentions the variable key.
func (c *checker) othersMention(operands []ast.Expr, skip int, key varKey) bool {
	for i, operand := range operands {
		if i != skip && !c.mentions(operand, key) {
			return false
		}
	}
	return true
}

// mentions reports whether expr uses the variable key.
func (c *checker) mentions(expr ast.Expr, key varKey) bool {
	for node := range ast.Preorder(expr) {
		if id, ok := node.(*ast.Ident); ok && c.key(id) == key {
			return true
		}
	}
	return false
}

// flatten splits expr at the logical operator op, looking through parentheses, without recursion.
func flatten(expr ast.Expr, op token.Token) []ast.Expr {
	var leaves []ast.Expr
	pending := []ast.Expr{expr}
	for i := 0; len(pending) > 0 && i < maxNodes; i++ {
		next := ast.Unparen(pending[len(pending)-1])
		pending = pending[:len(pending)-1]
		if bin, ok := next.(*ast.BinaryExpr); ok && bin.Op == op {
			pending = append(pending, bin.Y, bin.X)
			continue
		}
		leaves = append(leaves, next)
	}
	return leaves
}

// atomVars returns the variables one condition operand checks positively.
func atomVars(expr ast.Expr) []*ast.Ident {
	expr = ast.Unparen(expr)
	if not, ok := expr.(*ast.UnaryExpr); ok && not.Op == token.NOT {
		inner := ast.Unparen(not.X)
		if call, ok := inner.(*ast.CallExpr); ok {
			return negatedCallVars(call)
		}
		return comparisonVars(inner)
	}
	return comparisonVars(expr)
}

// comparisonVars returns v for v, string(v) or []byte(v) compared with == or !=, and for len(v) compared with any operator.
func comparisonVars(expr ast.Expr) []*ast.Ident {
	bin, ok := expr.(*ast.BinaryExpr)
	comparisons := []token.Token{token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ}
	if !ok || !slices.Contains(comparisons, bin.Op) {
		return nil
	}
	var found []*ast.Ident
	for _, operand := range []ast.Expr{bin.X, bin.Y} {
		if id := lenVar(operand); id != nil {
			found = append(found, id)
		}
		if id := targetVar(operand); id != nil && (bin.Op == token.EQL || bin.Op == token.NEQ) {
			found = append(found, id)
		}
	}
	return found
}

// negatedCallVars returns the variables of a negated Contains (first argument) or of a negated two-sided text check (either argument).
func negatedCallVars(call *ast.CallExpr) []*ast.Ident {
	pkg, name, ok := pkgCall(call)
	if !ok {
		return nil
	}
	var found []*ast.Ident
	if name == "Contains" && (pkg == "strings" || pkg == "bytes") {
		found = append(found, targetVar(call.Args[0]))
	}
	if isTwoSidedCheck(pkg, name) {
		found = append(found, targetVar(call.Args[0]), targetVar(call.Args[1]))
	}
	return slices.DeleteFunc(found, func(id *ast.Ident) bool { return id == nil })
}

// isTwoSidedCheck reports whether pkg.name compares two texts or slices and returns a boolean match.
func isTwoSidedCheck(pkg, name string) bool {
	switch name {
	case "HasPrefix", "HasSuffix", "EqualFold":
		return pkg == "strings" || pkg == "bytes"
	case "Equal":
		return pkg == "bytes" || pkg == "slices"
	default:
		return false
	}
}

// pkgCall splits a two-argument call of the form pkg.Name(a, b) into pkg and Name.
func pkgCall(call *ast.CallExpr) (pkg, name string, ok bool) {
	if len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return "", "", false
	}
	sel, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !isSel {
		return "", "", false
	}
	id := plainIdent(sel.X)
	if id == nil {
		return "", "", false
	}
	return id.Name, sel.Sel.Name, true
}

// lenVar returns v when expr is len(v), len(string(v)) or len([]byte(v)).
func lenVar(expr ast.Expr) *ast.Ident {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() || !isNamed(call.Fun, "len") {
		return nil
	}
	return targetVar(call.Args[0])
}

// containsVar returns the first-argument variable of strings.Contains(T, X) or bytes.Contains(T, X).
func containsVar(expr ast.Expr) *ast.Ident {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return nil
	}
	pkg, name, ok := pkgCall(call)
	if !ok || name != "Contains" || (pkg != "strings" && pkg != "bytes") {
		return nil
	}
	return targetVar(call.Args[0])
}

// targetVar returns v when expr is a plain variable v, string(v) or []byte(v).
func targetVar(expr ast.Expr) *ast.Ident {
	expr = ast.Unparen(expr)
	if id := plainIdent(expr); id != nil {
		return id
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil
	}
	if isNamed(call.Fun, "string") || isByteSliceType(call.Fun) {
		return plainIdent(call.Args[0])
	}
	return nil
}

// isByteSliceType reports whether expr is the slice type []byte.
func isByteSliceType(expr ast.Expr) bool {
	arr, ok := ast.Unparen(expr).(*ast.ArrayType)
	return ok && arr.Len == nil && isNamed(arr.Elt, "byte")
}

// isNamed reports whether expr is the identifier name.
func isNamed(expr ast.Expr, name string) bool {
	id := plainIdent(expr)
	return id != nil && id.Name == name
}

// plainIdent returns expr when it is a non-blank identifier and nil otherwise.
func plainIdent(expr ast.Expr) *ast.Ident {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	return id
}

// bodyFails reports whether body executes a call to Error, Errorf, Fatal, Fatalf, Fail or FailNow.
func bodyFails(body *ast.BlockStmt) bool {
	for node := range ast.Preorder(body) {
		if call := stmtCall(node); isFailCall(call) {
			return true
		}
	}
	return false
}

// stmtCall returns the call expression executed by an expression, defer or go statement.
func stmtCall(node ast.Node) *ast.CallExpr {
	switch stmt := node.(type) {
	case *ast.ExprStmt:
		call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
		return call
	case *ast.DeferStmt:
		return stmt.Call
	case *ast.GoStmt:
		return stmt.Call
	default:
		return nil
	}
}

// isFailCall reports whether call invokes Error, Errorf, Fatal, Fatalf, Fail or FailNow on a receiver.
func isFailCall(call *ast.CallExpr) bool {
	if call == nil {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	switch sel.Sel.Name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow":
		return true
	default:
		return false
	}
}
