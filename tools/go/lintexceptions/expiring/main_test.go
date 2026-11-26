package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v4"

	"github.com/golusoris/goenvoy/tools/go/lintexceptions"
)

const fixtureYAML = "exceptions:\n" +
	"- rule: within-window\n  path: within.go\n  expires: 2026-12-03\n" +
	"- rule: outside-window\n  path: future.go\n  expires: 2026-12-08\n"

// TestRunReport verifies stdout and optional summary output for planted dates.
func TestRunReport(t *testing.T) {
	t.Parallel()
	cases := [2]struct {
		name    string
		summary bool
	}{
		{"stdout and summary", true},
		{"stdout only", false},
	}
	for i := 0; i < len(cases) && i < maxTestCases; i++ {
		c := cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkRunReport(t, c.summary)
		})
	}
}

func checkRunReport(t *testing.T, withSummary bool) {
	t.Helper()
	root := t.TempDir()
	const source = "exceptions.yml"
	writeFixture(t, filepath.Join(root, source), fixtureYAML)
	const prefix = "Existing summary\n\n"
	summaryPath := filepath.Join(root, "summary.md")
	var summary string
	if withSummary {
		summary = summaryPath
		writeFixture(t, summaryPath, prefix)
	}
	var stdout strings.Builder
	if err := run(t.Context(), root, []string{source}, reportDay(), &stdout, summary); err != nil {
		t.Fatal(err)
	}
	report := stdout.String()
	if !strings.Contains(report, "| 2026-12-03 | 10 | exceptions.yml:4 | within.go | within-window |") ||
		strings.Contains(report, "outside-window") || strings.Contains(report, "2026-12-08") {
		t.Errorf("stdout report = %q", report)
	}
	verifySummary(t, summaryPath, prefix+report, withSummary)
}

func verifySummary(t *testing.T, path, want string, withSummary bool) {
	t.Helper()
	output, err := os.ReadFile(path)
	if !withSummary {
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unset summary unexpectedly present or unreadable: %v", err)
		}
		return
	}
	if err != nil || string(output) != want {
		t.Fatalf("summary = %q, %v; want %q", output, err, want)
	}
}

// TestRunRejectsSourceErrors verifies read and parse failures prevent a partial report.
func TestRunRejectsSourceErrors(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFixture(t, filepath.Join(root, "bad.yaml"), "expires: bad-date\n")
	sources := [2]string{"missing.yml", "bad.yaml"}
	for i := 0; i < len(sources) && i < maxTestCases; i++ {
		source := sources[i]
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			var stdout strings.Builder
			err := run(t.Context(), root, []string{source}, reportDay(), &stdout, "")
			if err == nil || !strings.Contains(err.Error(), source) || stdout.Len() != 0 {
				t.Fatalf("run = %v, stdout %q; want source error", err, stdout.String())
			}
		})
	}
}

// TestRepositoryDiscoveryAndReaders opens the actual tracked exception sources.
func TestRepositoryDiscoveryAndReaders(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..", "..")
	files, err := trackedFiles(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	sources := [5]string{
		".golangci.yml", ".standards.yaml", "upstream/endpoints-allow.yaml",
		"tools/go/osv-scanner.toml", "tools/semgrep-filter.sh",
	}
	for i := 0; i < len(sources) && i < maxTestCases; i++ {
		source := sources[i]
		if !slices.Contains(files, source) {
			t.Errorf("git ls-files did not find %s", source)
		}
	}
	var report strings.Builder
	args := []string{"-root", root, "-today", "2027-01-05"}
	if err := execute(t.Context(), args, reportDay(), &report, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.String(), "as of 2027-01-05") {
		t.Fatalf("repository report = %q", report.String())
	}
}

// TestTrackedFilesIncludesGitStderr verifies discovery errors report Git's diagnostic.
func TestTrackedFilesIncludesGitStderr(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	// Why: Git translates the diagnostic this test asserts.
	t.Setenv("LC_ALL", "C")
	_, err := trackedFiles(t.Context(), dir)
	if err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Fatalf("trackedFiles = %v; want Git's not-a-repository diagnostic", err)
	}
}

// TestExecuteDefaultsToUTC verifies the default report date at a UTC day boundary.
func TestExecuteDefaultsToUTC(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..", "..")
	today := time.Date(2026, 11, 23, 23, 30, 0, 0, time.FixedZone("west", -2*3600))
	var stdout strings.Builder
	if err := execute(t.Context(), []string{"-root", root}, today, &stdout, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stdout.String(), "### Dated exceptions expiring within 14 days (as of 2026-11-24)\n") {
		t.Fatalf("repository report = %q; want heading dated 2026-11-24", stdout.String())
	}
}

// TestExecuteRejectsPositionalArgument verifies stray arguments fail before discovery.
func TestExecuteRejectsPositionalArgument(t *testing.T) {
	t.Parallel()
	var stdout strings.Builder
	err := execute(t.Context(), []string{"-root", t.TempDir(), "stray"}, reportDay(), &stdout, "")
	if err == nil || !strings.Contains(err.Error(), "unexpected arguments") {
		t.Fatalf("execute = %v; want unexpected arguments error", err)
	}
}

// TestExecuteRejectsBadDate verifies an invalid report date fails before discovery.
func TestExecuteRejectsBadDate(t *testing.T) {
	t.Parallel()
	var stdout strings.Builder
	err := execute(t.Context(), []string{"-today", "2026-02-30"}, reportDay(), &stdout, "")
	if err == nil || !strings.Contains(err.Error(), "-today") {
		t.Fatalf("execute = %v; want date error", err)
	}
}

const (
	listingCommand     = "go run ./lintexceptions/expiring -root ../.."
	listingLine        = listingCommand + ` && exit "$$check_status"; \`
	lintExceptionsStep = "make lint-exceptions"
	maxTestCases       = 32
	maxWorkflowSteps   = 256
	maxMakefileLines   = 10000
)

// leadTimeText is the report window advertised in the Makefile and workflow.
func leadTimeText() string {
	return strconv.Itoa(lintexceptions.LeadDays) + " days"
}

// TestRepositoryWiring fails when the listing is unwired from the lint-exceptions target or the CI step.
func TestRepositoryWiring(t *testing.T) {
	t.Parallel()
	makefileData, err := os.ReadFile("../../../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	workflowData, err := os.ReadFile("../../../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	makefile, workflow := string(makefileData), string(workflowData)
	t.Run("repository", func(t *testing.T) {
		t.Parallel()
		assertWiringError(t, checkWiring(makefile, workflow), "")
	})
	t.Run("target missing", func(t *testing.T) {
		t.Parallel()
		assertWiringError(t, checkListingRecipe("other-target:\n\t"+listingLine+"\n"), "missing lint-exceptions target")
	})
	checkMakefileMutations(t, makefile)
	checkWorkflowMutations(t, makefile, workflow)
}

type wiringMutation struct {
	name, before, after, wantError string
}

// checkMakefileMutations checks for rejection of an omitted listing, a dropped exit status, and incorrect lead-time help.
func checkMakefileMutations(t *testing.T, makefile string) {
	t.Helper()
	leadTime := leadTimeText()
	cases := []wiringMutation{
		{"listing removed", listingLine, `exit "$$check_status"; \`, listingCommand},
		{"check status dropped", listingLine, listingCommand + `; \`, listingCommand},
		{"listing commented out", listingLine, "# " + listingLine, listingCommand},
		{"help lead time changed", "expiring within " + leadTime, "expiring within 7 days", leadTime},
	}
	checkWiringMutations(t, makefile, cases, checkListingRecipe)
}

// checkWorkflowMutations checks for rejection of changes to the CI step's command, conditions, error handling, and lead-time wording.
func checkWorkflowMutations(t *testing.T, makefile, workflow string) {
	t.Helper()
	const runLine = "        run: " + lintExceptionsStep
	leadTime := leadTimeText()
	cases := []wiringMutation{
		{"CI step removed", runLine, "        run: make lint", lintExceptionsStep},
		{"CI continue on error", runLine, runLine + "\n        continue-on-error: true", "continue-on-error"},
		{"CI conditional step", runLine, runLine + "\n        if: false", "if"},
		{"CI step lead time changed", "expiring within " + leadTime, "expiring within 7 days", leadTime},
	}
	checkWiringMutations(t, workflow, cases, func(mutated string) error { return checkWiring(makefile, mutated) })
}

// checkWiringMutations verifies that each replacement changes the input and produces the expected error.
func checkWiringMutations(t *testing.T, contents string, cases []wiringMutation, check func(string) error) {
	t.Helper()
	for i := 0; i < len(cases) && i < maxTestCases; i++ {
		c := cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			mutated := strings.Replace(contents, c.before, c.after, 1)
			if mutated == contents {
				t.Fatalf("mutation did not replace %q", c.before)
			}
			assertWiringError(t, check(mutated), c.wantError)
		})
	}
}

func assertWiringError(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("checkWiring = %v, want error containing %q", err, want)
	}
}

// checkWiring verifies the Makefile listing recipe and an unconditional CI step that reports the lead time and fails on error.
func checkWiring(makefile, workflow string) error {
	if err := checkListingRecipe(makefile); err != nil {
		return err
	}
	var ci struct {
		Jobs map[string]struct {
			Steps []struct {
				Name, Run       string
				If              string `yaml:"if"`
				ContinueOnError any    `yaml:"continue-on-error"`
			}
		}
	}
	if err := yaml.Unmarshal([]byte(workflow), &ci); err != nil {
		return fmt.Errorf("decode CI workflow: %w", err)
	}
	steps := ci.Jobs["lint-exceptions"].Steps
	for i := 0; i < len(steps) && i < maxWorkflowSteps; i++ {
		step := steps[i]
		if strings.TrimSpace(step.Run) != lintExceptionsStep {
			continue
		}
		if step.If != "" || step.ContinueOnError != nil {
			return fmt.Errorf("CI step %q must run without if or continue-on-error", lintExceptionsStep)
		}
		if leadTime := leadTimeText(); !strings.Contains(step.Name, leadTime) {
			return fmt.Errorf("CI step %q name must mention %s", lintExceptionsStep, leadTime)
		}
		return nil
	}
	return fmt.Errorf("CI lint-exceptions job is missing the %q step", lintExceptionsStep)
}

// checkListingRecipe verifies that the lint-exceptions target advertises the lead time and runs the listing command.
func checkListingRecipe(makefile string) error {
	lines := strings.SplitN(makefile, "\n", maxMakefileLines+1)
	for i := 0; i < len(lines) && i < maxMakefileLines; i++ {
		line := lines[i]
		if !strings.HasPrefix(line, "lint-exceptions:") {
			continue
		}
		_, help, _ := strings.Cut(line, "## ")
		if leadTime := leadTimeText(); !strings.Contains(help, leadTime) {
			return fmt.Errorf("Makefile lint-exceptions help must mention %s", leadTime)
		}
		return checkListingCommand(lines[i+1:])
	}
	return errors.New("Makefile is missing lint-exceptions target")
}

// checkListingCommand verifies that the recipe includes the listing command and preserves the check's exit status.
func checkListingCommand(lines []string) error {
	for i := 0; i < len(lines) && i < maxMakefileLines; i++ {
		line := lines[i]
		command := strings.TrimLeft(line, "\t ")
		if strings.HasPrefix(command, "#") {
			continue
		}
		if !strings.HasPrefix(line, "\t") {
			break
		}
		if command == listingLine {
			return nil
		}
	}
	return fmt.Errorf("Makefile lint-exceptions recipe is missing the listing command %q", listingLine)
}

func writeFixture(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func reportDay() time.Time {
	return time.Date(2026, time.November, 23, 0, 0, 0, 0, time.UTC)
}
