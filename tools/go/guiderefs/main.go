// Command guiderefs checks upstream page names and read-only state-ledger guidance.
//
// It reads Markdown as plain text and compares every docs/upstream/ name with the tracked pages, wherever the name stands.
// tools/doc-links.mjs checks where links and HTML attributes lead.
//
// The make-target check reads only code in Markdown (inline spans and fenced blocks, skipping third_party/ paths):
// every target of a `make` command must be a rule target of the root Makefile. A .PHONY line is no definition.
// A command is checked only when every word after `make` is a target, placeholder, plain assignment, or known flag.
//
// The state-ledger check looks only for the marker "Read-only session ->" with text after it. A reviewer
// must still check that the text tells a read-only session to return its record instead of writing it.
package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds the tracked-file listing.
const gitTimeout = 30 * time.Second

// maxFiles bounds tracked inputs for one run.
const maxFiles = 20000

// maxFileBytes bounds each Markdown file read.
const maxFileBytes = 4 << 20

// maxReported bounds the printed findings of one run.
const maxReported = 100

// upstreamDir starts every upstream page path.
const upstreamDir = "docs/upstream/"

// main runs guiderefs on command-line arguments and exits 1 on an error.
func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "guiderefs: ", 0).Fatal(err)
	}
}

// run checks tracked Markdown guidance under the requested repository root.
func run(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: guiderefs -root DIR")
	}
	files, err := trackedFiles(ctx, args[1])
	if err != nil {
		return err
	}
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

// trackedFiles lists every tracked path once, relative to root.
func trackedFiles(ctx context.Context, root string) ([]string, error) {
	body, err := gitout.Output(ctx, root, gitTimeout, "ls-files", "-z")
	if err != nil {
		return nil, fmt.Errorf("list tracked files in %s: %w", root, err)
	}
	body = strings.TrimSuffix(body, "\x00")
	if body == "" {
		return nil, fmt.Errorf("no tracked files under %s", root)
	}
	files := strings.Split(body, "\x00")
	if len(files) > maxFiles {
		return nil, fmt.Errorf("%d tracked files under %s, more than %d", len(files), root, maxFiles)
	}
	return files, nil
}

// check validates page names, page references, and the readonly ledger handoff.
func check(root *os.Root, files []string, out io.Writer) error {
	modules := moduleSlugs(files)
	pages, findings := pageNames(files, modules)
	if len(pages) == 0 {
		return errors.New("no tracked docs/upstream pages")
	}
	scanned := markdownFiles(files)
	if len(scanned) == 0 {
		return errors.New("no tracked Markdown files to scan")
	}
	contents, err := readFiles(root, scanned)
	if err != nil {
		return err
	}
	targets, err := makeTargets(root, files)
	if err != nil {
		return err
	}
	refs := 0
	for _, file := range scanned {
		refs += checkReferences(file, contents[file], pages, &findings)
		checkMakeTargets(file, contents[file], targets, &findings)
	}
	checkReadonly(files, contents, &findings)
	for _, finding := range findings[:min(len(findings), maxReported)] {
		if _, err := fmt.Fprintf(out, "%s:%d: %s; %s\n", finding.file, finding.line, finding.what, finding.fix); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	if len(findings) > 0 {
		return fmt.Errorf("%d finding(s), at most %d printed", len(findings), maxReported)
	}
	if _, err := fmt.Fprintf(out, "guiderefs: %d file(s), %d upstream page(s), %d reference(s) checked\n", len(scanned), len(pages), refs); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// readFiles returns the text of every named file by name.
func readFiles(root *os.Root, files []string) (map[string]string, error) {
	contents := make(map[string]string, len(files))
	for _, file := range files {
		body, err := readFile(root, file)
		if err != nil {
			return nil, err
		}
		contents[file] = body
	}
	return contents, nil
}

// moduleSlugs returns flattened directory names for tracked go.mod files.
func moduleSlugs(files []string) map[string]bool {
	slugs := make(map[string]bool)
	for _, file := range files {
		if path.Base(file) == "go.mod" {
			slugs[strings.ReplaceAll(path.Dir(file), "/", "-")] = true
		}
	}
	return slugs
}

// pageNames returns tracked flat upstream pages and findings for nested or moduleless pages.
func pageNames(files []string, modules map[string]bool) (map[string]bool, []finding) {
	pages := make(map[string]bool)
	var findings []finding
	for _, file := range files {
		if !strings.HasPrefix(file, upstreamDir) || !strings.HasSuffix(file, ".md") {
			continue
		}
		pages[file] = true
		base := path.Base(file)
		slug := strings.TrimSuffix(base, ".md")
		if path.Dir(file) != "docs/upstream" {
			findings = append(findings, finding{file: file, line: 1, what: "upstream page is nested", fix: "move it to docs/upstream/<category>-<service>.md"})
		} else if !modules[slug] {
			findings = append(findings, finding{file: file, line: 1, what: "upstream page has no matching tracked go.mod directory", fix: "use a slug derived from a tracked module directory"})
		}
	}
	return pages, findings
}

// markdownFiles selects tracked Markdown files, except files named CHANGELOG.md.
func markdownFiles(files []string) []string {
	var selected []string
	for _, file := range files {
		if path.Base(file) == "CHANGELOG.md" {
			continue
		}
		switch strings.ToLower(path.Ext(file)) {
		case ".md", ".mdc", ".markdown":
			selected = append(selected, file)
		}
	}
	return selected
}

// readFile returns a file with LF line endings and without NUL. It rejects symlinks, missing files, and files over the configured size bound.
func readFile(root *os.Root, file string) (body string, err error) {
	info, err := root.Lstat(file)
	if err != nil {
		return "", fmt.Errorf("stat tracked file %s: %w", file, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("tracked file %s is a symlink", file)
	}
	handle, err := root.Open(file)
	if err != nil {
		return "", fmt.Errorf("open tracked file %s: %w", file, err)
	}
	defer func() {
		if closeErr := handle.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close tracked file %s: %w", file, closeErr)
		}
	}()
	data, err := io.ReadAll(io.LimitReader(handle, maxFileBytes+1))
	if err != nil {
		return "", fmt.Errorf("read tracked file %s: %w", file, err)
	}
	if len(data) > maxFileBytes {
		return "", fmt.Errorf("tracked file %s exceeds %d bytes", file, maxFileBytes)
	}
	// Why: Markdown also ends a line at CRLF and at a bare CR, and shows NUL as the replacement character.
	return strings.NewReplacer("\r\n", "\n", "\r", "\n", "\x00", "\uFFFD").Replace(string(data)), nil
}

// finding describes one file-and-line diagnostic.
type finding struct {
	file, what, fix string
	line            int
}

// escaped matches a backslash escape and captures the character it stands for.
var escaped = regexp.MustCompile("\\\\([!-/:-@\\[-`{-~])")

// unescape decodes the backslash escapes in text.
func unescape(text string) string {
	return escaped.ReplaceAllString(text, "$1")
}

// nameGoesOn stands behind a mark that is part of a page name. readFile leaves no NUL in a file, so only checkReferences sets it.
const nameGoesOn = "\x00"

// escapedMark matches an escaped sentence or emphasis mark directly behind a page name.
var escapedMark = regexp.MustCompile(`(\.md)\\([._*~-])`)

// folderName matches the upstream folder at the start of a text or after a character that cannot belong to a folder name.
var folderName = regexp.MustCompile(`(?i)(?:^|[^\dA-Za-z-])(docs/upstream/)`)

// fileName matches a Markdown file name, the full page placeholder or the glob at the start of a text, up to the first ".md".
var fileName = regexp.MustCompile(`^(?:<category>-<service>|\*|[\w.-]+?)\.md`)

// gluedText matches the text behind the folder that a finding shows, up to a space or a closing mark.
var gluedText = regexp.MustCompile("^(?:<[\\w-]+>|[^\\s)\\]>\"'`,;:!?#|\\\\&])*")

// hiddenName matches a file name behind a character that no page name has, such as "!nope.md".
var hiddenName = regexp.MustCompile("^[^\\s)\\]<>\"'`|,;“”‘’—–…]{0,100}?\\.md")

// nameMarks matches sentence and emphasis marks, which can also stand inside a file name.
var nameMarks = regexp.MustCompile(`^[._*~-]+`)

// openTag matches a word in angle brackets: an HTML tag, or a placeholder when the second group holds more of a name behind it.
var openTag = regexp.MustCompile(`^<([\w-]+)>(\.\w|/|-[\w<])?`)

// checkReferences checks every upstream page named in body, and returns the number of names. The bare folder names no page.
func checkReferences(file, body string, pages map[string]bool, findings *[]finding) int {
	count := 0
	for lineNo, line := range strings.Split(body, "\n") {
		// Why: a reader sees an escape or a character reference as the character it stands for. An escaped mark closes no emphasis, so it
		// belongs to the name before it. Code spans are read the same way, so an example there must not name the folder and a wrong page.
		rest := html.UnescapeString(unescape(escapedMark.ReplaceAllString(line, "$1$2"+nameGoesOn)))
		for at := folderName.FindStringSubmatchIndex(rest); at != nil; at = folderName.FindStringSubmatchIndex(rest) {
			folder := rest[at[2]:at[3]]
			rest = rest[at[3]:]
			name := pageReference(rest)
			// Why: the search goes on directly behind the name, so a second name glued to the first one is read too.
			rest = rest[len(name):]
			if name == "" && folder == upstreamDir {
				continue
			}
			count++
			if ref := strings.ReplaceAll(folder+name, nameGoesOn, ""); !validReference(ref, pages) {
				*findings = append(*findings, finding{file: file, line: lineNo + 1, what: fmt.Sprintf("reference to %.200s is not a tracked upstream page or exact placeholder", ref), fix: "use a tracked flat page, docs/upstream/<category>-<service>.md, or docs/upstream/*.md"})
			}
		}
	}
	return count
}

// pageReference returns the name at the start of text, which follows the folder: a file name that ends there, "" for the bare folder,
// or else all glued text, which is no valid name.
func pageReference(text string) string {
	if name := fileName.FindString(text); name != "" && nameEnds(text[len(name):]) {
		return name
	}
	if startsName(text) {
		return gluedText.FindString(text)
	}
	if hidden := hiddenName.FindString(text); !strings.Contains(hidden, upstreamDir) {
		return hidden
	}
	return ""
}

// startsName reports whether text directly behind the folder goes on with a name, a placeholder or a glob.
func startsName(text string) bool {
	tag := openTag.FindStringSubmatch(text)
	placeholder := tag != nil && !strings.EqualFold(tag[1], "br")
	glob := strings.HasPrefix(text, "*") && !nameEnds(strings.TrimLeft(text, "*"))
	brackets := strings.HasPrefix(text, "[") || strings.HasPrefix(text, "(")
	return placeholder || glob || brackets || !nameEnds(text)
}

// nameEnds reports whether a file name directly before text is complete, so that text does not continue the name.
func nameEnds(text string) bool {
	marks := nameMarks.FindString(text)
	if strings.HasPrefix(text[len(marks):], nameGoesOn) {
		return false
	}
	if strings.HasPrefix(marks, "*") || strings.HasPrefix(marks, "~~") {
		return true
	}
	text = text[len(marks):]
	if tag := openTag.FindStringSubmatch(text); tag != nil {
		return tag[2] == ""
	}
	next, _ := utf8.DecodeRuneInString(text)
	return !unicode.IsLetter(next) && !unicode.IsDigit(next) && !strings.ContainsRune("/{$%+=@", next)
}

// validReference accepts tracked flat pages and the two documented reference forms.
func validReference(ref string, pages map[string]bool) bool {
	return (pages[ref] && path.Dir(ref) == "docs/upstream") || ref == "docs/upstream/<category>-<service>.md" || ref == "docs/upstream/*.md"
}

// checkReadonly requires tracked readonly guidance to carry the handoff marker for a direct private-state Markdown ledger.
func checkReadonly(files []string, contents map[string]string, findings *[]finding) {
	found := false
	for _, file := range files {
		if path.Base(file) != "AGENTS.readonly.md" {
			continue
		}
		found = true
		for lineNo, line := range strings.Split(unescape(contents[file]), "\n") {
			if !hasDirectLedgerPath(line) {
				continue
			}
			if !hasHandoff(line) {
				*findings = append(*findings, finding{file: file, line: lineNo + 1, what: "private-state ledger duty lacks a read-only handoff", fix: "add `Read-only session ->` with the same-line return instruction"})
			}
		}
	}
	if !found {
		*findings = append(*findings, finding{file: "AGENTS.readonly.md", line: 1, what: "no tracked AGENTS.readonly.md", fix: "track the read-only agent guide"})
	}
}

// hasHandoff reports whether a line carries the read-only marker followed by an instruction.
func hasHandoff(line string) bool {
	_, after, found := strings.Cut(line, "Read-only session ->")
	after = strings.TrimLeft(after, " \t\"'`*_[(")
	return found && strings.IndexFunc(after, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) == 0
}

// hasDirectLedgerPath reports whether a line names a Markdown file directly under .workingdir.
func hasDirectLedgerPath(line string) bool {
	const folder = ".workingdir/"
	for _, text := range strings.Split(line, folder)[1:] {
		if name := fileName.FindString(text); name != "" && nameEnds(text[len(name):]) {
			return true
		}
	}
	return false
}

// makeTargets returns the rule targets of the tracked root Makefile and fails when it is missing or defines none.
func makeTargets(root *os.Root, files []string) (map[string]bool, error) {
	if !slices.Contains(files, "Makefile") {
		return nil, errors.New("no tracked root Makefile")
	}
	body, err := readFile(root, "Makefile")
	if err != nil {
		return nil, err
	}
	targets := ruleTargets(body)
	if len(targets) == 0 {
		return nil, errors.New("root Makefile defines no targets")
	}
	return targets, nil
}

// varRule matches the colon of a variable assignment such as := or ::=.
var varRule = regexp.MustCompile(`^:{1,3}=`)

// ruleTargets returns the names before the first colon of every rule line that starts in column 1.
func ruleTargets(body string) map[string]bool {
	targets := make(map[string]bool)
	for _, line := range strings.Split(body, "\n") {
		if line == "" || strings.ContainsAny(line[:1], "# \t") {
			continue
		}
		head, rest, found := strings.Cut(line, ":")
		if !found || strings.Contains(head, "=") || varRule.MatchString(":"+rest) {
			continue
		}
		for _, name := range strings.Fields(head) {
			// Why: .PHONY declares names; it does not define a rule.
			if name != ".PHONY" {
				targets[name] = true
			}
		}
	}
	return targets
}

// checkMakeTargets reports every make target named in code of one Markdown file that the Makefile does not define.
func checkMakeTargets(file, body string, targets map[string]bool, findings *[]finding) {
	if slices.Contains(strings.Split(file, "/"), "third_party") {
		return
	}
	fence := ""
	for lineNo, line := range strings.Split(body, "\n") {
		var codes []string
		fence, codes = codeParts(line, fence)
		for _, code := range codes {
			for _, name := range commandTargets(code) {
				if !targets[name] {
					*findings = append(*findings, finding{file: file, line: lineNo + 1, what: fmt.Sprintf("make target %.200s is not defined in Makefile", name), fix: "name a target the Makefile defines"})
				}
			}
		}
	}
}

// fenceLine matches a line that opens or closes a fenced block and captures the fence.
var fenceLine = regexp.MustCompile("^\\s*(`{3,}|~{3,})")

// codeParts returns the fence state after line and the code texts the line holds: the whole line inside a fence, else its inline spans.
func codeParts(line, fence string) (string, []string) {
	m := fenceLine.FindStringSubmatch(line)
	if fence == "" {
		if m != nil {
			return m[1], nil
		}
		return "", inlineSpans(line)
	}
	closes := m != nil && m[1][0] == fence[0] && len(m[1]) >= len(fence) && strings.TrimSpace(line[len(m[0]):]) == ""
	if closes {
		return "", nil
	}
	return fence, []string{line}
}

// inlineSpans returns the texts between matching backtick runs of one line.
func inlineSpans(line string) []string {
	var spans []string
	rest := line
	for range len(line) {
		start := strings.IndexByte(rest, '`')
		if start < 0 {
			break
		}
		size := len(rest[start:]) - len(strings.TrimLeft(rest[start:], "`"))
		rest = rest[start+size:]
		end := indexRun(rest, size)
		if end < 0 {
			break
		}
		spans = append(spans, rest[:end])
		rest = rest[end+size:]
	}
	return spans
}

// indexRun returns the index of the first run of exactly size backticks in text, or -1.
func indexRun(text string, size int) int {
	for i := 0; i < len(text); {
		if text[i] != '`' {
			i++
			continue
		}
		run := len(text[i:]) - len(strings.TrimLeft(text[i:], "`"))
		if run == size {
			return i
		}
		i += run
	}
	return -1
}

// shellComment matches a comment up to the end of the text.
var shellComment = regexp.MustCompile(`(^|\s)#.*$`)

// plainAssignment matches a NAME=value word without quotes, backticks, backslashes, dollars or parentheses.
var plainAssignment = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]*=[^\"'`\\\\$()]*$")

// shortFlags matches make short options that take no value, alone or bundled.
var shortFlags = regexp.MustCompile(`^-[BeiknpqrRsStw]+$`)

// digitsWord matches an unsigned decimal number argument such as a job count.
var digitsWord = regexp.MustCompile(`^[0-9]+$`)

// targetWord matches a word that can name a Makefile target.
var targetWord = regexp.MustCompile(`^[A-Za-z0-9_./%+-]+$`)

// redirect matches the start of a shell redirection, which ends the target words.
var redirect = regexp.MustCompile(`^(&>|\d*>|\d*<[^>]*$)`)

// commandTargets returns the target words of every understood make command in one code text.
func commandTargets(code string) []string {
	segments := splitCommands(shellComment.ReplaceAllString(code, ""))
	names := make([]string, 0, len(segments))
	for _, segment := range segments {
		segment = strings.TrimPrefix(strings.TrimLeft(segment, " \t"), "$ ")
		names = append(names, segmentTargets(strings.Fields(segment))...)
	}
	return names
}

// splitCommands splits one shell line on command separators, keeping >&, <& and &> redirections whole.
func splitCommands(s string) []string {
	var parts []string
	start, skip := 0, 0
	for i := range len(s) {
		if skip > 0 {
			skip--
			continue
		}
		width := separatorWidth(s, i)
		if width == 0 {
			continue
		}
		parts = append(parts, s[start:i])
		start = i + width
		skip = width - 1
	}
	return append(parts, s[start:])
}

// separatorWidth returns the byte length of a command separator at s[i], or 0 inside words and redirections.
func separatorWidth(s string, i int) int {
	if strings.HasPrefix(s[i:], "&&") || strings.HasPrefix(s[i:], "||") {
		return 2
	}
	if s[i] == ';' || s[i] == '|' {
		return 1
	}
	if s[i] == '&' && !redirectAmpersand(s, i) {
		return 1
	}
	return 0
}

// redirectAmpersand reports whether s[i] is the & of a >&, <& or &> redirection.
func redirectAmpersand(s string, i int) bool {
	before := i > 0 && (s[i-1] == '>' || s[i-1] == '<')
	after := i+1 < len(s) && s[i+1] == '>'
	return before || after
}

// segmentTargets returns the target words of one command, or nil when it is no make command or has an unknown word.
func segmentTargets(words []string) []string {
	words = makeArguments(words)
	names := make([]string, 0, len(words))
	consumeDigits := false
	for _, word := range words {
		var target, ok bool
		target, consumeDigits, ok = stepWord(word, consumeDigits)
		if !ok {
			return nil
		}
		if target {
			names = append(names, word)
		}
	}
	return names
}

// makeArguments returns the words after make up to a redirection, or nil when the command is not a complete make call.
func makeArguments(words []string) []string {
	if len(words) == 0 || strings.HasSuffix(words[len(words)-1], `\`) {
		return nil
	}
	start := slices.IndexFunc(words, func(word string) bool { return !plainAssignment.MatchString(word) })
	if start < 0 || words[start] != "make" {
		return nil
	}
	words = words[start+1:]
	if end := slices.IndexFunc(words, redirect.MatchString); end >= 0 {
		return words[:end]
	}
	return words
}

// stepWord classifies one make argument and reports whether the next word may be a separate job count.
func stepWord(word string, consumeDigits bool) (target, nextDigits, ok bool) {
	if consumeDigits && digitsWord.MatchString(word) {
		return false, false, true
	}
	if word == "-j" || word == "--jobs" {
		return false, true, true
	}
	target, ok = classifyWord(word)
	return target, false, ok
}

// classifyWord reports whether word is an understood make argument and whether it names a target.
func classifyWord(word string) (target, ok bool) {
	if strings.ContainsAny(word, "\"'`\\$()") {
		return false, false
	}
	if strings.HasPrefix(word, "-") {
		return false, isFlag(word)
	}
	if plainAssignment.MatchString(word) || isPlaceholder(word) {
		return false, true
	}
	if targetWord.MatchString(word) {
		return true, true
	}
	return false, false
}

// isFlag reports whether word is an allowed make option that consumes no following word.
func isFlag(word string) bool {
	if after, ok := strings.CutPrefix(word, "-j"); ok && after != "" {
		return digitsWord.MatchString(after)
	}
	return shortFlags.MatchString(word) || isLongFlag(word)
}

// isLongFlag reports whether word is an allowed valueless long make option or --jobs=N.
func isLongFlag(word string) bool {
	if after, ok := strings.CutPrefix(word, "--jobs="); ok {
		return digitsWord.MatchString(after)
	}
	return slices.Contains([]string{
		"--always-make",
		"--dry-run",
		"--environment-overrides",
		"--ignore-errors",
		"--just-print",
		"--keep-going",
		"--no-builtin-rules",
		"--no-builtin-variables",
		"--no-print-directory",
		"--print-directory",
		"--question",
		"--quiet",
		"--recon",
		"--silent",
		"--touch",
		"--warn-undefined-variables",
	}, word)
}

// isPlaceholder reports whether word holds a documentation placeholder mark or ellipsis.
func isPlaceholder(word string) bool {
	return strings.ContainsAny(word, "<>*{}") || strings.Contains(word, "...")
}
