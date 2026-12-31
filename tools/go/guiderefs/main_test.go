package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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

// TestMakeTargets checks make targets that guides name in code.
func TestMakeTargets(t *testing.T) {
	t.Parallel()
	noMake := cleanFiles()
	delete(noMake, "Makefile")
	noTargets := withFile("Makefile", "CC := gcc\n.PHONY: build\n")
	runCases(t, makeTargetReportCases())
	runCases(t, makeTargetComputedOptionCases())
	runCases(t, makeTargetSkippedCases())
	runCases(t, makeTargetSilentCases())
	runCases(t, []runCase{
		{name: "no_makefile", tracked: noMake, wantErr: "no tracked root Makefile"},
		{name: "makefile_without_targets", tracked: noTargets, wantErr: "defines no targets"},
	})
}

// TestMakefileTargets checks target discovery from GNU Make's rule database across Makefile constructs.
func TestMakefileTargets(t *testing.T) {
	t.Parallel()
	runCases(t, makefileReportedCases())
	runCases(t, makefileSilentCases())
}

// makefileReportedCases returns Makefile constructs that define no target and must be reported when named.
func makefileReportedCases() []runCase {
	return []runCase{
		{
			name:    "recipe_continuation_column_zero",
			tracked: withMakefileAndDoc("build:\n\tdocker run a \\\nghost: b \\\nc\n", "`make build` and `make ghost`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target ghost is not defined"},
		},
		{
			name:    "custom_recipe_prefix",
			tracked: withMakefileAndDoc(".RECIPEPREFIX = >\nbuild:\n> @echo ghost: x\n", "`make build` and `make ghost`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target ghost is not defined"},
		},
		{
			name:    "escaped_colon_target",
			tracked: withMakefileAndDoc("foo\\:bar:\n\t@echo ok\n", "`make foo`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target foo is not defined"},
		},
		{
			name:    "catch_all_rule",
			tracked: withMakefileAndDoc("all:\n%:\n\t@:\n", "`make all` and `make nope`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target nope is not defined"},
		},
		{
			name:    "variable_only",
			tracked: withMakefileAndDoc("deploy: FLAGS += -x\nbuild:\n\t@echo ok\n", "`make deploy`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target deploy is not defined"},
		},
		{
			name:    "phony_only",
			tracked: withMakefileAndDoc(".PHONY: deploy\nbuild:\n\t@echo ok\n", "`make deploy`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target deploy is not defined"},
		},
		{
			name:    "phony_with_variable",
			tracked: withMakefileAndDoc(".PHONY: deploy\ndeploy: FLAGS += -x\nbuild:\n\t@echo ok\n", "`make deploy`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target deploy is not defined"},
		},
		{
			name:    "info_call",
			tracked: withMakefileAndDoc("$(info note: here)\nbuild:\n\t@echo ok\n", "`make note`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target note is not defined"},
		},
		{
			name:    "variable_value",
			tracked: withMakefileAndDoc("V := a:b\nbuild:\n\t@echo ok\n", "`make V`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target V is not defined"},
		},
	}
}

// makefileSilentCases returns Makefile rule forms that define real targets and produce no finding.
func makefileSilentCases() []runCase {
	included := withMakefileAndDoc("include rules.mk\n", "`make inc`")
	included["rules.mk"] = "inc:\n\t@echo ok\n"
	return []runCase{
		{
			name:    "continued_target_list",
			tracked: withMakefileAndDoc("alpha beta \\\n gamma:\n\t@echo ok\n", "`make alpha beta gamma`"),
			wantOut: []string{"checked"},
		},
		{
			name:    "space_indented_rule",
			tracked: withMakefileAndDoc("ifndef SKIP\n  spaced:\n\t@echo ok\nendif\n", "`make spaced`"),
			wantOut: []string{"checked"},
		},
		{
			name:    "double_colon",
			tracked: withMakefileAndDoc("build:\n\t@echo b\ndbl:: build\n\t@echo d\n", "`make dbl`"),
			wantOut: []string{"checked"},
		},
		{
			name:    "empty_rule",
			tracked: withMakefileAndDoc("FORCE:\n", "`make FORCE`"),
			wantOut: []string{"checked"},
		},
		{
			name:    "phony_with_prerequisites",
			tracked: withMakefileAndDoc(".PHONY: agg build\nagg: build\nbuild:\n\t@echo ok\n", "`make agg`"),
			wantOut: []string{"checked"},
		},
		{
			name:    "included_rule",
			tracked: included,
			wantOut: []string{"checked"},
		},
		{
			name:    "generated_include_rule",
			tracked: withMakefileAndDoc("build:\n\t@echo ok\ninclude gen.mk\ngen.mk:\n\t@printf 'made:\\n\\t@echo ok\\n' > $@\n", "`make made`"),
			wantOut: []string{"checked"},
		},
	}
}

// TestMakeDatabaseRun checks recipe suppression and broken-Makefile error handling.
func TestMakeDatabaseRun(t *testing.T) {
	t.Parallel()
	t.Run("plus_recipe_not_run", func(t *testing.T) {
		t.Parallel()
		makefile := ".PHONY: all sub other\nall: sub\n\t+@touch RAN\nsub:\n\t$(MAKE) other\nother:\n\t@touch RAN\n"
		dir := repo(t, withMakefileAndDoc(makefile, "`make all sub other`"), nil)
		assertRun(t, []string{"-root", dir}, "", []string{"checked"})
		if _, err := os.Stat(filepath.Join(dir, "RAN")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("stat RAN after run: err = %v, want os.ErrNotExist", err)
		}
	})
	t.Run("section_text_in_recipe", func(t *testing.T) {
		t.Parallel()
		makefile := "first:\n\t@printf x \\\n# files hash-table stats:\n\nbuild:\n\t@printf y \\\n# Files\n\nlast:\n\t@:\n"
		dir := repo(t, withMakefileAndDoc(makefile, "`make first build last nope`"), nil)
		assertRun(t, []string{"-root", dir}, "1 finding(s)", []string{"make target nope is not defined"})
	})
	t.Run("header_text_in_pattern_recipe", func(t *testing.T) {
		t.Parallel()
		makefile := "build:\n\t@:\nx/%.o:\n\t@printf x \\\n# Files\n\nlast:\n\t@:\n"
		dir := repo(t, withMakefileAndDoc(makefile, "`make build last nope`"), nil)
		assertRun(t, []string{"-root", dir}, "1 finding(s)", []string{"make target nope is not defined"})
	})
	t.Run("broken_makefile", func(t *testing.T) {
		t.Parallel()
		dir := repo(t, withMakefileAndDoc("ifeq (\nbuild:\n\t@echo ok\n", "`make nope`"), nil)
		var out bytes.Buffer
		err := run(t.Context(), []string{"-root", dir}, &out)
		if err == nil || !strings.Contains(err.Error(), "make") {
			t.Fatalf("run error = %v, want one naming make", err)
		}
		if strings.Contains(err.Error(), "finding") || out.Len() != 0 {
			t.Fatalf("broken Makefile produced findings: err = %v, out = %q", err, out.String())
		}
	})
}

// TestInheritedMakeflags checks that inherited MAKEFLAGS and LC_ALL values do not alter target discovery.
func TestInheritedMakeflags(t *testing.T) {
	dir := repo(t, withDoc("`make build` and `make nope`"), nil)
	var wantOut bytes.Buffer
	wantErr := run(t.Context(), []string{"-root", dir}, &wantOut)
	if wantErr == nil || !strings.Contains(wantErr.Error(), "1 finding(s)") {
		t.Fatalf("baseline error = %v, want 1 finding(s)", wantErr)
	}
	t.Setenv("MAKEFLAGS", "--no-such-flag -C /nonexistent")
	t.Setenv("MFLAGS", "--no-such-flag")
	t.Setenv("GNUMAKEFLAGS", "--no-such-flag")
	t.Setenv("MAKEFILES", "/nonexistent")
	t.Setenv("MAKELEVEL", "3")
	t.Setenv("LC_ALL", "de_DE.UTF-8")
	t.Setenv("LANGUAGE", "de")
	var gotOut bytes.Buffer
	gotErr := run(t.Context(), []string{"-root", dir}, &gotOut)
	if gotErr == nil || gotErr.Error() != wantErr.Error() {
		t.Fatalf("error with MAKEFLAGS/LC_ALL = %v, want %v", gotErr, wantErr)
	}
	if gotOut.String() != wantOut.String() {
		t.Fatalf("output with MAKEFLAGS/LC_ALL = %q, want %q", gotOut.String(), wantOut.String())
	}
}

// parseDBCase describes one unit-test input and expected result for parseMakeDatabase.
type parseDBCase struct {
	name    string
	db      string
	want    []string
	wantErr string
}

// TestParseMakeDatabase checks missing section boundaries, Make 3.81 recipe wording, and entry filtering.
func TestParseMakeDatabase(t *testing.T) {
	t.Parallel()
	for _, tc := range append(parseMakeDatabaseCases(), parseRecipeTextCases()...) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, _, err := parseMakeDatabase(tc.db)
			assertParsedTargets(t, got, err, tc.want, tc.wantErr)
		})
	}
}

// parseMakeDatabaseCases returns unit-test cases for the GNU Make # Files database parser.
func parseMakeDatabaseCases() []parseDBCase {
	return []parseDBCase{
		{
			name:    "missing_files_line",
			db:      "# Make data base\n\nbuild:\n\t@echo ok\n\n# files hash-table stats:\n",
			wantErr: "# Files",
		},
		{
			name:    "missing_end_line",
			db:      "# Files\n\nbuild:\n#  recipe to execute (from 'Makefile', line 1):\n\t@echo ok\n",
			wantErr: "# files hash-table stats",
		},
		{
			name: "commands_to_execute_wording",
			db: "# Files\n\n" +
				"legacy:\n#  Phony target (prerequisite of .PHONY).\n#  commands to execute (from `Makefile', line 2):\n\t@echo ok\n\n" +
				"undeclared:\n#  Phony target (prerequisite of .PHONY).\n\n" +
				"# files hash-table stats:\n",
			want: []string{"legacy"},
		},
		{
			name: "blank_looking_recipe_and_crlf",
			db: "# Files\r\n\r\n" +
				".PHONY: build only\r\n\r\n" +
				"guiderefs-list-targets:\r\n\r\n" +
				"# makefile (from 'Makefile', line 2)\r\n" +
				"only: FLAGS += -x\r\n" +
				"only:\r\n" +
				"#  Phony target (prerequisite of .PHONY).\r\n\r\n" +
				"build:\r\n" +
				"#  Phony target (prerequisite of .PHONY).\r\n" +
				"#  recipe to execute (from 'Makefile', line 5):\r\n" +
				"\t@echo a\r\n" +
				"\t\r\n" +
				"\tnamed: inside_recipe\r\n\r\n" +
				"# files hash-table stats:\r\n",
			want: []string{"build"},
		},
	}
}

// parseRecipeTextCases returns the cases where recipe text or a target name holds a colon.
func parseRecipeTextCases() []parseDBCase {
	return []parseDBCase{
		{
			name: "recipe_continuation_column_zero",
			db: "# Files\n\nbuild:\n#  recipe to execute (from 'Makefile', line 2):\n" +
				"\tdocker run a \\\nghost: b \\\nc\n\n# files hash-table stats:\n",
			want: []string{"build"},
		},
		{
			name: "recipe_continuation_spaces",
			db: "# Files\n\nbuild:\n#  recipe to execute (from 'Makefile', line 2):\n" +
				"\tdocker run a \\\n  img:latest\n\n# files hash-table stats:\n",
			want: []string{"build"},
		},
		{
			name: "custom_recipe_prefix",
			db: "# Files\n\nbuild:\n#  recipe to execute (from 'Makefile', line 3):\n" +
				"> @echo ghost: x\n\n# files hash-table stats:\n",
			want: []string{"build"},
		},
		{
			name: "commands_continuation_column_zero",
			db: "# Files\n\nbuild:\n#  commands to execute (from `Makefile', line 2):\n" +
				"\tdocker run a \\\nghost: b \\\nc\n\n# files hash-table stats:\n",
			want: []string{"build"},
		},
		{
			name: "last_database_counts",
			db:   "# Files\n\nold:\n#  recipe to execute (from 'Makefile', line 1):\n\t@:\n\n# files hash-table stats:\n# Files\n\nnew:\n#  recipe to execute (from 'gen.mk', line 1):\n\t@:\n\n# files hash-table stats:\n",
			want: []string{"new"},
		},
		{
			name: "header_text_in_recipe",
			db:   "# Files\n\nbuild:\n#  recipe to execute (from 'Makefile', line 2):\n\t@printf x \\\n# Files\n\nother:\n#  recipe to execute (from 'Makefile', line 6):\n\t@:\n\n# files hash-table stats:\n",
			want: []string{"build", "other"},
		},
		{
			name: "footer_text_in_recipe",
			db:   "# Files\n\nbuild:\n#  recipe to execute (from 'Makefile', line 2):\n\t@printf x \\\n# files hash-table stats:\n\nother:\n#  recipe to execute (from 'Makefile', line 6):\n\t@:\n\n# files hash-table stats:\n",
			want: []string{"build", "other"},
		},
		{
			name: "colon_in_target",
			db:   "# Files\n\nfoo:bar: a:b\n\ntwo::\n#  recipe to execute (from 'Makefile', line 1):\n\t@:\n\n# files hash-table stats:\n",
			want: []string{"foo:bar", "two"},
		},
	}
}

// assertParsedTargets compares the target set and error from parseMakeDatabase against expected values.
func assertParsedTargets(t *testing.T, got map[string]bool, err error, want []string, wantErr string) {
	t.Helper()
	if wantErr != "" {
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("parseMakeDatabase error = %v, want substring %q", err, wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("parseMakeDatabase unexpected error: %v", err)
	}
	names := make([]string, 0, len(got))
	for name := range got {
		names = append(names, name)
	}
	slices.Sort(names)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("parseMakeDatabase targets = %q, want %q", names, want)
	}
}

// TestEmptyPhonyRules checks that a .PHONY target with an empty rule is defined and a name that only .PHONY lists is not.
func TestEmptyPhonyRules(t *testing.T) {
	t.Parallel()
	included := withMakefileAndDoc(".PHONY: inc\ninclude rules.mk\n", "`make inc`")
	included["rules.mk"] = "inc:\n"
	runCases(t, []runCase{
		{name: "root_file", tracked: withMakefileAndDoc(".PHONY: empty\nempty:\n", "`make empty`"), wantOut: []string{"checked"}},
		{name: "included_file", tracked: included, wantOut: []string{"checked"}},
		{name: "name_from_variable", tracked: withMakefileAndDoc("N := empty\n.PHONY: $(N)\n$(N):\n", "`make empty`"), wantOut: []string{"checked"}},
		{name: "leading_dot", tracked: withMakefileAndDoc(".PHONY: .empty\n.empty:\n", "`make .empty`"), wantOut: []string{"checked"}},
		{name: "leading_slash", tracked: withMakefileAndDoc(".PHONY: /empty\n/empty:\n", "`make /empty`"), wantOut: []string{"checked"}},
		{name: "leading_plus", tracked: withMakefileAndDoc(".PHONY: +empty\n+empty:\n", "`make +empty`"), wantOut: []string{"checked"}},
		{
			name:    "bare_leading_dot",
			tracked: withMakefileAndDoc(".PHONY: .bare\nbuild:\n", "`make .bare`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target .bare is not defined"},
		},
		{
			name:    "percent_name_beside_empty_rule",
			tracked: withMakefileAndDoc(".PHONY: a%b empty\nempty:\n", "`make a%b empty`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target a%b is not defined"},
		},
		{name: "double_colon", tracked: withMakefileAndDoc(".PHONY: empty\nempty::\n", "`make empty`"), wantOut: []string{"checked"}},
		{
			name:    "several_rules_and_one_bare_name",
			tracked: withMakefileAndDoc(".PHONY: a b bare c\na:\nb:\nc:\n", "`make a b bare c`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target bare is not defined"},
		},
		{
			name:    "rule_in_false_condition",
			tracked: withMakefileAndDoc(".PHONY: off\nbuild:\nifdef NOT_SET\noff:\nendif\n", "`make off`"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:1: make target off is not defined"},
		},
		{name: "name_that_needs_quoting", tracked: withMakefileAndDoc(".PHONY: a\\:b empty\nempty:\n", "`make empty`"), wantOut: []string{"checked"}},
		{
			name:    "make_fails_on_second_read",
			tracked: withMakefileAndDoc("$(if $(wildcard seen),$(error second read))$(shell touch seen)\n.PHONY: bare\nbuild:\n", "`make build`"),
			wantErr: "second read",
		},
	})
}

// TestEmptyPhonyRuleNames checks discovery of empty phony rules whose names contain punctuation.
func TestEmptyPhonyRuleNames(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		makefile string
		want     []string
	}{
		{name: "embedded_punctuation", makefile: ".PHONY: check@local a,b\ncheck@local:\na,b:\n", want: []string{"check@local", "a,b"}},
		{name: "leading_punctuation", makefile: ".PHONY: @local ,local\n@local:\n,local:\n", want: []string{"@local", ",local"}},
		{name: "single_character", makefile: ".PHONY: @ ,\n@:\n,:\n", want: []string{"@", ","}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := repo(t, withFile("Makefile", tc.makefile), nil)
			targets, err := makeTargets(t.Context(), dir, []string{"Makefile"})
			assertParsedTargets(t, targets, err, tc.want, "")
		})
	}
}

// TestMakeEnv checks case-insensitive removal of inherited make and locale variables and LC_ALL=C injection.
func TestMakeEnv(t *testing.T) {
	t.Parallel()
	in := []string{
		"PATH=/usr/bin",
		"MAKEFLAGS=-j4",
		"mflags=-k",
		"MAKELEVEL=2",
		"Makefiles=extra.mk",
		"GNUMAKEFLAGS=--trace",
		"LC_ALL=de_DE.UTF-8",
		"language=de",
		"HOME=/tmp/home",
	}
	want := []string{"PATH=/usr/bin", "HOME=/tmp/home", "LC_ALL=C"}
	if got := makeEnv(in); !slices.Equal(got, want) {
		t.Fatalf("makeEnv() = %q, want %q", got, want)
	}
}

// TestFallbackContinuedLines checks backslash-continued commands inside code blocks that fall back to line parsing.
func TestFallbackContinuedLines(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{
			name:    "continued_command_reports_target_line",
			tracked: withDoc("```sh\nmake test-<module>\nmake build \\\n  nope\n```"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:4: make target nope is not defined"},
		},
		{
			name:    "continued_unparsed_silent_and_next_line_read",
			tracked: withDoc("```sh\nmake test-<module>\nmake bad \\\n  (\nmake nope\n```"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:5: make target nope is not defined"},
		},
		{
			name:    "continued_unparsed_silent",
			tracked: withDoc("```sh\nmake test-<module>\nmake nope \\\n  (\nmake build\n```"),
			wantOut: []string{"checked"},
		},
		{
			name:    "even_backslashes_not_continued",
			tracked: withDoc("```sh\nmake test-<module>\nmake nope FOO=a\\\\\nmake (\n```"),
			wantErr: "1 finding(s)",
			wantOut: []string{"README.md:3: make target nope is not defined"},
		},
		{
			name:    "continued_unparsed_cd_stops_block",
			tracked: withDoc("```sh\nmake test-<module>\necho ok && \\\n  (cd web\nmake nope\n```"),
			wantOut: []string{"checked"},
		},
	})
}

// TestFallbackDataRegions checks that fallback distinguishes shell data from commands and console prose.
func TestFallbackDataRegions(t *testing.T) {
	t.Parallel()
	runCases(t, []runCase{
		{name: "heredoc", tracked: withDoc("```sh\ncat > worker.sh <<'EOF'\nmake nope\nEOF\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "tab_stripped_heredoc", tracked: withDoc("```sh\ncat > worker.sh <<-EOF\nmake nope\n\tEOF\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "multiline_quote", tracked: withDoc("```sh\necho \"first\nmake nope\nlast\"\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "target_after_heredoc", tracked: withDoc("```sh\ncat > worker.sh <<'EOF'\nmake nope\nEOF\nmake nope\nmake test-<module>\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:5: make target nope is not defined"}},
		{name: "unclosed_heredoc", tracked: withDoc("```sh\ncat > worker.sh <<'EOF'\nmake nope\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "unclosed_heredoc_after_error", tracked: withDoc("```sh\nmake test-<module>\ncat <<'EOF'\nmake nope\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "console_apostrophes", tracked: withDoc("```console\ndon't\nmake nope\ncan't\nmake test-<module>\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:3: make target nope is not defined"}},
		{name: "console_heredoc", tracked: withDoc("```console\ncat > worker.sh <<'EOF'\nmake nope\nEOF\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "target_in_joined_command", tracked: withDoc("```sh\necho \"first\nlast\" && make nope\nmake test-<module>\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:3: make target nope is not defined"}},
		{name: "quote_at_bound", tracked: withDoc("```sh\necho \"first\nmake nope\n" + strings.Repeat("body\n", 62) + "last\"\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "quote_beyond_bound", tracked: withDoc("```sh\necho \"first\nmake nope\n" + strings.Repeat("body\n", 63) + "last\"\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "single_quote_beyond_bound", tracked: withDoc("```sh\necho 'first\n" + strings.Repeat("body\n", 70) + "make nope\nlast'\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "unclosed_quote_after_error", tracked: withDoc("```sh\nmake test-<module>\necho \"first\nmake nope\n```"), wantOut: []string{"checked"}},
		{name: "command_before_open_quote", tracked: withDoc("```sh\nmake nope\nmake test-<module>\necho \"first\nmake build\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "open_group_is_no_quote", tracked: withDoc("```sh\nmake test-<module>\n(echo first\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:4: make target nope is not defined"}},
		{name: "console_quote_beyond_bound", tracked: withDoc("```console\ncan't open\n" + strings.Repeat("body\n", 70) + "make nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:73: make target nope is not defined"}},
		{name: "heredoc_at_bound", tracked: withDoc("```sh\ncat <<'EOF'\nmake nope\n" + strings.Repeat("body\n", 62) + "EOF\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "heredoc_beyond_bound", tracked: withDoc("```sh\ncat <<'EOF'\nmake nope\n" + strings.Repeat("body\n", 63) + "EOF\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "unclosed_heredoc_beyond_bound", tracked: withDoc("```sh\ncat <<'EOF'\n" + strings.Repeat("body\n", 65) + "make nope\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "unclosed_heredoc_after_error_beyond_bound", tracked: withDoc("```sh\nmake test-<module>\ncat <<'EOF'\n" + strings.Repeat("body\n", 65) + "make nope\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "command_with_heredoc_beyond_bound", tracked: withDoc("```sh\nmake nope <<'EOF'\n" + strings.Repeat("body\n", 64) + "EOF\nmake test-<module>\n```"), wantOut: []string{"checked"}},
		{name: "multiple_heredocs", tracked: withDoc("```sh\ncat <<'ONE' <<-'TWO'\nmake nope\nONE\nmake nope\n\tTWO\nmake nope\nmake test-<module>\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:7: make target nope is not defined"}},
	})
}

// makeTargetReportCases returns cases where one undefined make target is reported on its source line.
func makeTargetReportCases() []runCase {
	return []runCase{
		{name: "span_undefined", tracked: withDoc("run `make nope` now"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined in Makefile; name a target the Makefile defines"}},
		{name: "fence_undefined", tracked: withDoc("text\n```sh\n$ make build\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:4: make target nope is not defined"}},
		{name: "tilde_fence_undefined", tracked: withDoc("~~~\nGOWORK=off make nope # make other\n~~~"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "second_target", tracked: withDoc("`make build nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "escaped_backslash_ends_command", tracked: withDoc("```sh\nmake nope; echo \\\\\n)\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "shell_quote_longer_than_lookahead", tracked: withDoc("```sh\necho \"first\n" + strings.Repeat("make inside\n", fallbackLookahead+1) + "last\"\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:69: make target nope is not defined"}},
		{name: "chained_command", tracked: withDoc("`make build && make nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "fence_continued_line", tracked: withDoc("```sh\nmake \\\n  nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:3: make target nope is not defined"}},
		{name: "blockquote_fence", tracked: withDoc("> ```sh\n> make build\n> make nope\n> ```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:3: make target nope is not defined"}},
		{name: "triple_backtick_span_then_prose", tracked: withDoc("```make nope```\nmake nope"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "multiline_code_span", tracked: withDoc("run `make\nnope` now"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "stray_backtick_before_double_span", tracked: withDoc("stray ` then ``make nope``"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "double_quoted_target", tracked: withDoc("`make \"nope\"`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "redirect_before_target", tracked: withDoc("`make >build.log nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "redirect_between_targets", tracked: withDoc("`make build >build.log nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "input_redirect_before_target", tracked: withDoc("`make <input.txt nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "spaced_input_redirect", tracked: withDoc("`make < input.txt nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "input_redirect_between_targets", tracked: withDoc("`make build <input.txt nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "input_redirect_after_target", tracked: withDoc("`make nope <input.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "input_and_output_redirect", tracked: withDoc("`make <input.txt nope >out.log`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "background_make", tracked: withDoc("`make build & make nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "subshell_make", tracked: withDoc("`(make nope)`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "if_cond_make", tracked: withDoc("`if make nope; then echo x; fi`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "fence_parse_error_fallback", tracked: withDoc("```sh\nmake (\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:3: make target nope is not defined"}},
		{name: "indented_code_block", tracked: withDoc("paragraph\n\n    make nope"), wantErr: "1 finding(s)", wantOut: []string{"README.md:3: make target nope is not defined"}},
		{name: "list_item_fence", tracked: withDoc("- item\n\n  ```bash\n  make nope\n  ```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:4: make target nope is not defined"}},
		{name: "shell_fence", tracked: withDoc("```shell\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "zsh_fence", tracked: withDoc("```zsh\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "console_fence", tracked: withDoc("```console\n$ make nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "text_fence", tracked: withDoc("```text\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "quote_across_lines_console", tracked: withDoc("```console\n$ make build\nerror: can't open cache\n$ make nope\nit won't retry\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:4: make target nope is not defined"}},
		{name: "quote_across_lines_text", tracked: withDoc("```text\n$ make build\nerror: can't open cache\n$ make nope\nit won't retry\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:4: make target nope is not defined"}},
		{name: "quote_across_lines_double_text", tracked: withDoc("```text\n$ make build\nerror: \"cache unavailable\n$ make nope\nretry later\"\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:4: make target nope is not defined"}},
		{name: "quote_across_lines_no_language", tracked: withDoc("```\n$ make build\nerror: can't open cache\n$ make nope\nit won't retry\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:4: make target nope is not defined"}},
		{name: "quote_across_lines_indented", tracked: withDoc("    $ make build\n    error: can't open cache\n    $ make nope\n    it won't retry\n"), wantErr: "1 finding(s)", wantOut: []string{"README.md:3: make target nope is not defined"}},
		{name: "bash_fence_uppercase", tracked: withDoc("```Bash\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "shell_session_fence", tracked: withDoc("```shell-session\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "sh_session_fence", tracked: withDoc("```sh-session\nmake nope\n```"), wantErr: "1 finding(s)", wantOut: []string{"README.md:2: make target nope is not defined"}},
		{name: "command_substitution_make", tracked: withDoc("`echo $(make nope)`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "time_make", tracked: withDoc("`time make nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "pipe_make", tracked: withDoc("`make nope | cat`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "redirect_merge_stderr", tracked: withDoc("`make nope > out.txt 2>&1`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "redirect_direct_merge", tracked: withDoc("`make nope >& out.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "phony_only", tracked: withDoc("`make deploy`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target deploy is not defined"}},
		{name: "variable_is_no_target", tracked: withDoc("`make CC`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target CC is not defined"}},
		{name: "assignment_quoted_single", tracked: withDoc("`make 'V=1' nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_quoted_double_spaces", tracked: withDoc("`make \"ARGS=-run X\" nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_quoted_double_dynamic", tracked: withDoc("`make \"ARGS=$X\" nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_hyphen_name", tracked: withDoc("`make go-flags=1 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_dot_name", tracked: withDoc("`make a.b=1 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_double_colon", tracked: withDoc("`make X::=1 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_triple_colon", tracked: withDoc("`make X:::=1 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_append_operator", tracked: withDoc("`make X+=1 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "assignment_shell_operator", tracked: withDoc("`make X!=cmd nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
	}
}

// makeTargetComputedOptionCases returns cases where an option takes a computed value and the target after it is still reported.
func makeTargetComputedOptionCases() []runCase {
	return []runCase{
		{name: "dynamic_short_jobs", tracked: withDoc("`make -j$(nproc) nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_jobs_quoted", tracked: withDoc("`make -j\"$(nproc)\" nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_jobs_following_number", tracked: withDoc("`make -j$N 4 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_jobs_static_operand", tracked: withDoc("`make -j4$N 8 nope`"), wantErr: "2 finding(s)", wantOut: []string{"README.md:1: make target 8 is not defined", "README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_load", tracked: withDoc("`make -l$LOAD nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_load_following_number", tracked: withDoc("`make -l$N 2.5 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_include_static_operand", tracked: withDoc("`make -Iinc/$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_include_quoted_static_operand", tracked: withDoc("`make -I\"inc/$X\" nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_old_file_static_operand", tracked: withDoc("`make -oobj/$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_what_if_static_operand", tracked: withDoc("`make -Wsrc/$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_long_jobs", tracked: withDoc("`make --jobs=$(nproc) nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_long_load_average", tracked: withDoc("`make --load-average=$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_long_max_load", tracked: withDoc("`make --max-load=$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_short_output_sync", tracked: withDoc("`make -O$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_long_output_sync", tracked: withDoc("`make --output-sync=$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "dynamic_long_include", tracked: withDoc("`make --include-dir=$X nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
	}
}

// makeTargetSkippedCases returns cases where non-target words are skipped and the undefined target is still reported.
func makeTargetSkippedCases() []runCase {
	return []runCase{
		{name: "understood_placeholders", tracked: withDoc("`make '<target>' 'a<b' 'c>d' a*b {x y} ... nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "understood_current_dir_prefix", tracked: withDoc("`make ./build .//build ././build ./nope a/./build`"), wantErr: "2 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined", "README.md:1: make target a/./build is not defined"}},
		{name: "current_dir_goal_defined", tracked: withMakefileAndDoc("./: ;\n", "`make ./ ././ .// nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "empty_argument", tracked: withDoc("`make '' nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "current_dir_goal_undefined", tracked: withDoc("`make ./`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target ./ is not defined"}},
		{name: "understood_plain_assignments", tracked: withDoc("`make CC=x CXX:=g++ FLAGS+=-O2 SUB?=a/b-1.2 DYN=$V nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "understood_short_options", tracked: withDoc("`make -B -s -BeiknpqrRsStw -O -Oline nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "understood_short_jobs_two", tracked: withDoc("`make -j 2 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "understood_short_jobs", tracked: withDoc("`make -j -j4 -j 2 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "understood_long_options", tracked: withDoc("`make --always-make --dry-run --just-print --recon --keep-going --no-keep-going --stop --ignore-errors --question --quiet --silent --touch --no-print-directory --print-directory --no-builtin-rules --no-builtin-variables --environment-overrides --warn-undefined-variables --print-data-base --trace --jobs --jobs=4 --jobs 2 --load-average --load-average=2 --max-load=2.5 --output-sync --output-sync=line --include-dir=inc --old-file=old --assume-old=old --what-if=main.go --new-file=main.go --assume-new=main.go nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "include_option_reports_target", tracked: withDoc("`make -I inc nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "old_file_option_reports_target", tracked: withDoc("`make -o foo nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "what_if_option_reports_target", tracked: withDoc("`make -W main.go nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "load_option_reports_target", tracked: withDoc("`make -l 2.5 nope`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
	}
}

// makeTargetSilentCases returns cases where valid targets, consumed operands, unread flags, or non-shell fences produce no finding.
func makeTargetSilentCases() []runCase {
	return []runCase{
		{name: "after_fence_is_prose", tracked: withDoc("```\nmake build\n```\nmake nope"), wantOut: []string{"checked"}},
		{name: "defined_target", tracked: withDoc("`make build` and `cd x && make test`"), wantOut: []string{"checked"}},
		{name: "prose_make", tracked: withDoc("make the change, then make nope happen"), wantOut: []string{"checked"}},
		{name: "assignment_single_quoted_make", tracked: withDoc("`make build MESSAGE='ok && make nope && ok'`"), wantOut: []string{"checked"}},
		{name: "subst_assignment_spaces", tracked: withDoc("`make build X=$(git rev-parse HEAD)`"), wantOut: []string{"checked"}},
		{name: "quoted_assignment_spaces", tracked: withDoc("`make build ARGS=\"run this now\"`"), wantOut: []string{"checked"}},
		{name: "long_jobs_two_build", tracked: withDoc("`make --jobs 2 build`"), wantOut: []string{"checked"}},
		{name: "long_jobs_value", tracked: withDoc("`make --jobs 4 build`"), wantOut: []string{"checked"}},
		{name: "short_load_two_build", tracked: withDoc("`make -l 2 build`"), wantOut: []string{"checked"}},
		{name: "short_include_build", tracked: withDoc("`make -I inc build`"), wantOut: []string{"checked"}},
		{name: "short_old_file_nope_build", tracked: withDoc("`make -o nope build`"), wantOut: []string{"checked"}},
		{name: "short_what_if_build", tracked: withDoc("`make -W main.go build`"), wantOut: []string{"checked"}},
		{name: "bundled_short_c", tracked: withDoc("`make -sC web nope`"), wantOut: []string{"checked"}},
		{name: "bundled_short_f", tracked: withDoc("`make -kf other.mk nope`"), wantOut: []string{"checked"}},
		{name: "dynamic_flags_unread", tracked: withDoc("`make $FLAGS nope`"), wantOut: []string{"checked"}},
		{name: "dynamic_jobs_unattached_unread", tracked: withDoc("`make -j $(nproc) nope`"), wantOut: []string{"checked"}},
		{name: "dynamic_short_include_quoted_unread", tracked: withDoc("`make -I\"$X\" nope build`"), wantOut: []string{"checked"}},
		{name: "dynamic_short_include_unread", tracked: withDoc("`make -I$X nope`"), wantOut: []string{"checked"}},
		{name: "dynamic_short_include_bundle_unread", tracked: withDoc("`make -kI$X nope`"), wantOut: []string{"checked"}},
		{name: "dynamic_short_old_file_unread", tracked: withDoc("`make -o$X nope`"), wantOut: []string{"checked"}},
		{name: "dynamic_short_what_if_unread", tracked: withDoc("`make -W$X nope`"), wantOut: []string{"checked"}},
		{name: "dynamic_short_include_discards_earlier_target", tracked: withDoc("`make nope -I$X build`"), wantOut: []string{"checked"}},
		{name: "placeholder_assignment_unread", tracked: withDoc("`make <x>=1 build`"), wantOut: []string{"checked"}},
		{name: "quote_in_shell_block", tracked: withDoc("```sh\necho 'first\nmake nope\nlast'\n```"), wantOut: []string{"checked"}},
		{name: "cd_before_make_undefined", tracked: withDoc("`cd web && make nope`"), wantOut: []string{"checked"}},
		{name: "pushd_before_make_undefined", tracked: withDoc("`pushd web && make nope`"), wantOut: []string{"checked"}},
		{name: "unquoted_placeholder", tracked: withDoc("`make test-<module> nope`"), wantOut: []string{"checked"}},
		{name: "whole_word_placeholder", tracked: withDoc("`make <module> nope`"), wantOut: []string{"checked"}},
		{name: "spaced_placeholder", tracked: withDoc("`make <target name> nope`"), wantOut: []string{"checked"}},
		{name: "spaced_placeholder_glued", tracked: withDoc("`make test-<module name> nope`"), wantOut: []string{"checked"}},
		{name: "three_word_placeholder", tracked: withDoc("`make nope <the target name>`"), wantOut: []string{"checked"}},
		{name: "spaced_placeholder_value", tracked: withDoc("`make PKG=<pkg path> nope`"), wantOut: []string{"checked"}},
		{name: "spaced_placeholder_suffix", tracked: withDoc("`make <module name>-test nope`"), wantOut: []string{"checked"}},
		{name: "two_spaced_placeholders", tracked: withDoc("`make <first one> <second one> nope`"), wantOut: []string{"checked"}},
		{name: "spaced_placeholder_in_fence", tracked: withDoc("```sh\nmake <target name> nope\nV=<the value>\n```"), wantOut: []string{"checked"}},
		{name: "redirections_with_spaces", tracked: withDoc("`make nope < in.txt > out.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "glued_input_spaced_output", tracked: withDoc("`make nope <in.txt >out.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "glued_output", tracked: withDoc("`make nope>out.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "two_glued_inputs", tracked: withDoc("`make nope <a.txt<b.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "two_glued_outputs", tracked: withDoc("`make nope >a.txt>b.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "spaced_input_glued_output", tracked: withDoc("`make nope < in.txt>out.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "output_before_input", tracked: withDoc("`make nope >out.txt <in.txt`"), wantErr: "1 finding(s)", wantOut: []string{"README.md:1: make target nope is not defined"}},
		{name: "input_redirect_defined_target", tracked: withDoc("`make <input.txt build`"), wantOut: []string{"checked"}},
		{name: "unparsed_cd_line", tracked: withDoc("```sh\n(cd web\nmake nope\n```"), wantOut: []string{"checked"}},
		{name: "go_fence_ignored", tracked: withDoc("```go\nmake nope\n```"), wantOut: []string{"checked"}},
		{name: "background_wait", tracked: withDoc("`make build & wait`"), wantOut: []string{"checked"}},
		{name: "backslash_line_end", tracked: withDoc("```\nmake nope \\\n```"), wantOut: []string{"checked"}},
		{name: "backslash_after_redirect", tracked: withDoc("```\nmake nope > out.txt \\\n```"), wantOut: []string{"checked"}},
		{name: "unread_discards_earlier_target", tracked: withDoc("`make nope $(T)` `make nope ${T}` ``make nope `cmd` ``"), wantOut: []string{"checked"}},
		{name: "unread_parens_and_backslash", tracked: withDoc("`make nope (sub` `make nope sub)` `make nope a\\ b ok`"), wantOut: []string{"checked"}},
		{name: "other_makefile", tracked: withDoc("`make -C sub nope` and `make nope -f other.mk`"), wantOut: []string{"checked"}},
		{name: "third_party", tracked: withFile("third_party/x/README.md", "`make nope`\n"), wantOut: []string{"checked"}},
	}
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
		{name: "nested_page", tracked: map[string]string{"Makefile": makefileBody, "go.mod": "module x\n", "docs/upstream/a-b/page.md": "page\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "1 finding(s)", wantOut: []string{"docs/upstream/a-b/page.md:1: upstream page is nested"}},
		{name: "nested_page_reference", tracked: map[string]string{"Makefile": makefileBody, "go.mod": "module x\n", "docs/upstream/a-b/page.md": "page\n", "AGENTS.readonly.md": "guide\n", "README.md": "docs/upstream/a-b/page.md\n"}, wantErr: "2 finding(s)", wantOut: []string{"docs/upstream/a-b/page.md:1: upstream page is nested", "README.md:1: reference to docs/upstream/a-b/page.md"}},
		{name: "page_without_module", tracked: map[string]string{"Makefile": makefileBody, "docs/upstream/no-module.md": "page\n", "AGENTS.readonly.md": "guide\n"}, wantErr: "1 finding(s)", wantOut: []string{"docs/upstream/no-module.md:1: upstream page has no matching tracked go.mod directory"}},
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
		{name: "no_readonly", tracked: map[string]string{"Makefile": makefileBody, "foo/go.mod": "module x\n", "docs/upstream/foo.md": "page\n"}, wantErr: "1 finding(s)", wantOut: []string{"AGENTS.readonly.md:1: no tracked AGENTS.readonly.md"}},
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

// maxDurationRatio bounds the long-to-short duration ratio for a 16x longer line.
// Why: proportional work grows by about 16x while linear parts keep measured quadratic growth below the ideal 256x, so 64x separates larger quadratic costs without claiming to catch every one.
const maxDurationRatio = 64

// ledgerDir names the private-state folder checked in AGENTS.readonly.md.
const ledgerDir = ".workingdir/"

// maxMeasureAttempts bounds paired timing retries so transient host load spikes do not fail proportional work.
const maxMeasureAttempts = 3

// minShortDuration sets the minimum short-input sample duration so coarse timers resolve it.
const minShortDuration = 10 * time.Millisecond

// maxWorkRepeats bounds how many times one timed sample repeats fast work to reach minShortDuration.
const maxWorkRepeats = 512

// proportionalSample records the durations, repeat count, attempt count, and verdict of a proportionality check.
type proportionalSample struct {
	short    time.Duration
	long     time.Duration
	repeats  int
	attempts int
	ok       bool
}

// longLineTree holds a prepared fixture directory, its confined root, and its tracked file list.
type longLineTree struct {
	dir   string
	root  *os.Root
	files []string
}

// TestFallbackQuoteGrowth checks proportional work for repeated incomplete quotes in shell and console blocks.
func TestFallbackQuoteGrowth(t *testing.T) {
	t.Parallel()
	const shortLines = 64
	const longLines = 16 * shortLines
	for _, language := range []string{"sh", "console"} {
		t.Run(language, func(t *testing.T) {
			t.Parallel()
			prefix := "```" + language + "\n"
			short := []byte(prefix + strings.Repeat("echo \"$(\n", shortLines) + "make nope\nmake test-<module>\n```")
			long := []byte(prefix + strings.Repeat("echo \"$(\n", longLines) + "make nope\nmake test-<module>\n```")
			want := []targetRef{{name: "nope", line: longLines + 2}}
			if got := markdownMakeTargets(long); !slices.Equal(got, want) {
				t.Fatalf("markdownMakeTargets = %v, want %v", got, want)
			}
			assertProportional(t, len(short), len(long),
				func() { _ = markdownMakeTargets(short) },
				func() { _ = markdownMakeTargets(long) },
			)
		})
	}
}

// TestPlaceholderGrowth checks proportional work for one make command with many redirections.
func TestPlaceholderGrowth(t *testing.T) {
	t.Parallel()
	const shortPairs = 1024
	const longPairs = 16 * shortPairs
	short := []byte("```sh\nmake nope" + strings.Repeat(" <in >out", shortPairs) + "\n```")
	long := []byte("```sh\nmake nope" + strings.Repeat(" <in >out", longPairs) + "\n```")
	want := []targetRef{{name: "nope", line: 2}}
	if got := markdownMakeTargets(long); !slices.Equal(got, want) {
		t.Fatalf("markdownMakeTargets = %v, want %v", got, want)
	}
	assertProportional(t, len(short), len(long),
		func() { _ = markdownMakeTargets(short) },
		func() { _ = markdownMakeTargets(long) },
	)
}

// TestLedgerPathLongLine checks that one very long line of folder names costs time in proportion to its length.
func TestLedgerPathLongLine(t *testing.T) {
	t.Parallel()
	const (
		unit      = ledgerDir
		shortSize = 1 << 18
		longSize  = 1 << 22
	)
	shortLine := strings.Repeat(unit, shortSize/len(unit))
	longLine := strings.Repeat(unit, longSize/len(unit))
	if hasDirectLedgerPath(longLine) || !hasDirectLedgerPath(longLine+"STATE.md") {
		t.Error("want a ledger path only with a file name after the folders")
	}
	assertProportional(
		t, shortSize, longSize,
		func() { _ = hasDirectLedgerPath(shortLine) },
		func() { _ = hasDirectLedgerPath(longLine) },
	)
}

// TestRunLongLines checks that one very long line costs time in proportion to its length.
func TestRunLongLines(t *testing.T) {
	t.Parallel()
	const (
		shortSize = 1 << 16
		longSize  = 1 << 20
	)
	tests := []struct{ name, file, unit, wantErr, wantOut string }{
		{"one_word_of_folders", "README.md", "docs/upstream/", "1 finding(s)", "README.md:1: reference to docs/upstream/docs/upstream/"},
		{"one_word_of_pages", "README.md", "docs/upstream/foo.md;", "", ", 49932 reference(s) checked"},
		{"folders_before_marks", "README.md", "docs/upstream/!", "", ", 0 reference(s) checked"},
		{"one_word_of_marks", "README.md", "`*", "", ", 0 reference(s) checked"},
		{"many_pages", "README.md", "docs/upstream/foo.md ", "", ", 49932 reference(s) checked"},
		{"many_links", "README.md", "[a](docs/upstream/foo.md)", "", ", 41943 reference(s) checked"},
		{"readonly_ledger_without_handoff", "AGENTS.readonly.md", ledgerDir + "STATE.md ", "1 finding(s)", "AGENTS.readonly.md:1: private-state ledger duty lacks a read-only handoff"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			short := openLongLineTree(t, tc.file, tc.unit, shortSize)
			long := openLongLineTree(t, tc.file, tc.unit, longSize)
			assertRun(t, []string{"-root", long.dir}, tc.wantErr, []string{tc.wantOut})
			var shortErr, longErr error
			assertProportional(
				t, shortSize, longSize,
				func() { shortErr = check(t.Context(), short.dir, short.root, short.files, io.Discard) },
				func() { longErr = check(t.Context(), long.dir, long.root, long.files, io.Discard) },
			)
			assertCheckError(t, "short", tc.wantErr, shortErr)
			assertCheckError(t, "long", tc.wantErr, longErr)
		})
	}
}

// openLongLineTree builds one fixture repository with unit repeated up to size bytes in file and opens its root.
func openLongLineTree(t *testing.T, file, unit string, size int) longLineTree {
	t.Helper()
	line := strings.Repeat(unit, size/len(unit))
	dir := repo(t, longLineFiles(file, line), nil)
	files, err := trackedFiles(t.Context(), dir)
	if err != nil {
		t.Fatalf("trackedFiles(%s): %v", dir, err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("open root %s: %v", dir, err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Errorf("close root %s: %v", dir, closeErr)
		}
	})
	return longLineTree{dir: dir, root: root, files: files}
}

// longLineFiles places line in file within a minimal valid tracked tree.
func longLineFiles(file, line string) map[string]string {
	body := line + "\n"
	switch file {
	case "AGENTS.readonly.md":
		return readonlyFiles(body)
	case "README.md":
		return withDoc(line)
	default:
		return withFile(file, body)
	}
}

// assertCheckError checks that err matches wantErr once a timed check loop has finished.
func assertCheckError(t *testing.T, label, wantErr string, err error) {
	t.Helper()
	if wantErr == "" {
		if err != nil {
			t.Fatalf("%s check: unexpected error: %v", label, err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), wantErr) {
		t.Fatalf("%s check: got error %v, want one containing %q", label, err, wantErr)
	}
}

// TestIsProportional checks the pure duration-ratio decision across valid, boundary, quadratic, zero, and negative inputs.
func TestIsProportional(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		short time.Duration
		long  time.Duration
		want  bool
	}{
		{"sixteen_times_passes", 10 * time.Millisecond, 160 * time.Millisecond, true},
		{"sublinear_passes", 10 * time.Millisecond, 5 * time.Millisecond, true},
		{"short_positive_long_zero_passes", 10 * time.Millisecond, 0, true},
		{"boundary_64x_passes", 10 * time.Millisecond, 640 * time.Millisecond, true},
		{"just_above_64x_fails", 10 * time.Millisecond, 640*time.Millisecond + time.Nanosecond, false},
		{"quadratic_256x_fails", 10 * time.Millisecond, 2560 * time.Millisecond, false},
		{"both_zero_passes", 0, 0, true},
		{"short_zero_long_positive_fails", 0, time.Nanosecond, false},
		{"negative_short_fails", -time.Millisecond, 0, false},
		{"negative_long_fails", 10 * time.Millisecond, -time.Millisecond, false},
		{"both_negative_fails", -time.Millisecond, -time.Millisecond, false},
		{"large_durations_no_overflow", time.Duration(1 << 62), time.Duration(1 << 62), true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := isProportional(tc.short, tc.long); got != tc.want {
				t.Errorf("isProportional(%v, %v) = %v, want %v", tc.short, tc.long, got, tc.want)
			}
		})
	}
}

// TestMeasureProportional checks constant-cost work, retry after a first-attempt load spike, and zero-cost termination.
func TestMeasureProportional(t *testing.T) {
	t.Parallel()
	const (
		unit      = "x"
		shortSize = 400
		longSize  = 16 * shortSize
	)
	steadyShort := 27 * shortSize * time.Microsecond
	steadyLong := 27 * longSize * time.Microsecond
	tests := []struct {
		name            string
		byteCost        time.Duration
		firstLongFactor time.Duration
		want            proportionalSample
	}{
		{"constant_cost_per_byte", time.Microsecond, 1, proportionalSample{short: steadyShort, long: steadyLong, repeats: 27, attempts: 1, ok: true}},
		{"first_long_load_spike", time.Microsecond, 100, proportionalSample{short: steadyShort, long: steadyLong, repeats: 27, attempts: 2, ok: true}},
		{"zero_cost", 0, 1, proportionalSample{repeats: maxWorkRepeats, attempts: 1, ok: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var clock fakeClock
			got := measureProportional(unit, shortSize, longSize, clock.now, simulatedWork(&clock, longSize, tc.byteCost, tc.firstLongFactor))
			if got != tc.want {
				t.Errorf("measureProportional() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestMeasureProportionalQuadratic checks that measureProportional rejects a real quadratic folder rescan.
func TestMeasureProportionalQuadratic(t *testing.T) {
	t.Parallel()
	if got := quadraticFolderSearch(strings.Repeat(upstreamDir, 3)); got != 6 {
		t.Fatalf("quadraticFolderSearch = %d, want 6", got)
	}
	const (
		shortSize = 40 * len(upstreamDir)
		longSize  = 16 * shortSize
	)
	var clock fakeClock
	sample := measureProportional(upstreamDir, shortSize, longSize, clock.now, func(line string) {
		clock.advance(time.Duration(quadraticFolderSearch(line)) * time.Microsecond)
	})
	t.Logf(
		"quadratic short (%d bytes) = %v, long (%d bytes) = %v (limit %dx, repeats %d, attempts %d)",
		shortSize, sample.short, longSize, sample.long, maxDurationRatio, sample.repeats, sample.attempts,
	)
	if sample.ok {
		t.Fatalf(
			"quadratic search passed: short (%d bytes) = %v, long (%d bytes) = %v, limit = %dx",
			shortSize, sample.short, longSize, sample.long, maxDurationRatio,
		)
	}
	if sample.attempts != maxMeasureAttempts {
		t.Errorf("attempts = %d, want %d", sample.attempts, maxMeasureAttempts)
	}
}

// fakeClock advances only when a test adds simulated elapsed time.
type fakeClock struct {
	at time.Time
}

// now returns the current simulated time.
func (c *fakeClock) now() time.Time {
	return c.at
}

// advance moves the simulated time forward by d.
func (c *fakeClock) advance(d time.Duration) {
	c.at = c.at.Add(d)
}

// simulatedWork returns a work callback with a constant byte cost and a multiplier on attempt 1's long sample.
func simulatedWork(clock *fakeClock, longSize int, byteCost, firstLongFactor time.Duration) func(string) {
	phase := 0
	return func(line string) {
		if len(line) == longSize && phase == 0 {
			phase = 1
		}
		if len(line) != longSize && phase == 1 {
			phase = 2
		}
		cost := time.Duration(len(line)) * byteCost
		if phase == 1 {
			cost *= firstLongFactor
		}
		clock.advance(cost)
	}
}

// assertProportional fails t when paired work grows past maxDurationRatio between shortSize and longSize across all attempts.
func assertProportional(t *testing.T, shortSize, longSize int, shortWork, longWork func()) {
	t.Helper()
	sample := measureProportionalWork(time.Now, shortWork, longWork)
	if !sample.ok {
		t.Errorf(
			"long (%d bytes) took %v vs short (%d bytes) %v: exceeds limit %dx across %d attempts",
			longSize, sample.long, shortSize, sample.short, maxDurationRatio, sample.attempts,
		)
		return
	}
	t.Logf(
		"short (%d bytes) = %v, long (%d bytes) = %v (limit %dx, repeats %d, attempt %d)",
		shortSize, sample.short, longSize, sample.long, maxDurationRatio, sample.repeats, sample.attempts,
	)
}

// measureProportional builds short and long inputs outside the clock and times paired runs up to maxMeasureAttempts times.
func measureProportional(unit string, shortSize, longSize int, now func() time.Time, work func(string)) proportionalSample {
	shortLine := strings.Repeat(unit, shortSize/len(unit))
	longLine := strings.Repeat(unit, longSize/len(unit))
	return measureProportionalWork(now, func() { work(shortLine) }, func() { work(longLine) })
}

// measureProportionalWork times paired shortWork and longWork runs up to maxMeasureAttempts times.
func measureProportionalWork(now func() time.Time, shortWork, longWork func()) proportionalSample {
	repeats := 1
	var sample proportionalSample
	for attempt := range maxMeasureAttempts {
		short, long, used := measurePair(repeats, now, shortWork, longWork)
		repeats = used
		sample = proportionalSample{
			short:    short,
			long:     long,
			repeats:  used,
			attempts: attempt + 1,
			ok:       isProportional(short, long),
		}
		if sample.ok {
			return sample
		}
	}
	return sample
}

// measurePair runs shortWork and longWork back to back with the same repeat count, raising repeats until short reaches minShortDuration or maxWorkRepeats.
func measurePair(repeats int, now func() time.Time, shortWork, longWork func()) (short, long time.Duration, used int) {
	used = repeats
	for range maxWorkRepeats {
		short = timeRepeats(used, now, shortWork)
		if short >= minShortDuration || used >= maxWorkRepeats {
			break
		}
		used = nextRepeatCount(used, short)
	}
	long = timeRepeats(used, now, longWork)
	return short, long, used
}

// timeRepeats runs work count times and returns the elapsed duration from now.
func timeRepeats(count int, now func() time.Time, work func()) time.Duration {
	began := now()
	for range count {
		work()
	}
	return now().Sub(began)
}

// nextRepeatCount scales current repeats toward minShortDuration without exceeding maxWorkRepeats.
func nextRepeatCount(current int, elapsed time.Duration) int {
	if elapsed < time.Millisecond {
		return min(current*4, maxWorkRepeats)
	}
	// Why: 5% headroom reaches minShortDuration in one step from a millisecond sample without overshooting.
	target := minShortDuration + minShortDuration/20
	scaled := (int64(current)*int64(target) + int64(elapsed) - 1) / int64(elapsed)
	return int(min(scaled, int64(maxWorkRepeats)))
}

// isProportional reports whether long stays within maxDurationRatio times short.
func isProportional(short, long time.Duration) bool {
	if short < 0 || long < 0 {
		return false
	}
	if short == 0 {
		return long == 0
	}
	quotient := long / short
	return quotient < maxDurationRatio || (quotient == maxDurationRatio && long%short == 0)
}

// quadraticFolderSearch rescans line from the start at every upstreamDir occurrence.
func quadraticFolderSearch(line string) int {
	total := 0
	limit := len(line)/len(upstreamDir) + 1
	pos := 0
	for range limit {
		rel := strings.Index(line[pos:], upstreamDir)
		if rel < 0 {
			break
		}
		pos += rel + len(upstreamDir)
		prefix := line[:pos]
		at := 0
		for range limit {
			hit := strings.Index(prefix[at:], upstreamDir)
			if hit < 0 {
				break
			}
			total++
			at += hit + len(upstreamDir)
		}
	}
	return total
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

// makefileBody is the root Makefile of the shared fixture: it defines build and test, and names deploy only in .PHONY.
const makefileBody = ".PHONY: build test deploy\nCC := gcc\n# comment: not a target\nbuild test: ## help\n\techo ok\n"

// cleanFiles returns a minimal valid tracked tree.
func cleanFiles() map[string]string {
	return map[string]string{"Makefile": makefileBody, "foo/go.mod": "module x\n", "docs/upstream/foo.md": "page\n", "AGENTS.readonly.md": "guide\n"}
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

// withMakefileAndDoc returns a clean tracked tree with the given Makefile and README.md line.
func withMakefileAndDoc(makefile, doc string) map[string]string {
	files := withDoc(doc)
	files["Makefile"] = makefile
	return files
}

// requireMake locates make in PATH, failing on Linux and skipping with a reason on other systems.
func requireMake(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("make"); err != nil {
		if runtime.GOOS == "linux" {
			t.Fatalf("make is not in PATH on Linux: %v", err)
		}
		t.Skipf("skip: make is not in PATH on %s: %v", runtime.GOOS, err)
	}
}

// repo creates a Git repository containing tracked and untracked fixture files.
func repo(t *testing.T, tracked, untracked map[string]string) string {
	t.Helper()
	requireMake(t)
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
