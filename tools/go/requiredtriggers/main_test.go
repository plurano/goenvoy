package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	rulesetPath = ".github/rulesets/main.json"
	ciPath      = ".github/workflows/ci.yml"
	mainAndLTS  = `"refs/heads/main","refs/heads/lts-*"`
	ciCheck     = `{"context":"CI success"}`
)

// checkCase is one fixture tree with the error and output check expects for it.
type checkCase struct {
	name    string
	files   map[string]string
	wantErr string
	want    string
}

// ruleset returns a ruleset JSON document protecting include and requiring checks; checks is a JSON array body.
func ruleset(enforcement, include, checks string) string {
	return `{"name":"p","target":"branch","enforcement":"` + enforcement + `",
"conditions":{"ref_name":{"include":[` + include + `],"exclude":[]}},
"rules":[{"type":"deletion"},{"type":"required_status_checks","parameters":{"required_status_checks":[` + checks + `]}}]}`
}

// protected returns the active ruleset that protects main and lts-* and requires CI success.
func protected() string { return ruleset("active", mainAndLTS, ciCheck) }

// workflow returns a workflow with the given on: block, plus a merge_group trigger, and one job named CI success.
func workflow(on string) string { return bareWorkflow(withMergeGroup(on)) }

// withMergeGroup adds a merge_group trigger to an on: block in its mapping, sequence or scalar form.
func withMergeGroup(on string) string {
	if strings.HasPrefix(on, "\n") {
		return on + "  merge_group:\n"
	}
	return " [" + strings.Trim(on, " []") + ", merge_group]"
}

// bareWorkflow returns a workflow with exactly the given on: block and one job named CI success.
func bareWorkflow(on string) string {
	return "name: CI\non:" + on + "\njobs:\n  status:\n    name: CI success\n    runs-on: ubuntu-26.04\n    steps:\n      - run: 'true'\n"
}

// withCI returns the protected ruleset plus one ci.yml workflow with the given on: block.
func withCI(on string) map[string]string {
	return map[string]string{rulesetPath: protected(), ciPath: workflow(on)}
}

// triggerCases are trigger forms that cover every protected branch.
func triggerCases() []checkCase {
	return []checkCase{
		{
			name: "covered", files: withCI("\n  pull_request:\n    branches: [main, 'lts-*']\n"),
			want: "1 required check(s) run on merge groups and on pull requests into every protected branch (lts-*, main)",
		},
		{name: "no_branch_filter", files: withCI("\n  pull_request:\n    types: [opened, synchronize, reopened, ready_for_review]\n"), want: "1 required check(s)"},
		{name: "null_types", files: withCI("\n  pull_request:\n    types:\n"), want: "1 required check(s)"},
		{name: "null_pull_request", files: withCI("\n  push:\n  pull_request:\n"), want: "1 required check(s)"},
		{name: "scalar_on", files: withCI(" pull_request"), want: "1 required check(s)"},
		{
			name: "sequence_on", files: map[string]string{rulesetPath: protected(), ".github/workflows/ci.yaml": workflow(" [push, pull_request]")},
			want: "1 required check(s)",
		},
		{name: "aliased_on", files: map[string]string{
			rulesetPath: protected(),
			ciPath:      "name: &t [pull_request, merge_group]\non: *t\njobs:\n  s:\n    name: CI success\n",
		}, want: "1 required check(s)"},
		{name: "aliased_filter_covered", files: withCI("\n  push: &f\n    branches: [main, 'lts-*']\n  pull_request: *f\n"), want: "1 required check(s)"},
	}
}

// mergeGroupCases are merge_group trigger forms: every one but an unfiltered trigger leaves the merge queue waiting.
func mergeGroupCases() []checkCase {
	on := func(block string) map[string]string {
		return map[string]string{rulesetPath: protected(), ciPath: bareWorkflow(block)}
	}
	const missing = "CI success: .github/workflows/ci.yml: no merge_group trigger"
	return []checkCase{
		{
			name: "merge_group_mapping", files: on("\n  merge_group:\n  pull_request:\n"),
			want: "1 required check(s) run on merge groups and on pull requests",
		},
		{name: "merge_group_sequence", files: on(" [merge_group, pull_request]"), want: "1 required check(s)"},
		{name: "merge_group_empty_filter", files: on("\n  pull_request:\n  merge_group: {}\n"), want: "1 required check(s)"},
		{name: "merge_group_missing_mapping", files: on("\n  pull_request:\n"), wantErr: "1 finding(s)", want: missing},
		{name: "merge_group_missing_sequence", files: on(" [push, pull_request]"), wantErr: "1 finding(s)", want: missing},
		{name: "merge_group_missing_scalar", files: on(" pull_request"), wantErr: "1 finding(s)", want: missing},
		{name: "merge_group_only", files: on(" merge_group"), wantErr: "1 finding(s)", want: "no pull_request trigger"},
		{
			name: "merge_group_as_filter_value", files: on("\n  push: merge_group\n  pull_request:\n"),
			wantErr: "1 finding(s)", want: missing,
		},
		{
			name: "merge_group_filtered", files: on("\n  pull_request:\n  merge_group:\n    branches: [main]\n"),
			wantErr: "1 finding(s)", want: "merge_group filter set",
		},
		{
			name: "merge_group_filter_alias", files: on("\n  push: &f\n    branches: [main]\n  pull_request:\n  merge_group: *f\n"),
			wantErr: "1 finding(s)", want: "merge_group filter set",
		},
	}
}

// scorecardCases are Scorecard jobs: one step outside the Scorecard API list costs the job its published results.
func scorecardCases() []checkCase {
	steps := func(list string) map[string]string {
		wf := "on: [pull_request, merge_group]\njobs:\n  s:\n    name: CI success\n    steps: [" + list + "]\n"
		return map[string]string{rulesetPath: protected(), ciPath: wf}
	}
	const (
		scan    = "{uses: ossf/scorecard-action@v2}"
		refused = "is not on the Scorecard API list"
	)
	allowed := "{uses: actions/checkout@v7}, {uses: actions/create-github-app-token@v3}, {uses: step-security/harden-runner@v2}, " +
		scan + ", {uses: actions/upload-artifact@v7}, {uses: github/codeql-action/upload-sarif@v4}"
	return []checkCase{
		{name: "scorecard_allowed_steps", files: steps(allowed), want: "1 required check(s)"},
		{name: "scorecard_run_before", files: steps("{if: false, run: 'true'}, " + scan), wantErr: "1 finding(s)", want: "step 1 " + refused},
		{name: "scorecard_run_after", files: steps(scan + ", {run: 'true'}"), wantErr: "1 finding(s)", want: "step 2 " + refused},
		{name: "scorecard_other_action", files: steps(scan + ", {uses: actions/cache@v5}"), wantErr: "1 finding(s)", want: "step 2 " + refused},
		{name: "no_scorecard_run_step", files: steps("{uses: actions/checkout@v7}, {run: 'true'}"), want: "1 required check(s)"},
	}
}

// findingCases are trigger forms that leave a protected pull request without a required check.
func findingCases() []checkCase {
	return []checkCase{
		{
			name: "main_only", files: withCI("\n  pull_request:\n    branches: [main]\n"), wantErr: "1 finding(s)",
			want: "CI success: .github/workflows/ci.yml: pull_request.branches lacks lts-*, which .github/rulesets/main.json protects",
		},
		{
			name: "aliased_filter_main_only", files: withCI("\n  push: &f\n    branches: [main]\n  pull_request: *f\n"),
			wantErr: "1 finding(s)", want: "lacks lts-*",
		},
		{
			name: "negative_branch_pattern", files: withCI("\n  pull_request:\n    branches: [main, 'lts-*', '!lts-1']\n"),
			wantErr: "1 finding(s)", want: "pull_request.branches holds negative pattern !lts-1",
		},
		{name: "branches_ignore", files: withCI("\n  pull_request:\n    branches-ignore: [dev]\n"), wantErr: "1 finding(s)", want: "branches-ignore set"},
		{name: "paths_filter", files: withCI("\n  pull_request:\n    paths: [docs/**]\n"), wantErr: "1 finding(s)", want: "paths filter set"},
		{
			name: "paths_alias", files: withCI("\n  push:\n    paths: &p [docs/**]\n  pull_request:\n    paths: *p\n"),
			wantErr: "1 finding(s)", want: "paths filter set",
		},
		{name: "paths_ignore", files: withCI("\n  pull_request:\n    paths-ignore: [docs/**]\n"), wantErr: "1 finding(s)", want: "paths filter set"},
		{
			name: "no_pr_trigger", files: withCI("\n  push:\n    branches: [main]\n"), wantErr: "1 finding(s)",
			want: "CI success: .github/workflows/ci.yml: no pull_request trigger",
		},
		{name: "sequence_without_pr", files: withCI(" [push]"), wantErr: "1 finding(s)", want: "no pull_request trigger"},
		{
			name: "no_on_key", files: map[string]string{rulesetPath: protected(), ciPath: "jobs:\n  s:\n    name: CI success\n"},
			wantErr: "2 finding(s)", want: "no pull_request trigger",
		},
		{
			name: "actions_app", files: map[string]string{
				rulesetPath: ruleset("active", mainAndLTS, `{"context":"CI success","integration_id":15368}`),
				ciPath:      workflow("\n  pull_request:\n    branches: [main]\n"),
			},
			wantErr: "1 finding(s)", want: "lacks lts-*",
		},
	}
}

// typesCases are explicit pull_request activity lists that miss a default type, and a filter key the check does not know.
func typesCases() []checkCase {
	lacks := func(kind string) string {
		return "CI success: .github/workflows/ci.yml: pull_request.types lacks " + kind + "; "
	}
	on := func(types string) map[string]string { return withCI("\n  pull_request:\n    types: " + types + "\n") }
	return []checkCase{
		{name: "types_without_opened", files: on("[synchronize, reopened]"), wantErr: "1 finding(s)", want: lacks("opened")},
		{name: "types_without_synchronize", files: on("[opened, reopened, ready_for_review]"), wantErr: "1 finding(s)", want: lacks("synchronize")},
		{name: "types_without_reopened", files: on("[opened, synchronize]"), wantErr: "1 finding(s)", want: lacks("reopened")},
		{name: "types_empty", files: on("[]"), wantErr: "3 finding(s)", want: lacks("opened")},
		{
			name: "unknown_filter_key", files: withCI("\n  pull_request:\n    tags: [v1]\n"),
			wantErr: ".github/workflows/ci.yml: on.pull_request: unknown filter key tags",
		},
	}
}

// producerCases cover how a job name maps to a required context.
func producerCases() []checkCase {
	reusable := "on: [pull_request, merge_group]\njobs:\n  wc:\n    name: Workflow check\n    uses: org/repo/.github/workflows/x.yml@0123456789abcdef0123456789abcdef01234567\n"
	return []checkCase{
		{
			name: "orphan_context", files: map[string]string{
				rulesetPath: ruleset("active", mainAndLTS, ciCheck+`,{"context":"Gone"}`), ciPath: workflow(" pull_request"),
			},
			wantErr: "1 finding(s)", want: "Gone: .github/workflows: no workflow job produces this required check",
		},
		{
			name: "other_app", files: map[string]string{
				rulesetPath: ruleset("active", mainAndLTS, ciCheck+`,{"context":"Gone","integration_id":12345}`), ciPath: workflow(" pull_request"),
			},
			want: "1 required check(s)",
		},
		{
			name: "reusable_prefix", files: map[string]string{
				rulesetPath: ruleset("active", mainAndLTS, `{"context":"Workflow check / Workflow check"}`), ciPath: reusable,
			},
			want: "1 required check(s)",
		},
		{
			name: "prefix_without_uses", files: map[string]string{
				rulesetPath: ruleset("active", mainAndLTS, `{"context":"Workflow check / Workflow check"}`),
				ciPath:      "on: [pull_request, merge_group]\njobs:\n  wc:\n    name: Workflow check\n    runs-on: x\n",
			},
			wantErr: "1 finding(s)", want: "no workflow job produces",
		},
		{
			name: "expression_name", files: map[string]string{
				rulesetPath: ruleset("active", mainAndLTS, `{"context":"CI (${{ matrix.m }})"}`),
				ciPath:      "on: [pull_request, merge_group]\njobs:\n  ci:\n    name: CI (${{ matrix.m }})\n    runs-on: x\n",
			},
			wantErr: "1 finding(s)", want: "no workflow job produces",
		},
		{
			name: "job_id_name", files: map[string]string{
				rulesetPath: ruleset("active", mainAndLTS, `{"context":"build"}`), ciPath: "on: [pull_request, merge_group]\njobs:\n  build:\n    runs-on: x\n",
			},
			want: "1 required check(s)",
		},
	}
}

// scopeCases cover rulesets that protect different branches with different required checks.
func scopeCases() []checkCase {
	mainOnly := ruleset("active", `"refs/heads/main"`, `{"context":"Main"}`)
	ltsOnly := strings.Replace(ruleset("active", `"refs/heads/lts-*"`, `{"context":"LTS"}`), `"name":"p"`, `"name":"l"`, 1)
	jobs := func(name string) string { return "\njobs:\n  j:\n    name: " + name + "\n" }
	return []checkCase{
		{name: "scope_per_ruleset", files: map[string]string{
			rulesetPath: mainOnly, ".github/rulesets/lts.json": ltsOnly,
			".github/workflows/main.yml": "on:\n  merge_group:\n  pull_request:\n    branches: [main]" + jobs("Main"),
			".github/workflows/lts.yml":  "on:\n  merge_group:\n  pull_request:\n    branches: ['lts-*']" + jobs("LTS"),
		}, want: "2 required check(s) run on merge groups and on pull requests into every protected branch (lts-*, main)"},
		{name: "scope_shared_context", files: map[string]string{
			rulesetPath:                  mainOnly,
			".github/rulesets/lts.json":  strings.Replace(ltsOnly, `"context":"LTS"`, `"context":"Main"`, 1),
			".github/workflows/main.yml": "on:\n  merge_group:\n  pull_request:\n    branches: [main]" + jobs("Main"),
		}, wantErr: "1 finding(s)", want: "Main: .github/workflows/main.yml: pull_request.branches lacks lts-*, which .github/rulesets/lts.json protects"},
		{name: "scope_shared_context_other_ruleset", files: map[string]string{
			rulesetPath:                  mainOnly,
			".github/rulesets/lts.json":  strings.Replace(ltsOnly, `"context":"LTS"`, `"context":"Main"`, 1),
			".github/workflows/main.yml": "on:\n  merge_group:\n  pull_request:\n    branches: ['lts-*']" + jobs("Main"),
		}, wantErr: "1 finding(s)", want: "Main: .github/workflows/main.yml: pull_request.branches lacks main, which .github/rulesets/main.json protects"},
	}
}

// errorCases are inputs check refuses before it compares anything.
func errorCases() []checkCase {
	return []checkCase{
		{
			name: "unsupported_ref", files: map[string]string{
				rulesetPath: ruleset("active", `"~DEFAULT_BRANCH"`, ciCheck), ciPath: workflow(" pull_request"),
			},
			wantErr: "unsupported ref pattern ~DEFAULT_BRANCH",
		},
		{
			name: "disabled_ruleset", files: map[string]string{
				rulesetPath: ruleset("disabled", mainAndLTS, ciCheck), ciPath: workflow(" pull_request"),
			},
			wantErr: "no required status checks under repo/.github/rulesets",
		},
		{name: "no_rulesets", files: map[string]string{ciPath: workflow(" pull_request")}, wantErr: "no required status checks"},
		{
			name: "bad_ruleset_json", files: map[string]string{rulesetPath: "{", ciPath: workflow(" pull_request")},
			wantErr: "decode .github/rulesets/main.json",
		},
		{
			name: "bad_workflow_yaml", files: map[string]string{rulesetPath: protected(), ciPath: "on: [\n"},
			wantErr: "decode .github/workflows/ci.yml",
		},
		{name: "bad_filter", files: withCI("\n  pull_request:\n    branches: {a: b}\n"), wantErr: "decode on.pull_request"},
	}
}

// TestCheck runs check on every fixture tree and compares its error and output.
func TestCheck(t *testing.T) {
	t.Parallel()
	var cases []checkCase
	for _, group := range [][]checkCase{triggerCases(), mergeGroupCases(), scorecardCases(), findingCases(), typesCases(), producerCases(), scopeCases(), errorCases()} {
		cases = append(cases, group...)
	}
	names := map[string]bool{}
	for _, tc := range cases {
		if names[tc.name] {
			t.Fatalf("duplicate case name %q", tc.name)
		}
		names[tc.name] = true
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fsys := fstest.MapFS{}
			for name, content := range tc.files {
				fsys[name] = &fstest.MapFile{Data: []byte(content)}
			}
			var out bytes.Buffer
			err := check(fsys, "repo", &out)
			assertResult(t, err, tc.wantErr, out.String(), tc.want)
		})
	}
}

// assertResult checks err against wantErr (empty means no error) and that out holds want.
func assertResult(t *testing.T, err error, wantErr, out, want string) {
	t.Helper()
	switch {
	case wantErr == "" && err != nil:
		t.Fatalf("unexpected error %v; output:\n%s", err, out)
	case wantErr != "" && err == nil:
		t.Fatalf("want error %q, got none; output:\n%s", wantErr, out)
	case wantErr != "" && !strings.Contains(err.Error(), wantErr):
		t.Fatalf("want error containing %q, got %v", wantErr, err)
	}
	if !strings.Contains(out, want) {
		t.Fatalf("want output containing %q, got:\n%s", want, out)
	}
}

// TestBounds checks the size and count limits on ruleset and workflow files.
func TestBounds(t *testing.T) {
	t.Parallel()
	big := fstest.MapFS{rulesetPath: &fstest.MapFile{Data: bytes.Repeat([]byte(" "), maxFileBytes+1)}}
	if err := check(big, "repo", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("want size error, got %v", err)
	}
	many := fstest.MapFS{}
	for i := 0; i <= maxRulesets; i++ {
		many[fmt.Sprintf(".github/rulesets/r%03d.json", i)] = &fstest.MapFile{Data: []byte("{}")}
	}
	if err := check(many, "repo", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "rulesets, more than") {
		t.Fatalf("want ruleset count error, got %v", err)
	}
	wfs := fstest.MapFS{rulesetPath: &fstest.MapFile{Data: []byte(protected())}}
	for i := 0; i <= maxWorkflows; i++ {
		wfs[fmt.Sprintf(".github/workflows/w%03d.yml", i)] = &fstest.MapFile{Data: []byte("on: push\n")}
	}
	if err := check(wfs, "repo", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "workflows, more than") {
		t.Fatalf("want workflow count error, got %v", err)
	}
}

// TestRun checks the argument shape, a missing root and a passing tree read from disk.
func TestRun(t *testing.T) {
	t.Parallel()
	if err := run([]string{"-x"}, &bytes.Buffer{}); err == nil || err.Error() != "usage: requiredtriggers -root DIR" {
		t.Fatalf("want usage error, got %v", err)
	}
	if err := run([]string{"-root", filepath.Join(t.TempDir(), "missing")}, &bytes.Buffer{}); err == nil {
		t.Fatal("want open error for a missing root")
	}
	dir := t.TempDir()
	for name, content := range withCI(" pull_request") {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := run([]string{"-root", dir}, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "1 required check(s)") {
		t.Fatalf("unexpected output %q", out.String())
	}
}
