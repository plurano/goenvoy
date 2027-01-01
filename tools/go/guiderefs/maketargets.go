package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/yuin/goldmark/v2"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/text"
	"mvdan.cc/sh/v3/syntax"
)

// assignPrefix matches a make assignment name and operator in a static word prefix; the +, ? or ! of an operator matches as the end of the name.
var assignPrefix = regexp.MustCompile(`^[^\s:#=$<>-][^\s:#=$<>]*(?::{1,3})?=`)

// digitsWord matches an unsigned decimal integer option operand.
var digitsWord = regexp.MustCompile(`^[0-9]+$`)

// loadWord matches a non-negative integer or decimal load-average operand.
var loadWord = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)$`)

// targetWord matches a static word that can name a Makefile target.
var targetWord = regexp.MustCompile(`^[A-Za-z0-9_./%+-]+$`)

// probeName matches the target names that a probe rule can hold without quoting.
var probeName = regexp.MustCompile(`^[A-Za-z0-9_./%+@,-]+$`)

// currentDirPrefix matches the leading "./" parts that make drops from a target name.
var currentDirPrefix = regexp.MustCompile(`^(?:\./+)+`)

// attachedShortOperand matches a single-dash make option prefix with an attached operand.
var attachedShortOperand = regexp.MustCompile(`^-[BeiknpqrRsStw]*[IojlOW]`)

// dirCommand matches a directory change in a line that does not parse.
var dirCommand = regexp.MustCompile(`\b(?:cd|pushd)\b`)

// pendingKind describes whether the previous make option expects or accepts a following operand word.
type pendingKind int

// pendingNone indicates that the previous make argument leaves no open operand slot.
const pendingNone pendingKind = 0

// pendingRequired indicates that the previous make option requires the next word as its operand.
const pendingRequired pendingKind = 1

// pendingOptInt indicates that the previous make option consumes the next word when it is an integer.
const pendingOptInt pendingKind = 2

// pendingOptLoad indicates that the previous make option consumes the next word when it is a load number.
const pendingOptLoad pendingKind = 3

// targetRef pairs a target name from a make command with its 1-based Markdown line number.
type targetRef struct {
	name string
	line int
}

// spanPart maps an ending byte offset in a joined code span to its 1-based Markdown line number.
type spanPart struct {
	end  int
	line int
}

// lineMapper resolves a syntax.Word position in parsed shell code to a 1-based Markdown line number.
type lineMapper func(*syntax.Word) int

// fallbackLookahead bounds the additional lines parsed after an incomplete logical command.
const fallbackLookahead = 64

// fallbackParser holds the lines of one block for bounded line parsing.
type fallbackParser struct {
	lines  []string
	parser *syntax.Parser
	shell  bool
}

// makeTimeout bounds the make database dump execution.
const makeTimeout = 60 * time.Second

// makeWaitDelay bounds how long runMakeDatabase waits for make's pipes to close after termination.
const makeWaitDelay = 2 * time.Second

// maxMakeStderr bounds the bytes of trimmed make standard error carried in a returned error.
const maxMakeStderr = 512

// makeListGoal names the stdin goal with an empty recipe so no Makefile recipe runs.
const makeListGoal = "guiderefs-list-targets"

// ruleConflict matches make's refusal of a double-colon rule for a name that has a rule with one colon.
var ruleConflict = regexp.MustCompile("target file [`'](.+)' has both : and :: entries")

// makeEntry holds the properties parsed from one entry in GNU Make's # Files database section.
type makeEntry struct {
	name       string
	hasName    bool
	hasPrereqs bool
	hasRecipe  bool
	isPhony    bool
	notTarget  bool
}

// makeTargets returns the rule targets of the tracked root Makefile and fails when it is missing or defines none.
func makeTargets(ctx context.Context, dir string, files []string) (map[string]bool, error) {
	if !slices.Contains(files, "Makefile") {
		return nil, errors.New("no tracked root Makefile")
	}
	db, err := runMakeDatabase(ctx, dir)
	if err != nil {
		return nil, err
	}
	targets, unclear, err := parseMakeDatabase(db)
	if err != nil {
		return nil, err
	}
	if err := addEmptyRules(ctx, dir, targets, unclear); err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		return nil, errors.New("root Makefile defines no targets")
	}
	return targets, nil
}

// addEmptyRules adds the names of unclear that have a rule to targets; make refuses a double-colon rule for such a name and accepts it for one that only .PHONY lists.
func addEmptyRules(ctx context.Context, dir string, targets map[string]bool, unclear []string) error {
	unclear = slices.DeleteFunc(slices.Clone(unclear), func(name string) bool { return !probeName.MatchString(name) })
	for range unclear {
		var rules strings.Builder
		for _, name := range unclear {
			rules.WriteString(name + ":: ;\n")
		}
		_, stderr, err := runMake(ctx, dir, rules.String())
		if err == nil {
			return nil
		}
		match := ruleConflict.FindStringSubmatch(stderr)
		if match == nil || !slices.Contains(unclear, match[1]) {
			return err
		}
		targets[match[1]] = true
		unclear = slices.DeleteFunc(unclear, func(name string) bool { return name == match[1] })
	}
	return nil
}

// runMakeDatabase runs GNU Make in dir to print its rule database; only $(shell) calls and rules that remake an included file still run.
func runMakeDatabase(ctx context.Context, dir string) (string, error) {
	db, _, err := runMake(ctx, dir, "")
	return db, err
}

// runMake runs GNU Make in dir with rules read after the root Makefile and returns its output and error output.
func runMake(ctx context.Context, dir, rules string) (stdout, stderrText string, err error) {
	ctx, cancel := context.WithTimeout(ctx, makeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "make", "-pRrnq", "-f", "Makefile", "-f", "-", makeListGoal)
	cmd.Dir = dir
	cmd.Env = makeEnv(os.Environ())
	cmd.Stdin = strings.NewReader(makeListGoal + ": ;\n" + rules)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	cmd.WaitDelay = makeWaitDelay
	out, err := cmd.Output()
	if err != nil {
		if msg := makeStderrText(stderr.String()); msg != "" {
			return "", stderr.String(), fmt.Errorf("make: %w: %s", err, msg)
		}
		return "", stderr.String(), fmt.Errorf("make: %w", err)
	}
	return string(out), stderr.String(), nil
}

// makeEnv strips inherited make and locale variables from environ and appends LC_ALL=C.
func makeEnv(environ []string) []string {
	kept := make([]string, 0, len(environ)+1)
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		if !isDroppedMakeEnv(name) {
			kept = append(kept, entry)
		}
	}
	return append(kept, "LC_ALL=C")
}

// isDroppedMakeEnv reports whether name is a make or locale variable excluded from make's environment.
func isDroppedMakeEnv(name string) bool {
	switch strings.ToUpper(name) {
	case "MAKEFLAGS", "MFLAGS", "MAKELEVEL", "MAKEFILES", "GNUMAKEFLAGS", "LC_ALL", "LANGUAGE":
		return true
	default:
		return false
	}
}

// makeStderrText trims surrounding whitespace from text and cuts it to maxMakeStderr bytes.
func makeStderrText(text string) string {
	text = strings.TrimSpace(text)
	return text[:min(len(text), maxMakeStderr)]
}

// parseMakeDatabase extracts defined rule target names from the # Files section of GNU Make's database output, and the names whose entry fits both an empty rule and a bare .PHONY listing.
func parseMakeDatabase(db string) (targets map[string]bool, unclear []string, err error) {
	lines := strings.Split(strings.ReplaceAll(db, "\r\n", "\n"), "\n")
	start := findFilesSection(lines)
	if start < 0 {
		return nil, nil, errors.New("make database lacks # Files section")
	}
	targets = make(map[string]bool)
	record := func(entry *makeEntry) {
		if name, ok := entry.targetName(); ok {
			targets[name] = true
		} else if entry.isUnclear() {
			unclear = append(unclear, entry.name)
		}
	}
	var entry makeEntry
	entries := lines[start:]
	for i, line := range entries {
		if strings.HasPrefix(line, "# files hash-table stats") && !continuesRecipe(entries, i) {
			record(&entry)
			return targets, unclear, nil
		}
		if line == "" {
			record(&entry)
			entry = makeEntry{}
			continue
		}
		entry.addLine(line)
	}
	return nil, nil, errors.New("make database lacks # files hash-table stats footer")
}

// findFilesSection returns the line index right after the last "# Files", or -1 when that header is absent; make prints one database per restart after it remade an included file, and only the last one is complete.
func findFilesSection(lines []string) int {
	for i, line := range slices.Backward(lines) {
		if line == "# Files" && !continuesRecipe(lines, i) {
			return i + 1
		}
	}
	return -1
}

// continuesRecipe reports whether line i continues a recipe line that ends in a backslash; make prints that text unchanged, so it can read like a section mark.
func continuesRecipe(lines []string, i int) bool {
	return i > 0 && strings.HasSuffix(lines[i-1], `\`)
}

// addLine updates e with one non-empty line from a # Files database entry.
func (e *makeEntry) addLine(line string) {
	if e.hasRecipe || strings.HasPrefix(line, "\t") {
		return
	}
	if strings.HasPrefix(line, "#") {
		e.addComment(line)
		return
	}
	name, rest, found := splitMakeRule(line)
	if !found || name == "" {
		return
	}
	e.name = name
	e.hasName = true
	e.hasPrereqs = strings.TrimSpace(rest) != ""
}

// splitMakeRule splits line at the colon that ends the target name; make prints a colon inside a name without a backslash.
func splitMakeRule(line string) (string, string, bool) {
	for i := range len(line) {
		rest := line[i+1:]
		if line[i] == ':' && (rest == "" || rest[0] == ' ' || rest[0] == ':') {
			return line[:i], rest, true
		}
	}
	return "", "", false
}

// addComment records target metadata flags from a "#" comment line in a # Files entry.
func (e *makeEntry) addComment(line string) {
	switch {
	case line == "# Not a target:":
		e.notTarget = true
	case line == "#  Phony target (prerequisite of .PHONY).":
		e.isPhony = true
	case strings.HasPrefix(line, "#  recipe to execute"), strings.HasPrefix(line, "#  commands to execute"):
		e.hasRecipe = true
	}
}

// targetName returns the defined target name of e and whether e counts as a Makefile rule target.
func (e *makeEntry) targetName() (string, bool) {
	if !e.hasName || e.notTarget || isIgnoredMakeTarget(e.name) || e.isUnclear() {
		return "", false
	}
	return e.name, true
}

// isUnclear reports whether e fits both a .PHONY target with an empty rule and a name that only .PHONY lists.
func (e *makeEntry) isUnclear() bool {
	return e.hasName && !e.notTarget && e.isPhony && !e.hasPrereqs && !e.hasRecipe
}

// isIgnoredMakeTarget reports whether name is a synthetic or meta target in GNU Make's database.
func isIgnoredMakeTarget(name string) bool {
	return name == makeListGoal || name == ".PHONY"
}

// checkMakeTargets reports every make target named in code of one Markdown file that the Makefile does not define.
func checkMakeTargets(file, body string, targets map[string]bool, findings *[]finding) {
	if slices.Contains(strings.Split(file, "/"), "third_party") {
		return
	}
	for _, ref := range markdownMakeTargets([]byte(body)) {
		if !targets[ref.name] {
			*findings = append(*findings, finding{
				file: file,
				line: ref.line,
				what: fmt.Sprintf("make target %.200s is not defined in Makefile", ref.name),
				fix:  "name a target the Makefile defines",
			})
		}
	}
}

// markdownMakeTargets parses Markdown source and returns target references from shell code blocks and code spans.
func markdownMakeTargets(source []byte) []targetRef {
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	lineStarts := sourceLineStarts(source)
	shParser := syntax.NewParser(syntax.Variant(syntax.LangBash))
	stack := []ast.Node{doc}
	var refs []targetRef
	for range len(source)*4 + 8 {
		if len(stack) == 0 {
			break
		}
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if nodeRefs, leaf := nodeMakeTargets(node, source, lineStarts, shParser); leaf {
			refs = append(refs, nodeRefs...)
			continue
		}
		stack = pushChildrenReverse(stack, node)
	}
	return refs
}

// nodeMakeTargets extracts make target references from a code AST node and reports whether traversal stops at node.
func nodeMakeTargets(node ast.Node, source []byte, lineStarts []int, shParser *syntax.Parser) ([]targetRef, bool) {
	switch n := node.(type) {
	case *ast.CodeSpan:
		return codeSpanMakeTargets(n, source, lineStarts, shParser), true
	case *ast.CodeBlock:
		return blockMakeTargets(n.Lines(), source, lineStarts, shParser, false), true
	case *ast.FencedCodeBlock:
		read, shell := fenceLanguage(string(n.Language(source)))
		if !read {
			return nil, true
		}
		return blockMakeTargets(n.Lines(), source, lineStarts, shParser, shell), true
	default:
		return nil, false
	}
}

// fenceLanguage reports whether a fenced block with language lang is read, and whether it is marked as shell code.
func fenceLanguage(lang string) (read, shell bool) {
	lang, _, _ = strings.Cut(strings.ToLower(lang), "\t")
	switch lang {
	case "sh", "bash", "shell", "zsh":
		return true, true
	case "", "console", "text", "shell-session", "sh-session":
		return true, false
	default:
		return false, false
	}
}

// blockMakeTargets parses a code block as Bash and falls back when a prose quote spans lines.
func blockMakeTargets(segments *text.Segments, source []byte, lineStarts []int, shParser *syntax.Parser, shell bool) []targetRef {
	count := segments.Len()
	if count == 0 {
		return nil
	}
	lines := make([]string, count)
	lineNums := make([]int, count)
	for i := range count {
		seg := segments.At(i)
		raw := strings.TrimSuffix(string(seg.Value(source)), "\n")
		lines[i], _ = stripPrompt(raw)
		lineNums[i] = lineAt(lineStarts, seg.Start)
	}
	code := strings.Join(lines, "\n")
	if file, err := shParser.Parse(strings.NewReader(code), ""); err == nil {
		if shell || !hasMultilineQuote(file, len(code)*4+8) {
			dirChanged := false
			return collectFileTargets(file, func(word *syntax.Word) int {
				return blockWordLine(word, lineNums)
			}, &dirChanged)
		}
	}
	return fallbackLineTargets(lines, lineNums, shParser, shell)
}

// hasMultilineQuote reports whether a bounded parsed shell file holds a quote spanning source lines.
func hasMultilineQuote(file *syntax.File, maxNodes int) bool {
	visited := 0
	for node := range syntax.Preorder(file) {
		if visited >= maxNodes {
			return true
		}
		visited++
		switch node.(type) {
		case *syntax.SglQuoted, *syntax.DblQuoted:
			if node.Pos().Line() != node.End().Line() {
				return true
			}
		}
	}
	return false
}

// fallbackLineTargets groups logical commands and bounded data regions of a failed block until a directory change.
func fallbackLineTargets(lines []string, lineNums []int, shParser *syntax.Parser, shell bool) []targetRef {
	var refs []targetRef
	dirChanged := false
	reader := fallbackParser{lines: lines, parser: shParser, shell: shell}
	start := 0
	for range lines {
		if start >= len(lines) {
			break
		}
		end := logicalCommandEnd(lines, start)
		file, next := reader.parse(start, end)
		if file == nil {
			// Why: a command such as `(cd web` moves the commands after it although it does not parse.
			dirChanged = dirChanged || dirCommand.MatchString(strings.Join(lines[start:end], "\n"))
			start = next
			continue
		}
		cmdLines := lineNums[start:next]
		start = next
		refs = append(refs, collectFileTargets(file, func(word *syntax.Word) int {
			return blockWordLine(word, cmdLines)
		}, &dirChanged)...)
	}
	return refs
}

// parse returns the file of one logical command, nil when it does not parse, and the index of the next unread line.
func (p fallbackParser) parse(start, end int) (*syntax.File, int) {
	code := strings.Join(p.lines[start:end], "\n")
	file, err := p.parser.Parse(strings.NewReader(code), "")
	var open *syntax.Redirect
	if !syntax.IsIncomplete(err) {
		if err != nil {
			return nil, end
		}
		open = openHeredoc(file, len(code)*4+8)
		if open == nil {
			return file, end
		}
	}
	joined, next := p.extend(start, end, open)
	if next == end && err == nil {
		return file, end
	}
	return joined, next
}

// extend reads one command of at most fallbackLookahead further lines leaves the rest of the block unread after an open here-document or shell quote, and rejects multiline prose quotes in blocks not marked as shell.
func (p fallbackParser) extend(start, end int, open *syntax.Redirect) (*syntax.File, int) {
	reader := &lineReader{lines: p.lines[start:min(len(p.lines), end+fallbackLookahead)]}
	file, err := p.firstCommand(reader)
	if p.shell && isOpenQuote(err) {
		// Why: the shell reads the lines after an open quote as data, not as commands.
		return nil, len(p.lines)
	}
	if file != nil {
		maxNodes := reader.size*4 + 8
		open = openHeredoc(file, maxNodes)
		if open == nil && !p.shell && hasMultilineQuote(file, maxNodes) {
			return nil, end
		}
	}
	if open != nil {
		// Why: the shell reads the lines after an open here-document as data, not as commands.
		return nil, len(p.lines)
	}
	if file == nil {
		return nil, end
	}
	return file, start + reader.next
}

// firstCommand returns the statements up to the first line end that completes them, or an error when none does.
func (p fallbackParser) firstCommand(reader io.Reader) (*syntax.File, error) {
	for stmts, err := range p.parser.InteractiveSeq(reader) {
		if err != nil {
			return nil, fmt.Errorf("parse command: %w", err)
		}
		if !p.parser.Incomplete() {
			return &syntax.File{Stmts: stmts}, nil
		}
	}
	return nil, fmt.Errorf("parse command: %w", io.ErrUnexpectedEOF)
}

// isOpenQuote reports whether err stands for a quote without a closing mark in the lines read.
func isOpenQuote(err error) bool {
	var parseErr syntax.ParseError
	return errors.As(err, &parseErr) && parseErr.Incomplete && strings.Contains(parseErr.Text, "without closing quote")
}

// lineReader hands out one line per Read, so that a parser stops at the line that completes a command.
type lineReader struct {
	lines []string
	rest  string
	next  int
	size  int
}

// Read copies the rest of the current line, or the next line with its newline.
func (r *lineReader) Read(buf []byte) (int, error) {
	if r.rest == "" {
		if r.next >= len(r.lines) {
			return 0, io.EOF
		}
		r.rest = r.lines[r.next] + "\n"
		r.next++
		r.size += len(r.rest)
	}
	n := copy(buf, r.rest)
	r.rest = r.rest[n:]
	return n, nil
}

// openHeredoc returns the first here-document without a closing word in a bounded parsed file.
func openHeredoc(file *syntax.File, maxNodes int) *syntax.Redirect {
	visited := 0
	for node := range syntax.Preorder(file) {
		if visited >= maxNodes {
			break
		}
		visited++
		redirect, ok := node.(*syntax.Redirect)
		if ok && (redirect.Op == syntax.Hdoc || redirect.Op == syntax.DashHdoc) && !redirect.ClosePos.IsValid() {
			return redirect
		}
	}
	return nil
}

// logicalCommandEnd returns the exclusive ending line index of the logical command starting at start.
func logicalCommandEnd(lines []string, start int) int {
	end := start + 1
	for range len(lines) - start - 1 {
		if !continuesLine(lines[end-1]) {
			break
		}
		end++
	}
	return end
}

// continuesLine reports whether line ends with an odd number of backslashes.
func continuesLine(line string) bool {
	backslashes := 0
	for i := range len(line) {
		if line[len(line)-1-i] != '\\' {
			break
		}
		backslashes++
	}
	return backslashes%2 == 1
}

// blockWordLine maps a 1-based shell parser line number back to its 1-based Markdown line number.
func blockWordLine(word *syntax.Word, lineNums []int) int {
	idx := int(word.Pos().Line()) - 1
	if idx < 0 {
		return lineNums[0]
	}
	if idx >= len(lineNums) {
		return lineNums[len(lineNums)-1]
	}
	return lineNums[idx]
}

// codeSpanMakeTargets joins a code span across line breaks with spaces and extracts make target references.
func codeSpanMakeTargets(span *ast.CodeSpan, source []byte, lineStarts []int, shParser *syntax.Parser) []targetRef {
	joined, parts := joinCodeSpan(span, source, lineStarts)
	if len(parts) == 0 {
		return nil
	}
	code, shift := stripPrompt(joined)
	file, err := shParser.Parse(strings.NewReader(code), "")
	if err != nil {
		return nil
	}
	dirChanged := false
	return collectFileTargets(file, func(word *syntax.Word) int {
		return spanWordLine(word, parts, shift)
	}, &dirChanged)
}

// joinCodeSpan concatenates the text segments of a code span, replacing segment-ending newlines with spaces.
func joinCodeSpan(span *ast.CodeSpan, source []byte, lineStarts []int) (string, []spanPart) {
	var buf strings.Builder
	parts := make([]spanPart, 0, span.ChildCount())
	child := span.FirstChild()
	for range span.ChildCount() {
		if child == nil {
			break
		}
		appendCodeSpanChild(&buf, &parts, child, source, lineStarts)
		child = child.NextSibling()
	}
	return buf.String(), parts
}

// appendCodeSpanChild appends one *ast.Text child of a code span to buf and records its line mapping.
func appendCodeSpanChild(buf *strings.Builder, parts *[]spanPart, child ast.Node, source []byte, lineStarts []int) {
	textNode, ok := child.(*ast.Text)
	if !ok {
		return
	}
	val := textNode.Segment.Value(source)
	if len(val) == 0 {
		return
	}
	if trimmed, hasNL := bytes.CutSuffix(val, []byte("\n")); hasNL {
		buf.Write(trimmed)
		buf.WriteByte(' ')
	} else {
		buf.Write(val)
	}
	*parts = append(*parts, spanPart{end: buf.Len(), line: lineAt(lineStarts, textNode.Segment.Start)})
}

// spanWordLine returns the 1-based Markdown line of the code-span segment holding word.
func spanWordLine(word *syntax.Word, parts []spanPart, shift int) int {
	offset := int(word.Pos().Offset()) + shift
	for _, part := range parts {
		if offset < part.end {
			return part.line
		}
	}
	return parts[len(parts)-1].line
}

// stripPrompt removes an optional leading "$ " shell prompt from one line and returns the stripped byte count.
func stripPrompt(line string) (string, int) {
	trimmed := strings.TrimLeft(line, " \t")
	if after, ok := strings.CutPrefix(trimmed, "$ "); ok {
		return after, len(line) - len(after)
	}
	return line, 0
}

// collectFileTargets walks all simple commands in file, stopping after cd or pushd, and returns make target references.
func collectFileTargets(file *syntax.File, lineOf lineMapper, dirChanged *bool) []targetRef {
	if *dirChanged {
		return nil
	}
	var refs []targetRef
	for node := range syntax.Preorder(file) {
		stmt, ok := node.(*syntax.Stmt)
		if !ok {
			continue
		}
		callRefs, stop := stepCallTargets(stmt, lineOf)
		if stop {
			*dirChanged = true
			break
		}
		refs = append(refs, callRefs...)
	}
	return refs
}

// stepCallTargets inspects one statement and reports any make target references or a directory-changing command.
func stepCallTargets(stmt *syntax.Stmt, lineOf lineMapper) ([]targetRef, bool) {
	call, ok := stmt.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) == 0 {
		return nil, false
	}
	cmd, static := staticWord(call.Args[0])
	if !static {
		return nil, false
	}
	switch cmd {
	case "cd", "pushd":
		return nil, true
	case "make":
		if holdsPlaceholder(stmt, call.Args) {
			return nil, false
		}
		return callMakeTargets(call.Args[1:], lineOf), false
	default:
		return nil, false
	}
}

// holdsPlaceholder reports whether stmt holds a placeholder such as <module> or <target name>, which parses as an input redirection touching its word and then an output redirection touching the word before it.
func holdsPlaceholder(stmt *syntax.Stmt, args []*syntax.Word) bool {
	words := slices.Clone(args)
	for _, r := range stmt.Redirs {
		words = append(words, r.Word)
	}
	wordEnds := make(map[uint]bool, len(words))
	for _, w := range words {
		wordEnds[w.End().Offset()] = true
	}
	opened := false
	for _, r := range stmt.Redirs {
		if opened && strings.HasPrefix(r.Op.String(), ">") && wordEnds[r.OpPos.Offset()] {
			return true
		}
		opened = r.Op == syntax.RdrIn && r.OpPos.Offset()+1 == r.Word.Pos().Offset()
	}
	return false
}

// staticWord resolves word when it consists only of literals, single quotes, and double quotes around literals.
func staticWord(word *syntax.Word) (string, bool) {
	var buf strings.Builder
	for _, part := range word.Parts {
		if !appendStaticPart(&buf, part) {
			return "", false
		}
	}
	return buf.String(), true
}

// appendStaticPart appends the unquoted value of one static WordPart to buf and reports whether it is static.
func appendStaticPart(buf *strings.Builder, part syntax.WordPart) bool {
	switch p := part.(type) {
	case *syntax.Lit:
		writeUnescapedLiteral(buf, p.Value, false)
		return true
	case *syntax.SglQuoted:
		if p.Dollar {
			return false
		}
		buf.WriteString(p.Value)
		return true
	case *syntax.DblQuoted:
		return !p.Dollar && appendDoubleQuoted(buf, p.Parts)
	default:
		return false
	}
}

// appendDoubleQuoted appends literal parts inside double quotes to buf and fails if any part is dynamic.
func appendDoubleQuoted(buf *strings.Builder, parts []syntax.WordPart) bool {
	for _, part := range parts {
		lit, ok := part.(*syntax.Lit)
		if !ok {
			return false
		}
		writeUnescapedLiteral(buf, lit.Value, true)
	}
	return true
}

// writeUnescapedLiteral writes value to buf, resolving shell backslash escapes outside or inside double quotes.
func writeUnescapedLiteral(buf *strings.Builder, value string, inDoubleQuotes bool) {
	skip := false
	for i := range len(value) {
		if skip {
			skip = false
			continue
		}
		if canEscapeAt(value, i, inDoubleQuotes) {
			buf.WriteByte(value[i+1])
			skip = true
			continue
		}
		buf.WriteByte(value[i])
	}
}

// canEscapeAt reports whether value[i] is a backslash that escapes the byte after it.
func canEscapeAt(value string, i int, inDoubleQuotes bool) bool {
	if value[i] != '\\' || i+1 >= len(value) {
		return false
	}
	return !inDoubleQuotes || isDoubleQuoteEscaped(value[i+1])
}

// isDoubleQuoteEscaped reports whether a backslash escapes next inside double quotes in Bash.
func isDoubleQuoteEscaped(next byte) bool {
	return next == '$' || next == '`' || next == '"' || next == '\\'
}

// callMakeTargets classifies the arguments after make and returns target references, or nil if any argument is unread.
func callMakeTargets(args []*syntax.Word, lineOf lineMapper) []targetRef {
	var refs []targetRef
	pending := pendingNone
	for _, arg := range args {
		ref, hasTarget, nextPending, ok := stepMakeArg(arg, pending, lineOf)
		if !ok {
			return nil
		}
		pending = nextPending
		if hasTarget {
			refs = append(refs, ref)
		}
	}
	if pending == pendingRequired {
		return nil
	}
	return refs
}

// stepMakeArg advances the make argument state machine by one shell word.
func stepMakeArg(arg *syntax.Word, pending pendingKind, lineOf lineMapper) (targetRef, bool, pendingKind, bool) {
	if consumesOperand(arg, pending) {
		return targetRef{}, false, pendingNone, true
	}
	if isMakeAssignment(arg) {
		return targetRef{}, false, pendingNone, true
	}
	val, static := staticWord(arg)
	if !static {
		nextPending, ok := dynamicOptionOperand(arg)
		return targetRef{}, false, nextPending, ok
	}
	if strings.HasPrefix(val, "-") {
		nextPending, ok := parseMakeFlag(val)
		return targetRef{}, false, nextPending, ok
	}
	// Why: make skips an empty argument
	if val == "" || isPlaceholder(val) {
		return targetRef{}, false, pendingNone, true
	}
	if name := makeGoalName(val); targetWord.MatchString(name) {
		return targetRef{name: name, line: lineOf(arg)}, true, pendingNone, true
	}
	return targetRef{}, false, pendingNone, false
}

// makeGoalName returns the goal that make reads from name: without leading "./" parts, or "./" if nothing else is left.
func makeGoalName(name string) string {
	name = currentDirPrefix.ReplaceAllString(name, "")
	if name == "" {
		return "./"
	}
	return name
}

// consumesOperand reports whether arg is the operand of the option before it.
func consumesOperand(arg *syntax.Word, pending pendingKind) bool {
	switch pending {
	case pendingRequired:
		return true
	case pendingOptInt:
		val, static := staticWord(arg)
		return static && digitsWord.MatchString(val)
	case pendingOptLoad:
		val, static := staticWord(arg)
		return static && loadWord.MatchString(val)
	case pendingNone:
	}
	return false
}

// isMakeAssignment reports whether word starts with a static make assignment header.
func isMakeAssignment(word *syntax.Word) bool {
	return assignPrefix.MatchString(staticWordPrefix(word))
}

// staticWordPrefix returns the unquoted leading text of word before its first dynamic part.
func staticWordPrefix(word *syntax.Word) string {
	var prefix strings.Builder
	for _, part := range word.Parts {
		if !appendStaticPart(&prefix, part) {
			break
		}
	}
	return prefix.String()
}

// dynamicOptionOperand preserves optional operand states and refuses a possibly empty required attached operand.
func dynamicOptionOperand(word *syntax.Word) (pendingKind, bool) {
	if !isDynamicOptionOperand(word) {
		return pendingNone, false
	}
	// Why: a long option reaches the default case, because its operand is attached with "=".
	pending, _ := parseShortFlag(staticWordPrefix(word))
	return pending, pending != pendingRequired
}

// isDynamicOptionOperand reports whether a dynamic word is an allowed option with an attached dynamic operand.
func isDynamicOptionOperand(word *syntax.Word) bool {
	if len(word.Parts) == 0 {
		return false
	}
	lit, ok := word.Parts[0].(*syntax.Lit)
	if !ok {
		return false
	}
	if !strings.HasPrefix(lit.Value, "--") {
		return attachedShortOperand.MatchString(lit.Value)
	}
	name, _, hasEq := strings.Cut(lit.Value, "=")
	return hasEq && (isRequiredLongOption(name) || slices.Contains([]string{
		"--jobs", "--load-average", "--max-load", "--output-sync",
	}, name))
}

// parseMakeFlag classifies a static option argument starting with "-" and returns any operand state it opens.
func parseMakeFlag(word string) (pendingKind, bool) {
	if strings.HasPrefix(word, "--") {
		return parseLongFlag(word)
	}
	if len(word) < 2 {
		return pendingNone, false
	}
	return parseShortFlag(word)
}

// parseShortFlag classifies a single-dash make option or bundle and returns any operand state it opens.
func parseShortFlag(word string) (pendingKind, bool) {
	rest := strings.TrimLeft(word[1:], "BeiknpqrRsStw")
	if rest == "" {
		return pendingNone, true
	}
	tail := rest[1:]
	switch rest[0] {
	case 'j':
		return optionalNumberFlag(tail, digitsWord, pendingOptInt)
	case 'l':
		return optionalNumberFlag(tail, loadWord, pendingOptLoad)
	case 'O':
		return pendingNone, true
	case 'I', 'o', 'W':
		if tail == "" {
			return pendingRequired, true
		}
		return pendingNone, true
	default:
		return pendingNone, false
	}
}

// optionalNumberFlag validates an optional attached numeric suffix or opens nextKind when no suffix is attached.
func optionalNumberFlag(tail string, pattern *regexp.Regexp, nextKind pendingKind) (pendingKind, bool) {
	if tail == "" {
		return nextKind, true
	}
	return pendingNone, pattern.MatchString(tail)
}

// parseLongFlag classifies a double-dash make option and returns any operand state it opens.
func parseLongFlag(word string) (pendingKind, bool) {
	if isSimpleLongFlag(word) {
		return pendingNone, true
	}
	name, value, hasEq := strings.Cut(word, "=")
	if isRequiredLongOption(name) {
		if !hasEq {
			return pendingRequired, true
		}
		return pendingNone, value != ""
	}
	return parseOptionalLongFlag(name, value, hasEq)
}

// parseOptionalLongFlag classifies long make options with an optional operand.
func parseOptionalLongFlag(name, value string, hasEq bool) (pendingKind, bool) {
	switch name {
	case "--jobs":
		if !hasEq {
			return pendingOptInt, true
		}
		return pendingNone, digitsWord.MatchString(value)
	case "--load-average", "--max-load":
		if !hasEq {
			return pendingOptLoad, true
		}
		return pendingNone, loadWord.MatchString(value)
	case "--output-sync":
		return pendingNone, !hasEq || value != ""
	default:
		return pendingNone, false
	}
}

// isSimpleLongFlag reports whether word is an exact valueless long make option.
func isSimpleLongFlag(word string) bool {
	return slices.Contains([]string{
		"--always-make",
		"--dry-run",
		"--just-print",
		"--recon",
		"--keep-going",
		"--no-keep-going",
		"--stop",
		"--ignore-errors",
		"--question",
		"--quiet",
		"--silent",
		"--touch",
		"--print-directory",
		"--no-print-directory",
		"--no-builtin-rules",
		"--no-builtin-variables",
		"--environment-overrides",
		"--warn-undefined-variables",
		"--print-data-base",
		"--trace",
	}, word)
}

// isRequiredLongOption reports whether name is a long make option that requires an operand.
func isRequiredLongOption(name string) bool {
	return slices.Contains([]string{
		"--include-dir",
		"--old-file",
		"--assume-old",
		"--what-if",
		"--new-file",
		"--assume-new",
	}, name)
}

// isPlaceholder reports whether a static word holds a documentation placeholder mark or ellipsis.
func isPlaceholder(word string) bool {
	return strings.ContainsAny(word, "<>*{}") || strings.Contains(word, "...")
}

// pushChildrenReverse appends node's children to stack in reverse order for pre-order traversal.
func pushChildrenReverse(stack []ast.Node, node ast.Node) []ast.Node {
	child := node.LastChild()
	for range node.ChildCount() {
		if child == nil {
			break
		}
		stack = append(stack, child)
		child = child.PreviousSibling()
	}
	return stack
}

// sourceLineStarts returns the starting byte offset of each 1-based line in source.
func sourceLineStarts(source []byte) []int {
	starts := []int{0}
	for i, b := range source {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// lineAt returns the 1-based line number containing byte offset in source.
func lineAt(lineStarts []int, offset int) int {
	pos, found := slices.BinarySearch(lineStarts, offset)
	if found {
		return pos + 1
	}
	return max(pos, 1)
}
