package lintexceptions

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestExpiredUsesUTCDay checks local times on opposite sides of UTC midnight.
func TestExpiredUsesUTCDay(t *testing.T) {
	t.Parallel()
	cases := [...]struct {
		name   string
		expiry string
		today  time.Time
		want   bool
	}{
		{"west of UTC", "2026-11-23", time.Date(2026, 11, 23, 23, 30, 0, 0, time.FixedZone("west", -2*3600)), true},
		{"east of UTC", "2026-11-23", time.Date(2026, 11, 24, 0, 30, 0, 0, time.FixedZone("east", 2*3600)), false},
	}
	for i := 0; i < len(cases) && i < maxNodes; i++ {
		c := cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := Expired(c.expiry, c.today)
			if err != nil || got != c.want {
				t.Fatalf("Expired(%s, %s) = %v, %v; want %v", c.expiry, c.today, got, err, c.want)
			}
		})
	}
}

// TestConfigEntries exercises dated rules, baselines, and invalid dates.
func TestConfigEntries(t *testing.T) {
	t.Parallel()
	const baseline = "      # baseline #141\n" +
		"      - path: ^arr/b_test\\.go$\n        linters:\n          - funlen\n" +
		"        text: Function 'TestB'\n"
	const linter = "          - funlen\n"
	const source = ".golangci.yml"
	want := Entry{Source: source, Line: 8, File: "arr/a_test.go", Rule: "gocognit", Expires: "2026-10-29"}
	today := day(t, "2026-11-23")
	entries, err := ConfigEntries(source, header+begin+rule+baseline+end, today)
	if err != nil || !slices.Equal(entries, []Entry{want}) {
		t.Fatalf("ConfigEntries = %v, %v; want %v", entries, err, want)
	}
	want.Rule += ", funlen"
	entries, err = ConfigEntries(source, header+begin+rule+linter+end, today)
	if err != nil || !slices.Equal(entries, []Entry{want}) {
		t.Fatalf("multiple linters ConfigEntries = %v, %v; want %v", entries, err, want)
	}
	entries, err = ConfigEntries(source, header+begin+baseline+end, today)
	if err != nil || len(entries) != 0 {
		t.Fatalf("baseline ConfigEntries = %v, %v; want no entries", entries, err)
	}
	bad := strings.Replace(rule, "expires 2026-10-29", "expires 2026-13-29", 1)
	_, err = ConfigEntries(source, header+begin+bad+end, today)
	requireErrorText(t, err, ".golangci.yml: line 9: expiry")
}

// TestConfigEntriesConsecutiveRules verifies each dated rule keeps its own fields.
func TestConfigEntriesConsecutiveRules(t *testing.T) {
	t.Parallel()
	const source = ".golangci.yml"
	const second = "      # category C, entered 2026-11-23, expires 2026-12-03, #141\n" +
		"      - path: ^arr/b_test\\.go$\n        linters:\n          - funlen\n          - cyclop\n"
	want := []Entry{
		{Source: source, Line: 8, File: "arr/a_test.go", Rule: "gocognit", Expires: "2026-10-29"},
		{Source: source, Line: 12, File: "arr/b_test.go", Rule: "funlen, cyclop", Expires: "2026-12-03"},
	}
	got, err := ConfigEntries(source, header+begin+rule+second+end, day(t, "2026-11-23"))
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("ConfigEntries = %v, %v; want %v", got, err, want)
	}
}

// TestSourceReaders verifies fields and line numbers across the source formats.
func TestSourceReaders(t *testing.T) {
	t.Parallel()
	const yamlSource = "upstream/endpoints-allow.yaml"
	const osvSource = "tools/go/osv-scanner.toml"
	const semgrepSource = "tools/semgrep-filter.sh"
	cases := []struct {
		name, source, data string
		read               func(string, []byte) ([]Entry, error)
		want               Entry
	}{
		{
			"YAML module", yamlSource,
			"allow:\n- module: arr/sonarr\n  func: Client.UpdateRootFolder\n  path: /api/v3/rootfolder/{}\n  expires: 2027-03-02\n",
			YAMLEntries,
			Entry{yamlSource, 5, "arr/sonarr", "Client.UpdateRootFolder", "2027-03-02"},
		},
		{
			"YAML second document", ".standards.yaml",
			"unrelated: value\n---\nexceptions:\n- rule: HISS-19\n  path: file.go\n  expires: '2027-01-16'\n",
			YAMLEntries,
			Entry{".standards.yaml", 6, "file.go", "HISS-19", "2027-01-16"},
		},
		{
			"OSV", osvSource,
			"ignoreUntil = 2026-12-03\n[[IgnoredVulns]]\nignoreUntil = 2027-01-09 # date\nid = \"GO-2026-5932\"\n[other]\n",
			OSVEntries,
			Entry{osvSource, 3, "", "GO-2026-5932", "2027-01-09"},
		},
		{
			"Semgrep", semgrepSource,
			"#!/bin/sh\nexceptions='[{\"file\":\"a.go\",\"rule\":\"rule-1\",\"expires\":\"2026-12-03\",\"reason\":\"test\"}]'\n",
			SemgrepEntries,
			Entry{semgrepSource, 2, "a.go", "rule-1", "2026-12-03"},
		},
	}
	for i := 0; i < len(cases) && i < maxNodes; i++ {
		c := cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := c.read(c.source, []byte(c.data))
			if err != nil || !slices.Equal(got, []Entry{c.want}) {
				t.Fatalf("read %s = %v, %v; want %v", c.source, got, err, c.want)
			}
		})
	}
}

type osvEntryCase struct {
	name, data string
	want       []Entry
}

// TestOSVEntries verifies date aliases, table boundaries, and rule labels.
func TestOSVEntries(t *testing.T) {
	t.Parallel()
	const source = "osv-scanner.toml"
	runOSVEntryCases(t, source, []osvEntryCase{
		{
			name: "consecutive ignores through EOF",
			data: "[[IgnoredVulns]]\nid = 'GO-2026-1'\nignoreUntil = 2026-12-01\n" +
				"[[IgnoredVulns]]\neffectiveUntil = 2026-12-02\nid = \"GO-2026-2\"",
			want: []Entry{
				{Source: source, Line: 3, Rule: "GO-2026-1", Expires: "2026-12-01"},
				{Source: source, Line: 5, Rule: "GO-2026-2", Expires: "2026-12-02"},
			},
		},
		{
			name: "package override with name",
			data: "[[PackageOverrides]]\nname = 'pkg#name\\part' # a literal name\neffectiveUntil = 2026-12-03\n",
			want: []Entry{{Source: source, Line: 3, Rule: "pkg#name\\part", Expires: "2026-12-03"}},
		},
		{
			name: "unnamed package override and unrelated tables",
			data: "[[PackageOverrides]]\nignoreUntil = 2026-12-04\n[other]\neffectiveUntil = invalid\n" +
				"[[IgnoredVulns]]\nid = \"GO-2026-3\"\n[[Other]]\nignoreUntil = invalid",
			want: []Entry{{Source: source, Line: 2, Rule: "PackageOverrides", Expires: "2026-12-04"}},
		},
		{
			name: "multiline basic reason hides fields and tables",
			data: "[[IgnoredVulns]]\nid = \"GO-1\"\nignoreUntil = 2026-12-01\nreason = \"\"\"\n" +
				"effectiveUntil = 2026-12-02\n[[IgnoredVulns]]\n\\\"\"\"\n\"\"\"\n" +
				"[[IgnoredVulns]]\nid = \"GO-2\"\neffectiveUntil = 2026-12-05",
			want: []Entry{
				{Source: source, Line: 3, Rule: "GO-1", Expires: "2026-12-01"},
				{Source: source, Line: 11, Rule: "GO-2", Expires: "2026-12-05"},
			},
		},
		{
			name: "multiline literal reason hides expiry",
			data: "[[IgnoredVulns]]\nid = \"GO-1\"\nreason = '''\nignoreUntil = 2026-12-09\n'''\nignoreUntil = 2026-12-06",
			want: []Entry{{Source: source, Line: 6, Rule: "GO-1", Expires: "2026-12-06"}},
		},
		{
			name: "multiline string outside exception tables hides tables",
			data: "note = '''\n[[IgnoredVulns]]\nignoreUntil = 2026-12-08\n'''\n" +
				"[[IgnoredVulns]]\nid = \"GO-3\"\nignoreUntil = 2026-12-09",
			want: []Entry{{Source: source, Line: 7, Rule: "GO-3", Expires: "2026-12-09"}},
		},
	})
}

// TestOSVEntriesStrings verifies one-line multiline strings and TOML string escapes.
func TestOSVEntriesStrings(t *testing.T) {
	t.Parallel()
	const source = "osv-scanner.toml"
	runOSVEntryCases(t, source, []osvEntryCase{
		{"one-line multiline reason", "[[IgnoredVulns]]\nid = \"GO-1\"\nreason = \"\"\"closed on one line\"\"\"\nignoreUntil = 2026-12-07", []Entry{{Source: source, Line: 4, Rule: "GO-1", Expires: "2026-12-07"}}},
		{"one-line multiline reason at the line limit", "[[IgnoredVulns]]\nid = \"GO-1\"\n" + `reason = """` + strings.Repeat("x", maxNodes-15) + `"""` + "\nignoreUntil = 2026-12-07", []Entry{{Source: source, Line: 4, Rule: "GO-1", Expires: "2026-12-07"}}},
		{
			name: "TOML basic string escapes",
			data: "[[PackageOverrides]]\n" + `name = "a\\b\"c\e\x41\u00e9\U0001F600\t"` + "\neffectiveUntil = 2026-12-03",
			want: []Entry{{Source: source, Line: 3, Rule: "a\\b\"c\x1bAé\U0001F600\t", Expires: "2026-12-03"}},
		},
		{
			name: "TOML escape at the top of the Unicode range",
			data: "[[PackageOverrides]]\n" + `name = "\U0010FFFF"` + "\neffectiveUntil = 2026-12-03",
			want: []Entry{{Source: source, Line: 3, Rule: "\U0010FFFF", Expires: "2026-12-03"}},
		},
	})
}

// runOSVEntryCases runs OSV parser cases with a shared source label.
func runOSVEntryCases(t *testing.T, source string, cases []osvEntryCase) {
	t.Helper()
	for i := 0; i < len(cases) && i < maxNodes; i++ {
		c := cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := OSVEntries(source, []byte(c.data))
			if err != nil || !slices.Equal(got, c.want) {
				t.Fatalf("OSVEntries = %v, %v; want %v", got, err, c.want)
			}
		})
	}
}

// TestSourceReadersRejectMalformedInput verifies errors retain the source location.
func TestSourceReadersRejectMalformedInput(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, data, want string
		read             func(string, []byte) ([]Entry, error)
	}{
		{"YAML syntax", "expires: [\n", "decode YAML", YAMLEntries},
		{"YAML date", "expires: 2027-02-29", "expiry", YAMLEntries},
		{"YAML non-scalar", "expires: [2027-01-16]", "scalar expires", YAMLEntries},
		{"OSV date", "[[IgnoredVulns]]\nid = \"GO-1\"\nignoreUntil = yesterday", "expiry", OSVEntries},
		{
			"OSV duplicate dates", "[[IgnoredVulns]]\nignoreUntil = 2026-12-01\neffectiveUntil = 2026-12-02",
			"fixture:3: duplicate OSV expiry", OSVEntries,
		},
		{"OSV unquoted ID", "[[IgnoredVulns]]\nid = GO-1\nignoreUntil = 2026-12-01", "fixture:2: parse OSV id", OSVEntries},
		{"OSV invalid basic string", "[[PackageOverrides]]\nname = \"\\x\"", "fixture:2: parse OSV name", OSVEntries},
		{"OSV BEL escape", `[[PackageOverrides]]
name = "pkg\a"`, "fixture:2: parse OSV name", OSVEntries},
		{"OSV octal escape", `[[PackageOverrides]]
name = "\101"`, "fixture:2: parse OSV name", OSVEntries},
		{"OSV surrogate escape", `[[PackageOverrides]]
name = "\ud800"`, "fixture:2: parse OSV name", OSVEntries},
		{"OSV escape above the Unicode range", `[[PackageOverrides]]
name = "\U00110000"`, "fixture:2: parse OSV name", OSVEntries},
		{"OSV escape at the 32-bit limit", `[[PackageOverrides]]
name = "\UFFFFFFFF"`, "fixture:2: parse OSV name", OSVEntries},
		{"OSV whitespace escape", `[[PackageOverrides]]
name = "a\ b"`, "fixture:2: parse OSV name", OSVEntries},
		{"OSV line over the limit", "[[IgnoredVulns]]\nid = \"GO-1\"\n" + `reason = """` + strings.Repeat("x", maxNodes-14) + `"""` + "\nignoreUntil = 2026-12-07", "fixture:3: line exceeds 100000 bytes", OSVEntries},
		{"OSV one-line multiline string past the scan limit", "[[IgnoredVulns]]\nid = \"GO-1\"\n" + `reason = """` + strings.Repeat("x", maxNodes) + `"""` + "\nignoreUntil = 2026-12-07", "fixture:3: line exceeds 100000 bytes", OSVEntries},
		{"Semgrep absent", "# renamed filter\n", "missing exceptions assignment", SemgrepEntries},
		{"Semgrep JSON", "exceptions='[}'\n", "decode exceptions JSON", SemgrepEntries},
		{"Semgrep date", "exceptions='[{\"expires\":\"yesterday\"}]'\n", "expiry", SemgrepEntries},
	}
	for i := 0; i < len(cases) && i < maxNodes; i++ {
		c := cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := c.read("fixture", []byte(c.data))
			requireErrorText(t, err, "fixture")
			requireErrorText(t, err, c.want)
		})
	}
}

func requireErrorText(t *testing.T, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Fatalf("error = %v; want %q", err, text)
	}
}

// TestSelfExpiryEntries verifies the declaration's location and rejects missing or invalid dates.
func TestSelfExpiryEntries(t *testing.T) {
	t.Parallel()
	const source = "fixture.go"
	cases := [...]struct {
		name, data, errText string
		want                []Entry
	}{
		{
			name: "valid declaration",
			data: "package lintexceptions\r\n\r\nconst selfExpiry = \"2027-03-23\"\r\n",
			want: []Entry{{Source: source, Line: 3, File: "tools/go/lintexceptions", Rule: "HISS-19", Expires: "2027-03-23"}},
		},
		{
			name:    "missing declaration",
			data:    "package lintexceptions\n// const selfExpiry = \"2027-03-23\"\n",
			errText: "fixture.go: missing const selfExpiry declaration",
		},
		{
			name:    "invalid date",
			data:    "package lintexceptions\nconst selfExpiry = \"2027-02-30\"\n",
			errText: `fixture.go:2: expiry "2027-02-30"`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := SelfExpiryEntries(source, []byte(c.data))
			if c.errText != "" {
				requireErrorText(t, err, c.errText)
			} else if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("SelfExpiryEntries = %v; want %v", got, c.want)
			}
		})
	}
}

// TestSelfExpiryEntriesSource verifies the reader points to the package constant.
func TestSelfExpiryEntriesSource(t *testing.T) {
	t.Parallel()
	const source = "lintexceptions.go"
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("read %s: %v", source, err)
	}
	entries, err := SelfExpiryEntries(source, data)
	if err != nil || len(entries) != 1 {
		t.Fatalf("SelfExpiryEntries = %v, %v; want one entry", entries, err)
	}
	entry := entries[0]
	if entry.Expires != selfExpiry {
		t.Errorf("SelfExpiryEntries expiry = %q; want %q", entry.Expires, selfExpiry)
	}
	lines := strings.Split(string(data), "\n")
	if entry.Line <= 0 || entry.Line > len(lines) {
		t.Fatalf("SelfExpiryEntries line %d outside %s", entry.Line, source)
	}
	want := `const selfExpiry = "` + selfExpiry + `"`
	if line := strings.TrimSuffix(lines[entry.Line-1], "\r"); line != want {
		t.Fatalf("SelfExpiryEntries points to %s:%d (%q); want %q", entry.Source, entry.Line, line, want)
	}
}

// TestExpiring checks both sides of the UTC lead-time boundary and overdue entries.
func TestExpiring(t *testing.T) {
	t.Parallel()
	today := day(t, "2026-11-23").Add(time.Hour).In(time.FixedZone("west", -2*60*60))
	cases := []struct {
		name, expiry string
		daysLeft     int64
		want         bool
	}{
		{"ten days", "2026-12-03", 10, true},
		{"fifteen days", "2026-12-08", 15, false},
		{"fourteen days", "2026-12-07", 14, true},
		{"overdue", "2026-11-22", -1, true},
	}
	for i := 0; i < len(cases) && i < maxNodes; i++ {
		c := cases[i]
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			entry := Entry{Source: "waivers.yml", Expires: c.expiry}
			got, err := Expiring([]Entry{entry}, today, LeadDays)
			var want []Due
			if c.want {
				want = []Due{{Entry: entry, DaysLeft: c.daysLeft}}
			}
			if err != nil || !slices.Equal(got, want) {
				t.Fatalf("Expiring = %v, %v; want %v", got, err, want)
			}
		})
	}
}

// TestExpiringOrderAndMarkdown verifies sort order, escaping, and signed days left.
func TestExpiringOrderAndMarkdown(t *testing.T) {
	t.Parallel()
	today := day(t, "2026-11-23")
	older := Entry{Source: "c.yml", Line: 3, Expires: "2026-11-22"}
	first := Entry{Source: "a|.yml", Line: 1, File: "x|y", Rule: "a|b", Expires: "2026-12-07"}
	second := Entry{Source: "b.yml", Line: 2, Expires: first.Expires}
	got, err := Expiring([]Entry{second, first, older}, today, LeadDays)
	want := []Due{{Entry: older, DaysLeft: -1}, {Entry: first, DaysLeft: 14}, {Entry: second, DaysLeft: 14}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Expiring order = %v, %v", got, err)
	}
	report := Markdown(got, 3, today, LeadDays)
	for _, want := range [3]string{
		"### Dated exceptions expiring within 14 days (as of 2026-11-23)",
		"| 2026-11-22 | -1 | c.yml:3 |",
		`| 2026-12-07 | 14 | a\|.yml:1 | x\|y | a\|b |`,
	} {
		if !strings.Contains(report, want) {
			t.Errorf("Markdown missing %q in %q", want, report)
		}
	}
	if empty := Markdown(nil, 3, today, LeadDays); !strings.Contains(empty, "None of the 3 dated exceptions expires within 14 days.") {
		t.Errorf("empty Markdown = %q", empty)
	}
}

// TestExpiringBreaksTiesByLine checks reverse-ordered entries in one YAML source.
func TestExpiringBreaksTiesByLine(t *testing.T) {
	t.Parallel()
	today := day(t, "2026-11-23")
	first := Entry{Source: "waivers.yml", Line: 4, Expires: "2026-12-07"}
	second := Entry{Source: first.Source, Line: 8, Expires: first.Expires}
	got, err := Expiring([]Entry{second, first}, today, LeadDays)
	want := []Due{{Entry: first, DaysLeft: 14}, {Entry: second, DaysLeft: 14}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("Expiring = %v, %v; want %v", got, err, want)
	}
}

// TestMarkdownEscapesBackslashBeforePipe verifies a field cannot add a table separator.
func TestMarkdownEscapesBackslashBeforePipe(t *testing.T) {
	t.Parallel()
	entry := Entry{Source: "waivers.yml", Line: 4, File: "a.go", Rule: "a\\|b", Expires: "2026-12-07"}
	report := Markdown([]Due{{Entry: entry, DaysLeft: 14}}, 1, day(t, "2026-11-23"), LeadDays)
	lines := strings.Split(strings.TrimSpace(report), "\n")
	row := lines[len(lines)-1]
	if !strings.Contains(row, `| a\\\|b |`) {
		t.Errorf("Markdown row did not escape the backslash and pipe: %q", row)
	}
	unescaped := regexp.MustCompile(`\\.`).ReplaceAllString(row, "")
	if got := strings.Count(unescaped, "|"); got != 6 {
		t.Errorf("Markdown row has %d unescaped separators, want 6: %q", got, row)
	}
}

// TestExpiringRejectsInvalidDate verifies bad dates fail even outside the listing path.
func TestExpiringRejectsInvalidDate(t *testing.T) {
	t.Parallel()
	_, err := Expiring([]Entry{{Source: "waivers.yml", Line: 42, Expires: "invalid"}}, day(t, "2026-11-23"), LeadDays)
	requireErrorText(t, err, `waivers.yml:42: expiry "invalid"`)
}
