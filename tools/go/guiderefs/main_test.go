package main

import (
	"bytes"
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
		{name: "link_wrong_depth", tracked: withDoc("](../docs/upstream/foo.md)", "docs/upstream/foo.md"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link", "resolves to a different page"}},
		{name: "link_right_depth", tracked: withDoc("](docs/upstream/foo.md)", "docs/upstream/foo.md"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "nested_module_link_right_depth", tracked: nestedModuleFiles("../../../docs/upstream/metadata-game-igdb.md"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "nested_module_link_wrong_depth", tracked: nestedModuleFiles("../../docs/upstream/metadata-game-igdb.md"), wantErr: "1 finding(s)", wantOut: []string{"metadata/game/igdb/AGENTS.md:1: relative Markdown link ../../docs/upstream/metadata-game-igdb.md"}},
		{name: "link_fragment", tracked: withDoc("](docs/upstream/foo.md#part)", "docs/upstream/foo.md"), wantOut: []string{", 1 reference(s) checked"}},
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

// TestRunPathForms checks page tokens, link destination forms, handoff text, and quoted ledger paths.
func TestRunPathForms(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "full_page_token", tracked: withDoc(`docs/upstream/foo.md-bar.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.md-bar.md"}},
		{name: "page_token_suffix", tracked: withDoc(`docs/upstream/foo.mdx`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/foo.mdx"}},
		{name: "full_page_token_tracked", tracked: map[string]string{"foo.md-bar/go.mod": "module x\n", "docs/upstream/foo.md-bar.md": "page\n", "AGENTS.readonly.md": "guide\n", "README.md": "docs/upstream/foo.md-bar.md\n"}, wantOut: []string{", 1 reference(s) checked"}},
		{name: "sentence_and_emphasis", tracked: withDoc(`See **docs/upstream/foo.md** and docs/upstream/foo.md.`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "definition_wrong_depth", tracked: withDoc(`[pin]: ../docs/upstream/foo.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_angle_wrong_depth", tracked: withDoc(`  [pin]: <../docs/upstream/foo.md>`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_right_depth", tracked: withDoc(`[pin]: docs/upstream/foo.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_nested_wrong_depth", tracked: withMDC("[pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "link_title", tracked: withDoc(`[a](docs/upstream/foo.md "API docs")`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_title_wrong_depth", tracked: withDoc(`[a](../docs/upstream/foo.md "API docs")`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "link_angle", tracked: withDoc(`[a](<docs/upstream/foo.md>)`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_angle_wrong_depth", tracked: withDoc(`[a](<../docs/upstream/foo.md>)`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "link_angle_nested_wrong_depth", tracked: withMDC("[a](<docs/upstream/foo.md>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "link_query", tracked: withDoc(`[a](docs/upstream/foo.md?plain=1)`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_query_fragment", tracked: withDoc(`[a](docs/upstream/foo.md?plain=1#part)`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_query_wrong_depth", tracked: withDoc(`[a](../docs/upstream/foo.md?plain=1)`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "link_absolute", tracked: withMDC("[a](/docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_path_in_folder", tracked: withMDC("Read docs/upstream/foo.md first.\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_label_path", tracked: withMDC("See [pin]: docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_relative_wrong_depth", tracked: withMDC("Read ../../docs/upstream/foo.md first.\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link ../../docs/upstream/foo.md resolves to a different page"}},
		{name: "html_closing_tag", tracked: withDoc(`<code>docs/upstream/foo.md</code> and docs/upstream/<category>-<service>.md</b>`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "html_folder_then_page", tracked: withDoc(`<code>docs/upstream/</code>docs/upstream/foo.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "html_line_break", tracked: withDoc(`docs/upstream/foo.md<br>docs/upstream/foo.md<!-- pin -->`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "html_unquoted_link", tracked: withDoc(`<a href=docs/upstream/foo.md>foo</a>`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "html_bad_page", tracked: withDoc(`<code>docs/upstream/nope.md</code>`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: reference to docs/upstream/nope.md is not"}},
		{name: "html_wrong_depth", tracked: withDoc(`<code>../docs/upstream/foo.md</code>`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_in_bullet", tracked: withMDC("- [pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_in_ordered_item", tracked: withMDC("> 12) [pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_in_bullet_right_depth", tracked: withDoc(`* [pin]: docs/upstream/foo.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_angle_undotted", tracked: withMDC("[pin]: <docs/upstream/foo.md>\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_without_space", tracked: withMDC("[pin]:docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_escaped_label", tracked: withMDC("[a\\]b]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "task_item_prose_label", tracked: withMDC("- [x] Read [pin]: docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_title_prose_label", tracked: withMDC("[a]: b.md [pin]: docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_in_definition_label", tracked: withMDC("[docs/upstream/foo.md]: https://example.com\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "footnote_text", tracked: withMDC("[^1]: docs/upstream/foo.md has the limits.\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "readonly_linked_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> [report it](#reporting).\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_empty_link_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> [](report.md).\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_empty_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session ->\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_punctuation_handoff", tracked: readonlyFiles("- append to `.workingdir/STATE.md` same turn. Read-only session -> ``. Next rule.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_double_quoted", tracked: readonlyFiles("- append to \".workingdir/STATE.md\" same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_single_quoted", tracked: readonlyFiles("- append to '.workingdir/STATE.md' same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_quoted_evidence", tracked: readonlyFiles("- append to \".workingdir/evidence/STATE.md\" same turn.\n"), wantOut: []string{", 0 reference(s) checked"}},
	})
}

// TestRunLinkDestinations checks where a link destination starts and ends, also across one line break.
func TestRunLinkDestinations(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "definition_next_line", tracked: withMDC("[pin]:\n  docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_next_line_quoted", tracked: withMDC("> [pin]:\r\n> <docs/upstream/foo.md>\r\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_next_line_right_depth", tracked: withMDC("[pin]:\n  ../docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_next_line", tracked: withMDC("[a](\ndocs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "link_next_line_angle", tracked: withMDC("[a]( \n  <docs/upstream/foo.md>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_then_blank_line", tracked: withMDC("[pin]:\n\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_then_later_line", tracked: withMDC("[pin]:\nb.md\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_label_next_line", tracked: withMDC("See [pin]:\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "footnote_next_line", tracked: withMDC("[^1]:\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_parenthesis", tracked: withMDC("[pin]: ../(old)/docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link ../(old)/docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_undotted_folder", tracked: withMDC("[pin]: a,b/docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link a,b/docs/upstream/foo.md resolves to a different page"}},
		{name: "link_parenthesis", tracked: withMDC("[a](../(old)/docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link ../(old)/docs/upstream/foo.md resolves to a different page"}},
		{name: "link_angle_space", tracked: withMDC("[a]( <../my old/docs/upstream/foo.md>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link ../my old/docs/upstream/foo.md resolves to a different page"}},
		{name: "link_after_definition", tracked: withMDC("[pin]: b.md [a](docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_title_page", tracked: withMDC("[pin]: ../README.md \"see docs/upstream/foo.md\"\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_title_page", tracked: withMDC("[a](b.md \"docs/upstream/foo.md\")\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_closed_before_page", tracked: withMDC("[a](b.md)docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_angle_closed_before_page", tracked: withMDC("[a](<b.md>)docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_query_page", tracked: withMDC("[a](b.md?c=docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_angle_query_page", tracked: withMDC("[a](<b.md?c=docs/upstream/foo.md>)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_url_parenthesis", tracked: withMDC("[a](https://example.test/(old)/docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_escaped_close", tracked: withMDC("[a](old\\)/docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link old)/docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_escaped_close", tracked: withMDC("[pin]: old\\)/docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link old)/docs/upstream/foo.md resolves to a different page"}},
		{name: "link_angle_escaped_close", tracked: withMDC("[a](<old\\>/docs/upstream/foo.md>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link old>/docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_escaped_caret", tracked: withMDC("[\\^1]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "link_next_line_after_backslash", tracked: withMDC("[a\\\\](\ndocs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "link_escaped_open_closed_before_page", tracked: withMDC("[a](x\\()docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_bracket_next_line", tracked: withMDC("a\\](\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_bracket_before_page", tracked: withMDC("a\\](docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_escaped_query_page", tracked: withMDC("[a](b.md\\?c=docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_escaped_prefix", tracked: withMDC("[a](..\\/docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_escaped_wrong_prefix", tracked: withMDC("[a](..\\/..\\/docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link ../../docs/upstream/foo.md resolves to a different page"}},
		{name: "page_escaped_dot", tracked: withMDC("docs/upstream/missing\\.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/missing.md is not a tracked upstream page"}},
		{name: "page_escaped_directory", tracked: withMDC("docs\\/upstream\\/missing.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/missing.md is not a tracked upstream page"}},
		{name: "page_escaped_placeholder", tracked: withMDC("docs/upstream/\\<category\\>-\\<service\\>.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "readonly_escaped_ledger", tracked: readonlyFiles("- append to .workingdir\\/STATE.md same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_escaped_quotes", tracked: readonlyFiles("- append to \\\".workingdir/STATE\\.md\\\" same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_escaped_evidence", tracked: readonlyFiles("- append to .workingdir\\/evidence\\/STATE.md same turn.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_escaped_handoff", tracked: readonlyFiles("- append to .workingdir\\/STATE.md same turn. Read-only session -\\> report it.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "link_escaped_fragment_page", tracked: withMDC("[a](b.md\\#docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
	})
}

// TestRunPageNames checks where a page name ends, which a link and prose decide differently.
func TestRunPageNames(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "page_escaped_trailing_mark", tracked: withMDC("docs/upstream/foo.md\\_.\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md_ is not a tracked upstream page"}},
		{name: "link_escaped_trailing_mark", tracked: withMDC("[a](../docs/upstream/foo.md\\*)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md* is not a tracked upstream page"}},
		{name: "link_escaped_trailing_parenthesis", tracked: withMDC("[a](../docs/upstream/foo.md\\))\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md) is not a tracked upstream page"}},
		{name: "link_escaped_trailing_angle", tracked: withMDC("[a](<../docs/upstream/foo.md\\>>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md> is not a tracked upstream page"}},
		{name: "prose_escaped_brackets", tracked: withMDC("\\[docs/upstream/foo.md\\]\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_trailing_mark", tracked: withMDC("[a](../docs/upstream/foo.md_)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md_ is not a tracked upstream page"}},
		{name: "link_trailing_dot", tracked: withMDC("[a](../docs/upstream/foo.md.)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md. is not a tracked upstream page"}},
		{name: "link_trailing_slash", tracked: withMDC("[a](../docs/upstream/foo.md/)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md/ is not a tracked upstream page"}},
		{name: "link_balanced_parentheses", tracked: withMDC("[a](../docs/upstream/foo.md(extra))\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md(extra) is not a tracked upstream page"}},
		{name: "link_nested_parentheses", tracked: withMDC("[a](../docs/upstream/foo.md(b(c)))\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md(b(c)) is not a tracked upstream page"}},
		{name: "link_trailing_comma", tracked: withMDC("[a](../docs/upstream/foo.md,b)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md,b is not a tracked upstream page"}},
		{name: "link_trailing_quote", tracked: withMDC("[a](../docs/upstream/foo.md\"b\")\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md\"b\" is not a tracked upstream page"}},
		{name: "link_trailing_backtick", tracked: withMDC("[a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "link_trailing_backtick_after_code", tracked: withMDC("`x` [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "link_cut_by_code_span", tracked: withMDC("`[a](../docs/upstream/foo.md`\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_parenthesis_open_before_page", tracked: withMDC("[a](x(/../../docs/upstream/foo.md))\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md) is not a tracked upstream page"}},
		{name: "link_trailing_tag", tracked: withMDC("[a](../docs/upstream/foo.md</b>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md</b> is not a tracked upstream page"}},
		{name: "link_angle_trailing_space", tracked: withMDC("[a](<../docs/upstream/foo.md b>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md b is not a tracked upstream page"}},
		{name: "link_angle_trailing_parenthesis", tracked: withMDC("[a](<../docs/upstream/foo.md)>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md) is not a tracked upstream page"}},
		{name: "definition_trailing_mark", tracked: withMDC("[pin]: ../docs/upstream/foo.md_\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md_ is not a tracked upstream page"}},
		{name: "link_title_after_page", tracked: withMDC("[a](../docs/upstream/foo.md \"t\")\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_fragment_after_page", tracked: withMDC("[a](../docs/upstream/foo.md#b_)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_placeholder", tracked: withMDC("[a](../docs/upstream/<category>-<service>.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_parentheses_after_page", tracked: withMDC("docs/upstream/foo.md(extra)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_mark_after_page", tracked: withMDC("docs/upstream/foo.md_\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_mark_after_link", tracked: withMDC("([a](../docs/upstream/foo.md))._\n"), wantOut: []string{", 1 reference(s) checked"}},
	})
}

// TestRunCodeSpans checks which runs of backticks open a code span, and that a span ends with its Markdown block.
func TestRunCodeSpans(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "span_over_two_lines", tracked: withMDC("`\n[a](../docs/upstream/foo.md`\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "span_over_three_lines", tracked: withMDC("See `a\nb\n[a](../docs/upstream/foo.md` c\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "span_in_quote", tracked: withMDC("> a `\n> [a](../docs/upstream/foo.md`\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "span_beside_other_run", tracked: withMDC("Text ``` then `[a](../docs/upstream/foo.md`\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "span_of_double_run", tracked: withMDC("``a ` [a](../docs/upstream/foo.md`` b\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "span_closed_after_backslash", tracked: withMDC("`x\\` `[a](../docs/upstream/foo.md`\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "target_with_pair", tracked: withMDC("[a](../docs/upstream/foo.md`b`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md`b` is not a tracked upstream page"}},
		{name: "target_before_code", tracked: withMDC("[a](../docs/upstream/foo.md`) and `code`\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "target_with_pair_and_title", tracked: withMDC("[a](../docs/upstream/foo.md`b` \"t\")\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md`b` is not a tracked upstream page"}},
		{name: "target_angled_with_pair", tracked: withMDC("[a](<../docs/upstream/foo.md`b`>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md`b` is not a tracked upstream page"}},
		{name: "target_wrapped_with_pair", tracked: withMDC("[a](\n../docs/upstream/foo.md`b`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: reference to docs/upstream/foo.md`b` is not a tracked upstream page"}},
		{name: "target_with_pair_in_parentheses", tracked: withMDC("[a](../docs/upstream/foo.md(`b`))\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md(`b`) is not a tracked upstream page"}},
		{name: "target_with_escape_and_pair", tracked: withMDC("[a](../docs/upstream/foo.md\\)`b`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md)`b` is not a tracked upstream page"}},
		{name: "target_never_closed", tracked: withMDC("[a](../docs/upstream/foo.md`b` c\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "target_in_span", tracked: withMDC("`[a](../docs/upstream/foo.md` b)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "target_angled_with_escape_in_pair", tracked: withMDC("[a](<../docs/upstream/foo.md `b\\>`>)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md `b>` is not a tracked upstream page"}},
		{name: "definition_unpaired_run", tracked: withMDC("[pin]: ../docs/upstream/foo.md`\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "definition_unpaired_double_run", tracked: withMDC("[pin]: ../docs/upstream/foo.md``\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md`` is not a tracked upstream page"}},
		{name: "unpaired_double_run", tracked: withMDC("[a](../docs/upstream/foo.md``)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md`` is not a tracked upstream page"}},
		{name: "unpaired_triple_run", tracked: withMDC("[a](../docs/upstream/foo.md```)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md``` is not a tracked upstream page"}},
		{name: "unpaired_after_escape", tracked: withMDC("\\` [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "unpaired_after_other_run", tracked: withMDC("a `` [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_blank_line", tracked: withMDC("a `\n\n[a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:3: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_list_item", tracked: withMDC("- a `\n- [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_ordered_item", tracked: withMDC("1. a `\n2. [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_next_heading", tracked: withMDC("a `\n# [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_heading", tracked: withMDC("# a `\n[a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_quote_start", tracked: withMDC("a `\n> [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_table_row", tracked: withMDC("| a ` |\n| [a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_rule", tracked: withMDC("a `\n---\n[a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:3: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
		{name: "no_span_over_fence", tracked: withMDC("a `\n~~~\n[a](../docs/upstream/foo.md`)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:3: reference to docs/upstream/foo.md` is not a tracked upstream page"}},
	})
}

// TestRunLongLines checks that one very long line costs time in proportion to its length.
func TestRunLongLines(t *testing.T) {
	t.Parallel()
	const size = 1 << 20
	tests := []struct{ name, lead, unit, wantOut string }{
		{name: "prefixes_without_page", unit: "docs/upstream/", wantOut: ", 0 reference(s) checked"},
		{name: "pages_without_space", unit: "docs/upstream/foo.md;", wantOut: ", 49932 reference(s) checked"},
		{name: "pages_with_anchor", unit: "docs/upstream/foo.md#", wantOut: ", 49932 reference(s) checked"},
		{name: "closing_tags", unit: "docs/upstream/</", wantOut: ", 0 reference(s) checked"},
		{name: "closed_links_before_pages", unit: "[a](b)docs/upstream/foo.md", wantOut: ", 40329 reference(s) checked"},
		{name: "labels_after_long_quote", lead: strings.Repeat("> ", size/4), unit: "]: docs/upstream/foo.md", wantOut: ", 22795 reference(s) checked"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := repo(t, withDoc(tc.lead+strings.Repeat(tc.unit, (size-len(tc.lead))/len(tc.unit))), nil)
			began := time.Now()
			assertRun(t, []string{"-root", dir}, "", []string{tc.wantOut})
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

// nestedModuleFiles returns a nested module with its correctly flattened upstream page.
func nestedModuleFiles(link string) map[string]string {
	return map[string]string{
		"metadata/game/igdb/go.mod":           "module x\n",
		"docs/upstream/metadata-game-igdb.md": "page\n",
		"metadata/game/igdb/AGENTS.md":        "[upstream](" + link + ")\n",
		"AGENTS.readonly.md":                  "guide\n",
	}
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

// git runs git with no user configuration and none of the caller's repository-location variables.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	env, err := gitout.Environ(t.Context(), dir, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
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
