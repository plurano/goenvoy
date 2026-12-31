package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// knownRootFields returns the root fields reviewed for their effect on manifest pins.
func knownRootFields() []string {
	return []string{
		"$schema", "customManagers", "extends", "gomod", "labels", "packageRules",
		"postUpdateOptions", "prBodyNotes", "prConcurrentLimit",
	}
}

// knownRuleFields returns the package rule fields reviewed for their effect on manifest pins.
func knownRuleFields() []string {
	return []string{
		"addLabels", "automerge", "automergeStrategy", "description", "enabled",
		"excludeDepNames", "excludePackageNames", "groupName", "labels", "matchBaseBranches",
		"matchCategories", "matchCurrentValue", "matchCurrentVersion", "matchDatasources",
		"matchDepNames", "matchDepTypes", "matchFileNames", "matchManagers",
		"matchPackageNames", "matchRepositories", "matchSourceUrls", "matchUpdateTypes",
		"minimumReleaseAge", "platformAutomerge", "prBodyNotes", "rangeStrategy",
		"separateMinorPatch",
	}
}

const (
	// committedManifest is the manifest as the Renovate configuration names it, as a pattern.
	committedManifest     = `/^upstream/specs\.yaml$/`
	committedManifestPath = "../../../upstream/specs.yaml"
	manifestFile          = "upstream/specs.yaml"
	// tagSource lists the releases of a repository with the date and pre-release flag of each;
	// a tag list would also offer tags another project pushed into the repository (Sonarr/Sonarr
	// carries Radarr's). branchSource resolves a
	// branch to its newest commit and dates it; git-refs would do the first but gives no date,
	// and Renovate holds an update without one for as long as minimumReleaseAge is set.
	tagSource    = "github-releases"
	branchSource = "github-digest"
	// readers is the number of custom managers that read the manifest: one per datasource.
	readers = 2
	// literalChars lists the ASCII characters allowed in a literal Renovate matcher entry.
	literalChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._/-"
)

// renovateConfig holds the reviewed part of renovate.json and records unrecognized root fields.
//
//nolint:tagliatelle // renovate.json is camelCase
type renovateConfig struct {
	CustomManagers []customManager `json:"customManagers"`
	PackageRules   []packageRule   `json:"packageRules"`
	Unknown        []string        `json:"-"`
}

// UnmarshalJSON decodes the root config and records fields absent from knownRootFields.
func (c *renovateConfig) UnmarshalJSON(data []byte) error {
	type plain renovateConfig
	if err := json.Unmarshal(data, (*plain)(c)); err != nil {
		return fmt.Errorf("renovate.json: %w", err)
	}
	unknown, err := unknownFields(data, knownRootFields())
	if err != nil {
		return fmt.Errorf("renovate.json: %w", err)
	}
	c.Unknown = unknown
	return nil
}

// unknownFields returns sorted object field names absent from the reviewed field list.
func unknownFields(data []byte, known []string) ([]string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	var unknown []string
	for name := range fields {
		if !slices.Contains(known, name) {
			unknown = append(unknown, name)
		}
	}
	slices.Sort(unknown)
	return unknown, nil
}

// customManager describes a Renovate regex manager used to read manifest pins.
//
//nolint:tagliatelle // renovate.json is camelCase
type customManager struct {
	CustomType          string   `json:"customType"`
	ManagerFilePatterns []string `json:"managerFilePatterns"`
	MatchStrings        []string `json:"matchStrings"`
	DatasourceTemplate  string   `json:"datasourceTemplate"`
	VersioningTemplate  string   `json:"versioningTemplate"`
}

// packageRule records an entry, its narrowing selectors, and unrecognized fields.
//
//nolint:tagliatelle // renovate.json is camelCase
type packageRule struct {
	MatchFileNames []string `json:"matchFileNames"`
	MatchManagers  []string `json:"matchManagers"`
	Automerge      *bool    `json:"automerge"`
	Narrowed       bool     `json:"-"`
	Unknown        []string `json:"-"`
}

// UnmarshalJSON records unrecognized fields and whether matchers or exclusions narrow the rule.
func (r *packageRule) UnmarshalJSON(data []byte) error {
	type plain packageRule
	if err := json.Unmarshal(data, (*plain)(r)); err != nil {
		return fmt.Errorf("package rule: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("package rule: %w", err)
	}
	unknown, err := unknownFields(data, knownRuleFields())
	if err != nil {
		return fmt.Errorf("package rule: %w", err)
	}
	r.Unknown = unknown
	r.Narrowed = false
	for name := range fields {
		if narrowsRule(name) {
			r.Narrowed = true
			break
		}
	}
	return nil
}

// narrowsRule reports whether a packageRule field name restricts which updates of a matched file
// and manager the rule applies to.
func narrowsRule(name string) bool {
	if name == "matchFileNames" || name == "matchManagers" {
		return false
	}
	return strings.HasPrefix(name, "match") || strings.HasPrefix(name, "exclude")
}

// reading is what Renovate takes from one manifest entry, and the datasource it asks about it.
type reading struct{ datasource, repository, ref, commit string }

// wanted returns the reading that keeps p current: a tag pin is asked of the releases of its
// repository, a branch pin of the newest commit of its branch.
func wanted(p pin) reading {
	if p.Branch != "" {
		return reading{branchSource, p.Repository, p.Branch, p.Commit}
	}
	return reading{tagSource, p.Repository, p.Tag, p.Commit}
}

// versioningFor returns the versioning a manager of the datasource must name, and whether the
// datasource is one the pins are asked of. Tags have four parts, which only loose compares; a
// branch is compared with nothing, which is the default of its datasource.
func versioningFor(datasource string) (versioning string, known bool) {
	switch datasource {
	case tagSource:
		return "loose", true
	case branchSource:
		return "", true
	default:
		return "", false
	}
}

// renovateProblems returns why Renovate might not keep the pins current, one line per reason:
// the manifest is not read by one manager for tag pins and one for branch pins, a manager asks
// another datasource or compares with another versioning, the patterns do not capture a pin as
// the manifest has it or capture it for the wrong datasource, a pin update would be merged
// without a person, or an unreviewed config field could change that decision.
func renovateProblems(config renovateConfig, manifest string, pins []pin) []string {
	var problems []string
	for _, name := range config.Unknown {
		problems = append(problems, fmt.Sprintf("renovate.json: field %q is not known to this test; check whether it can switch automerge on for upstream/specs.yaml, then add it to knownRootFields", name))
	}
	for index, rule := range config.PackageRules {
		for _, name := range rule.Unknown {
			problems = append(problems, fmt.Sprintf("package rule %d: field %q is not known to this test; check whether it can switch automerge on for upstream/specs.yaml, then add it to knownRuleFields", index, name))
		}
	}
	if !config.mergedByHand() {
		problems = append(problems, "the last package rule that sets automerge for upstream/specs.yaml does not set it to false")
	}
	var reading []customManager
	for _, manager := range config.CustomManagers {
		if slices.Contains(manager.ManagerFilePatterns, committedManifest) {
			reading = append(reading, manager)
		}
	}
	if len(reading) != readers {
		return append(problems, fmt.Sprintf("%d custom manager(s) read %s; want %d, one for tag pins and one for branch pins",
			len(reading), manifestFile, readers))
	}
	var settings []string
	for _, manager := range reading {
		settings = append(settings, manager.settingProblems()...)
	}
	if len(settings) > 0 {
		return append(problems, settings...)
	}
	return append(problems, pinProblems(reading, manifest, pins)...)
}

// matchVerdict states whether a Renovate pattern list matches a wanted literal value.
type matchVerdict int

const (
	verdictApplies matchVerdict = iota
	verdictMisses
	verdictUnsure
)

// literalEntry reports whether entry is plain text that Renovate compares as written: only
// [A-Za-z0-9._/-], not starting with "/", and without a path segment Renovate would rewrite.
// Why: Renovate normalizes dot segments and repeated separators before matching paths.
func literalEntry(entry string) bool {
	if entry == "" || strings.HasPrefix(entry, "/") || path.Clean(entry) != entry {
		return false
	}
	for _, r := range entry {
		if !strings.ContainsRune(literalChars, r) {
			return false
		}
	}
	return true
}

// matcherVerdict classifies entries against want: verdictApplies when the matcher is absent or
// holds want without any negation, verdictMisses when every entry is a literal that names something
// else, and verdictUnsure otherwise. An empty list matches nothing in Renovate. A literal that
// differs from want only in letter case, or that is the former name of the custom.regex manager,
// is unsure, because Renovate ignores case and rewrites that name.
func matcherVerdict(entries []string, want string) matchVerdict {
	equal := entries == nil
	allLiteral := true
	for _, entry := range entries {
		if strings.HasPrefix(entry, "!") {
			return verdictUnsure
		}
		switch {
		case entry == want:
			equal = true
		case !literalEntry(entry), strings.EqualFold(entry, want), "custom."+entry == want:
			allLiteral = false
		}
	}
	switch {
	case equal:
		return verdictApplies
	case allLiteral:
		return verdictMisses
	default:
		return verdictUnsure
	}
}

// countsForManifest reports whether rule sets automerge and must be counted for manifest updates.
func countsForManifest(rule packageRule) bool {
	if rule.Automerge == nil {
		return false
	}
	files := matcherVerdict(rule.MatchFileNames, manifestFile)
	managers := matcherVerdict(rule.MatchManagers, "custom.regex")
	if *rule.Automerge {
		return files != verdictMisses && managers != verdictMisses
	}
	return files == verdictApplies && managers == verdictApplies && !rule.Narrowed
}

// mergedByHand reports whether the last package rule that sets automerge and can apply to an
// update of the manifest sets it to false. Later rules win in Renovate. Each file and manager
// matcher is judged conservatively without evaluating globs, regular expressions or negations:
// a rule that turns automerge on counts unless a literal-only matcher misses the manifest or its
// custom.regex manager, whereas a rule that turns automerge off counts only when both matchers
// apply unconditionally and no other match or exclude field narrows the rule.
func (c renovateConfig) mergedByHand() bool {
	byHand := false
	for _, rule := range c.PackageRules {
		if countsForManifest(rule) {
			byHand = !*rule.Automerge
		}
	}
	return byHand
}

// settingProblems reports manager settings that cannot read the intended pins.
func (m customManager) settingProblems() []string {
	versioning, known := versioningFor(m.DatasourceTemplate)
	if !known {
		return []string{fmt.Sprintf("datasourceTemplate is %q; want %q for tag pins or %q for branch pins",
			m.DatasourceTemplate, tagSource, branchSource)}
	}
	settings := []struct{ name, got, want string }{
		{"customType", m.CustomType, "regex"},
		{"versioningTemplate", m.VersioningTemplate, versioning},
	}
	var problems []string
	for _, setting := range settings {
		if setting.got != setting.want {
			problems = append(problems, fmt.Sprintf("the %s manager: %s is %q; want %q", m.DatasourceTemplate, setting.name, setting.got, setting.want))
		}
	}
	return problems
}

// readInto applies matchStrings to the manifest text the way the regex manager does (every match
// of every pattern is one dependency), stores what it captures by dependency name and returns the
// number of matches.
func (m customManager) readInto(read map[string]reading, manifest string) (int, error) {
	matches := 0
	for _, pattern := range m.MatchStrings {
		expression, err := regexp.Compile(pattern)
		if err != nil {
			return 0, fmt.Errorf("matchStrings: %w", err)
		}
		for _, match := range expression.FindAllStringSubmatch(manifest, -1) {
			group := func(name string) string {
				if index := expression.SubexpIndex(name); index >= 0 {
					return match[index]
				}
				return ""
			}
			read[group("depName")] = reading{m.DatasourceTemplate, group("packageName"), group("currentValue"), group("currentDigest")}
			matches++
		}
	}
	return matches, nil
}

// pinProblems compares what the managers capture from the manifest text with the pins.
func pinProblems(managers []customManager, manifest string, pins []pin) []string {
	read := map[string]reading{}
	matches := 0
	for _, manager := range managers {
		count, err := manager.readInto(read, manifest)
		if err != nil {
			return []string{err.Error()}
		}
		matches += count
	}
	var problems []string
	for _, p := range pins {
		if got, want := read[p.Name], wanted(p); got != want {
			problems = append(problems, fmt.Sprintf("%s: Renovate reads %+v; the manifest pins %+v", p.Name, got, want))
		}
	}
	if matches != len(pins) {
		problems = append(problems, fmt.Sprintf("matchStrings match %d time(s); the manifest has %d pin(s)", matches, len(pins)))
	}
	return problems
}

// committed returns the Renovate configuration, the manifest text and its pins as committed.
func committed(t *testing.T) (config renovateConfig, manifest string, pins []pin) {
	t.Helper()
	data, err := os.ReadFile("../../../renovate.json")
	if err != nil {
		t.Fatalf("read the Renovate configuration: %v", err)
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("decode the Renovate configuration: %v", err)
	}
	text, err := os.ReadFile(committedManifestPath)
	if err != nil {
		t.Fatalf("read the manifest: %v", err)
	}
	pins, err = readManifest(committedManifestPath)
	if err != nil {
		t.Fatalf("readManifest: %v", err)
	}
	return config, string(text), pins
}

// TestRenovateKeepsThePinsCurrent binds renovate.json to the manifest: every pin is read, by the
// manager of its kind, as the manifest has it, and is merged by a person.
func TestRenovateKeepsThePinsCurrent(t *testing.T) {
	t.Parallel()
	config, manifest, pins := committed(t)
	if problems := renovateProblems(config, manifest, pins); len(problems) > 0 {
		t.Fatalf("renovate.json does not keep the pins current:\n%s", strings.Join(problems, "\n"))
	}
}

// managerOf returns the custom manager of the datasource in config.
func managerOf(t *testing.T, config *renovateConfig, datasource string) *customManager {
	t.Helper()
	for index := range config.CustomManagers {
		manager := &config.CustomManagers[index]
		if manager.DatasourceTemplate == datasource && slices.Contains(manager.ManagerFilePatterns, committedManifest) {
			return manager
		}
	}
	t.Fatalf("no custom manager of %s reads the manifest", datasource)
	return nil
}

// refusalCase is one planted defect for TestRenovateRefuses.
type refusalCase struct {
	name   string
	change func(t *testing.T, config *renovateConfig, manifest *string)
	want   string
}

// removePinRule drops every package rule whose matchFileNames lists manifestFile literally.
func removePinRule(config *renovateConfig) {
	config.PackageRules = slices.DeleteFunc(config.PackageRules, func(r packageRule) bool {
		return slices.Contains(r.MatchFileNames, manifestFile)
	})
}

// decodeRule unmarshals raw JSON into a packageRule so packageRule.UnmarshalJSON runs.
func decodeRule(t *testing.T, raw string) packageRule {
	t.Helper()
	var rule packageRule
	if err := json.Unmarshal([]byte(raw), &rule); err != nil {
		t.Fatalf("decode packageRule %s: %v", raw, err)
	}
	return rule
}

// appendRuleChange returns a TestRenovateRefuses mutation that appends raw JSON as a packageRule.
func appendRuleChange(raw string) func(t *testing.T, config *renovateConfig, manifest *string) {
	return func(t *testing.T, c *renovateConfig, _ *string) {
		t.Helper()
		c.PackageRules = append(c.PackageRules, decodeRule(t, raw))
	}
}

// replacePinRuleChange returns a TestRenovateRefuses mutation that drops the pin rule and appends raw JSON.
func replacePinRuleChange(raw string) func(t *testing.T, config *renovateConfig, manifest *string) {
	return func(t *testing.T, c *renovateConfig, _ *string) {
		t.Helper()
		removePinRule(c)
		c.PackageRules = append(c.PackageRules, decodeRule(t, raw))
	}
}

// prependRuleChange returns a mutation that puts a package rule before the pin rule.
func prependRuleChange(raw string) func(t *testing.T, config *renovateConfig, manifest *string) {
	return func(t *testing.T, c *renovateConfig, _ *string) {
		t.Helper()
		c.PackageRules = slices.Insert(c.PackageRules, 0, decodeRule(t, raw))
	}
}

// formerSelectorChange puts an automerge rule before an off rule using a former selector name.
func formerSelectorChange(field string) func(t *testing.T, config *renovateConfig, manifest *string) {
	return func(t *testing.T, c *renovateConfig, _ *string) {
		t.Helper()
		removePinRule(c)
		c.PackageRules = append(c.PackageRules,
			decodeRule(t, `{"matchFileNames":["upstream/**"],"automerge":true}`),
			decodeRule(t, fmt.Sprintf(`{"%s":["docs/x"],"automerge":false}`, field)))
	}
}

// rootForceChange decodes the committed config with a root force field added.
func rootForceChange(t *testing.T, c *renovateConfig, _ *string) {
	t.Helper()
	data, err := os.ReadFile("../../../renovate.json")
	if err != nil {
		t.Fatalf("read the Renovate configuration: %v", err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("decode the Renovate configuration fields: %v", err)
	}
	fields["force"] = json.RawMessage(`{"automerge":true}`)
	data, err = json.Marshal(fields)
	if err != nil {
		t.Fatalf("encode the Renovate configuration fields: %v", err)
	}
	if err := json.Unmarshal(data, c); err != nil {
		t.Fatalf("decode the Renovate configuration with force: %v", err)
	}
}

// refusalCases lists the planted configuration and manifest defects for TestRenovateRefuses.
func refusalCases() []refusalCase {
	return []refusalCase{
		{"the tag manager reads another file", func(t *testing.T, c *renovateConfig, _ *string) {
			t.Helper()
			managerOf(t, c, tagSource).ManagerFilePatterns = []string{"specs.yaml"}
		}, "1 custom manager(s) read"},
		{"a datasource that lists every tag", func(t *testing.T, c *renovateConfig, _ *string) {
			t.Helper()
			managerOf(t, c, tagSource).DatasourceTemplate = "github-tags"
		}, `datasourceTemplate is "github-tags"`},
		{"the default versioning for tags", func(t *testing.T, c *renovateConfig, _ *string) {
			t.Helper()
			managerOf(t, c, tagSource).VersioningTemplate = ""
		}, `the github-releases manager: versioningTemplate is ""`},
		{"a pattern that does not compile", func(t *testing.T, c *renovateConfig, _ *string) {
			t.Helper()
			managerOf(t, c, tagSource).MatchStrings = []string{"("}
		}, "matchStrings: "},
		{"branch pins asked of the tags", func(t *testing.T, c *renovateConfig, _ *string) {
			t.Helper()
			branches := managerOf(t, c, branchSource)
			branches.DatasourceTemplate, branches.VersioningTemplate = tagSource, "loose"
		}, ": Renovate reads {datasource:github-releases"},
		{"no rule keeps the pins from automerge", func(_ *testing.T, c *renovateConfig, _ *string) {
			removePinRule(c)
		}, "automerge"},
		{"the rule for the pins comes before the general automerge rule", func(_ *testing.T, c *renovateConfig, _ *string) {
			index := slices.IndexFunc(c.PackageRules, func(r packageRule) bool { return slices.Contains(r.MatchFileNames, manifestFile) })
			rule := c.PackageRules[index]
			c.PackageRules = slices.Insert(slices.Delete(c.PackageRules, index, index+1), 0, rule)
		}, "automerge"},
		{"fields in another order", func(_ *testing.T, _ *renovateConfig, m *string) {
			*m = strings.Replace(*m, "    repository: Sonarr/Sonarr\n    tag: v4.0.20.3014\n",
				"    tag: v4.0.20.3014\n    repository: Sonarr/Sonarr\n", 1)
		}, "sonarr: Renovate reads"},
		{"automerge on by glob file name", appendRuleChange(`{"matchFileNames":["upstream/**"],"automerge":true}`), "automerge"},
		{"automerge on by regex file name", appendRuleChange(`{"matchFileNames":["/^upstream/"],"automerge":true}`), "automerge"},
		{"automerge on by plain regex file name", appendRuleChange(`{"matchFileNames":["/upstream/"],"automerge":true}`), "automerge"},
		{"automerge on by negated file name", appendRuleChange(`{"matchFileNames":["!README.md"],"automerge":true}`), "automerge"},
		{"automerge on by glob manager", appendRuleChange(`{"matchManagers":["custom.*"],"automerge":true}`), "automerge"},
		{"automerge on by file name in other letter case", appendRuleChange(`{"matchFileNames":["Upstream/Specs.yaml"],"automerge":true}`), "automerge"},
		{"automerge on by manager in other letter case", appendRuleChange(`{"matchManagers":["Custom.Regex"],"automerge":true}`), "automerge"},
		{"automerge on by former manager name", appendRuleChange(`{"matchManagers":["regex"],"automerge":true}`), "automerge"},
		{"automerge false by empty file list", replacePinRuleChange(`{"matchFileNames":[],"automerge":false}`), "automerge"},
		{"automerge false by glob file name", replacePinRuleChange(`{"matchFileNames":["upstream/**"],"automerge":false}`), "automerge"},
		{"automerge false with negation beside the manifest", replacePinRuleChange(`{"matchFileNames":["upstream/specs.yaml","!README.md"],"automerge":false}`), "automerge"},
		{"automerge false with excludeDepNames", replacePinRuleChange(`{"matchFileNames":["upstream/specs.yaml"],"excludeDepNames":["sonarr"],"automerge":false}`), "automerge"},
	}
}

// unknownFieldCases lists defects that the field allow-lists and clean literal check must refuse.
func unknownFieldCases() []refusalCase {
	return []refusalCase{
		{"force on exact manifest before pin rule", prependRuleChange(`{"matchFileNames":["upstream/specs.yaml"],"force":{"automerge":true}}`), `field "force"`},
		{"force on manifest glob before pin rule", prependRuleChange(`{"matchFileNames":["upstream/**"],"force":{"automerge":true}}`), `field "force"`},
		{"automerge preset on manifest", appendRuleChange(`{"matchFileNames":["upstream/specs.yaml"],"extends":[":automergeAll"]}`), `field "extends"`},
		{"former paths selector on off rule", formerSelectorChange("paths"), `field "paths"`},
		{"former updateTypes selector on off rule", formerSelectorChange("updateTypes"), `field "updateTypes"`},
		{"former packageNames selector on off rule", formerSelectorChange("packageNames"), `field "packageNames"`},
		{"former managers selector on off rule", formerSelectorChange("managers"), `field "managers"`},
		{"dot segment in manifest path", appendRuleChange(`{"matchFileNames":["docs/../upstream/specs.yaml"],"automerge":true}`), "automerge"},
		{"repeated separator in manifest path", appendRuleChange(`{"matchFileNames":["upstream//specs.yaml"],"automerge":true}`), "automerge"},
		{"leading dot in manifest path", appendRuleChange(`{"matchFileNames":["./upstream/specs.yaml"],"automerge":true}`), "automerge"},
		{"digest update block on manifest", appendRuleChange(`{"matchFileNames":["upstream/specs.yaml"],"digest":{"automerge":true}}`), `field "digest"`},
		{"unknown field on unrelated file", appendRuleChange(`{"matchFileNames":["docs/a.txt"],"force":{"automerge":true}}`), `field "force"`},
		{"incorrectly cased automerge field", appendRuleChange(`{"matchFileNames":["upstream/specs.yaml"],"AutoMerge":true}`), `field "AutoMerge"`},
		{"root force on manifest", rootForceChange, `field "force"`},
	}
}

// TestRenovateRefuses plants each defect in a copy of the committed configuration or manifest
// and expects renovateProblems to name it.
func TestRenovateRefuses(t *testing.T) {
	t.Parallel()
	for _, test := range append(refusalCases(), unknownFieldCases()...) {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			config, manifest, pins := committed(t)
			test.change(t, &config, &manifest)
			problems := strings.Join(renovateProblems(config, manifest, pins), "\n")
			if !strings.Contains(problems, test.want) {
				t.Fatalf("problems = %q, want one with %q", problems, test.want)
			}
		})
	}
}

// TestRenovateAcceptsUnrelatedRules appends automerge rules for unrelated literal files or
// managers to a copy of the committed configuration and expects no problem.
func TestRenovateAcceptsUnrelatedRules(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		rule string
	}{
		{"literal file name", `{"matchFileNames":["docs/requirements.txt"],"automerge":true}`},
		{"literal file with reviewed selector", `{"matchFileNames":["docs/a.txt"],"matchCurrentVersion":"1.0.0","automerge":true}`},
		{"literal manager", `{"matchManagers":["npm"],"automerge":true}`},
		{"empty file list", `{"matchFileNames":[],"automerge":true}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			config, manifest, pins := committed(t)
			config.PackageRules = append(config.PackageRules, decodeRule(t, test.rule))
			if problems := renovateProblems(config, manifest, pins); len(problems) > 0 {
				t.Fatalf("renovateProblems(%s) = %q, want none", test.rule, strings.Join(problems, "\n"))
			}
		})
	}
}
