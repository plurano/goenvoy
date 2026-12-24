// Command guiderefs checks upstream page names and read-only state-ledger guidance.
//
// It reads Markdown as plain text and compares every docs/upstream/ name with the tracked pages, wherever the name stands.
// tools/doc-links.mjs checks where links and HTML attributes lead.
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

// pageName matches the upstream folder and the page name after it, at the start of a line or after a character that cannot belong to a folder name.
// The second group holds the text that follows without a space or a closing mark, such as "{service}.md" or "</td".
var pageName = regexp.MustCompile(`(?i)(?:^|[^\dA-Za-z-])(docs/upstream/(?:<[\w-]+>|[\w./*-])*)([^\s)\]>"'\x60,;:!?#|\\&]*)`)

// checkReferences checks every upstream page named in body, and returns the number of names. The bare folder names no page.
func checkReferences(file, body string, pages map[string]bool, findings *[]finding) int {
	count := 0
	for lineNo, line := range strings.Split(body, "\n") {
		// Why: a reader sees an escape or a character reference as the character it stands for.
		for _, match := range pageName.FindAllStringSubmatch(html.UnescapeString(unescape(line)), -1) {
			ref := referenceName(match[1], match[2])
			if ref == upstreamDir {
				continue
			}
			count++
			if !validReference(ref, pages) {
				*findings = append(*findings, finding{file: file, line: lineNo + 1, what: fmt.Sprintf("reference to %.200s is not a tracked upstream page or exact placeholder", ref), fix: "use a tracked flat page, docs/upstream/<category>-<service>.md, or docs/upstream/*.md"})
			}
		}
	}
	return count
}

// referenceName returns the page name in name, with the text after it when that text continues the name.
func referenceName(name, after string) string {
	// Why: an HTML tag can stand directly behind a page name; the pattern reads it as a placeholder.
	if at := strings.Index(name, ".md<"); at >= 0 {
		name, after = name[:at+len(".md")], name[at+len(".md"):]+after
	}
	first, _ := utf8.DecodeRuneInString(after)
	if unicode.IsLetter(first) || unicode.IsDigit(first) || strings.ContainsRune("{$%+=@", first) || strings.Contains(strings.ToLower(after), ".md") {
		return name + after
	}
	// Why: a sentence end or an emphasis mark can follow the name.
	return strings.TrimRight(name, ".*_")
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
	paths := strings.FieldsFunc(line, func(r rune) bool { return strings.ContainsRune("` \t),;\"'<>]|", r) })
	for _, text := range paths {
		// Why: only the last folder name in a path can stand directly before the file name.
		at := strings.LastIndex(text, folder)
		if at < 0 {
			continue
		}
		name := strings.TrimRight(text[at+len(folder):], ".:)")
		if len(name) > len(".md") && strings.HasSuffix(name, ".md") && !strings.Contains(name, "/") {
			return true
		}
	}
	return false
}
