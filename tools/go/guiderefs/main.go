// Command guiderefs checks upstream page names and read-only state-ledger guidance.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// gitTimeout bounds the tracked-file listing.
const gitTimeout = 30 * time.Second

// maxFiles bounds tracked inputs for one run.
const maxFiles = 20000

// maxFileBytes bounds each Markdown file read.
const maxFileBytes = 4 << 20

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
	for lineNo, line := range strings.Split(body, "\n") {
		count += checkReferenceLine(file, line, lineNo+1, pages, findings)
	}
	return count
}

// checkReferenceLine checks all upstream page tokens and links on one line.
func checkReferenceLine(file, line string, lineNo int, pages map[string]bool, findings *[]finding) int {
	links := markdownLinks(line)
	linkIndex := 0
	count := 0
	for start := 0; start < len(line); {
		rel := strings.Index(line[start:], "docs/upstream/")
		if rel < 0 {
			break
		}
		begin := start + rel
		token, end := pageToken(line, begin)
		if token == "" {
			start = begin + len("docs/upstream/")
			continue
		}
		count++
		if !validReference(token, pages) {
			*findings = append(*findings, finding{file, "reference to " + token + " is not a tracked upstream page or exact placeholder", "use a tracked flat page, docs/upstream/<category>-<service>.md, or docs/upstream/*.md", lineNo})
		}
		if target, ok := linkAt(links, &linkIndex, begin); ok && !linkTargetValid(file, target, token) {
			*findings = append(*findings, finding{file, "relative Markdown link " + target + " resolves to a different page", "correct the relative path so it resolves to " + token, lineNo})
		}
		start = end
	}
	return count
}

// pageToken returns a page token through its first .md suffix and its ending offset.
func pageToken(line string, start int) (string, int) {
	rel := strings.Index(line[start:], ".md")
	if rel < 0 || strings.ContainsAny(line[start:start+rel], " \t\r") {
		return "", start
	}
	end := start + rel + len(".md")
	return line[start:end], end
}

// validReference accepts tracked flat pages and the two documented reference forms.
func validReference(token string, pages map[string]bool) bool {
	return (pages[token] && path.Dir(token) == "docs/upstream") || token == "docs/upstream/<category>-<service>.md" || token == "docs/upstream/*.md"
}

// markdownLinks returns link target spans in source order.
func markdownLinks(line string) []markdownLink {
	var links []markdownLink
	for start := 0; start < len(line); {
		rel := strings.Index(line[start:], "](")
		if rel < 0 {
			return links
		}
		targetStart := start + rel + 2
		targetLen := strings.IndexByte(line[targetStart:], ')')
		if targetLen < 0 {
			return links
		}
		targetEnd := targetStart + targetLen
		links = append(links, markdownLink{start: targetStart, end: targetEnd, target: strings.TrimSpace(line[targetStart:targetEnd])})
		start = targetEnd + 1
	}
	return links
}

// markdownLink stores a link target's byte span and text.
type markdownLink struct {
	start, end int
	target     string
}

// linkAt returns the target containing position and advances past earlier target spans.
func linkAt(links []markdownLink, index *int, position int) (string, bool) {
	for *index < len(links) && links[*index].end <= position {
		*index++
	}
	if *index < len(links) && links[*index].start <= position {
		return links[*index].target, true
	}
	return "", false
}

// linkTargetValid accepts URLs and checks relative targets against their source file.
func linkTargetValid(source, target, token string) bool {
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "" {
		return true
	}
	targetPath := strings.SplitN(target, "#", 2)[0]
	if path.IsAbs(targetPath) {
		return true
	}
	resolved := path.Clean(path.Join(path.Dir(source), targetPath))
	return resolved == token
}

// checkReadonly requires tracked readonly guidance to hand off a direct private-state Markdown ledger.
func checkReadonly(files []string, contents map[string]string, findings *[]finding) {
	found := false
	for _, file := range files {
		if path.Base(file) != "AGENTS.readonly.md" {
			continue
		}
		found = true
		for lineNo, line := range strings.Split(contents[file], "\n") {
			if !hasDirectLedgerPath(line) {
				continue
			}
			if !strings.Contains(line, "Read-only session ->") {
				*findings = append(*findings, finding{file: file, line: lineNo + 1, what: "private-state ledger duty lacks a read-only handoff", fix: "add `Read-only session ->` with the same-line return instruction"})
			}
		}
	}
	if !found {
		*findings = append(*findings, finding{file: "AGENTS.readonly.md", line: 1, what: "no tracked AGENTS.readonly.md", fix: "track the read-only agent guide"})
	}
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
		if end := strings.IndexAny(tail, "` \t),;"); end >= 0 {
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
