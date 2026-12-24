// Command requiredtriggers reports required status checks that do not run on pull requests into every branch the rulesets protect, or not on merge groups, and steps that make the Scorecard API refuse a job's results.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

const (
	rulesetGlob    = ".github/rulesets/*.json"
	workflowDir    = ".github/workflows"
	maxRulesets    = 64
	maxWorkflows   = 256
	maxFileBytes   = 1 << 20
	actionsAppID   = 15368
	refHeadsPrefix = "refs/heads/"

	mergeGroupEvent = "merge_group"
	scorecardAction = "ossf/scorecard-action"
)

// rulesetFile holds the parts of a GitHub repository ruleset this check reads.
type rulesetFile struct {
	Target      string `json:"target"`
	Enforcement string `json:"enforcement"`
	Conditions  struct {
		RefName struct {
			Include []string `json:"include"`
		} `json:"ref_name"`
	} `json:"conditions"`
	Rules []struct {
		Type       string `json:"type"`
		Parameters struct {
			RequiredStatusChecks []struct {
				Context       string `json:"context"`
				IntegrationID *int64 `json:"integration_id"`
			} `json:"required_status_checks"`
		} `json:"parameters"`
	} `json:"rules"`
}

// protection maps each required context to its branch scope: the branch patterns of the rulesets that require it, each mapped to the ruleset file protecting it.
type protection struct {
	contexts map[string]map[string]string
}

// workflowFile holds the triggers and the job names of one workflow.
type workflowFile struct {
	On   yaml.Node      `yaml:"on"`
	Jobs map[string]job `yaml:"jobs"`
}

// job is one workflow job; Uses is set for a call to a reusable workflow.
type job struct {
	Name  string `yaml:"name"`
	Uses  string `yaml:"uses"`
	Steps []step `yaml:"steps"`
}

// step is one job step; Uses is empty for a run step.
type step struct {
	Uses string `yaml:"uses"`
}

// action returns the action s calls, without its ref.
func (s step) action() string {
	name, _, _ := strings.Cut(s.Uses, "@")
	return name
}

// prFilter is the filter block of a pull_request trigger; Types is nil when the trigger keeps GitHub's default activity types.
type prFilter struct {
	Types          []string `yaml:"types"`
	Branches       []string `yaml:"branches"`
	BranchesIgnore []string `yaml:"branches-ignore"`
	Paths          []string `yaml:"paths"`
	PathsIgnore    []string `yaml:"paths-ignore"`
}

// defaultTypes lists the activity types GitHub runs a pull_request workflow on when types is unset.
func defaultTypes() []string { return []string{"opened", "synchronize", "reopened"} }

// trigger is the pull_request trigger of a workflow: present, and its filter when it has one.
type trigger struct {
	present bool
	filter  prFilter
}

// producer is a workflow job that reports a status check, with its workflow's pull_request and merge_group triggers.
type producer struct {
	path       string
	display    string
	reuse      bool
	steps      []step
	pr         trigger
	mergeGroup mergeTrigger
}

// mergeTrigger is the merge_group trigger of a workflow: present, and whether it carries a filter.
type mergeTrigger struct {
	present  bool
	filtered bool
}

// main runs requiredtriggers on the command-line arguments and exits 1 on any finding or error.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		log.New(os.Stderr, "requiredtriggers: ", 0).Fatal(err)
	}
}

// run opens -root DIR and checks its rulesets against its workflows.
func run(args []string, out io.Writer) (err error) {
	if len(args) != 2 || args[0] != "-root" {
		return errors.New("usage: requiredtriggers -root DIR")
	}
	// Why: os.Root keeps every read inside DIR, symlinks included (gosec G304, G703).
	root, err := os.OpenRoot(args[1])
	if err != nil {
		return fmt.Errorf("open %s: %w", args[1], err)
	}
	defer func() {
		if closeErr := root.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", args[1], closeErr)
		}
	}()
	return check(root.FS(), args[1], out)
}

// check writes one line per finding in fsys and returns an error when it found any; dir names fsys in messages.
func check(fsys fs.FS, dir string, out io.Writer) error {
	prot, err := loadProtection(fsys)
	if err != nil {
		return err
	}
	if len(prot.contexts) == 0 {
		return fmt.Errorf("no required status checks under %s/.github/rulesets", dir)
	}
	producers, err := loadProducers(fsys)
	if err != nil {
		return err
	}
	findings := evaluate(prot, producers)
	for _, line := range findings {
		if _, err := fmt.Fprintln(out, line); err != nil {
			return fmt.Errorf("write finding: %w", err)
		}
	}
	if len(findings) > 0 {
		return fmt.Errorf("%d finding(s): required checks that do not run on merge groups or on pull requests into every protected branch, or that lose their Scorecard results", len(findings))
	}
	_, err = fmt.Fprintf(out, "requiredtriggers: %d required check(s) run on merge groups and on pull requests into every protected branch (%s)\n",
		len(prot.contexts), strings.Join(allBranches(prot), ", "))
	if err != nil {
		return fmt.Errorf("write summary: %w", err)
	}
	return nil
}

// readBounded reads name from fsys and refuses files past maxFileBytes.
func readBounded(fsys fs.FS, name string) ([]byte, error) {
	info, err := fs.Stat(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", name, err)
	}
	if info.Size() > maxFileBytes {
		return nil, fmt.Errorf("%s: larger than %d bytes", name, maxFileBytes)
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return data, nil
}

// loadProtection reads every active branch ruleset and collects its branch patterns and required contexts.
func loadProtection(fsys fs.FS) (protection, error) {
	prot := protection{contexts: map[string]map[string]string{}}
	names, err := fs.Glob(fsys, rulesetGlob)
	if err != nil {
		return prot, fmt.Errorf("glob %s: %w", rulesetGlob, err)
	}
	if len(names) > maxRulesets {
		return prot, fmt.Errorf("%d rulesets, more than %d", len(names), maxRulesets)
	}
	for _, name := range names {
		if err := addRuleset(fsys, name, prot); err != nil {
			return prot, err
		}
	}
	return prot, nil
}

// addRuleset adds the branch patterns and required contexts of one ruleset file to prot when the ruleset is an active branch ruleset.
func addRuleset(fsys fs.FS, name string, prot protection) error {
	data, err := readBounded(fsys, name)
	if err != nil {
		return err
	}
	var rs rulesetFile
	if err := json.Unmarshal(data, &rs); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	if rs.Target != "branch" || rs.Enforcement != "active" {
		return nil
	}
	contexts := requiredContexts(rs)
	if len(contexts) == 0 {
		return nil
	}
	branches, err := refBranches(name, rs.Conditions.RefName.Include)
	if err != nil {
		return err
	}
	// Why: a context covers only the branches of the rulesets that require it; two rulesets requiring it merge their scopes.
	for _, c := range contexts {
		scope := prot.contexts[c]
		if scope == nil {
			scope = map[string]string{}
			prot.contexts[c] = scope
		}
		for _, branch := range branches {
			scope[branch] = name
		}
	}
	return nil
}

// refBranches turns the refs/heads/ include patterns of ruleset file name into branch patterns.
func refBranches(name string, include []string) ([]string, error) {
	branches := make([]string, 0, len(include))
	for _, ref := range include {
		branch, ok := strings.CutPrefix(ref, refHeadsPrefix)
		if !ok || branch == "" {
			return nil, fmt.Errorf("%s: unsupported ref pattern %s", name, ref)
		}
		branches = append(branches, branch)
	}
	return branches, nil
}

// allBranches lists every branch pattern any required context's scope holds.
func allBranches(prot protection) []string {
	all := map[string]string{}
	for _, scope := range prot.contexts {
		for branch, file := range scope {
			all[branch] = file
		}
	}
	return sortedKeys(all)
}

// requiredContexts lists the contexts GitHub Actions must report for rs; a context bound to another app is that app's to report.
func requiredContexts(rs rulesetFile) []string {
	var contexts []string
	for _, r := range rs.Rules {
		if r.Type != "required_status_checks" {
			continue
		}
		for _, c := range r.Parameters.RequiredStatusChecks {
			if c.IntegrationID != nil && *c.IntegrationID != actionsAppID {
				continue
			}
			contexts = append(contexts, c.Context)
		}
	}
	return contexts
}

// loadProducers reads every workflow and lists its jobs with the workflow's triggers.
func loadProducers(fsys fs.FS) ([]producer, error) {
	var names []string
	for _, pattern := range []string{workflowDir + "/*.yml", workflowDir + "/*.yaml"} {
		found, err := fs.Glob(fsys, pattern)
		if err != nil {
			return nil, fmt.Errorf("glob %s: %w", pattern, err)
		}
		names = append(names, found...)
	}
	if len(names) > maxWorkflows {
		return nil, fmt.Errorf("%d workflows, more than %d", len(names), maxWorkflows)
	}
	sort.Strings(names)
	var producers []producer
	for _, name := range names {
		found, err := workflowProducers(fsys, name)
		if err != nil {
			return nil, err
		}
		producers = append(producers, found...)
	}
	return producers, nil
}

// workflowProducers decodes one workflow file into its job producers.
func workflowProducers(fsys fs.FS, name string) ([]producer, error) {
	data, err := readBounded(fsys, name)
	if err != nil {
		return nil, err
	}
	var wf workflowFile
	if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&wf); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("decode %s: %w", name, err)
	}
	pr, err := pullRequestTrigger(&wf.On)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	mergeGroup := mergeGroupTrigger(&wf.On)
	producers := make([]producer, 0, len(wf.Jobs))
	for id, j := range wf.Jobs {
		display := j.Name
		if display == "" {
			display = id
		}
		producers = append(producers, producer{path: name, display: display, reuse: j.Uses != "", steps: j.Steps, pr: pr, mergeGroup: mergeGroup})
	}
	return producers, nil
}

// pullRequestTrigger reads the pull_request trigger from the on: node in its scalar, sequence and mapping forms.
func pullRequestTrigger(node *yaml.Node) (trigger, error) {
	node = resolve(node)
	switch node.Kind {
	case yaml.ScalarNode:
		return trigger{present: node.Value == "pull_request"}, nil
	case yaml.SequenceNode:
		for _, item := range node.Content {
			if item.Kind == yaml.ScalarNode && item.Value == "pull_request" {
				return trigger{present: true}, nil
			}
		}
		return trigger{}, nil
	case yaml.MappingNode:
		return mappingTrigger(node)
	case yaml.DocumentNode, yaml.AliasNode, yaml.StreamNode:
		// Why: none of these holds a pull_request trigger; a missing on: key (zero Kind) also ends below.
	}
	return trigger{}, nil
}

// mergeGroupTrigger reads the merge_group trigger from the on: node in its scalar, sequence and mapping forms.
func mergeGroupTrigger(node *yaml.Node) mergeTrigger {
	node = resolve(node)
	if node.Kind == yaml.ScalarNode {
		return mergeTrigger{present: node.Value == mergeGroupEvent}
	}
	for i, item := range node.Content {
		if item.Value != mergeGroupEvent {
			continue
		}
		if node.Kind == yaml.SequenceNode {
			return mergeTrigger{present: true}
		}
		// Why: a mapping lists key, value, key, value; only an even index holds an event name.
		if node.Kind == yaml.MappingNode && i%2 == 0 && i+1 < len(node.Content) {
			return mergeTrigger{present: true, filtered: len(resolve(node.Content[i+1]).Content) > 0}
		}
	}
	return mergeTrigger{}
}

// resolve follows a YAML alias to the node its anchor names.
func resolve(node *yaml.Node) *yaml.Node {
	if node.Kind == yaml.AliasNode && node.Alias != nil {
		return node.Alias
	}
	return node
}

// mappingTrigger reads the pull_request key of an on: mapping and decodes its filter.
func mappingTrigger(node *yaml.Node) (trigger, error) {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value != "pull_request" {
			continue
		}
		value := resolve(node.Content[i+1])
		pr := trigger{present: true}
		if value.Kind != yaml.MappingNode {
			return pr, nil
		}
		if err := knownFilterKeys(value); err != nil {
			return trigger{}, err
		}
		if err := value.Decode(&pr.filter); err != nil {
			return trigger{}, fmt.Errorf("decode on.pull_request: %w", err)
		}
		return pr, nil
	}
	return trigger{}, nil
}

// knownFilterKeys refuses a pull_request filter key prFilter does not hold.
func knownFilterKeys(filter *yaml.Node) error {
	// Why: the decoder drops an unknown key, so a filter this check never reads would pass as full coverage.
	for i := 0; i+1 < len(filter.Content); i += 2 {
		switch key := filter.Content[i].Value; key {
		case "types", "branches", "branches-ignore", "paths", "paths-ignore":
		default:
			return fmt.Errorf("on.pull_request: unknown filter key %s", key)
		}
	}
	return nil
}

// produces reports whether p reports the status check named context.
func (p producer) produces(context string) bool {
	if strings.Contains(p.display, "${{") {
		return false
	}
	return context == p.display || (p.reuse && strings.HasPrefix(context, p.display+" / "))
}

// evaluate returns one sorted finding line per required context that some protected pull request or merge group would never receive.
func evaluate(prot protection, producers []producer) []string {
	var findings []string
	for _, context := range sortedKeys(prot.contexts) {
		matched := false
		for _, p := range producers {
			if !p.produces(context) {
				continue
			}
			matched = true
			for _, reason := range p.reasons(prot.contexts[context]) {
				findings = append(findings, fmt.Sprintf("%s: %s: %s", context, p.path, reason))
			}
		}
		if !matched {
			findings = append(findings, fmt.Sprintf("%s: %s: no workflow job produces this required check; a renamed job leaves pull requests waiting", context, workflowDir))
		}
	}
	return findings
}

// reasons lists why p's workflow would not report on a merge group or on a pull request into one of the protected branches.
func (p producer) reasons(branches map[string]string) []string {
	out := append(p.pullRequestReasons(branches), p.mergeGroup.reasons()...)
	return append(out, scorecardReasons(p.steps)...)
}

// scorecardReasons lists the steps next to scorecard-action that make the Scorecard API refuse the job's results.
func scorecardReasons(steps []step) []string {
	var out []string
	scorecard := false
	for i, s := range steps {
		switch s.action() {
		case scorecardAction:
			scorecard = true
		// Why: the list api/app/server/verify_workflow.go of ossf/scorecard-infra allows; the API reads the file, so an if: on the step changes nothing.
		case "actions/checkout", "actions/create-github-app-token", "actions/upload-artifact", "github/codeql-action/upload-sarif", "step-security/harden-runner":
		default:
			out = append(out, fmt.Sprintf("step %d is not on the Scorecard API list; the API refuses the job's results", i+1))
		}
	}
	if !scorecard {
		return nil
	}
	return out
}

// reasons lists why a workflow with trigger m would not report on every merge group.
func (m mergeTrigger) reasons() []string {
	switch {
	case !m.present:
		return []string{"no merge_group trigger; the merge queue waits for the check"}
	case m.filtered:
		return []string{"merge_group filter set; a required check must report on every merge group"}
	}
	return nil
}

// pullRequestReasons lists why p's workflow would not report on a pull request into one of the protected branches.
func (p producer) pullRequestReasons(branches map[string]string) []string {
	if !p.pr.present {
		return []string{"no pull_request trigger"}
	}
	f := p.pr.filter
	out := typeReasons(f.Types)
	out = append(out, branchReasons(f.Branches, branches)...)
	if len(f.BranchesIgnore) > 0 {
		out = append(out, "pull_request.branches-ignore set; list the protected branches in branches instead")
	}
	if len(f.Paths) > 0 || len(f.PathsIgnore) > 0 {
		out = append(out, "pull_request.paths filter set; a required check must report on every pull request")
	}
	return out
}

// typeReasons lists the default activity types an explicit pull_request.types list misses; nil keeps the defaults.
func typeReasons(types []string) []string {
	if types == nil {
		return nil
	}
	var out []string
	for _, kind := range defaultTypes() {
		if !contains(types, kind) {
			out = append(out, fmt.Sprintf("pull_request.types lacks %s; the check does not run on that event", kind))
		}
	}
	return out
}

// branchReasons lists why a pull_request.branches filter misses a protected branch; an empty filter matches every branch.
func branchReasons(filter []string, branches map[string]string) []string {
	if len(filter) == 0 {
		return nil
	}
	var out []string
	// Why: a '!' pattern after a positive one drops matching branches; this check reads no globs, so it refuses negatives.
	for _, pattern := range filter {
		if strings.HasPrefix(pattern, "!") {
			out = append(out, fmt.Sprintf("pull_request.branches holds negative pattern %s; it can exclude a protected branch", pattern))
		}
	}
	for _, branch := range sortedKeys(branches) {
		if !contains(filter, branch) {
			out = append(out, fmt.Sprintf("pull_request.branches lacks %s, which %s protects", branch, path.Clean(branches[branch])))
		}
	}
	return out
}

// contains reports whether list holds s verbatim; no glob reasoning, so a pattern is covered only by the same pattern.
func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// sortedKeys returns the keys of m in order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
