// Command testclaimcalls reports full-line Go test comments that claim a call the commented function never makes.
//
// It reads NUL-separated file paths, relative to -root, from standard input and writes one diagnostic per unmet
// claim to standard error. It exits 0 when every claim is met, 3 when a claim is unmet, and 2 on a usage or read error.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// maxPaths bounds the number of paths read from standard input.
	maxPaths = 100000
	// maxFileBytes bounds the size of one scanned Go file.
	maxFileBytes = 16 << 20
	// maxStdinBytes bounds the size of the path list on standard input.
	maxStdinBytes = 64 << 20
	// maxChain bounds the selector depth followed for one call name.
	maxChain = 64
	// usage is the command line the tool accepts.
	usage = "usage: testclaimcalls -root <dir> < NUL-separated paths"
)

// claimRE matches a verb followed by a call name and the bracket that opens its arguments or type arguments; names use
// the Go identifier classes (letter or '_', then letters, Nd digits or '_'), so non-ASCII names are claims too.
//
// Why: case folding stays on the verb and "that"; on the name it would widen the classes, for example to U+017F.
var claimRE = regexp.MustCompile(
	`((?i:checks?|asserts?|verif(?:y|ies)|proves?|ensures?|tests?))[ \t]+(?:(?i:that)[ \t]+)?` +
		`([\p{L}_][\p{L}\p{Nd}_]*(?:\.[\p{L}_][\p{L}\p{Nd}_]*)*)([(\[])`)

// claim is one call a comment says its function makes.
type claim struct {
	line int
	name string
}

// main runs the claim check and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stderr))
}

// run checks every listed file and returns 0 when all claims are met, 3 when one is not, and 2 on error.
func run(args []string, stdin io.Reader, stderr io.Writer) int {
	dir, ok := parseArgs(args)
	if !ok {
		return say(stderr, 2, usage)
	}
	paths, err := readPaths(stdin)
	if err != nil {
		return say(stderr, 2, err.Error())
	}
	lines, err := scanAll(dir, paths)
	code := 0
	if len(lines) > 0 {
		code = say(stderr, 3, strings.Join(lines, "\n"))
	}
	if err != nil {
		return say(stderr, 2, err.Error())
	}
	return code
}

// parseArgs returns the -root directory, or false when the command line is not exactly one non-empty -root.
func parseArgs(args []string) (string, bool) {
	flags := flag.NewFlagSet("testclaimcalls", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", "", "directory the listed paths are relative to")
	if err := flags.Parse(args); err != nil || *root == "" || flags.NArg() != 0 {
		return "", false
	}
	return *root, true
}

// say writes msg and a newline to w and returns code, or 2 when the write fails.
func say(w io.Writer, code int, msg string) int {
	if _, err := fmt.Fprintln(w, msg); err != nil {
		return 2
	}
	return code
}

// readPaths splits standard input on NUL bytes and drops empty entries.
func readPaths(r io.Reader) ([]string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxStdinBytes+1))
	if err != nil {
		return nil, fmt.Errorf("testclaimcalls: read stdin: %w", err)
	}
	if len(data) > maxStdinBytes {
		return nil, fmt.Errorf("testclaimcalls: read stdin: more than %d bytes", maxStdinBytes)
	}
	var paths []string
	for _, part := range bytes.Split(data, []byte{0}) {
		if len(part) == 0 {
			continue
		}
		if len(paths) == maxPaths {
			return nil, fmt.Errorf("testclaimcalls: read stdin: more than %d paths", maxPaths)
		}
		paths = append(paths, string(part))
	}
	return paths, nil
}

// scanAll scans each path inside dir and returns the diagnostics found before the first error.
func scanAll(dir string, paths []string) (lines []string, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("testclaimcalls: open root %s: %w", dir, err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("testclaimcalls: close root %s: %w", dir, closeErr)
		}
	}()
	fset := token.NewFileSet()
	for _, path := range paths {
		found, scanErr := scanFile(fset, root, path)
		if scanErr != nil {
			return lines, scanErr
		}
		lines = append(lines, found...)
	}
	return lines, nil
}

// scanFile parses one Go file and returns a diagnostic for every claim its function does not call.
func scanFile(fset *token.FileSet, root *os.Root, path string) ([]string, error) {
	// Why: os.Root errors are *os.PathError values that already name the operation and the path.
	info, err := root.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("testclaimcalls: %w", err)
	}
	if info.Size() > maxFileBytes {
		return nil, fmt.Errorf("testclaimcalls: %s: more than %d bytes", path, maxFileBytes)
	}
	src, err := root.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("testclaimcalls: %w", err)
	}
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("testclaimcalls: parse %s: %w", path, err)
	}
	var lines []string
	for _, decl := range file.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok {
			lines = append(lines, unmetClaims(fset, src, file.Comments, fd, path)...)
		}
	}
	return lines, nil
}

// unmetClaims returns a diagnostic for every claim in fd's comments that names no call in fd's body.
func unmetClaims(fset *token.FileSet, src []byte, groups []*ast.CommentGroup, fd *ast.FuncDecl, path string) []string {
	claims := claimsIn(fset, src, groups, scopeStart(fd), fd.End())
	if len(claims) == 0 {
		return nil
	}
	names := callNames(fset, src, fd)
	var lines []string
	for _, c := range claims {
		if !names[c.name] {
			lines = append(lines, fmt.Sprintf("%s:%d: comment claims %s( but the function never calls %s(",
				path, c.line, c.name, c.name))
		}
	}
	return lines
}

// scopeStart returns where fd's comment scope begins: its doc comment when it has one, else the func keyword.
func scopeStart(fd *ast.FuncDecl) token.Pos {
	if fd.Doc != nil {
		return fd.Doc.Pos()
	}
	return fd.Pos()
}

// claimsIn returns the claims of every full-line // comment that starts in [start, end).
func claimsIn(fset *token.FileSet, src []byte, groups []*ast.CommentGroup, start, end token.Pos) []claim {
	var claims []claim
	for _, group := range groups {
		if group.End() <= start || group.Pos() >= end {
			continue
		}
		for _, c := range group.List {
			claims = append(claims, commentClaims(fset, src, c, start, end)...)
		}
	}
	return claims
}

// commentClaims returns the claims of c when it is a // comment alone on its line and starts in [start, end).
func commentClaims(fset *token.FileSet, src []byte, c *ast.Comment, start, end token.Pos) []claim {
	if c.Slash < start || c.Slash >= end || !strings.HasPrefix(c.Text, "//") {
		return nil
	}
	// Why: //line directives must not move the reported line away from the physical one.
	pos := fset.PositionFor(c.Slash, false)
	if !lineStartComment(src, pos.Offset) {
		return nil
	}
	names := claimNames(c.Text[2:])
	claims := make([]claim, 0, len(names))
	for _, name := range names {
		claims = append(claims, claim{line: pos.Line, name: name})
	}
	return claims
}

// lineStartComment reports whether only blanks and tabs precede offset off on its line.
func lineStartComment(src []byte, off int) bool {
	for step := 1; step <= off; step++ {
		switch src[off-step] {
		case '\n':
			return true
		case ' ', '\t':
		default:
			return false
		}
	}
	return true
}

// claimNames returns each call name that text claims, with explicit type arguments and no blanks.
func claimNames(text string) []string {
	var names []string
	var pairs map[int]int
	off := 0
	for i := 0; i <= len(text) && off < len(text); i++ {
		m := claimRE.FindStringSubmatchIndex(text[off:])
		if m == nil {
			break
		}
		if pairs == nil {
			pairs = closers(text)
		}
		for j := range m {
			m[j] += off
		}
		if name, ok := claimAt(text, m, pairs); ok && wordStart(text, m[0]) {
			names = append(names, name)
		}
		off = m[0] + 1
	}
	return names
}

// wordStart reports whether the rune before start cannot continue a Go identifier.
func wordStart(text string, start int) bool {
	r, size := utf8.DecodeLastRuneInString(text[:start])
	return size == 0 || !identRune(r)
}

// identRune reports whether r can continue a Go identifier: a letter, a decimal digit (Nd) or '_'.
func identRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.Is(unicode.Nd, r)
}

// claimAt returns the call name of match m, or false when a type argument list is empty, unclosed or not
// followed by '('.
func claimAt(text string, m []int, pairs map[int]int) (string, bool) {
	name, open := text[m[4]:m[5]], m[6]
	if text[open] == '(' {
		return name, true
	}
	end, closed := pairs[open]
	if !closed || end+1 >= len(text) || text[end+1] != '(' {
		return "", false
	}
	args := normalize(text[open+1 : end])
	if args == "" {
		return "", false
	}
	return name + "[" + args + "]", true
}

// closers maps the index of every '[' in text to the index of the ']' that closes it.
//
// Why: one pass for the whole comment keeps an unclosed '[' from making each later claim rescan the line.
func closers(text string) map[int]int {
	pairs := make(map[int]int)
	var open []int
	for i := range len(text) {
		switch text[i] {
		case '[':
			open = append(open, i)
		case ']':
			if n := len(open); n > 0 {
				pairs[open[n-1]] = i
				open = open[:n-1]
			}
		}
	}
	return pairs
}

// normalize returns the Go tokens of s without comments, separated by one space only where two tokens written
// together would scan as another token, as a and int or & and ^ do, so claim and call type arguments compare equal;
// literals keep their text. Each run of written or line-end semicolons becomes one ";", dropped before a closing }
// and at the end, where Go lets it be left out.
func normalize(s string) string {
	sc := newScanner(s)
	var b strings.Builder
	prev, separated := "", false
	// Why: every token but EOF and one semicolon the scanner inserts at the end consumes at least one byte.
	for range len(s) + 2 {
		_, tok, lit := sc.Scan()
		if tok == token.EOF {
			return b.String()
		}
		if tok == token.SEMICOLON {
			// Why: a line end stands in for a written field separator, as in struct{a int; b int} over three lines.
			separated = true
			continue
		}
		if separated && tok != token.RBRACE {
			// Why: struct{a; b} embeds two types where struct{a b} declares one field a of type b.
			b.WriteByte(';')
			prev = ";"
		}
		separated = false
		text := tokenText(tok, lit)
		if joins(prev, text) {
			// Why: func(a int) and func(aint), or A&^B and A & ^B, differ only in this space.
			b.WriteByte(' ')
		}
		b.WriteString(text)
		prev = text
	}
	return b.String()
}

// joins reports whether the token texts a and b, written with no space between them, scan as a first token other
// than a; an empty a joins nothing.
func joins(a, b string) bool {
	if a == "" {
		return false
	}
	_, tok, lit := newScanner(a + b).Scan()
	return tokenText(tok, lit) != a
}

// newScanner returns a scanner over src that skips comments and reports no errors.
func newScanner(src string) *scanner.Scanner {
	var sc scanner.Scanner
	fset := token.NewFileSet()
	// Why: a scan error only yields text that matches no claim, so no error handler is needed.
	sc.Init(fset.AddFile("", fset.Base(), len(src)), []byte(src), nil, 0)
	return &sc
}

// tokenText returns the source text of a scanned token: its literal text, or the operator's spelling when the
// scanner reports none.
func tokenText(tok token.Token, lit string) string {
	if lit == "" {
		return tok.String()
	}
	return lit
}

// callee is the name of one call's function: its dotted selector base and its normalized bracketed index, if any.
type callee struct {
	base, args string
	// indexed is true when args index a value, such as handlers[i](x), rather than instantiate a generic function.
	indexed bool
}

// callNames returns every name, with and without explicit type arguments, that fd's body calls, including calls in
// function literals whether or not the test invokes the literal.
//
// Why: tests run literals through t.Run, defer, go and table fields; telling invoked from stored ones needs data flow.
func callNames(fset *token.FileSet, src []byte, fd *ast.FuncDecl) map[string]bool {
	set := make(map[string]bool)
	if fd.Body == nil {
		return set
	}
	locals := localValues(fd)
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if c, named := funName(fset, src, call.Fun, locals); named {
				record(set, c)
			}
		}
		return true
	})
	return set
}

// funName returns the callee of a call's function expression, read without parentheses around it or around an
// indexed base, or false when it ends in no name.
func funName(fset *token.FileSet, src []byte, fun ast.Expr, locals scopes) (callee, bool) {
	switch x := ast.Unparen(fun).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		base, ok := selectorBase(x)
		return callee{base: base}, ok
	case *ast.IndexExpr:
		base, ok := selectorBase(ast.Unparen(x.X))
		indexed := indexesValue(x, locals)
		return callee{base: base, args: indexArgs(fset, src, []ast.Expr{x.Index}), indexed: indexed}, ok
	case *ast.IndexListExpr:
		base, ok := selectorBase(ast.Unparen(x.X))
		return callee{base: base, args: indexArgs(fset, src, x.Indices)}, ok
	}
	return callee{}, false
}

// indexesValue reports whether x selects an element of a value rather than instantiating a generic function: its base
// starts with a value name in scope at x, such as handlers[k] or s.handlers[k] with s a parameter, or its index,
// read without parentheses around it, is a literal, a call, an operator or starts with such a name. A package-level
// base indexed by a package-level name, such as pkg.Map[T] or pkg.Map[(T)], still reads as an instantiation.
//
// Why: both have the same syntax, and this check reads syntax only, without type information.
func indexesValue(x *ast.IndexExpr, locals scopes) bool {
	if name, ok := leftmostName(x.X); ok && locals.has(name, x.Pos()) {
		return true
	}
	switch idx := ast.Unparen(x.Index).(type) {
	case *ast.BasicLit, *ast.CallExpr, *ast.BinaryExpr, *ast.UnaryExpr, *ast.CompositeLit, *ast.FuncLit,
		*ast.TypeAssertExpr, *ast.SliceExpr:
		return true
	default:
		name, ok := leftmostName(idx)
		return ok && locals.has(name, x.Pos())
	}
}

// leftmostName returns the first name of an expression such as s.field, *p, ids[0] or (i), at most maxChain steps
// deep, or false when it starts with no name.
func leftmostName(e ast.Expr) (string, bool) {
	x := e
	for range maxChain {
		switch t := x.(type) {
		case *ast.Ident:
			return t.Name, true
		case *ast.SelectorExpr:
			x = t.X
		case *ast.StarExpr:
			x = t.X
		case *ast.IndexExpr:
			x = t.X
		case *ast.ParenExpr:
			x = t.X
		default:
			return "", false
		}
	}
	return "", false
}

// binding is a value or local type name, whether it names a type, and the source range [from, to) in which it is
// in scope.
type binding struct {
	name     string
	from, to token.Pos
	isType   bool
}

// scopes lists the value and local type names a function declares, each with the range in which it is in scope.
type scopes []binding

// has reports whether name is a value at pos: the innermost binding of name in scope at pos, the one whose scope
// starts last, exists and names no type.
//
// Why: lexical scopes nest, so of the bindings that hold pos the latest start is the innermost declaration.
func (s scopes) has(name string, pos token.Pos) bool {
	found, isType, from := false, false, token.NoPos
	for _, b := range s {
		if b.name == name && b.from <= pos && pos < b.to && (!found || b.from > from) {
			found, isType, from = true, b.isType, b.from
		}
	}
	return found && !isType
}

// localValues returns the value and local type names fd declares, each with its lexical scope: receivers, parameters
// and results of fd across fd and those of a function literal across its body; variables, constants and := names from
// the end of their declaration to the end of the enclosing block, clause or statement; range variables across the loop
// body; local type names from their name to the end of the enclosing block, masking an outer value of the same name.
//
// Why: one name can call a generic function in one statement and name a callback parameter in a later literal.
func localValues(fd *ast.FuncDecl) scopes {
	s := addFields(nil, fd.Pos(), fd.End(), fd.Recv, fd.Type.Params, fd.Type.Results)
	var stack []ast.Node
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		s = append(s, declared(n, stack)...)
		stack = append(stack, n)
		return true
	})
	return s
}

// declared returns the bindings node n declares, given the nodes that enclose it with the innermost last.
func declared(n ast.Node, stack []ast.Node) []binding {
	switch x := n.(type) {
	case *ast.FuncLit:
		return addFields(nil, x.Body.Pos(), x.Body.End(), x.Type.Params, x.Type.Results)
	case *ast.AssignStmt:
		if x.Tok == token.DEFINE {
			return addIdents(nil, x.End(), scopeEnd(stack), x.Lhs...)
		}
	case *ast.RangeStmt:
		if x.Tok == token.DEFINE {
			return addIdents(nil, x.Body.Pos(), x.Body.End(), x.Key, x.Value)
		}
	case *ast.TypeSpec:
		// Why: Go scopes a local type from its name in the TypeSpec to the end of the innermost containing block.
		return []binding{{name: x.Name.Name, from: x.Name.Pos(), to: scopeEnd(stack), isType: true}}
	case *ast.ValueSpec:
		end := scopeEnd(stack)
		bound := make([]binding, 0, len(x.Names))
		for _, id := range x.Names {
			bound = append(bound, binding{name: id.Name, from: x.End(), to: end})
		}
		return bound
	}
	return nil
}

// scopeEnd returns the end of the innermost block, clause or statement in stack that bounds a declaration's scope,
// or token.NoPos when stack holds none.
func scopeEnd(stack []ast.Node) token.Pos {
	for i := range stack {
		switch n := stack[len(stack)-1-i].(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.IfStmt, *ast.ForStmt, *ast.SwitchStmt,
			*ast.TypeSwitchStmt:
			return n.End()
		}
	}
	return token.NoPos
}

// addFields appends to s a binding over [from, to) for the name of every field in lists.
func addFields(s scopes, from, to token.Pos, lists ...*ast.FieldList) scopes {
	for _, list := range lists {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			for _, id := range field.Names {
				s = append(s, binding{name: id.Name, from: from, to: to})
			}
		}
	}
	return s
}

// addIdents appends to s a binding over [from, to) for every expression in exprs that is a plain name.
func addIdents(s scopes, from, to token.Pos, exprs ...ast.Expr) scopes {
	for _, e := range exprs {
		if id, ok := e.(*ast.Ident); ok {
			s = append(s, binding{name: id.Name, from: from, to: to})
		}
	}
	return s
}

// selectorBase returns the dotted names at the end of a selector chain, at most maxChain of them, or false when
// it ends in no name.
func selectorBase(e ast.Expr) (string, bool) {
	var parts []string
	x := e
	for range maxChain {
		switch t := x.(type) {
		case *ast.Ident:
			return joinReversed(append(parts, t.Name)), true
		case *ast.SelectorExpr:
			parts = append(parts, t.Sel.Name)
			x = t.X
		default:
			return joinReversed(parts), len(parts) > 0
		}
	}
	// Why: a claim compares against dotted suffixes, so the last maxChain names still meet every shorter claim.
	return joinReversed(parts), true
}

// joinReversed joins parts with dots in reverse order.
func joinReversed(parts []string) string {
	slices.Reverse(parts)
	return strings.Join(parts, ".")
}

// indexArgs returns the normalized source of idx, comma-joined inside brackets.
func indexArgs(fset *token.FileSet, src []byte, idx []ast.Expr) string {
	texts := make([]string, 0, len(idx))
	for _, e := range idx {
		from, to := fset.PositionFor(e.Pos(), false).Offset, fset.PositionFor(e.End(), false).Offset
		texts = append(texts, normalize(string(src[from:to])))
	}
	return "[" + strings.Join(texts, ",") + "]"
}

// record adds c's base and every dotted suffix of it to set, each with its args and, unless c indexes a value,
// without them.
//
// Why: handlers[i](x) calls an element, so it meets a claim for handlers[i]( but not one for handlers(.
func record(set map[string]bool, c callee) {
	set[c.base+c.args] = true
	if !c.indexed {
		set[c.base] = true
	}
	for i := range len(c.base) {
		if c.base[i] != '.' {
			continue
		}
		set[c.base[i+1:]+c.args] = true
		if !c.indexed {
			set[c.base[i+1:]] = true
		}
	}
}
