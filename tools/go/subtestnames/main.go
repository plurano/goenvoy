// Command subtestnames reports repeated literal subtest names in tracked Go tests.
// Sibling expression statements and single-value assignments are compared within
// individual blocks, switch cases and select clauses. A counted Run call has two
// arguments and an identifier receiver resolving to an enclosing *testing.T or
// *testing.B parameter, including through a renamed testing import.
// Tables are checked only for a for key, value := range source loop whose body
// passes exactly value.name or value.Name to a counted Run call. Only Run callbacks
// are traversed inside nested function literals. Sources are composite literals,
// calls to same-file functions without receivers, or identifiers bound to either by
// single var, := or = assignments in the same function or at file level.
// Such helpers contribute direct return literals and identifiers bound to literals;
// helper calls within helpers are not followed. Only the selected keyed field is
// compared within each table, including nested collections whose struct rows resolve
// inline or through file-local types. Computed names, positional fields, selector
// receivers, function values, methods, dot imports and declarations in other files
// are outside this syntax-only scope.
package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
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
	fset          *token.FileSet
	types         map[string][]scopedType
	bindings      map[string][]binding
	functions     map[string]*ast.FuncDecl
	testingImport string
	checked       map[tableField]bool
	path          string
	out           io.Writer
	findings      int
}

// scopedType pairs a type declaration with its enclosing lexical scope.
type scopedType struct {
	spec  *ast.TypeSpec
	scope ast.Node
}

// nameKey separates sibling calls by receiver and decoded name.
type nameKey struct {
	receiver receiverKey
	name     string
}

// receiverKey identifies a parameter independently of shadowed names.
type receiverKey struct {
	name     string
	position token.Pos
}

// binding records a declaration or assignment and its lexical visibility.
type binding struct {
	ident    *ast.Ident
	scope    ast.Node
	function ast.Node
	start    token.Pos
	value    ast.Expr
	testing  bool
	write    bool
}

// tableField prevents duplicate reports when a table field feeds several Run calls.
type tableField struct {
	literal *ast.CompositeLit
	field   string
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
	c.indexBindings(file)
	c.checked = make(map[tableField]bool)
	var checkErr error
	ast.PreorderStack(file, nil, func(node ast.Node, stack []ast.Node) bool {
		if checkErr == nil {
			checkErr = c.checkNode(node, stack)
		}
		return checkErr == nil
	})
	return checkErr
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

// checkNode checks range-fed tables and sibling statement lists.
func (c *checker) checkNode(node ast.Node, stack []ast.Node) error {
	switch node := node.(type) {
	case *ast.RangeStmt:
		return c.checkRange(node, functionScope(stack))
	case *ast.BlockStmt:
		return c.checkStatements(node.List)
	case *ast.CaseClause:
		return c.checkStatements(node.Body)
	case *ast.CommClause:
		return c.checkStatements(node.Body)
	}
	return nil
}

// checkTables checks a typed table and nested collection rows with inherited types.
func (c *checker) checkTables(table *ast.CompositeLit, elementType ast.Expr, field string) error {
	if c.checked[tableField{literal: table, field: field}] {
		return nil
	}
	pending := []tableLiteral{{literal: table, elementType: elementType}}
	for i := 0; i < len(pending) && i < maxNodes; i++ {
		current := pending[i]
		if err := c.checkTable(current.literal, current.elementType, field); err != nil {
			return err
		}
		nestedElementType := c.tableElementType(current.elementType)
		if nestedElementType == nil {
			continue
		}
		for _, element := range current.literal.Elts {
			if row := tableRow(element); row != nil {
				pending = append(pending, tableLiteral{literal: row, elementType: nestedElementType})
			}
		}
	}
	return nil
}

// checkTable compares the selected keyed field once within this table literal.
func (c *checker) checkTable(table *ast.CompositeLit, elementType ast.Expr, field string) error {
	key := tableField{literal: table, field: field}
	if c.checked[key] {
		return nil
	}
	c.checked[key] = true
	seen := make(map[nameKey]token.Pos)
	for _, element := range table.Elts {
		for _, literal := range c.tableName(element, elementType, field) {
			if err := c.record(seen, receiverKey{}, literal); err != nil {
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
func (c *checker) tableName(element, elementType ast.Expr, field string) []*ast.BasicLit {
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
	return structNames(row, field)
}

// structNames returns literals for the selected field in a resolved struct row.
func structNames(row *ast.CompositeLit, fieldName string) []*ast.BasicLit {
	var names []*ast.BasicLit
	for _, field := range row.Elts {
		keyed, ok := field.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := keyed.Key.(*ast.Ident)
		if ok && key.Name == fieldName {
			if literal := stringLiteral(keyed.Value); literal != nil {
				names = append(names, literal)
			}
		}
	}
	return names
}

// checkStatements compares direct Run expressions and assignments by parameter.
func (c *checker) checkStatements(statements []ast.Stmt) error {
	seen := make(map[nameKey]token.Pos)
	for _, statement := range statements {
		call := statementCall(statement)
		receiver := c.testingReceiver(call)
		if receiver.position == token.NoPos {
			continue
		}
		if err := c.record(seen, receiver, stringLiteral(call.Args[0])); err != nil {
			return err
		}
	}
	return nil
}

// statementCall extracts a call from an expression or a single-value assignment.
func statementCall(statement ast.Stmt) *ast.CallExpr {
	var expr ast.Expr
	switch statement := statement.(type) {
	case *ast.ExprStmt:
		expr = statement.X
	case *ast.AssignStmt:
		if len(statement.Rhs) == 1 {
			expr = statement.Rhs[0]
		}
	}
	call, _ := expr.(*ast.CallExpr)
	return call
}

// testingReceiver resolves a two-argument Run receiver to a testing parameter.
func (c *checker) testingReceiver(call *ast.CallExpr) receiverKey {
	if call == nil || len(call.Args) != 2 {
		return receiverKey{}
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Run" {
		return receiverKey{}
	}
	ident, ok := selector.X.(*ast.Ident)
	if !ok {
		return receiverKey{}
	}
	decl := c.bindingAt(ident, false)
	if decl == nil || !decl.testing {
		return receiverKey{}
	}
	return receiverKey{name: ident.Name, position: decl.ident.Pos()}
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
func (c *checker) record(seen map[nameKey]token.Pos, receiver receiverKey, literal *ast.BasicLit) error {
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

// functionScope returns the innermost enclosing function, or nil at file level.
func functionScope(stack []ast.Node) ast.Node {
	for i := len(stack) - 1; i >= 0; i-- {
		switch node := stack[i].(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return node
		}
	}
	return nil
}

// valueScope includes the implicit scopes of control-statement initializers.
func valueScope(file *ast.File, stack []ast.Node) ast.Node {
	for i := len(stack) - 1; i >= 0; i-- {
		switch node := stack[i].(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause,
			*ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
			return node
		}
	}
	return file
}

// testingImportName finds the testing package's usable import identifier.
func testingImportName(file *ast.File) string {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil || path != "testing" {
			continue
		}
		if spec.Name == nil {
			return "testing"
		}
		if spec.Name.Name != "." && spec.Name.Name != "_" {
			return spec.Name.Name
		}
	}
	return ""
}

// testingType recognizes exactly a pointer to the imported testing T or B type.
func (c *checker) testingType(expr ast.Expr) bool {
	star, ok := expr.(*ast.StarExpr)
	if !ok {
		return false
	}
	selector, ok := star.X.(*ast.SelectorExpr)
	if !ok || (selector.Sel.Name != "T" && selector.Sel.Name != "B") {
		return false
	}
	pkg, ok := selector.X.(*ast.Ident)
	return ok && pkg.Name == c.testingImport
}

// indexBindings records parameters, declarations and assignments in source order.
func (c *checker) indexBindings(file *ast.File) {
	c.bindings = make(map[string][]binding)
	c.functions = make(map[string]*ast.FuncDecl)
	c.testingImport = testingImportName(file)
	ast.PreorderStack(file, nil, func(node ast.Node, stack []ast.Node) bool {
		base := binding{scope: valueScope(file, stack), function: functionScope(stack), start: node.End()}
		c.indexBindingNode(node, base)
		return true
	})
}

// indexBindingNode dispatches the syntax forms that introduce or update bindings.
func (c *checker) indexBindingNode(node ast.Node, base binding) {
	switch node := node.(type) {
	case *ast.FuncDecl:
		c.indexFunction(node)
	case *ast.FuncLit:
		c.indexParameters(node.Type, node.Body, node)
	case *ast.ValueSpec:
		c.indexValue(node, base)
	case *ast.TypeSpec:
		base.start = node.Name.End()
		c.addBinding(node.Name, base)
	case *ast.AssignStmt:
		c.indexAssignment(node, base)
	case *ast.RangeStmt:
		if node.Tok == token.DEFINE {
			base.scope, base.start = node, node.Body.Pos()
			c.addBinding(node.Key, base)
			c.addBinding(node.Value, base)
		}
	}
}

// indexFunction records callable file-level functions, parameters and method receivers.
func (c *checker) indexFunction(node *ast.FuncDecl) {
	if node.Body == nil {
		return
	}
	if node.Recv == nil {
		c.functions[node.Name.Name] = node
	}
	c.indexParameters(node.Type, node.Body, node)
	c.indexFields(node.Recv, binding{scope: node.Body, function: node}, false)
}

// indexValue records single initializers and masks unsupported declaration shapes.
func (c *checker) indexValue(spec *ast.ValueSpec, base binding) {
	if len(spec.Names) == 1 && len(spec.Values) == 1 {
		base.value = spec.Values[0]
	}
	for _, name := range spec.Names {
		c.addBinding(name, base)
	}
}

// indexParameters marks only input parameters as eligible testing receivers.
func (c *checker) indexParameters(typ *ast.FuncType, body *ast.BlockStmt, function ast.Node) {
	if body == nil {
		return
	}
	base := binding{scope: body, function: function, start: body.Pos()}
	c.indexFields(typ.Params, base, true)
	c.indexFields(typ.Results, base, false)
}

// indexFields records named parameters or results without resolving type aliases.
func (c *checker) indexFields(fields *ast.FieldList, base binding, parameters bool) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		base.testing = parameters && c.testingType(field.Type)
		for _, name := range field.Names {
			c.addBinding(name, base)
		}
	}
}

// indexAssignment records single values and masks unsupported assignment shapes.
func (c *checker) indexAssignment(stmt *ast.AssignStmt, base binding) {
	if len(stmt.Lhs) == 1 && len(stmt.Rhs) == 1 {
		base.value = stmt.Rhs[0]
	}
	for _, expr := range stmt.Lhs {
		base.write = stmt.Tok != token.DEFINE
		if ident, ok := expr.(*ast.Ident); ok && !base.write {
			previous := c.bindingAt(ident, false)
			base.write = previous != nil && previous.scope == base.scope
		}
		c.addBinding(expr, base)
	}
}

// addBinding stores a named binding, making file declarations visible throughout the file.
func (c *checker) addBinding(expr ast.Expr, base binding) {
	ident, ok := expr.(*ast.Ident)
	if !ok || ident.Name == "_" {
		return
	}
	base.ident = ident
	if _, global := base.scope.(*ast.File); global {
		base.start = base.scope.Pos()
	}
	c.bindings[ident.Name] = append(c.bindings[ident.Name], base)
}

// bindingAt selects the nearest preceding binding in the narrowest visible scope.
func (c *checker) bindingAt(ident *ast.Ident, writes bool) *binding {
	var match *binding
	for _, decl := range c.bindings[ident.Name] {
		if decl.write && !writes {
			continue
		}
		if ident.Pos() < decl.start || ident.Pos() < decl.scope.Pos() || ident.Pos() >= decl.scope.End() {
			continue
		}
		if match == nil || nearerBinding(decl, *match) {
			match = &decl
		}
	}
	return match
}

// nearerBinding orders nested scopes first, then later assignments in the same scope.
func nearerBinding(candidate, previous binding) bool {
	width := candidate.scope.End() - candidate.scope.Pos()
	previousWidth := previous.scope.End() - previous.scope.Pos()
	return width < previousWidth || (width == previousWidth && candidate.ident.Pos() > previous.ident.Pos())
}

// rangeSource resolves one binding without following aliases or captured local values.
func (c *checker) rangeSource(expr ast.Expr, function ast.Node) ast.Expr {
	if ident, ok := expr.(*ast.Ident); ok {
		decl := c.bindingAt(ident, true)
		if decl == nil || (decl.function != nil && decl.function != function) {
			return nil
		}
		expr = decl.value
	}
	return expr
}

// rangeTables resolves literal sources and one level of same-file helper calls.
func (c *checker) rangeTables(expr ast.Expr, function ast.Node) []*ast.CompositeLit {
	switch source := c.rangeSource(expr, function).(type) {
	case *ast.CompositeLit:
		return []*ast.CompositeLit{source}
	case *ast.CallExpr:
		return c.helperTables(source)
	}
	return nil
}

// helperTables collects literal returns without entering closures or following calls.
func (c *checker) helperTables(call *ast.CallExpr) []*ast.CompositeLit {
	ident, ok := call.Fun.(*ast.Ident)
	if !ok || c.bindingAt(ident, false) != nil {
		return nil
	}
	function := c.functions[ident.Name]
	if function == nil {
		return nil
	}
	var tables []*ast.CompositeLit
	ast.Inspect(function.Body, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		statement, ok := node.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		for _, result := range statement.Results {
			if literal, ok := c.rangeSource(result, function).(*ast.CompositeLit); ok {
				tables = append(tables, literal)
			}
		}
		return true
	})
	return tables
}

// checkRange checks fields used directly as Run names by this range's value binding.
func (c *checker) checkRange(stmt *ast.RangeStmt, function ast.Node) error {
	value, ok := stmt.Value.(*ast.Ident)
	if !ok || stmt.Tok != token.DEFINE {
		return nil
	}
	if _, ok := stmt.Key.(*ast.Ident); !ok {
		return nil
	}
	tables := c.rangeTables(stmt.X, function)
	if len(tables) == 0 {
		return nil
	}
	var checkErr error
	ast.PreorderStack(stmt.Body, nil, func(node ast.Node, stack []ast.Node) bool {
		if checkErr != nil || !c.rangeTraversal(node, stack) {
			return false
		}
		if call, ok := node.(*ast.CallExpr); ok {
			checkErr = c.checkRangeCall(call, value, tables)
		}
		return checkErr == nil
	})
	return checkErr
}

// checkRangeCall checks the source tables only for a matching Run name selector.
func (c *checker) checkRangeCall(call *ast.CallExpr, value *ast.Ident, tables []*ast.CompositeLit) error {
	field := c.rangeField(call, value)
	if field == "" {
		return nil
	}
	for _, table := range tables {
		if err := c.checkTables(table, c.tableElementType(table.Type), field); err != nil {
			return err
		}
	}
	return nil
}

// rangeTraversal enters nested function literals only when they are testing Run callbacks.
func (c *checker) rangeTraversal(node ast.Node, stack []ast.Node) bool {
	literal, ok := node.(*ast.FuncLit)
	if !ok {
		return true
	}
	var callback ast.Expr = literal
	for i := len(stack) - 1; i >= 0; i-- {
		if paren, ok := stack[i].(*ast.ParenExpr); ok {
			callback = paren
			continue
		}
		call, ok := stack[i].(*ast.CallExpr)
		return ok && c.testingReceiver(call).position != token.NoPos && call.Args[1] == callback
	}
	return false
}

// rangeField accepts only the original range value's exact name or Name selector.
func (c *checker) rangeField(call *ast.CallExpr, value *ast.Ident) string {
	if c.testingReceiver(call).position == token.NoPos {
		return ""
	}
	selector, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok || (selector.Sel.Name != "name" && selector.Sel.Name != "Name") {
		return ""
	}
	ident, ok := selector.X.(*ast.Ident)
	if !ok {
		return ""
	}
	decl := c.bindingAt(ident, false)
	if decl == nil || decl.ident != value {
		return ""
	}
	return selector.Sel.Name
}
