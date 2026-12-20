// Command subtestnames reports repeated literal subtest names in tracked Go tests.
// It checks keyed name/Name fields in table literals and sibling X.Run calls.
// Table names are read only from rows whose struct type is inline or declared in
// the same file; other rows are skipped.
// Positional struct elements and computed names are outside its syntax-only scope.
package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds the git ls-files call.
const gitTimeout = 30 * time.Second

// maxFiles bounds the number of tracked test files checked in one run.
const maxFiles = 20000

// maxNodes bounds each parsed tree and all subsequent loops over its child lists.
const maxNodes = 1000000

// maxTypeDepth bounds pointer, parenthesis and named-type resolution steps.
const maxTypeDepth = 16

// checker reports findings in one file using physical source lines.
type checker struct {
	fset     *token.FileSet
	types    map[string][]scopedType
	path     string
	out      io.Writer
	findings int
}

// scopedType pairs a type declaration with its enclosing lexical scope.
type scopedType struct {
	spec  *ast.TypeSpec
	scope ast.Node
}

// nameKey separates sibling calls by receiver and decoded name.
type nameKey struct {
	receiver string
	name     string
}

// tableLiteral pairs a collection literal with its declared element type.
type tableLiteral struct {
	literal     *ast.CompositeLit
	elementType ast.Expr
}

// main runs subtestnames and exits 1 on any finding or error.
func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "subtestnames: ", 0).Fatal(err)
	}
}

// run checks tracked test files under -root DIR and returns an error on repeats.
func run(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: subtestnames -root DIR")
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

// check reports every repeat in files and returns an error when any were found.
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
		return fmt.Errorf("%d repeated subtest name(s)", findings)
	}
	if _, err := fmt.Fprintf(out, "subtestnames: %d test file(s) without repeated names\n", len(files)); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// checkFile parses one confined file and checks each table and block independently.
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
	c.types = fileTypes(file)
	for node := range ast.Preorder(file) {
		if err := c.checkNode(node); err != nil {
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

// fileTypes collects type declarations after boundNodes has bounded the file's tree.
func fileTypes(file *ast.File) map[string][]scopedType {
	types := make(map[string][]scopedType)
	ast.PreorderStack(file, nil, func(node ast.Node, stack []ast.Node) bool {
		if spec, ok := node.(*ast.TypeSpec); ok {
			decl := scopedType{spec: spec, scope: typeScope(file, stack)}
			types[spec.Name.Name] = append(types[spec.Name.Name], decl)
		}
		return true
	})
	return types
}

// typeScope finds the innermost explicit or clause block, falling back to the file.
func typeScope(file *ast.File, stack []ast.Node) ast.Node {
	for i := len(stack) - 1; i >= 0; i-- {
		switch scope := stack[i].(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			return scope
		}
	}
	return file
}

// typeAt returns the innermost declaration visible at the identifier's position.
func (c *checker) typeAt(ident *ast.Ident) ast.Expr {
	var match *ast.TypeSpec
	var width token.Pos
	for _, decl := range c.types[ident.Name] {
		start, end := decl.scope.Pos(), decl.scope.End()
		if _, global := decl.scope.(*ast.File); !global && ident.Pos() < decl.spec.Name.Pos() {
			continue
		}
		if ident.Pos() < start || ident.Pos() >= end {
			continue
		}
		if match == nil || end-start < width {
			match, width = decl.spec, end-start
		}
	}
	if match == nil {
		return nil
	}
	return match.Type
}

// resolveType unwraps file-local types within maxTypeDepth steps, rejecting cycles.
func (c *checker) resolveType(expr ast.Expr) ast.Expr {
	seen := make(map[*ast.Ident]bool)
	for range maxTypeDepth {
		switch typ := expr.(type) {
		case *ast.StarExpr:
			expr = typ.X
		case *ast.ParenExpr:
			expr = typ.X
		case *ast.Ident:
			if seen[typ] {
				return nil
			}
			seen[typ] = true
			expr = c.typeAt(typ)
		default:
			return expr
		}
	}
	return nil
}

// checkNode checks the two supported name scopes.
func (c *checker) checkNode(node ast.Node) error {
	switch node := node.(type) {
	case *ast.CompositeLit:
		if elementType := c.tableElementType(node.Type); elementType != nil {
			return c.checkTables(node, elementType)
		}
	case *ast.BlockStmt:
		return c.checkBlock(node)
	}
	return nil
}

// checkTables checks a typed table and its elided collection rows with inherited types.
func (c *checker) checkTables(table *ast.CompositeLit, elementType ast.Expr) error {
	pending := []tableLiteral{{literal: table, elementType: elementType}}
	for i := 0; i < len(pending) && i < maxNodes; i++ {
		current := pending[i]
		if err := c.checkTable(current.literal, current.elementType); err != nil {
			return err
		}
		nestedElementType := c.tableElementType(current.elementType)
		if nestedElementType == nil {
			continue
		}
		for _, element := range current.literal.Elts {
			if row := tableRow(element); row != nil && row.Type == nil {
				pending = append(pending, tableLiteral{literal: row, elementType: nestedElementType})
			}
		}
	}
	return nil
}

// checkTable compares keyed name fields only within this table literal.
func (c *checker) checkTable(table *ast.CompositeLit, elementType ast.Expr) error {
	seen := make(map[nameKey]token.Pos)
	for _, element := range table.Elts {
		for _, literal := range c.tableName(element, elementType) {
			if err := c.record(seen, "", literal); err != nil {
				return err
			}
		}
	}
	return nil
}

// tableElementType returns the declared element type of a resolved collection type.
func (c *checker) tableElementType(expr ast.Expr) ast.Expr {
	switch expr := c.resolveType(expr).(type) {
	case *ast.ArrayType:
		return expr.Elt
	case *ast.MapType:
		return expr.Value
	default:
		return nil
	}
}

// tableRow unwraps keyed and address-of rows to their composite literal.
func tableRow(element ast.Expr) *ast.CompositeLit {
	if keyed, ok := element.(*ast.KeyValueExpr); ok {
		element = keyed.Value
	}
	if unary, ok := element.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		element = unary.X
	}
	row, _ := element.(*ast.CompositeLit)
	return row
}

// tableName returns literal name/Name fields only from rows with resolved struct types.
func (c *checker) tableName(element, elementType ast.Expr) []*ast.BasicLit {
	row := tableRow(element)
	if row == nil {
		return nil
	}
	if row.Type != nil {
		elementType = row.Type
	}
	if _, ok := c.resolveType(elementType).(*ast.StructType); !ok {
		return nil
	}
	return structNames(row)
}

// structNames returns every literal name/Name field in a resolved struct row.
func structNames(row *ast.CompositeLit) []*ast.BasicLit {
	var names []*ast.BasicLit
	for _, field := range row.Elts {
		keyed, ok := field.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := keyed.Key.(*ast.Ident)
		if ok && (key.Name == "name" || key.Name == "Name") {
			if literal := stringLiteral(keyed.Value); literal != nil {
				names = append(names, literal)
			}
		}
	}
	return names
}

// checkBlock compares direct Run expressions and assignments with the same receiver.
func (c *checker) checkBlock(block *ast.BlockStmt) error {
	seen := make(map[nameKey]token.Pos)
	for _, statement := range block.List {
		receiver, literal, err := c.runName(statement)
		if err != nil {
			return err
		}
		if err := c.record(seen, receiver, literal); err != nil {
			return err
		}
	}
	return nil
}

// runName extracts X and the literal first argument from an X.Run statement.
func (c *checker) runName(statement ast.Stmt) (string, *ast.BasicLit, error) {
	var expr ast.Expr
	switch statement := statement.(type) {
	case *ast.ExprStmt:
		expr = statement.X
	case *ast.AssignStmt:
		if len(statement.Rhs) == 1 {
			expr = statement.Rhs[0]
		}
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return "", nil, nil
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Run" {
		return "", nil, nil
	}
	var receiver strings.Builder
	if err := printer.Fprint(&receiver, token.NewFileSet(), selector.X); err != nil {
		return "", nil, fmt.Errorf("print receiver in %s: %w", c.path, err)
	}
	return receiver.String(), stringLiteral(call.Args[0]), nil
}

// stringLiteral returns expr only when it is a string literal.
func stringLiteral(expr ast.Expr) *ast.BasicLit {
	literal, ok := expr.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return nil
	}
	return literal
}

// record reports later occurrences against the first decoded name in this scope.
func (c *checker) record(seen map[nameKey]token.Pos, receiver string, literal *ast.BasicLit) error {
	if literal == nil {
		return nil
	}
	name, err := strconv.Unquote(literal.Value)
	if err != nil {
		return fmt.Errorf("unquote name in %s: %w", c.path, err)
	}
	key := nameKey{receiver: receiver, name: name}
	first, exists := seen[key]
	if !exists {
		seen[key] = literal.Pos()
		return nil
	}
	line := c.fset.PositionFor(literal.Pos(), false).Line
	firstLine := c.fset.PositionFor(first, false).Line
	if _, err := fmt.Fprintf(c.out, "%s:%d: subtest name %q repeats line %d\n", c.path, line, name, firstLine); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	c.findings++
	return nil
}
