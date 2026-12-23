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
		{name: "full_page_token_tracked", tracked: map[string]string{"foo.md-bar/go.mod": "module x\n", "docs/upstream/foo.md-bar.md": "page\n", "AGENTS.readonly.md": "guide\n", "README.md": "docs/upstream/foo.md-bar.md\n"}, wantOut: []string{", 1 reference(s) checked"}},
		{name: "sentence_and_emphasis", tracked: withDoc(`See **docs/upstream/foo.md** and docs/upstream/foo.md.`), wantOut: []string{", 2 reference(s) checked"}},
		{name: "definition_wrong_depth", tracked: withDoc(`[pin]: ../docs/upstream/foo.md`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_right_depth", tracked: withDoc(`[pin]: docs/upstream/foo.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_nested_wrong_depth", tracked: withMDC("[pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "link_title", tracked: withDoc(`[a](docs/upstream/foo.md "API docs")`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_title_wrong_depth", tracked: withDoc(`[a](../docs/upstream/foo.md "API docs")`), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: relative Markdown link ../docs/upstream/foo.md resolves to a different page"}},
		{name: "prose_path_in_folder", tracked: withMDC("Read docs/upstream/foo.md first.\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_relative_wrong_depth", tracked: withMDC("Read ../../docs/upstream/foo.md first.\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link ../../docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_in_bullet", tracked: withMDC("- [pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_in_ordered_item", tracked: withMDC("> 12) [pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_in_bullet_right_depth", tracked: withDoc(`* [pin]: docs/upstream/foo.md`), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_escaped_label", tracked: withMDC("[a\\]b]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "page_in_definition_label", tracked: withMDC("[docs/upstream/foo.md]: https://example.com\n"), wantOut: []string{", 1 reference(s) checked"}},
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
		{name: "definition_next_line_right_depth", tracked: withMDC("[pin]:\n  ../docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_next_line", tracked: withMDC("[a](\ndocs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_then_blank_line", tracked: withMDC("[pin]:\n\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_then_later_line", tracked: withMDC("[pin]:\nb.md\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_after_definition", tracked: withMDC("[pin]: b.md [a](docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "definition_title_page", tracked: withMDC("[pin]: ../README.md \"see docs/upstream/foo.md\"\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_title_page", tracked: withMDC("[a](b.md \"docs/upstream/foo.md\")\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "definition_escaped_caret", tracked: withMDC("[\\^1]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "link_next_line_after_backslash", tracked: withMDC("[a\\\\](\ndocs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: relative Markdown link docs/upstream/foo.md resolves to a different page"}},
		{name: "readonly_escaped_ledger", tracked: readonlyFiles("- append to .workingdir\\/STATE.md same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_escaped_quotes", tracked: readonlyFiles("- append to \\\".workingdir/STATE\\.md\\\" same turn.\n"), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"}},
		{name: "readonly_escaped_evidence", tracked: readonlyFiles("- append to .workingdir\\/evidence\\/STATE.md same turn.\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "readonly_escaped_handoff", tracked: readonlyFiles("- append to .workingdir\\/STATE.md same turn. Read-only session -\\> report it.\n"), wantOut: []string{", 0 reference(s) checked"}},
	})
}

// TestRunPageNames checks the marks that may follow a page, and links that follow another link.
func TestRunPageNames(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "link_title_after_page", tracked: withMDC("[a](../docs/upstream/foo.md \"t\")\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_fragment_after_page", tracked: withMDC("[a](../docs/upstream/foo.md#b_)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_placeholder", tracked: withMDC("[a](../docs/upstream/<category>-<service>.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_after_link", tracked: withMDC("[a](b.md)[c](../docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_around_image", tracked: withMDC("[![a](b.png)](../docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_joined_to_angled", tracked: withMDC("[a](<b.md>)[c](../docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_after_less_than", tracked: withMDC("If a <b read [c](../docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_single_quoted", tracked: withMDC("See 'docs/upstream/foo.md'\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "carriage_return_after_page", tracked: withMDC("[pin]: ../docs/upstream/foo.md\r\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "tab_before_page", tracked: withMDC("[pin]:\t../docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_after_angled", tracked: withMDC("[a](<b c.md>) and [d](../docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_mark_after_page", tracked: withMDC("docs/upstream/foo.md_\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_mark_after_link", tracked: withMDC("([a](../docs/upstream/foo.md))._\n"), wantOut: []string{", 1 reference(s) checked"}},
	})
}

// TestRunRefusedNesting checks a link that stands inside the destination of another link or definition.
func TestRunRefusedNesting(t *testing.T) {
	t.Parallel()
	refuseCases(t, []refusedCase{
		{"link_in_definition", "[pin]: [a](../docs/upstream/foo.md)\n", 1},
		{"link_in_definition_without_space", "[pin]:[a](../docs/upstream/foo.md)\n", 1},
		{"link_in_definition_next_line", "[pin]:\n[a](../docs/upstream/foo.md)\n", 2},
		{"link_in_definition_after_parenthesis", "[pin]: b.md)[a](../docs/upstream/foo.md)\n", 1},
		{"link_in_link", "[b]([a](../docs/upstream/foo.md))\n", 1},
		{"link_after_nested_parentheses", "[b](x(y)[a](../docs/upstream/foo.md))\n", 1},
		{"link_after_escaped_parenthesis", "[b](x\\)[a](../docs/upstream/foo.md)\n", 1},
		{"link_in_angled", "[b](<x)[a](../docs/upstream/foo.md>)\n", 1},
		{"link_in_angled_after_space", "[b](<x y)[a](../docs/upstream/foo.md>)\n", 1},
		{"link_in_open_angled", "[b](<x y z)[a](../docs/upstream/foo.md) w>)\n", 1},
		{"link_in_angled_after_two_spaces", "[b](<x y z)[a](../docs/upstream/foo.md>)\n", 1},
	})
}

// TestRunRefusedLinks checks link and definition destinations that are not a plain path, also where Markdown accepts them.
func TestRunRefusedLinks(t *testing.T) {
	t.Parallel()
	refuseCases(t, []refusedCase{
		{"link_angle", "[a](<docs/upstream/foo.md>)\n", 1},
		{"link_query", "[a](docs/upstream/foo.md?plain=1)\n", 1},
		{"link_query_fragment", "[a](docs/upstream/foo.md?plain=1#part)\n", 1},
		{"link_absolute", "[a](/docs/upstream/foo.md)\n", 1},
		{"link_closed_before_page", "[a](b.md)docs/upstream/foo.md\n", 1},
		{"link_angle_closed_before_page", "[a](<b.md>)docs/upstream/foo.md\n", 1},
		{"link_query_page", "[a](b.md?c=docs/upstream/foo.md)\n", 1},
		{"link_angle_query_page", "[a](<b.md?c=docs/upstream/foo.md>)\n", 1},
		{"link_url_parenthesis", "[a](https://example.test/(old)/docs/upstream/foo.md)\n", 1},
		{"link_escaped_open_closed_before_page", "[a](x\\()docs/upstream/foo.md\n", 1},
		{"link_escaped_query_page", "[a](b.md\\?c=docs/upstream/foo.md)\n", 1},
		{"link_escaped_prefix", "[a](..\\/docs/upstream/foo.md)\n", 1},
		{"link_escaped_fragment_page", "[a](b.md\\#docs/upstream/foo.md)\n", 1},
		{"link_escaped_trailing_mark", "[a](../docs/upstream/foo.md\\*)\n", 1},
		{"link_escaped_trailing_parenthesis", "[a](../docs/upstream/foo.md\\))\n", 1},
		{"link_escaped_trailing_angle", "[a](<../docs/upstream/foo.md\\>>)\n", 1},
		{"link_trailing_mark", "[a](../docs/upstream/foo.md_)\n", 1},
		{"link_trailing_dot", "[a](../docs/upstream/foo.md.)\n", 1},
		{"link_trailing_slash", "[a](../docs/upstream/foo.md/)\n", 1},
		{"link_balanced_parentheses", "[a](../docs/upstream/foo.md(extra))\n", 1},
		{"link_nested_parentheses", "[a](../docs/upstream/foo.md(b(c)))\n", 1},
		{"link_trailing_comma", "[a](../docs/upstream/foo.md,b)\n", 1},
		{"link_trailing_quote", "[a](../docs/upstream/foo.md\"b\")\n", 1},
		{"link_parenthesis_open_before_page", "[a](x(/../../docs/upstream/foo.md))\n", 1},
		{"link_trailing_tag", "[a](../docs/upstream/foo.md</b>)\n", 1},
		{"link_angle_trailing_space", "[a](<../docs/upstream/foo.md b>)\n", 1},
		{"link_angle_trailing_parenthesis", "[a](<../docs/upstream/foo.md)>)\n", 1},
		{"definition_trailing_mark", "[pin]: ../docs/upstream/foo.md_\n", 1},
		{"link_no_break_space", "[a](../docs/upstream/foo.md\u00a0b)\n", 1},
		{"link_opening_in_destination", "[a](../docs/upstream/foo.md](b)\n", 1},
		{"link_then_joined_page", "[a](../docs/upstream/foo.md)docs/upstream/nope.md\n", 1},
		{"link_then_escaped_page", "[a](../docs/upstream/foo.md)docs\\/upstream/nope.md\n", 1},
		{"link_from_current_folder", "[a](./../docs/upstream/foo.md)\n", 1},
		{"definition_angle_wrong_depth", "  [pin]: <../docs/upstream/foo.md>\n", 1},
		{"link_angle_wrong_depth", "[a](<../docs/upstream/foo.md>)\n", 1},
		{"definition_angle_undotted", "[pin]: <docs/upstream/foo.md>\n", 1},
		{"definition_without_space", "[pin]:docs/upstream/foo.md\n", 1},
		{"definition_next_line_quoted", "> [pin]:\r\n> <docs/upstream/foo.md>\r\n", 2},
		{"link_next_line_angle", "[a]( \n  <docs/upstream/foo.md>)\n", 2},
		{"definition_parenthesis", "[pin]: ../(old)/docs/upstream/foo.md\n", 1},
		{"definition_undotted_folder", "[pin]: a,b/docs/upstream/foo.md\n", 1},
		{"link_parenthesis", "[a](../(old)/docs/upstream/foo.md)\n", 1},
		{"link_angle_space", "[a]( <../my old/docs/upstream/foo.md>)\n", 1},
		{"link_escaped_close", "[a](old\\)/docs/upstream/foo.md)\n", 1},
		{"definition_escaped_close", "[pin]: old\\)/docs/upstream/foo.md\n", 1},
		{"link_angle_escaped_close", "[a](<old\\>/docs/upstream/foo.md>)\n", 1},
		{"link_escaped_wrong_prefix", "[a](..\\/..\\/docs/upstream/foo.md)\n", 1},
	})
}

// TestRunRefusedSpacedAngles checks pages that stand as their own word inside an angled destination, at a depth that is right for a plain one.
func TestRunRefusedSpacedAngles(t *testing.T) {
	t.Parallel()
	refuseCases(t, []refusedCase{
		{"text_before_page", "[a](<wrong ../docs/upstream/foo.md >)\n", 1},
		{"only_spaces", "[a](< ../docs/upstream/foo.md >)\n", 1},
		{"text_after_page", "[a](< ../docs/upstream/foo.md wrong>)\n", 1},
		{"space_before_angle", "[a]( <wrong ../docs/upstream/foo.md >)\n", 1},
		{"tabs", "[a](<wrong\t../docs/upstream/foo.md\t>)\n", 1},
		{"web_address", "[a](<wrong https://example.test/docs/upstream/foo.md >)\n", 1},
		{"folder", "[a](<wrong ../docs/upstream/ >)\n", 1},
		{"definition", "[pin]: <wrong ../docs/upstream/foo.md >\n", 1},
		{"escaped_close", "[a](<wrong\\> ../docs/upstream/foo.md >)\n", 1},
		{"escaped_close_alone", "> [pin]: < \\>\thttps://example.test/docs/upstream/foo.md\t>\n", 1},
		{"second_link_after_angle", "[a](<x y>)[c](<wrong ../docs/upstream/foo.md >)\n", 1},
		{"second_link_after_parentheses", "[a](x(y))[c](<wrong ../docs/upstream/foo.md >)\n", 1},
		{"second_link_after_angled_parenthesis", "[a](<(x>)[c](<wrong ../docs/upstream/foo.md >)\n", 1},
		{"page_on_next_line", "[a](<wrong\n../docs/upstream/foo.md >)\n", 2},
		{"page_on_next_quoted_line", "> [a](<wrong\n> ../docs/upstream/foo.md >)\n", 2},
		{"angle_on_next_line", "> [pin]:\n> <wrong ../docs/upstream/foo.md >\n", 2},
	})
	root := repo(t, withDoc("[a](<wrong docs/upstream/foo.md >)"), nil)
	assertRun(t, []string{"-root", root}, "1 finding(s)", []string{"README.md:1: unsupported form"})
}

// TestRunLineEndings checks that CRLF and bare CR files give the same findings, on the same lines, as LF files.
func TestRunLineEndings(t *testing.T) {
	t.Parallel()
	const missing = "private-state ledger duty lacks a read-only handoff"
	for name, end := range map[string]string{"lf": "\n", "crlf": "\r\n", "cr": "\r"} {
		text := func(lines ...string) string { return strings.Join(lines, end) + end }
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			runCases(t, []runCase{
				{name: "blank_line_ends_link", tracked: withMDC(text("a](", "", "docs/upstream/foo.md)")), wantOut: []string{", 1 reference(s) checked"}},
				{name: "page_line", tracked: withMDC(text("a", "", "docs/upstream/nope.md")), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:3: reference to docs/upstream/nope.md"}},
				{name: "ledger_ends_line", tracked: readonlyFiles(text("a", "append to .workingdir/STATE.md")), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:2: " + missing}},
				{name: "handoff_on_other_line", tracked: readonlyFiles(text("append to `.workingdir/STATE.md` same turn.", "Read-only session -> report it.")), wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: " + missing}},
			})
		})
	}
}

// TestRunLinkAfterTerm checks that the finding for a link behind a bracketed term and a colon names that term as the cause.
func TestRunLinkAfterTerm(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "in_sentence", tracked: withMDC("See [API]: [a](../docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: unsupported form", "with no [term]: before it"}},
		{name: "reworded", tracked: withMDC("See API: [a](../docs/upstream/foo.md)\n"), wantOut: []string{", 1 reference(s) checked"}},
	})
}

// TestRunRefusedEncodings checks spellings that a Markdown parser or a browser turns into the upstream folder.
func TestRunRefusedEncodings(t *testing.T) {
	t.Parallel()
	refuseCases(t, []refusedCase{
		{"angled_numeric", "[a](<docs&#47;upstream&#47;missing.md>)\n", 1},
		{"numeric", "[a](../docs&#47;upstream/foo.md)\n", 1},
		{"hexadecimal", "[a](../docs&#x2F;upstream/foo.md)\n", 1},
		{"named", "[a](../docs&sol;upstream/foo.md)\n", 1},
		{"letter", "[a](../docs/&#117;pstream/foo.md)\n", 1},
		{"percent_letter", "[a](../docs/%75pstream/foo.md)\n", 1},
		{"percent_slash", "[pin]: ../docs%2fupstream/foo.md\n", 1},
		{"dot_step", "[a](../docs/./upstream/foo.md)\n", 1},
		{"parent_step", "[a](../docs/x/../upstream/foo.md)\n", 1},
		{"folder_with_dot_step", "[a](../docs/./upstream/)\n", 1},
		{"definition_ends_at_folder", "[pin]: ../docs/./upstream/\n", 1},
		{"path_leaves_folder", "[a](../docs/upstream/../foo.txt)\n", 1},
		{"double_slash", "[a](../docs//upstream/foo.md)\n", 1},
		{"second_path", "[a](../docs/upstream/foo.md)docs&#47;upstream/nope.md\n", 1},
	})
}

// TestRunRefusedCodeMarks checks backticks joined to a link destination, wherever a Markdown parser would see a code span.
func TestRunRefusedCodeMarks(t *testing.T) {
	t.Parallel()
	refuseCases(t, []refusedCase{
		{"link_trailing_backtick", "[a](../docs/upstream/foo.md`)\n", 1},
		{"link_trailing_backtick_after_code", "`x` [a](../docs/upstream/foo.md`)\n", 1},
		{"link_cut_by_code_span", "`[a](../docs/upstream/foo.md`\n", 1},
		{"span_over_two_lines", "`\n[a](../docs/upstream/foo.md`\n", 2},
		{"span_over_three_lines", "See `a\nb\n[a](../docs/upstream/foo.md` c\n", 3},
		{"span_in_quote", "> a `\n> [a](../docs/upstream/foo.md`\n", 2},
		{"span_beside_other_run", "Text ``` then `[a](../docs/upstream/foo.md`\n", 1},
		{"span_of_double_run", "``a ` [a](../docs/upstream/foo.md`` b\n", 1},
		{"span_closed_after_backslash", "`x\\` `[a](../docs/upstream/foo.md`\n", 1},
		{"target_with_pair", "[a](../docs/upstream/foo.md`b`)\n", 1},
		{"target_before_code", "[a](../docs/upstream/foo.md`) and `code`\n", 1},
		{"target_with_pair_and_title", "[a](../docs/upstream/foo.md`b` \"t\")\n", 1},
		{"target_angled_with_pair", "[a](<../docs/upstream/foo.md`b`>)\n", 1},
		{"target_wrapped_with_pair", "[a](\n../docs/upstream/foo.md`b`)\n", 2},
		{"target_with_pair_in_parentheses", "[a](../docs/upstream/foo.md(`b`))\n", 1},
		{"target_with_escape_and_pair", "[a](../docs/upstream/foo.md\\)`b`)\n", 1},
		{"target_never_closed", "[a](../docs/upstream/foo.md`b` c\n", 1},
		{"target_in_span", "`[a](../docs/upstream/foo.md` b)\n", 1},
		{"target_angled_with_escape_in_pair", "[a](<../docs/upstream/foo.md `b\\>`>)\n", 1},
		{"definition_unpaired_run", "[pin]: ../docs/upstream/foo.md`\n", 1},
		{"definition_unpaired_double_run", "[pin]: ../docs/upstream/foo.md``\n", 1},
		{"unpaired_double_run", "[a](../docs/upstream/foo.md``)\n", 1},
		{"unpaired_triple_run", "[a](../docs/upstream/foo.md```)\n", 1},
		{"unpaired_after_escape", "\\` [a](../docs/upstream/foo.md`)\n", 1},
		{"unpaired_after_other_run", "a `` [a](../docs/upstream/foo.md`)\n", 1},
		{"no_span_over_blank_line", "a `\n\n[a](../docs/upstream/foo.md`)\n", 3},
		{"no_span_over_list_item", "- a `\n- [a](../docs/upstream/foo.md`)\n", 2},
		{"no_span_over_ordered_item", "1. a `\n2. [a](../docs/upstream/foo.md`)\n", 2},
		{"no_span_over_next_heading", "a `\n# [a](../docs/upstream/foo.md`)\n", 2},
		{"no_span_over_heading", "# a `\n[a](../docs/upstream/foo.md`)\n", 2},
		{"no_span_over_quote_start", "a `\n> [a](../docs/upstream/foo.md`)\n", 2},
		{"no_span_over_table_row", "| a ` |\n| [a](../docs/upstream/foo.md`)\n", 2},
		{"no_span_over_rule", "a `\n---\n[a](../docs/upstream/foo.md`)\n", 3},
		{"no_span_over_fence", "a `\n~~~\n[a](../docs/upstream/foo.md`)\n", 3},
		{"heading_in_list_item", "- # a `\n  [a](../docs/upstream/foo.md`)\n", 2},
		{"definition_with_open_backtick", "[pin]: ../docs/upstream/foo.md`b\nc`\n", 1},
		{"definition_wrapped_with_open_backtick", "[pin]:\n../docs/upstream/foo.md`b\nc`\n", 2},
		{"table_row", "| h |\n| --- |\n| a ` |\n| [a](../docs/upstream/foo.md`) |\n", 4},
		{"link_nested_parentheses_with_code", "[a](docs/upstream/((`x`))missing.md)\n", 1},
		{"link_nested_parentheses_with_code_right_depth", "[a](../docs/upstream/((`x`))foo.md)\n", 1},
	})
}

// TestRunRefusedText checks escapes, HTML and other text joined to a path outside a link.
func TestRunRefusedText(t *testing.T) {
	t.Parallel()
	refuseCases(t, []refusedCase{
		{"page_token_suffix", "docs/upstream/foo.mdx\n", 1},
		{"html_folder_then_page", "<code>docs/upstream/</code>docs/upstream/foo.md\n", 1},
		{"html_line_break", "docs/upstream/foo.md<br>docs/upstream/foo.md<!-- pin -->\n", 1},
		{"html_unquoted_link", "<a href=docs/upstream/foo.md>foo</a>\n", 1},
		{"html_bad_page", "<code>docs/upstream/nope.md</code>\n", 1},
		{"page_escaped_dot", "docs/upstream/missing\\.md\n", 1},
		{"page_escaped_directory", "docs\\/upstream\\/missing.md\n", 1},
		{"page_escaped_placeholder", "docs/upstream/\\<category\\>-\\<service\\>.md\n", 1},
		{"page_escaped_trailing_mark", "docs/upstream/foo.md\\_.\n", 1},
		{"prose_escaped_brackets", "\\[docs/upstream/foo.md\\]\n", 1},
		{"prose_parentheses_after_page", "docs/upstream/foo.md(extra)\n", 1},
		{"prose_joined_text", "xdocs/upstream/foo.md\n", 1},
		{"prose_two_pages", "docs/upstream/foo.md,docs/upstream/foo.md\n", 1},
		{"prose_no_markdown_page", "docs/upstream/foo\n", 1},
		{"prose_unsafe_address", "http://example.test/docs/upstream/foo.md\n", 1},
		{"html_wrong_depth", "<code>../docs/upstream/foo.md</code>\n", 1},
		{"html_closing_tag", "<code>docs/upstream/foo.md</code>\n", 1},
	})
}

// TestRunLinkPositions checks where a word counts as a link destination, so that its path must resolve from its own file.
func TestRunLinkPositions(t *testing.T) {
	t.Parallel()
	const wrong = "relative Markdown link docs/upstream/foo.md resolves to a different page"
	runCases(t, []runCase{
		{name: "prose_label_path", tracked: withMDC("See [pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: " + wrong}},
		{name: "task_item_prose_label", tracked: withMDC("- [x] Read [pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: " + wrong}},
		{name: "definition_title_prose_label", tracked: withMDC("[a]: b.md [pin]: docs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: " + wrong}},
		{name: "footnote_text", tracked: withMDC("[^1]: docs/upstream/foo.md has the limits.\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: " + wrong}},
		{name: "prose_label_next_line", tracked: withMDC("See [pin]:\ndocs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: " + wrong}},
		{name: "footnote_next_line", tracked: withMDC("[^1]:\ndocs/upstream/foo.md\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: " + wrong}},
		{name: "escaped_bracket_next_line", tracked: withMDC("a\\](\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_bracket_before_page", tracked: withMDC("a\\](docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "escaped_backslash_before_link", tracked: withMDC("[a\\\\](docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: " + wrong}},
		{name: "escaped_backslash_then_escaped_bracket", tracked: withMDC("[a\\\\\\](docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_after_separate_closing_angle", tracked: withMDC("[b]: <another page.md >\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_after_separate_closing_angle_in_quote", tracked: withMDC("> > [b]: <another page.md >\n> > docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_after_two_quote_marks", tracked: withMDC("> > [a](\n> > docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: " + wrong}},
		{name: "link_space_before_page", tracked: withMDC("[a]( docs/upstream/foo.md )\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: " + wrong}},
		{name: "link_after_quote_mark", tracked: withMDC("> [a](\n> docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:2: " + wrong}},
		{name: "link_to_folder", tracked: withMDC("[a](docs/upstream/)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: relative Markdown link docs/upstream/ resolves to a different page"}},
		{name: "link_to_folder_right_depth", tracked: withMDC("[a](../docs/upstream/).\n"), wantOut: []string{", 0 reference(s) checked"}},
		{name: "link_web_address", tracked: withMDC("[a](https://example.test/blob/main/docs/upstream/foo.md#part)\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "link_labeled_with_page", tracked: withMDC("([`docs/upstream/foo.md`](../docs/upstream/foo.md)), then\n"), wantOut: []string{", 2 reference(s) checked"}},
		{name: "two_links", tracked: withMDC("[a](../docs/upstream/foo.md)/[b](docs/upstream/foo.md)\n"), wantErr: "1 finding(s)", wantOut: []string{"rules/guide.mdc:1: " + wrong}},
		{name: "page_after_closed_angle", tracked: withMDC("[a](<b c.md>) docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_after_escaped_backslash_and_close", tracked: withMDC("[a](<b c\\\\>) docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_after_open_angle_and_blank_line", tracked: withMDC("[a](<b\n\ndocs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "page_after_prose_angle", tracked: withMDC("a < b docs/upstream/foo.md > c\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_after_link", tracked: withMDC("[a](b.md) docs/upstream/foo.md\n"), wantOut: []string{", 1 reference(s) checked"}},
		{name: "prose_marks", tracked: withMDC("| (**`docs/upstream/foo.md`**), | \"docs/upstream/foo.md#part\"! |\n"), wantOut: []string{", 2 reference(s) checked"}},
	})
}

// TestRunLongLines checks that one very long line costs time in proportion to its length.
func TestRunLongLines(t *testing.T) {
	t.Parallel()
	const size = 1 << 20
	tests := []struct{ name, unit, wantErr, wantOut string }{
		{"one_word_of_folders", "docs/upstream/", "1 finding(s)", "README.md:1: unsupported form"},
		{"one_word_of_pages", "docs/upstream/foo.md;", "1 finding(s)", "README.md:1: unsupported form"},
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

// refusedCase describes a file whose upstream reference on one line has an unsupported form.
type refusedCase struct {
	name, text string
	line       int
}

// refuseCases checks that each case gives exactly one finding, for its unsupported form.
func refuseCases(t *testing.T, tests []refusedCase) {
	t.Helper()
	cases := make([]runCase, 0, len(tests))
	for _, tc := range tests {
		want := fmt.Sprintf("rules/guide.mdc:%d: unsupported form of an upstream reference: ", tc.line)
		cases = append(cases, runCase{name: tc.name, tracked: withMDC(tc.text), wantErr: "1 finding(s)", wantOut: []string{want}})
	}
	runCases(t, cases)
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
