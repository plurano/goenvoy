package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// runCase describes one checker run and its expected error and output.
type runCase struct {
	name      string
	tracked   map[string]string
	untracked map[string]string
	args      []string
	wantErr   string
	wantOut   []string
}

// TestRun checks valid references, bad references, page names, readonly guidance, and refusals.
func TestRun(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "clean_tree", tracked: cleanFiles(), wantOut: []string{"guiderefs: 2 file(s), 1 upstream page(s), 0 reference(s) checked"}},
		{name: "flat_placeholder", tracked: withDoc("docs/upstream/<category>-<service>.md"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "exact_glob", tracked: withDoc("docs/upstream/*.md"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "short_placeholder", tracked: withDoc("docs/upstream/<service>.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/<service>.md"}},
		{name: "nested_placeholder", tracked: withDoc("docs/upstream/<category>/<service>.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/<category>/<service>.md"}},
		{name: "missing_page_name", tracked: withDoc("docs/upstream/nope.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md"}},
		{name: "second_bad_token", tracked: withDoc("docs/upstream/foo.md and docs/upstream/arr-bar.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/arr-bar.md"}},
		{name: "nested_page", tracked: map[string]string{"go.mod": "module x\n", "docs/upstream/a-b/page.md": "page\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "1 finding(s)", wantOut: []string{"docs/upstream/a-b/page.md:1: upstream page is nested"}},
		{name: "nested_page_reference", tracked: map[string]string{"go.mod": "module x\n", "docs/upstream/a-b/page.md": "page\n", "AGENTS.readonly.md": "guide\n", "README.md": "docs/upstream/a-b/page.md\n"}, wantErr: "2 finding(s)", wantOut: []string{"docs/upstream/a-b/page.md:1: upstream page is nested", "README.md:1: reference to docs/upstream/a-b/page.md"}},
		{name: "page_without_module", tracked: map[string]string{"docs/upstream/no-module.md": "page\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "1 finding(s)", wantOut: []string{"docs/upstream/no-module.md:1: upstream page has no matching tracked go.mod directory"}},
		{name: "https_good_and_bad_page", tracked: withDoc("](https://example.test/docs/upstream/foo.md) and https://example.test/docs/upstream/nope.md", "docs/upstream/foo.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md"}},
		{name: "readonly_without_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_with_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> report it.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_evidence_path", tracked: readonlyFiles("- append to `.workingdir/evidence/STATE.md` same turn.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_evidence_then_ledger", tracked: readonlyFiles("- `.workingdir/evidence/STATE.md` then `.workingdir/STATE.md` same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "bad_mdc_reference", tracked: withMDC("docs/upstream/nope.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/nope.md"}},
		{name: "agents_only_duty", tracked: agentsDutyFiles(), wantOut: []string{", 0 reference(s) checked"}},
		{name: "changelog_ignored", tracked: changelogFiles(), wantOut: []string{", 0 reference(s) checked"}},
		{name: "untracked_ignored", tracked: cleanFiles(), untracked: map[string]string{"untracked.md": "docs/upstream/nope.md\n"}, wantOut: []string{", 0 reference(s) checked"}},
		{name: "no_pages", tracked: map[string]string{"README.md": "plain\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "no tracked docs/upstream pages"},
		{name: "no_readonly", tracked: map[string]string{"foo/go.mod": "module x\n", "docs/upstream/foo.md": "page\n"}, wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: no tracked AGENTS.readonly.md"}},
		{name: "bad_args", args: []string{"-root"}, wantErr: "usage: guiderefs -root DIR"},
		{name: "not_a_repository", args: []string{"-root", filepath.Join(t.TempDir(), "missing")}, wantErr: "list tracked files in"},
	})
}

// TestRunPageText checks where a page name in plain text starts and ends.
func TestRunPageText(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "sentence_and_emphasis", tracked: withDoc(`See **docs/upstream/foo.md**, _docs/upstream/foo.md_ and docs/upstream/foo.md.`), wantOut: []string{", 3 reference(s) checked"}},
		{name: "page_beside_marks", tracked: withDoc(`(docs/upstream/foo.md) "docs/upstream/foo.md" docs/upstream/foo.md#part|docs/upstream/foo.md`), wantOut: []string{", 4 reference(s) checked"}},
		{name: "bare_folder", tracked: withDoc(`Pages live in docs/upstream/.`), wantOut: []string{", 0 reference(s) checked"}},
		{name: "other_folder", tracked: withDoc(`mydocs/upstream/nope.md`), wantOut: []string{", 0 reference(s) checked"}},
		{name: "prose_in_folder", tracked: withMDC("Read docs/upstream/foo.md first.\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_without_suffix", tracked: withDoc(`docs/upstream/foo`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo is not"}},
		{name: "longer_suffix", tracked: withDoc(`docs/upstream/foo.md.bak`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md.bak is not"}},
		{name: "longer_name", tracked: withDoc(`docs/upstream/foo.md-bar.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md-bar.md is not"}},
		{name: "letter_case", tracked: withDoc(`docs/Upstream/foo.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/Upstream/foo.md is not"}},
		{name: "step_in_path", tracked: withDoc(`docs/upstream/../upstream/foo.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/../upstream/foo.md is not"}},
		{name: "glob_with_more_text", tracked: withDoc(`docs/upstream/arr-*.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/arr-*.md is not"}},
		{name: "brace_name", tracked: withDoc(`docs/upstream/{service}.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/{service}.md is not"}},
		{name: "dollar_name", tracked: withDoc(`docs/upstream/${slug}.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/${slug}.md is not"}},
		{name: "accented_name", tracked: withDoc(`docs/upstream/é.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/é.md is not"}},
		{name: "accented_suffix", tracked: withDoc(`docs/upstream/foo.mdé`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.mdé is not"}},
		{name: "second_line", tracked: withDoc("docs/upstream/foo.md\r\ndocs/upstream/nope.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: reference to docs/upstream/nope.md is not"}},
	})
}

// TestRunMarkedPageText checks page names beside typographic marks, HTML tags, escapes, and character references.
func TestRunMarkedPageText(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "struck", tracked: withDoc(`~~docs/upstream/foo.md~~`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "code_tag", tracked: withDoc(`<code>docs/upstream/foo.md</code>`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "table_cell", tracked: withDoc(`<td>docs/upstream/foo.md</td>`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "line_break_tag", tracked: withDoc(`docs/upstream/foo.md<br>next`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "curly_quotes", tracked: withDoc(`“docs/upstream/foo.md”`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "dash", tracked: withDoc(`docs/upstream/foo.md—the page`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "possessive", tracked: withDoc(`docs/upstream/foo.md’s table`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "ellipsis", tracked: withDoc(`docs/upstream/foo.md…`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "braces", tracked: withDoc(`{docs/upstream/foo.md}`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "placeholder_in_tag", tracked: withDoc(`<b>docs/upstream/<category>-<service>.md</b>`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_dot", tracked: withDoc(`docs/upstream/foo\.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "folder_in_quotes", tracked: withDoc(`“docs/upstream/”`), wantOut: []string{", 0 reference(s) checked"}},
		{name: "escaped_underscore_after_page", tracked: withDoc(`docs/upstream/foo.md\_`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md_ is not"}},
		{name: "escaped_underscore_then_stop", tracked: withDoc(`docs/upstream/foo.md\_.`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md_. is not"}},
		{name: "escaped_dot_after_page", tracked: withDoc(`docs/upstream/foo.md\.`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md. is not"}},
		{name: "escaped_star_after_page", tracked: withDoc(`docs/upstream/foo.md\*`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md* is not"}},
		{name: "escaped_tilde_after_page", tracked: withDoc(`docs/upstream/foo.md\~`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md~ is not"}},
		{name: "escaped_hyphen_after_page", tracked: withDoc(`docs/upstream/foo.md\-`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md- is not"}},
		{name: "escaped_text_in_code_span", tracked: withDoc("`docs\\/upstream\\/.*\\.md`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/.*.md is not"}},
		{name: "escaped_backslash_after_page", tracked: withDoc(`docs/upstream/foo.md\\ next`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_brackets_around_page", tracked: withDoc(`\[docs/upstream/foo.md\]`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_hyphen_in_placeholder", tracked: withDoc(`docs/upstream/<category>\-<service>.md.`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_mark_in_later_word", tracked: withDoc(`**docs/upstream/foo.md** and x.md\.`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "word_joiner_in_page", tracked: withDoc("docs/upstream/f\u2060oo.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/f\u2060oo.md is not"}},
		{name: "word_joiner_after_page", tracked: withDoc("docs/upstream/foo.md\u2060."), wantOut: []string{", 1 reference(s) checked"}},
		{name: "nul_in_page", tracked: withDoc("docs/upstream/f\x00oo.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/f\uFFFDoo.md is not"}},
		{name: "nul_after_page", tracked: withDoc("docs/upstream/foo.md\x00"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_marks_twice_in_name", tracked: withDoc(`docs/upstream/foo.md\_x.md\_`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md_x.md_ is not"}},
		{name: "escaped_marks_twice_in_line", tracked: withDoc(`docs/upstream/foo.md\_ docs/upstream/foo.md\*`), wantErr: "2 finding(s)"},
		{name: "escaped_backslash_before_mark", tracked: withDoc(`docs/upstream/foo.md\\_`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_longer_name", tracked: withDoc(`docs/upstream/foo.md\_old.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md_old.md is not"}},
		{name: "entity_longer_name", tracked: withDoc(`docs/upstream/foo.md&#95;old.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md_old.md is not"}},
		{name: "entity_slash", tracked: withDoc(`docs&#47;upstream/nope.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md is not"}},
		{name: "escaped_slash", tracked: withDoc(`docs\/upstream/nope.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md is not"}},
		{name: "tag_in_name", tracked: withDoc(`docs/upstream/foo.md<br>.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md<br>.md is not"}},
		{name: "tilde_name", tracked: withDoc(`docs/upstream/foo.md~old.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md~old.md is not"}},
		{name: "percent_name", tracked: withDoc(`docs/upstream/foo.md%20old`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md%20old is not"}},
		{name: "struck_wrong_name", tracked: withDoc(`~~docs/upstream/nope.md~~`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md is not"}},
		{name: "tagged_wrong_name", tracked: withDoc(`<td>docs/upstream/nope.md</td>`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md is not"}},
		{name: "brace_in_quotes", tracked: withDoc(`“docs/upstream/{service}”`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/{service}” is not"}},
		{name: "upper_case_suffix", tracked: withFile("docs/B.MD", "docs/upstream/nope.md\n"), wantErr: "1 finding(s)", wantOut: []string{"docs/B.MD:1: reference to docs/upstream/nope.md is not"}},
		{name: "long_suffix", tracked: withFile("docs/b.markdown", "docs/upstream/nope.md\n"), wantErr: "1 finding(s)", wantOut: []string{"docs/b.markdown:1: reference to docs/upstream/nope.md is not"}},
	})
}

// TestRunGluedPageText covers names, tags and marks with no space between them.
func TestRunGluedPageText(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "symbol_name", tracked: withDoc(`docs/upstream/🎉.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/🎉.md is not"}},
		{name: "mark_before_name", tracked: withDoc(`docs/upstream/!nope.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/!nope.md is not"}},
		{name: "colon_before_name", tracked: withDoc(`docs/upstream/:service.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/:service.md is not"}},
		{name: "folder_before_other_file", tracked: withDoc(`docs/upstream/, docs/upstream/—README.md and docs/upstream/:docs/upstream/foo.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "wrong_after_break_tag", tracked: withDoc(`docs/upstream/foo.md<br>docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_break_tag", tracked: withDoc(`docs/upstream/foo.md<br>docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_cell_tag", tracked: withDoc(`docs/upstream/foo.md<td>docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_cell_tag", tracked: withDoc(`docs/upstream/foo.md<td>docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_end_tag", tracked: withDoc(`docs/upstream/foo.md</td><td>docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_end_tag", tracked: withDoc(`docs/upstream/foo.md</td><td>docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_dash", tracked: withDoc(`docs/upstream/foo.md—docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_dash", tracked: withDoc(`docs/upstream/foo.md—docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_ellipsis", tracked: withDoc(`docs/upstream/foo.md…docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_ellipsis", tracked: withDoc(`docs/upstream/foo.md…docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_slash_in_quotes", tracked: withDoc(`docs/upstream/foo.md”/“docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_slash_in_quotes", tracked: withDoc(`docs/upstream/foo.md”/“docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_comma", tracked: withDoc(`docs/upstream/foo.md,docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_comma", tracked: withDoc(`docs/upstream/foo.md,docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_comma_and_address", tracked: withDoc(`docs/upstream/foo.md,https://example.test/docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_comma_and_address", tracked: withDoc(`docs/upstream/foo.md,https://example.test/docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_tag_and_steps", tracked: withDoc(`docs/upstream/foo.md<br>../docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_tag_and_steps", tracked: withDoc(`docs/upstream/foo.md<br>../docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_strong_and_slash", tracked: withDoc(`docs/upstream/foo.md**/**docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_strong_and_slash", tracked: withDoc(`docs/upstream/foo.md**/**docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "wrong_after_arrow", tracked: withDoc(`docs/upstream/foo.md→docs/upstream/nope`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope is not"}},
		{name: "good_after_arrow", tracked: withDoc(`docs/upstream/foo.md→docs/upstream/<category>-<service>.md`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "other_file_after_tag", tracked: withDoc(`docs/upstream/foo.md<br>README.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "other_file_after_dash", tracked: withDoc(`docs/upstream/foo.md—see README.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_as_folder", tracked: withDoc(`docs/upstream/foo.md/docs/upstream/foo.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md/docs/upstream/foo.md is not"}},
		{name: "placeholder_without_suffix", tracked: withDoc(`docs/upstream/<service>`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/<service> is not"}},
		{name: "placeholder_after_page", tracked: withDoc(`docs/upstream/foo.md-<service>.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md-<service>.md is not"}},
		{name: "glob_of_other_files", tracked: withDoc(`docs/upstream/*.txt`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/*.txt is not"}},
		{name: "glob_with_name", tracked: withDoc(`docs/upstream/*foo`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/*foo is not"}},
		{name: "folder_before_tag", tracked: withDoc(`docs/upstream/<br>next, <td>docs/upstream/</td> and **docs/upstream/**`), wantOut: []string{", 0 reference(s) checked"}},
		{name: "square_brackets", tracked: withDoc(`docs/upstream/[service].md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/[service is not"}},
		{name: "round_brackets", tracked: withDoc(`docs/upstream/(service).md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/(service is not"}},
		{name: "placeholder_glued_to_page", tracked: withDoc(`docs/upstream/foo.md<category>-<service>.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md<category>-<service>.md is not"}},
		{name: "text_after_struck", tracked: withDoc(`~~docs/upstream/foo.md~~next`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "folder_letter_case", tracked: withDoc(`Pages live in docs/Upstream/ here`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/Upstream/ is not"}},
	})
}

// TestRunLedgerForms checks quoted and escaped ledger paths, and the text after the read-only marker.
func TestRunLedgerForms(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "readonly_strong", tracked: readonlyFiles("- append to **.workingdir/STATE.md** same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_emphasis", tracked: readonlyFiles("- append to _.workingdir/STATE.md_ same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_exclamation", tracked: readonlyFiles("- append to .workingdir/STATE.md! same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_dash", tracked: readonlyFiles("- append to .workingdir/STATE.md—append same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_curly", tracked: readonlyFiles("- append to “.workingdir/STATE.md” same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_second", tracked: readonlyFiles("- append to .workingdir/evidence/a.md—.workingdir/STATE.md same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_other_suffix", tracked: readonlyFiles("- read .workingdir/STATE.md.bak first.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_linked_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> [report it](#reporting).\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_empty_link_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> [](report.md).\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_empty_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session ->\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_punctuation_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> ``. Next rule.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_double_quoted", tracked: readonlyFiles("- append to \".workingdir/STATE.md\" same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_single_quoted", tracked: readonlyFiles("- append to '.workingdir/STATE.md' same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_quoted_evidence", tracked: readonlyFiles("- append to \".workingdir/evidence/STATE.md\" same turn.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_escaped_ledger", tracked: readonlyFiles("- append to .workingdir\\/STATE.md same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_word_joiner_after_ledger", tracked: readonlyFiles("- append to **.workingdir/STATE.md**\u2060 same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_nul_after_ledger", tracked: readonlyFiles("- append to **.workingdir/STATE.md**\x00 same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_escaped_quotes", tracked: readonlyFiles("- append to \\\".workingdir/STATE\\.md\\\" same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_escaped_evidence", tracked: readonlyFiles("- append to .workingdir\\/evidence\\/STATE.md same turn.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_escaped_handoff", tracked: readonlyFiles("- append to .workingdir\\/STATE.md same turn. Read-only session -\\> report it.\n"), wantOut: []string{", 0 reference(s) checked"}},
	})
}

// TestRunReportBound checks that one bad file cannot flood the report.
func TestRunReportBound(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	dir := repo(t, withDoc(strings.Repeat("docs/upstream/nope.md ", 5000)), nil)
	err := run(t.Context(), []string{"-root", dir}, &out)
	if err == nil || !strings.Contains(err.Error(), "5000 finding(s)") {
		t.Errorf("error = %v, want all 5000 findings counted", err)
	}
	if lines := strings.Count(out.String(), "\n"); lines != maxReported {
		t.Errorf("printed %d lines, want %d", lines, maxReported)
	}
}

// TestLedgerPathLongLine checks that one very long line of folder names costs time in proportion to its length.
func TestLedgerPathLongLine(t *testing.T) {
	t.Parallel()
	const size = 4 << 20
	line := strings.Repeat(".workingdir/", size/len(".workingdir/"))
	began := time.Now()
	if hasDirectLedgerPath(line) || !hasDirectLedgerPath(line+"STATE.md") {
		t.Error("want a ledger path only with a file name after the folders")
	}
	if took := time.Since(began); took > 10*time.Second {
		t.Errorf("one %d byte line took %v, want under 10s", size, took)
	}
}

// TestRunLongLines checks that one very long line costs time in proportion to its length.
func TestRunLongLines(t *testing.T) {
	t.Parallel()
	const size = 1 << 20
	tests := []struct{ name, unit, wantErr, wantOut string }{
		{"one_word_of_folders", "docs/upstream/", "1 finding(s)", "README.md:1: reference to docs/upstream/docs/upstream/"},
		{"one_word_of_pages", "docs/upstream/foo.md;", "", ", 49932 reference(s) checked"},
		{"folders_before_marks", "docs/upstream/!", "", ", 0 reference(s) checked"},
		{"one_word_of_marks", "`*", "", ", 0 reference(s) checked"},
		{"many_pages", "docs/upstream/foo.md ", "", ", 49932 reference(s) checked"},
		{"many_links", "[a](docs/upstream/foo.md)", "", ", 41943 reference(s) checked"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := repo(t, withDoc(strings.Repeat(tc.unit, size/len(tc.unit))), nil)
			began := time.Now()
			assertRun(t, []string{"-root", dir}, tc.wantErr, []string{tc.wantOut})
			if took := time.Since(began); took > 10*time.Second {
				t.Errorf("one %d byte line took %v, want under 10s", size, took)
			}
		})
	}
}

// runCases runs each case against its own fixture repository.
func runCases(t *testing.T, tests []runCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := tc.args
			if args == nil {
				args = []string{"-root", repo(t, tc.tracked, tc.untracked)}
			}
			assertRun(t, args, tc.wantErr, tc.wantOut)
		})
	}
}

// TestTrackedFilesBound checks that a tree with more files than the bound is refused.
func TestTrackedFilesBound(t *testing.T) {
	t.Parallel()
	dir := repo(t, cleanFiles(), nil)
	var index strings.Builder
	for i := range maxFiles {
		fmt.Fprintf(&index, "100644 e69de29bb2d1d6434b8b29ae775ad8c2e48c5391 0\tmany/%d.txt\n", i)
	}
	list := filepath.Join(t.TempDir(), "index")
	if err := os.WriteFile(list, []byte(index.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "hash-object", "-w", os.DevNull)
	gitInput(t, dir, list, "update-index", "--index-info")
	assertRun(t, []string{"-root", dir}, "more than 20000", nil)
}

// TestRunReadFailures checks tracked Markdown symlinks, missing files, and size bounds.
func TestRunReadFailures(t *testing.T) {
	t.Parallel()
	t.Run("tracked_markdown_symlink", func(t *testing.T) {
		t.Parallel()
		dir := repo(t, withDoc("plain"), nil)
		link := filepath.Join(dir, "AGENTS.readonly.md")
		if err := os.Remove(link); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("README.md", link); err != nil {
			t.Skipf("skip: operating system refused Markdown symlink creation: %v", err)
		}
		git(t, dir, "add", "AGENTS.readonly.md")
		assertRun(t, []string{"-root", dir}, "tracked file AGENTS.readonly.md is a symlink", nil)
	})
	t.Run("tracked_markdown_deleted", func(t *testing.T) {
		t.Parallel()
		dir := repo(t, withDoc("plain"), nil)
		if err := os.Remove(filepath.Join(dir, "README.md")); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		assertRun(t, []string{"-root", dir}, "stat tracked file README.md", nil)
	})
	t.Run("tracked_markdown_over_size_limit", func(t *testing.T) {
		t.Parallel()
		dir := repo(t, withDoc("plain"), nil)
		oversized := make([]byte, maxFileBytes+1)
		if err := os.WriteFile(filepath.Join(dir, "README.md"), oversized, 0o600); err != nil {
			t.Fatal(err)
		}
		assertRun(t, []string{"-root", dir}, "tracked file README.md exceeds", nil)
	})
}

// changelogFiles returns a valid tree whose bad reference appears only in an ignored changelog.
func changelogFiles() map[string]string {
	files := cleanFiles()
	files["CHANGELOG.md"] = "docs/upstream/<service>.md\n"
	return files
}

// cleanFiles returns a minimal valid tracked tree.
func cleanFiles() map[string]string {
	return map[string]string{"foo/go.mod": "module x\n", "docs/upstream/foo.md": "page\n", "AGENTS.readonly.md": "guide\n"}
}

// withFile returns the clean tree with one more tracked file.
func withFile(name, body string) map[string]string {
	files := cleanFiles()
	files[name] = body
	return files
}

// withMDC adds a tracked Markdown configuration file to a valid tree.
func withMDC(content string) map[string]string {
	files := cleanFiles()
	files["rules/guide.mdc"] = content
	return files
}

// agentsDutyFiles returns a valid readonly guide and a state duty in AGENTS.md only.
func agentsDutyFiles() map[string]string {
	files := cleanFiles()
	files["AGENTS.md"] = "append to `.workingdir/STATE.md`\n"
	return files
}

// withDoc adds a README and optional upstream page to a clean tracked tree.
func withDoc(line string, page ...string) map[string]string {
	files := cleanFiles()
	files["README.md"] = line + "\n"
	if len(page) > 0 {
		files[page[0]] = "page\n"
	}
	return files
}

// readonlyFiles returns a tracked tree with the provided readonly guide content.
func readonlyFiles(content string) map[string]string {
	files := cleanFiles()
	files["AGENTS.readonly.md"] = content
	return files
}

// git runs one git command in dir without the caller's configuration.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	gitInput(t, dir, os.DevNull, args...)
}

// gitInput runs one git command in dir with the file input as its standard input.
func gitInput(t *testing.T, dir, input string, args ...string) {
	t.Helper()
	env, err := gitout.Environ(t.Context(), dir, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	stdin, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stdin.Close() }()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Stdin = stdin
	env = append(env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	cmd.Env = env
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
}

// repo creates a Git repository containing tracked and untracked fixture files.
func repo(t *testing.T, tracked, untracked map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write := func(files map[string]string) {
		for name, content := range files {
			file := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(tracked)
	if len(tracked) > 0 {
		git(t, dir, "add", "-A")
	}
	write(untracked)
	return dir
}

// assertRun checks both the returned error and each required output substring.
func assertRun(t *testing.T, args []string, wantErr string, wantOut []string) {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, &out)
	if wantErr == "" && err != nil {
		t.Fatalf("run: %v\n%s", err, out.String())
	}
	if wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr)) {
		t.Fatalf("run: got error %v, want one containing %q\n%s", err, wantErr, out.String())
	}
	for _, want := range wantOut {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}
