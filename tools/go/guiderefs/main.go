// Command guiderefs checks upstream page names and read-only state-ledger guidance.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds the tracked-file listing.
const gitTimeout = 30 * time.Second

// maxFiles bounds tracked inputs for one run.
const maxFiles = 20000

// maxFileBytes bounds each Markdown file read.
const maxFileBytes = 4 << 20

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
	contents := make(map[string]string, len(scanned))
	for _, file := range scanned {
		body, err := readFile(root, file)
		if err != nil {
			return err
		}
		contents[file] = body
	}
	refs := 0
	for _, file := range scanned {
		refs += checkReferences(file, contents[file], pages, &findings)
	}
	checkReadonly(files, contents, &findings)
	for _, finding := range findings {
		if _, err := fmt.Fprintf(out, "%s:%d: %s; %s\n", finding.file, finding.line, finding.what, finding.fix); err != nil {
			return fmt.Errorf("write report: %w", err)
		}
	}
	if len(findings) > 0 {
		return fmt.Errorf("%d finding(s)", len(findings))
	}
	if _, err := fmt.Fprintf(out, "guiderefs: %d file(s), %d upstream page(s), %d reference(s) checked\n", len(scanned), len(pages), refs); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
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
		if !strings.HasPrefix(file, "docs/upstream/") || !strings.HasSuffix(file, ".md") {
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
		if strings.HasSuffix(file, ".md") || strings.HasSuffix(file, ".mdc") {
			selected = append(selected, file)
		}
	}
	return selected
}

// readFile rejects symlinks, missing files, and files over the configured size bound.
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
	return string(data), nil
}

// finding describes one file-and-line diagnostic.
type finding struct {
	file, what, fix string
	line            int
}

// checkReferences checks each line for upstream page tokens and relative Markdown links.
func checkReferences(file, body string, pages map[string]bool, findings *[]finding) int {
	count := 0
	wrapped := false
	texts, markups := decodeLines(strings.Split(body, "\n"))
	for lineNo, markup := range markups {
		// Why: a line starts at most one destination outside `](`, so it is located once and not again for each page.
		dest := definitionDest(markup)
		if wrapped {
			dest = continuation.FindStringIndex(markup)[1]
		}
		count += checkReferenceLine(file, texts[lineNo], markup, lineNo+1, dest, pages, findings)
		wrapped = destinationWraps(markup, dest)
	}
	return count
}

// escaped matches a backslash escape and captures the character it stands for.
var escaped = regexp.MustCompile("\\\\([!-/:-@\\[-`{-~])")

// unescape decodes the backslash escapes in text.
func unescape(text string) string {
	return escaped.ReplaceAllString(text, "$1")
}

// block matches a line that starts a new Markdown block, or ends one: a blank line, list item, heading, fence, table row or rule.
var block = regexp.MustCompile("^[ \t>]*(?:\r?$|[-*+][ \t]|[0-9]{1,9}[.)][ \t]|#{1,6}[ \t]|```|~~~|\\||[-=*_]{3,}[ \t\r]*$)")

// heading matches a line that is a whole block of its own.
var heading = regexp.MustCompile(`^[ \t>]*#{1,6}[ \t]`)

// startsBlock reports whether line belongs to another Markdown block than the line previous before it.
func startsBlock(previous, line string) bool {
	quoted := func(text string) bool { return strings.HasPrefix(strings.TrimLeft(text, " \t"), ">") }
	return block.MatchString(line) || heading.MatchString(previous) || (quoted(line) && !quoted(previous))
}

// decodeLines decodes each line into its text and its markup, as decodeBlock does.
// Why: a code span may cross a line ending but not the end of its block.
func decodeLines(lines []string) (texts, markups []string) {
	for start := 0; start < len(lines); {
		end := start + 1
		for end < len(lines) && !startsBlock(lines[end-1], lines[end]) {
			end++
		}
		text, markup := decodeBlock(strings.Join(lines[start:end], "\n"))
		texts = append(texts, strings.Split(text, "\n")...)
		markups = append(markups, strings.Split(markup, "\n")...)
		start = end
	}
	return texts, markups
}

// backticks matches one run of backticks.
var backticks = regexp.MustCompile("`+")

// target matches a whole link target up to its closing parenthesis or title. A plain one may hold one level of parentheses.
var target = regexp.MustCompile("\\]\\([ \t]*(?:\r?\n[ \t>]*)?(?:<(?:\\\\.|[^<>\n\\\\])*>|(?:\\\\.|\\([^ \t\r\n()]*\\)|[^ \t\r\n()\\\\])*)(?:\\)|[ \t\r\n]+[\"'()])")

// special matches a backslash escape, one run of backticks, or a whole link target.
var special = regexp.MustCompile(escaped.String() + "|" + backticks.String() + "|" + target.String())

// decodeBlock returns the text of a Markdown block with its backslash escapes decoded, and its markup.
// The markup has the same length, and masks every character that only looks like a delimiter.
func decodeBlock(source string) (decoded, delimiters string) {
	runs := map[int][]int{}
	for _, run := range backticks.FindAllStringIndex(source, -1) {
		runs[run[1]-run[0]] = append(runs[run[1]-run[0]], run[0])
	}
	var text, markup strings.Builder
	for at := 0; at < len(source); {
		next := special.FindStringIndex(source[at:])
		if next == nil {
			next = []int{len(source) - at, len(source) - at}
		}
		plain, token := source[at:at+next[0]], source[at+next[0]:at+next[1]]
		at += next[1]
		text.WriteString(plain)
		markup.WriteString(plain)
		// Why: a link that starts outside a code span is read before any span inside its target, so a backtick there is literal.
		if strings.Trim(token, "`") != "" {
			text.WriteString(unescape(token))
			markup.WriteString(strings.ReplaceAll(escaped.ReplaceAllStringFunc(token, maskEscape), "`", "x"))
			continue
		}
		// Why: a run closes only a code span opened by a run of the same length, and a backslash inside a span is literal.
		size := len(token)
		for len(runs[size]) > 0 && runs[size][0] < at {
			runs[size] = runs[size][1:]
		}
		if len(runs[size]) == 0 {
			text.WriteString(token)
			markup.WriteString(strings.Repeat("x", size))
			continue
		}
		end := runs[size][0] + size
		text.WriteString(token + source[at:end])
		markup.WriteString(token + source[at:end])
		at = end
	}
	return text.String(), markup.String()
}

// maskEscape replaces a backslash escape with one letter, so that only real delimiters are left.
// An escaped `?` or `#` still ends the path of a URL, so both stay.
func maskEscape(escape string) string {
	if char := escape[1:]; char == "?" || char == "#" {
		return char
	}
	return "x"
}

// checkReferenceLine checks all upstream page tokens and links on one line.
// The strings text and markup are the line with its backslash escapes decoded and masked, so they share every offset.
// The offset dest is where a definition or a link wrapped from the line before expects its destination, or -1.
func checkReferenceLine(file, text, markup string, lineNo, dest int, pages map[string]bool, findings *[]finding) int {
	count := 0
	for start := 0; start < len(text); {
		rel := strings.Index(text[start:], upstreamDir)
		if rel < 0 {
			break
		}
		begin := start + rel
		// Why: resuming after the whole token, and reading prefixes only back to the last one, scans a line once.
		previous := start
		left := linkStart(markup[:begin], previous, dest)
		linked := -1
		if left >= 0 {
			linked = destinationLength(markup[left:], angledAt(markup, left)) - (begin - left)
		}
		ref, size := pageRef(text[begin:], markup[begin:], linked)
		start = begin + size
		if ref == "" {
			continue
		}
		count++
		if !validReference(ref, pages) {
			*findings = append(*findings, finding{file, "reference to " + ref + " is not a tracked upstream page or exact placeholder", "use a tracked flat page, docs/upstream/<category>-<service>.md, or docs/upstream/*.md", lineNo})
		}
		if prefix := relativePrefix(text[:begin], left, previous); prefix != "" && path.Join(path.Dir(file), prefix+ref) != path.Clean(ref) {
			*findings = append(*findings, finding{file, "relative Markdown link " + strings.TrimPrefix(prefix, "./") + ref + " resolves to a different page", "correct the relative path so it resolves to " + ref, lineNo})
		}
	}
	return count
}

// pageRef returns the page named by the token at the start of text and the token's full length.
// The page is "" when the token names no Markdown file. The strings text and markup are as in checkReferenceLine.
// The length linked is what is left of the link destination around the token, or -1 in prose.
func pageRef(text, markup string, linked int) (string, int) {
	// Why: a link opens exactly the path it names, so nothing in it is punctuation around the page.
	size, end := linked, linked
	if linked < 0 {
		size = tokenLength(text)
		// Why: a sentence dot, emphasis mark, or closing angle bracket after the name is not part of it, unless it is escaped.
		end = len(strings.TrimRight(markup[:size], "._-/>*"))
	}
	name := text[:end]
	if !strings.Contains(name, ".md") {
		return "", size
	}
	return name, size
}

// tokenLength returns the length of the page token at the start of prose.
func tokenLength(text string) int {
	for i, r := range text {
		// Why: a tag may follow the name directly, while a placeholder keeps its angle brackets before the suffix.
		tag := (r == '<' || r == '>') && (strings.HasSuffix(text[:i], ".md") || strings.HasPrefix(text[i:], "</"))
		if tag || (!unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("._-/<>*", r)) {
			return i
		}
	}
	return len(text)
}

// validReference accepts tracked flat pages and the two documented reference forms.
func validReference(ref string, pages map[string]bool) bool {
	return (pages[ref] && path.Dir(ref) == "docs/upstream") || ref == "docs/upstream/<category>-<service>.md" || ref == "docs/upstream/*.md"
}

// relativePrefix returns the path before a page token when that path must resolve from the source file.
// It reads back no further than from, and returns "" for a URL, an absolute path, and a repository path outside a link.
// The offset left is where the link destination around the page starts, or -1 outside a link.
func relativePrefix(before string, left, from int) string {
	linked := left >= 0
	if !linked {
		left = from + strings.LastIndexAny(before[from:], " \t\r\"'`(<>[]|=,;") + 1
	}
	prefix := before[left:]
	if strings.Contains(prefix, "://") || path.IsAbs(prefix) {
		return ""
	}
	dotted := strings.HasPrefix(prefix, "./") || strings.HasPrefix(prefix, "../") || strings.Contains(prefix, "/../")
	if !dotted && !linked {
		return ""
	}
	return "./" + prefix
}

// linkStart returns the offset of the link destination that is still open at the end of before, or -1.
// It reads back no further than from. The offset dest is where the line expects a destination outside `](`, or -1.
func linkStart(before string, from, dest int) int {
	start := dest
	if open := strings.LastIndex(before[from:], "]("); open >= 0 {
		start = len(before) - len(strings.TrimLeft(before[from+open+len("]("):], " \t"))
		if strings.HasPrefix(before[start:], "<") {
			start++
		}
	}
	if start < from || start > len(before) {
		return -1
	}
	if destinationLength(before[start:], angledAt(before, start)) < len(before)-start {
		return -1
	}
	return start
}

// angledAt reports whether the link destination at offset start of line is written in angle brackets.
func angledAt(line string, start int) bool {
	return start > 0 && line[start-1] == '<'
}

// destinationLength returns how much of text, read from the start of a link destination, still belongs to its path.
// An angled destination may hold spaces. A plain one ends at a space or at a parenthesis it did not open.
// A backtick ends a plain one too, because a code span takes precedence over a link.
func destinationLength(text string, angled bool) int {
	ends := " \t\r`?#"
	if angled {
		ends = "<>?#"
	}
	depth := 0
	for i, r := range text {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		}
		if (depth < 0 && !angled) || strings.ContainsRune(ends, r) {
			return i
		}
	}
	return len(text)
}

// continuation matches everything before a destination that starts on the line after its link.
var continuation = regexp.MustCompile(`^[ \t>]*<?`)

// destinationWraps reports whether a line ends where a link still expects its destination.
func destinationWraps(line string, dest int) bool {
	line = strings.TrimRight(line, " \t\r")
	return strings.HasSuffix(line, "](") || (dest >= len(line) && strings.HasSuffix(line, "]:"))
}

// definition matches everything before the destination of a link reference definition, also inside a block quote or list item.
// A label holds no bare bracket, and a footnote definition holds text, not a link destination.
var definition = regexp.MustCompile(`^(?:[ \t>]|[-*+][ \t]|[0-9]{1,9}[.)][ \t])*\[[^\]\[^][^\]\[]*\]:[ \t]*<?`)

// definitionDest returns the offset where a line's reference definition expects its destination, or -1.
func definitionDest(line string) int {
	if loc := definition.FindStringIndex(line); loc != nil {
		return loc[1]
	}
	return -1
}

// checkReadonly requires tracked readonly guidance to hand off a direct private-state Markdown ledger.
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

// hasDirectLedgerPath reports whether any path on a line names a Markdown file directly under .workingdir.
func hasDirectLedgerPath(line string) bool {
	const folder = ".workingdir/"
	for start := 0; start < len(line); {
		rel := strings.Index(line[start:], folder)
		if rel < 0 {
			return false
		}
		begin := start + rel + len(folder)
		tail := line[begin:]
		if end := strings.IndexAny(tail, "` \t),;\"'<>]|"); end >= 0 {
			tail = tail[:end]
		}
		tail = strings.TrimRight(tail, ".:)")
		if len(tail) > len(".md") && strings.HasSuffix(tail, ".md") && !strings.Contains(tail, "/") {
			return true
		}
		start = begin
	}
	return false
}
