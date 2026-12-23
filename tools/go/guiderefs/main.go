// Command guiderefs checks upstream page names and read-only state-ledger guidance.
//
// It accepts an upstream page in two forms, and refuses any other form instead of guessing what Markdown makes of it:
//   - the destination of a link or definition, such as [label](../docs/upstream/foo.md#part)
//   - the path as its own word, with only punctuation or backticks around it
//
// The path may start with ../ steps or an https address. Escapes, character references, percent encoding,
// angle brackets, HTML attributes, a definition without a space after its colon, a link directly after a
// bracketed term and a colon, and text joined to the path are refused, also where Markdown would accept them.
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
	"strconv"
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

// readFile returns a file with LF line endings. It rejects symlinks, missing files, and files over the configured size bound.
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
	// Why: Markdown also ends a line at CRLF and at a bare CR.
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(data)), nil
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

// percentCode matches one percent-encoded byte and captures its hexadecimal digits.
var percentCode = regexp.MustCompile(`%([0-9A-Fa-f]{2})`)

// namesUpstream reports whether text names the upstream folder, also behind escapes, character references, percent encoding, or extra path steps.
func namesUpstream(text string) bool {
	decoded := percentCode.ReplaceAllStringFunc(html.UnescapeString(unescape(text)), func(code string) string {
		value, err := strconv.ParseUint(code[1:], 16, 8)
		if err != nil {
			return code
		}
		return string([]byte{byte(value)})
	})
	// Why: Clean drops a trailing slash, so the added letter keeps the bare folder recognizable.
	return strings.Contains(decoded, upstreamDir) || strings.Contains(path.Clean(decoded+"x"), upstreamDir)
}

// location matches the path of an upstream page: an optional web address or parent steps, the page or the bare folder, and an optional anchor.
const location = `(https://[\w./-]+/|(?:\.\./)+)?(docs/upstream/(?:[\w./<>*-]*\.md)?)(?:#[\w-]+)?`

// linkForm matches a word that starts a link destination. The destination must end with its page.
var linkForm = regexp.MustCompile(`^` + location + `(?:\)|$)`)

// proseForm matches a word outside a link destination, with nothing but punctuation and code marks around its page.
var proseForm = regexp.MustCompile(`^[(\["'*_|` + "`" + `]*` + location + `[)\]"'*_|.,:;!?` + "`" + `]*(?:\]\()?$`)

// closedLink matches text that ends the link destination it stands in, before it can open another link.
var closedLink = regexp.MustCompile(`^[^()\\]*\)`)

// linkEnd matches text that ends by opening a link. An odd number of backslashes before "](" makes it plain text.
var linkEnd = regexp.MustCompile(`(?:^|[^\\])(?:\\\\)*\]\($`)

// openAngle matches text whose last angled destination is still open. A backslash before ">" keeps it open.
var openAngle = regexp.MustCompile(`(?:^|\]\(|\]:)<(?:[^\\>]|\\.)*\\?$`)

// lineWord is a part of a line without spaces, with the mark described at nextOpener that stands before it.
type lineWord struct {
	text, opener string
}

// checkReferences checks every word that names the upstream folder, and returns the number of page references.
// Why: it accepts the forms above and refuses every other one, so it needs no Markdown parser to find where a path ends.
func checkReferences(file, body string, pages map[string]bool, findings *[]finding) int {
	count := 0
	opener := ""
	for lineNo, line := range strings.Split(body, "\n") {
		var words []lineWord
		words, opener = splitLine(line, opener)
		for _, word := range words {
			page, problem := checkWord(file, word, pages)
			if page {
				count++
			}
			if problem.what != "" {
				problem.line = lineNo + 1
				*findings = append(*findings, problem)
			}
		}
	}
	return count
}

// splitLine splits a line at spaces and link openings. It takes and returns the mark described at nextOpener,
// because a destination may start on the line after its opening. A blank line ends that search.
func splitLine(line, opener string) (words []lineWord, next string) {
	for _, rest := range strings.FieldsFunc(line, func(r rune) bool { return strings.ContainsRune(" \t", r) }) {
		if len(words) == 0 && strings.Trim(rest, ">") == "" {
			// Why: a quote mark may stand between a link and its destination on the next line.
			continue
		}
		for word := ""; rest != ""; opener = nextOpener(word, opener) {
			word, rest = cutWord(rest, opener)
			words = append(words, lineWord{text: word, opener: opener})
		}
	}
	if len(words) == 0 {
		return nil, ""
	}
	return words, opener
}

// cutWord splits text after its first link opening, so that a link destination starts its own word.
// Why: a link opening inside a destination belongs to that destination, so such text stays one word.
func cutWord(text, opener string) (word, rest string) {
	at := strings.Index(text, "](")
	if at < 0 || strings.Contains(text[:at], "]:") {
		return text, ""
	}
	if opener != "" && (opener != "](" || !closedLink.MatchString(text)) {
		return text, ""
	}
	return text[:at+len("](")], text[at+len("]("):]
}

// nextOpener returns the mark that makes the text after word a link destination, or "" outside a destination.
// The marks are "](" for a link, "]:" for a definition, and "<" for an angled destination that is still open.
func nextOpener(word, opener string) string {
	text := word
	switch opener {
	case "":
		// Why: outside a destination, "<" at the start of a word opens none.
		text = " " + word
	case "<":
		text = "<" + word
	}
	switch {
	case openAngle.MatchString(text):
		return "<"
	case linkEnd.MatchString(word):
		return "]("
	case strings.HasSuffix(word, "]:"):
		return "]:"
	}
	return ""
}

// checkWord reports whether word names an upstream page, and what is wrong with it.
func checkWord(file string, word lineWord, pages map[string]bool) (page bool, problem finding) {
	if !namesUpstream(word.text) {
		return false, finding{}
	}
	prefix, ref := splitWord(word)
	if ref == "" {
		return false, finding{file: file, what: fmt.Sprintf("unsupported form of an upstream reference: %.120s", word.text), fix: "write [label](../docs/upstream/<category>-<service>.md) with no [term]: before it, or the plain path between spaces or backticks"}
	}
	page = ref != upstreamDir
	if page && !validReference(ref, pages) {
		return page, finding{file: file, what: "reference to " + ref + " is not a tracked upstream page or exact placeholder", fix: "use a tracked flat page, docs/upstream/<category>-<service>.md, or docs/upstream/*.md"}
	}
	// Why: a plain path outside a link names a page from the repository root, and a web address names no local file.
	local := !strings.HasPrefix(prefix, "https://") && (word.opener != "" || prefix != "")
	if local && path.Join(path.Dir(file), prefix+ref) != path.Clean(ref) {
		return page, finding{file: file, what: "relative Markdown link " + prefix + ref + " resolves to a different page", fix: "correct the relative path so it resolves to " + ref}
	}
	return page, finding{}
}

// splitWord returns the address or parent steps before the upstream path in word, and the path.
// The path is "" when the word has an unsupported form.
func splitWord(word lineWord) (prefix, ref string) {
	form := proseForm
	switch word.opener {
	case "":
	case "<":
		// Why: an angled destination may hold spaces, so this word can be only a part of it.
		return "", ""
	default:
		form = linkForm
	}
	match := form.FindStringSubmatch(word.text)
	if match == nil || namesUpstream(word.text[len(match[0]):]) {
		return "", ""
	}
	return match[1], match[2]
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
