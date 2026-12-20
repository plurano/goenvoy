package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runCase describes a tracked fixture and the command's exact expected report.
type runCase struct {
	name      string
	tracked   map[string]string
	untracked map[string]string
	args      []string
	wantErr   string
	wantOut   string
}

// tableSource builds a table whose first row begins on line 3.
func tableSource(rows string) string {
	return "package p; import \"testing\"\nfunc TestCases(t *testing.T) { cases := []struct{name string}{\n" + rows + "\n}; for _, tc := range cases { t.Run(tc.name, func(t *testing.T) {}) } }\n"
}

// callSource builds a function whose first statement begins on line 3.
func callSource(statements string) string {
	return "package p; import \"testing\"\nfunc TestCases(t *testing.T, u *testing.T) {\n" + statements + "\n}\n"
}

// rangedSource consumes file-level tables without changing their physical row lines.
func rangedSource(source string, tables ...string) string {
	source = strings.Replace(source, "package p\n", "package p; import \"testing\"\n", 1)
	loops := make([]string, len(tables))
	for i, table := range tables {
		loops[i] = "for _, tc := range " + table + " { t.Run(tc.name, func(t *testing.T) {}) }"
	}
	return source + "\nfunc TestTables(t *testing.T) {" + strings.Join(loops, ";") + "}\n"
}

// TestRunTables covers decoded names, table boundaries, keyed rows and unsupported fields.
func TestRunTables(t *testing.T) {
	t.Parallel()
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	cases := []runCase{
		{name: "repeated_name", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "repeated_Name", tracked: map[string]string{"a_test.go": strings.ReplaceAll(tableSource("{name: \"a\"},\n{name: \"a\"},"), "name", "Name")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "quoted_and_raw", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: `a`},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "escaped_value", tracked: map[string]string{"a_test.go": tableSource("{name: \"\\x61\"},\n{name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "empty_name", tracked: map[string]string{"a_test.go": tableSource("{name: \"\"},\n{name: ``},")}, wantErr: "1 repeated", wantOut: "a_test.go:4: subtest name \"\" repeats line 3\n"},
		{name: "three_occurrences", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: \"a\"},\n{name: \"a\"},")}, wantErr: "2 repeated", wantOut: repeat + "a_test.go:5: subtest name \"a\" repeats line 3\n"},
		{name: "map_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = map[int]Case{\n0: {name: \"a\"},\n1: {name: \"a\"},\n}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "indexed_rows", tracked: map[string]string{"a_test.go": tableSource("0: {name: \"a\"},\n1: {name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "array_rows", tracked: map[string]string{"a_test.go": strings.ReplaceAll(tableSource("{name: \"a\"},\n{name: \"a\"},"), "[]struct", "[2]struct")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "elided_nested_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = map[string][]Case{\"x\": {\n{name: \"a\"},\n{name: \"a\"},\n}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "pointer_to_slice_elements", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = map[string]*[]Case{\"x\": {\n{name: \"a\"},\n{name: \"a\"},\n}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "pointer_to_map_elements", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []*map[string]Case{{\n\"x\": {name: \"a\"},\n\"y\": {name: \"a\"},\n}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "nested_slice_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = [][]Case{{\n{name: \"a\"},\n{name: \"a\"},\n}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "deep_mixed_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []map[string][][]Case{{\"x\": {{\n{name: \"a\"},\n{name: \"a\"},\n}}}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "elided_map_identifier_keys", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []map[int]Case{{\nx: {name: \"a\"},\ny: {name: \"a\"},\n}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "explicit_nested_table_once", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = [][]Case{[]Case{\n{name: \"a\"},\n{name: \"a\"},\n}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "separate_elided_tables", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = [][]Case{{{name: \"a\"}}, {{name: \"a\"}}}\n", "cases")}, wantOut: pass},
		{name: "struct_row", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Item struct{ Name string }; type Case struct{ name string; input, want Item }; var row = Case{name: \"u\", input: Item{Name: \"same\"}, want: Item{Name: \"same\"}}\n", "row")}, wantOut: pass},
		{name: "elided_struct_row", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Item struct{ Name string }; var cases = []struct{ name string; input, want Item }{{name: \"u\", input: Item{Name: \"same\"}, want: Item{Name: \"same\"}}}\n", "cases")}, wantOut: pass},
		{name: "elided_positional_struct_row", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Item struct{ Name string }; type Case struct{ input, want Item }; var cases = []Case{{Item{Name: \"same\"}, Item{Name: \"same\"}}}\n", "cases")}, wantOut: pass},
		{name: "elided_row_of_struct_slice", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Item struct{ Name string }; type Case struct { name string; items []Item }; var cases = []Case{{name: \"a\", items: []Item{{Name: \"same\"}}}, {name: \"b\", items: []Item{{Name: \"same\"}}}}\n", "cases")}, wantOut: pass},
		{name: "pointer_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []*Case{\n&Case{name: \"a\"},\n&Case{name: \"a\"},\n}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "indexed_pointer_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []*Case{\n0: &Case{name: \"a\"},\n1: &Case{name: \"a\"},\n}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "map_pointer_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = map[string]*Case{\n\"x\": &Case{name: \"a\"},\n\"y\": &Case{name: \"a\"},\n}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "elided_pointer_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = map[string][]*Case{\"x\": {\n&Case{name: \"a\"},\n&Case{name: \"a\"},\n}}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "both_name_fields", tracked: map[string]string{"a_test.go": strings.ReplaceAll(tableSource("{name: \"x\", Name: \"a\"},\n{Name: \"a\"},"), "tc.name", "tc.Name")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "computed_first_name_field", tracked: map[string]string{"a_test.go": strings.ReplaceAll(tableSource("{name: prefix, Name: \"a\"},\n{Name: \"a\"},"), "tc.name", "tc.Name")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "both_name_fields_repeated", tracked: map[string]string{"a_test.go": tableSource("{Name: \"a\", name: \"x\"},\n{name: \"x\", Name: \"a\"},")}, wantErr: "1 repeated", wantOut: "a_test.go:4: subtest name \"x\" repeats line 3\n"},
		{name: "separate_tables", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var x = []Case{{name: \"a\"}}\nvar y = []Case{{name: \"a\"}}\n", "x", "y")}, wantOut: pass},
		{name: "distinct_names", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: \"b\"},")}, wantOut: pass},
		{name: "single_row", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},")}, wantOut: pass},
		{name: "empty_table", tracked: map[string]string{"a_test.go": tableSource("")}, wantOut: pass},
		{name: "positional_fields", tracked: map[string]string{"a_test.go": tableSource("{\"a\"},\n{\"a\"},")}, wantOut: pass},
		{name: "computed_fields", tracked: map[string]string{"a_test.go": tableSource("{name: prefix + \"a\"},\n{name: prefix + \"a\"},")}, wantOut: pass},
		{name: "other_field", tracked: map[string]string{"a_test.go": tableSource("{label: \"a\"},\n{label: \"a\"},")}, wantOut: pass},
		{name: "non_string_fields", tracked: map[string]string{"a_test.go": tableSource("{name: 1},\n{name: 1},")}, wantOut: pass},
		{name: "non_literal_rows", tracked: map[string]string{"a_test.go": tableSource(strings.Repeat("row,", 2))}, wantOut: pass},
		{name: "map_string_keys", tracked: map[string]string{"a_test.go": rangedSource("package p\nvar x = []map[string]string{{\"name\": \"a\"}, {\"name\": \"a\"}}\n", "x")}, wantOut: pass},
		{name: "pointer_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": rangedSource("package p\nconst name = \"label\"\nvar data = []*map[string]string{&map[string]string{name: \"same\"}, &map[string]string{name: \"same\"}}\n", "data")}, wantOut: pass},
		{name: "elided_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": rangedSource("package p\nconst name = \"label\"\nvar data = []map[string]string{{name: \"same\"}, {name: \"same\"}}\n", "data")}, wantOut: pass},
		{name: "elided_pointer_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": rangedSource("package p\nconst name = \"label\"\nvar data = []*map[string]string{{name: \"same\"}, {name: \"same\"}}\n", "data")}, wantOut: pass},
		{name: "explicit_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": rangedSource("package p\nconst name = \"label\"\nvar data = []any{map[string]string{name: \"same\"}, map[string]string{name: \"same\"}}\n", "data")}, wantOut: pass},
	}
	runCases(t, cases)
}

// TestRunTableTypes covers file-local struct resolution and skips other row types.
func TestRunTableTypes(t *testing.T) {
	t.Parallel()
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	const rows = "{name: \"a\"},\n{name: \"a\"},\n}\n"
	cases := []runCase{
		{name: "named_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": rangedSource("package p\nconst name = \"label\"; type labels map[string]string; var data = []labels{{name: \"same\"}, {name: \"same\"}}\n", "data")}, wantOut: pass},
		{name: "named_struct_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []Case{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_struct_pointer_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []*Case{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "mixed_struct_pointer_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []*Case{\n{name: \"a\"},\n&Case{name: \"a\"},\n}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "local_type_declaration", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nfunc TestCases(t *testing.T) { type Case struct{ name string }; cases := []Case{\n" + rows + "for _, tc := range cases { t.Run(tc.name, fn) }; }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "alias_chain", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype A = B; type B struct{ name string }; var cases = []A{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "unresolved_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\nvar cases = []Case{\n"+rows, "cases")}, wantOut: pass},
		{name: "qualified_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\nvar cases = []other.Case{\n"+rows, "cases")}, wantOut: pass},
		{name: "generic_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case[T any] struct{ name string }; var cases = []Case[int]{\n"+rows, "cases")}, wantOut: pass},
		{name: "generic_multi_argument_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case[T, U any] struct{ name string }; var cases = []Case[int, string]{\n"+rows, "cases")}, wantOut: pass},
		{name: "alias_to_generic_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case[T any] struct{ name string }; type Alias = Case[int]; var cases = []Alias{\n"+rows, "cases")}, wantOut: pass},
		{name: "parenthesized_pointer_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = [](*Case){\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "explicit_struct_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; var cases = []any{\nCase{name: \"a\"},\n&Case{name: \"a\"},\n}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "explicit_unknown_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\nvar cases = []any{\nCase{name: \"a\"},\nCase{name: \"a\"},\n}\n", "cases")}, wantOut: pass},
		{name: "explicit_named_map_rows", tracked: map[string]string{"a_test.go": rangedSource("package p\nconst name = \"label\"; type labels map[string]string; var data = []any{labels{name: \"same\"}, labels{name: \"same\"}}\n", "data")}, wantOut: pass},
		{name: "named_slice_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; type Cases []Case; var cases = Cases{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_array_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; type Cases [2]Case; var cases = Cases{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_map_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; type Cases map[int]Case; var cases = Cases{\n0: {name: \"a\"},\n1: {name: \"a\"},\n}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_elided_nested_table", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; type Cases []Case; var cases = []Cases{{\n"+strings.TrimSuffix(rows, "\n")+"}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_explicit_nested_table_once", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case struct{ name string }; type Cases []Case; var cases = []Cases{Cases{\n"+strings.TrimSuffix(rows, "\n")+"}\n", "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "grouped_type_declarations", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype ( A = B; B struct{ name string } ); var cases = []A{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "cyclic_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype A = B; type B = A; var cases = []A{\n"+rows, "cases")}, wantOut: pass},
		{name: "cyclic_pointer_row_type", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype A *A; var cases = []A{\n"+rows, "cases")}, wantOut: pass},
		{name: "type_resolution_at_limit", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case = "+strings.Repeat("*", 14)+"struct{ name string }; var cases = []Case{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "type_resolution_over_limit", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype Case = "+strings.Repeat("*", 15)+"struct{ name string }; var cases = []Case{\n"+rows, "cases")}, wantOut: pass},
	}
	runCases(t, cases)
}

// TestRunScopedTypes resolves type declarations within their lexical scopes.
func TestRunScopedTypes(t *testing.T) {
	t.Parallel()
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	const rows = "{name: \"a\"},\n{name: \"a\"},\n}\n"
	cases := []runCase{
		{name: "shadowed_local_types", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; func mapRows(t *testing.T) { type labels map[string]string; tests := []labels{{name: \"same\"}, {name: \"same\"}}; for _, tc := range tests { t.Run(tc.name, fn) } }; func structRows() { type labels struct{ name string }; _ = labels{} }\n"}, wantOut: pass},
		{name: "local_struct_shadows_top_level_map", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\ntype labels map[string]string; func rows(t *testing.T) { type labels struct{ name string }; tests := []labels{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "local_type_used_before_declaration", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; type labels map[string]string; func rows(t *testing.T) { tests := []labels{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; type labels struct{ name string }; _ = labels{} }\n"}, wantOut: pass},
		{name: "nested_map_scope_ends", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; func rows(t *testing.T) { type labels struct{ name string }; { type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}} }; tests := []labels{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "sibling_block_types", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; func rows(t *testing.T) { { type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}} }; { type labels struct{ name string }; tests := []labels{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; } }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "local_map_does_not_shadow_file", tracked: map[string]string{"a_test.go": rangedSource("package p\ntype labels struct{ name string }; func rows() { type labels map[string]string; _ = labels{} }; var cases = []labels{\n"+rows, "cases")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "alias_resolves_at_declaration", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; type labels map[string]string; type alias = labels; func rows(t *testing.T) { type labels struct{ name string }; _ = labels{}; tests := []alias{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; }\n"}, wantOut: pass},
		{name: "alias_before_local_declaration", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; type labels map[string]string; func rows(t *testing.T) { type alias = labels; type labels struct{ name string }; _ = labels{}; tests := []alias{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; }\n"}, wantOut: pass},
		{name: "alias_chain_reuses_type_name", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\ntype labels struct{ name string }; type alias = labels; func rows(t *testing.T) { type labels alias; tests := []labels{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_collection_keeps_element_scope", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\ntype labels struct{ name string }; type cases []labels; func rows(t *testing.T) { type labels map[string]string; _ = labels{}; tests := cases{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "switch_clause_types", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; func rows(t *testing.T, n int) { switch n { case 0: type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}}; default: type labels struct{ name string }; tests := []labels{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; } }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "select_clause_types", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nconst name = \"label\"; func rows(t *testing.T, ch chan int) { select { case <-ch: type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}}; default: type labels struct{ name string }; tests := []labels{\n" + rows + "for _, tc := range tests { t.Run(tc.name, fn) }; } }\n"}, wantErr: "1 repeated", wantOut: repeat},
	}
	runCases(t, cases)
}

// TestRunCalls covers direct sibling calls, receiver boundaries and excluded call forms.
func TestRunCalls(t *testing.T) {
	t.Parallel()
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	cases := []runCase{
		{name: "sibling_calls", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nt.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "raw_call_name", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nt.Run(`a`, fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "different_receivers", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nu.Run(\"a\", fn)")}, wantOut: pass},
		{name: "different_literal_receivers", tracked: map[string]string{"a_test.go": callSource("[]*testing.T{t}[0].Run(\"a\", fn)\n[]*testing.T{u}[0].Run(\"a\", fn)")}, wantOut: pass},
		{name: "multiline_literal_receivers", tracked: map[string]string{"a_test.go": callSource("[]*testing.T{t}[0].Run(\"a\", fn)\n[]*testing.T{\n\tt,\n}[0].Run(\"a\", fn)")}, wantOut: pass},
		{name: "same_literal_receivers", tracked: map[string]string{"a_test.go": callSource("[]*testing.T{t}[0].Run(\"a\", fn)\n[]*testing.T{t}[0].Run(\"a\", fn)")}, wantOut: pass},
		{name: "different_blocks", tracked: map[string]string{"a_test.go": callSource("{ t.Run(\"a\", fn) }\n{ t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "nested_block", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\n{ t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "distinct_call_names", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nt.Run(\"b\", fn)")}, wantOut: pass},
		{name: "computed_call_names", tracked: map[string]string{"a_test.go": callSource("t.Run(name, fn)\nt.Run(name, fn)")}, wantOut: pass},
		{name: "no_arguments", tracked: map[string]string{"a_test.go": callSource(strings.Repeat("t.Run()\n", 2))}, wantOut: pass},
		{name: "other_method", tracked: map[string]string{"a_test.go": callSource(strings.Repeat("t.Log(\"a\")\n", 2))}, wantOut: pass},
		{name: "free_function", tracked: map[string]string{"a_test.go": callSource("Run(\"a\", fn)\nRun(\"a\", fn)")}, wantOut: pass},
		{name: "non_identifier_receiver", tracked: map[string]string{"a_test.go": callSource("suite.t.Run(\"a\", fn)\nsuite.t.Run(\"a\", fn)")}, wantOut: pass},
		{name: "different_selector_receivers", tracked: map[string]string{"a_test.go": callSource("suite.t.Run(\"a\", fn)\nsuite.u.Run(\"a\", fn)")}, wantOut: pass},
		{name: "assignment_calls", tracked: map[string]string{"a_test.go": callSource("_ = t.Run(\"a\", fn)\n_ = t.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "short_declaration_calls", tracked: map[string]string{"a_test.go": callSource("ok := t.Run(\"a\", fn)\nagain := t.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "mixed_call_statements", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nok := t.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "multiple_assignment_values", tracked: map[string]string{"a_test.go": callSource("_, _ = t.Run(\"a\", fn), true\n_, _ = t.Run(\"a\", fn), true")}, wantOut: pass},
		{name: "non_call_assignment", tracked: map[string]string{"a_test.go": callSource("_ = 1\n_ = 1")}, wantOut: pass},
		{name: "go_and_defer_calls", tracked: map[string]string{"a_test.go": callSource("go t.Run(\"a\", fn)\ndefer t.Run(\"a\", fn)")}, wantOut: pass},
		{name: "physical_lines", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\n//line other.go:200\nt.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: "a_test.go:5: subtest name \"a\" repeats line 3\n"},
	}
	runCases(t, cases)
}

// TestRunReachability checks that only names reaching testing Run calls are compared.
func TestRunReachability(t *testing.T) {
	t.Parallel()
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const table = "[]struct{name, desc string}{\n{name: \"a\", desc: \"x\"},\n{name: \"a\", desc: \"y\"},\n}"
	const start = "package p; import \"testing\"\nfunc TestX(t *testing.T) { "
	const loop = "; for _, tc := range tests { t.Run(tc.name, func(t *testing.T) {}) } }"
	calls := "t.Run(\"a\", fn)\nt.Run(\"a\", fn)"
	cases := []runCase{
		{name: "fixture_table_not_ranged", tracked: map[string]string{"a_test.go": "package p; type Tag struct{ Name string }; var tags = []Tag{{Name: \"x\"}, {Name: \"x\"}}"}, wantOut: pass},
		{name: "sprintf_names", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for i, tc := range tests { t.Run(fmt.Sprintf(\"%s/%d\", tc.name, i), fn) } }"}, wantOut: pass},
		{name: "non_testing_receiver", tracked: map[string]string{"a_test.go": start + strings.Repeat("sched.Run(\"job\");", 2) + strings.Repeat("cmd.Run(\"job\", fn);", 2) + " }"}, wantOut: pass},
		{name: "case_clause_calls", tracked: map[string]string{"a_test.go": start + "switch { case c:\n" + calls + "\n} }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "comm_clause_calls", tracked: map[string]string{"a_test.go": start + "select { case <-ch:\n" + calls + "\n} }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "ranged_identifier_table", tracked: map[string]string{"a_test.go": start + "tests := " + table + loop}, wantErr: "1 repeated", wantOut: repeat},
		{name: "ranged_literal_table", tracked: map[string]string{"a_test.go": start + "for _, tc := range " + table + " { t.Run(tc.name, fn) } }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "range_uses_other_field", tracked: map[string]string{"a_test.go": start + "tests := " + table + strings.ReplaceAll(loop, "tc.name", "tc.desc")}, wantOut: pass},
		{name: "renamed_testing_import", tracked: map[string]string{"a_test.go": "package p; import check \"testing\"\nfunc TestX(t *check.T) {\n" + calls + "\n}"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "benchmark_receiver", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nfunc BenchmarkX(b *testing.B) {\n" + strings.ReplaceAll(calls, "t.Run", "b.Run") + "\n}"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "closure_param_receiver", tracked: map[string]string{"a_test.go": start + "t.Run(\"outer\", func(t *testing.T) {\n" + calls + "\n}) }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "selector_receiver_out_of_scope", tracked: map[string]string{"a_test.go": start + strings.ReplaceAll(calls, "t.Run", "suite.t.Run") + " }"}, wantOut: pass},
	}
	runCases(t, cases)
}

// TestRunClientPlant preserves the table and loop from arr/sonarr/series_tvdb_test.go with one repeated name.
func TestRunClientPlant(t *testing.T) {
	t.Parallel()
	const source = `package sonarr_test
import "testing"
func TestGetSeriesByTVDBID(t *testing.T) {
	tests := []struct {
		name string
		body []sonarr.Series
		want int
	}{
		{name: "found", body: []sonarr.Series{{ID: 7, Title: "Breaking Bad", TvdbID: 81189}}, want: 1},
		{name: "found", body: []sonarr.Series{}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			checkSeriesByTVDBID(t, tt.body, tt.want)
		})
	}
}`
	dir := repo(t, map[string]string{"a_test.go": source}, nil)
	assertRun(t, []string{"-root", dir}, "1 repeated", "a_test.go:10: subtest name \"found\" repeats line 9\n")
}

// TestRunFiles covers tracked-file selection, parse failures and command usage.
func TestRunFiles(t *testing.T) {
	t.Parallel()
	repeated := tableSource("{name: \"a\"},\n{name: \"a\"},")
	cases := []runCase{
		{name: "untracked_repeat", tracked: map[string]string{"a_test.go": "package p\n"}, untracked: map[string]string{"b_test.go": repeated}, wantOut: "subtestnames: 1 test file(s) without repeated names\n"},
		{name: "only_untracked_repeat", untracked: map[string]string{"a_test.go": repeated}, wantErr: "no tracked test files"},
		{name: "non_test_repeat", tracked: map[string]string{"a.go": repeated}, wantErr: "no tracked test files"},
		{name: "nested_test_path", tracked: map[string]string{"sub/a_test.go": repeated}, wantErr: "1 repeated", wantOut: "sub/a_test.go:4: subtest name \"a\" repeats line 3\n"},
		{name: "separate_files", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},"), "b_test.go": tableSource("{name: \"a\"},")}, wantOut: "subtestnames: 2 test file(s) without repeated names\n"},
		{name: "type_declared_in_other_file", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }\n", "b_test.go": rangedSource("package p\nvar cases = []Case{{name: \"a\"}, {name: \"a\"}}\n", "cases")}, wantOut: "subtestnames: 2 test file(s) without repeated names\n"},
		{name: "multiple_files", tracked: map[string]string{"a_test.go": repeated, "b_test.go": repeated}, wantErr: "2 repeated", wantOut: "a_test.go:4: subtest name \"a\" repeats line 3\nb_test.go:4: subtest name \"a\" repeats line 3\n"},
		{name: "parse_error", tracked: map[string]string{"broken_test.go": "package p\nfunc"}, wantErr: "parse broken_test.go:"},
		{name: "empty_repository", wantErr: "no tracked test files"},
		{name: "no_cli_arguments", args: []string{}, wantErr: "usage: subtestnames -root DIR"},
		{name: "missing_root", args: []string{"-root"}, wantErr: "usage: subtestnames -root DIR"},
		{name: "wrong_flag", args: []string{"-dir", "."}, wantErr: "usage: subtestnames -root DIR"},
		{name: "extra_argument", args: []string{"-root", ".", "extra"}, wantErr: "usage: subtestnames -root DIR"},
		{name: "missing_directory", args: []string{"-root", filepath.Join(t.TempDir(), "missing")}, wantErr: "list test files in"},
	}
	runCases(t, cases)
}

// runCases checks each fixture's exact output and expected error substring.
func runCases(t *testing.T, cases []runCase) {
	t.Helper()
	for _, tc := range cases {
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

// assertRun checks the command's error and exact output.
func assertRun(t *testing.T, args []string, wantErr, wantOut string) {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, &out)
	switch {
	case wantErr == "" && err != nil:
		t.Fatalf("run: %v", err)
	case wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr)):
		t.Fatalf("run error = %v, want %q", err, wantErr)
	}
	if got := out.String(); got != wantOut {
		t.Errorf("output = %q, want %q", got, wantOut)
	}
}

// git runs fixture commands without inherited Git variables or user/system configuration.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(entry), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// repo creates tracked and untracked files in an isolated temporary Git repository.
func repo(t *testing.T, tracked, untracked map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	writeFiles(t, dir, tracked)
	if len(tracked) > 0 {
		git(t, dir, "add", "-A")
	}
	writeFiles(t, dir, untracked)
	return dir
}

// writeFiles writes fixture content beneath dir.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// failWriter fails every report write.
type failWriter struct{}

// Write returns an error for every write.
func (failWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

// TestRunWriteErrors verifies report failures propagate for findings and clean trees.
func TestRunWriteErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		source string
	}{
		{name: "finding", source: tableSource("{name: \"a\"},\n{name: \"a\"},")},
		{name: "clean", source: "package p\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := repo(t, map[string]string{"a_test.go": tc.source}, nil)
			err := run(t.Context(), []string{"-root", dir}, failWriter{})
			if err == nil || !strings.Contains(err.Error(), "write report: closed") {
				t.Fatalf("run error = %v, want write report error", err)
			}
		})
	}
}

// TestRunReceiverScopes covers lexical shadowing, closure capture and receiver type boundaries.
func TestRunReceiverScopes(t *testing.T) {
	t.Parallel()
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const calls = "t.Run(\"a\", fn)\nt.Run(\"a\", fn)"
	cases := []runCase{
		{name: "captured_testing_parameter", tracked: map[string]string{"a_test.go": callSource("_ = func() { t.Run(\"a\", fn)\nt.Run(\"a\", fn) }")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "shadowed_callback_parameter", tracked: map[string]string{"a_test.go": callSource("_ = func(t *Scheduler) { " + calls + " }")}, wantOut: pass},
		{name: "shadowed_local_receiver", tracked: map[string]string{"a_test.go": callSource("{ t := scheduler; " + calls + " }")}, wantOut: pass},
		{name: "shadowed_var_receiver", tracked: map[string]string{"a_test.go": callSource("{ var t Scheduler; " + calls + " }")}, wantOut: pass},
		{name: "shadowed_type_receiver", tracked: map[string]string{"a_test.go": callSource("{ type t Scheduler; " + calls + " }")}, wantOut: pass},
		{name: "shadowed_if_receiver", tracked: map[string]string{"a_test.go": callSource("if t := scheduler; ready { " + calls + " }")}, wantOut: pass},
		{name: "shadowed_range_receiver", tracked: map[string]string{"a_test.go": callSource("for _, t := range schedulers { " + calls + " }")}, wantOut: pass},
		{name: "receiver_scope_restored", tracked: map[string]string{"a_test.go": callSource("{ t := scheduler; t.Run(\"job\", fn) }; " + calls)}, wantErr: "1 repeated", wantOut: repeat},
		{name: "receiver_before_shadow", tracked: map[string]string{"a_test.go": callSource("{ t.Run(\"a\", fn)\nt := scheduler; t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "parameter_reassigned", tracked: map[string]string{"a_test.go": callSource("t = u; " + calls)}, wantErr: "1 repeated", wantOut: repeat},
		{name: "parameter_short_redeclaration", tracked: map[string]string{"a_test.go": callSource("t, ok := u, true; " + calls)}, wantErr: "1 repeated", wantOut: repeat},
		{name: "non_pointer_testing_parameter", tracked: map[string]string{"a_test.go": strings.ReplaceAll(callSource(calls), "t *testing.T", "t testing.T")}, wantOut: pass},
		{name: "testing_f_parameter", tracked: map[string]string{"a_test.go": strings.ReplaceAll(callSource(calls), "t *testing.T", "t *testing.F")}, wantOut: pass},
		{name: "local_testing_variable", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nfunc test() { var t *testing.T; " + calls + " }"}, wantOut: pass},
		{name: "named_testing_result", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nfunc test() (t *testing.T) { " + calls + "; return }"}, wantOut: pass},
		{name: "testing_method_receiver", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nfunc (t *testing.T) test() { " + calls + " }"}, wantOut: pass},
		{name: "dot_testing_import", tracked: map[string]string{"a_test.go": "package p; import . \"testing\"\nfunc test(t *T) { " + calls + " }"}, wantOut: pass},
		{name: "wrong_testing_import_path", tracked: map[string]string{"a_test.go": strings.ReplaceAll(callSource(calls), "import \"testing\"", "import testing \"scheduler\"")}, wantOut: pass},
		{name: "single_run_argument", tracked: map[string]string{"a_test.go": callSource(strings.Repeat("t.Run(\"a\")\n", 2))}, wantOut: pass},
		{name: "three_run_arguments", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn, extra)\nt.Run(\"a\", fn, extra)")}, wantOut: pass},
		{name: "distinct_case_clauses", tracked: map[string]string{"a_test.go": callSource("switch { case c: t.Run(\"a\", fn); default: t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "distinct_comm_clauses", tracked: map[string]string{"a_test.go": callSource("select { case <-ch: t.Run(\"a\", fn); default: t.Run(\"a\", fn) }")}, wantOut: pass},
	}
	runCases(t, cases)
}

// TestRunRangeScopes covers source binding, field selection and nested function boundaries.
func TestRunRangeScopes(t *testing.T) {
	t.Parallel()
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const start = "package p; import \"testing\"\nfunc TestX(t *testing.T) { "
	const table = "[]struct{name, Name string}{\n{name: \"a\", Name: \"x\"},\n{name: \"a\", Name: \"y\"},\n}"
	const loop = "for _, tc := range tests { t.Run(tc.name, fn) }"
	cases := []runCase{
		{name: "ranged_var_table", tracked: map[string]string{"a_test.go": start + "var tests = " + table + "; " + loop + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "ranged_assigned_table", tracked: map[string]string{"a_test.go": start + "var tests []Case; tests = " + table + "; " + loop + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "ranged_file_table", tracked: map[string]string{"a_test.go": rangedSource("package p\nvar tests = "+table, "tests")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "later_nonliteral_assignment", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; tests = other; " + loop + " }"}, wantOut: pass},
		{name: "later_literal_assignment", tracked: map[string]string{"a_test.go": start + "tests := other; tests = " + table + "; " + loop + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "assignment_after_range", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; " + loop + "; tests = other }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "nearest_table_declaration", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; { tests := []Case{{name: \"x\"}, {name: \"y\"}}; " + loop + " } }"}, wantOut: pass},
		{name: "nested_assignment_scope_ends", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; { tests := other; _ = tests }; " + loop + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "nested_if_table_scope", tracked: map[string]string{"a_test.go": start + "if tests := " + table + "; ready { " + loop + " } }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "table_from_other_function", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; }; func Other(t *testing.T) { " + loop + " }"}, wantOut: pass},
		{name: "captured_local_table_out_of_scope", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; _ = func() { " + loop + " } }"}, wantOut: pass},
		{name: "table_parameter_shadows_file", tracked: map[string]string{"a_test.go": "package p; import \"testing\"\nvar tests = " + table + "; func TestX(t *testing.T, tests []Case) { " + loop + " }"}, wantOut: pass},
		{name: "table_alias_out_of_scope", tracked: map[string]string{"a_test.go": start + "original := " + table + "; tests := original; " + loop + " }"}, wantOut: pass},
		{name: "range_assignment_out_of_scope", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; " + strings.ReplaceAll(loop, ":=", "=") + " }"}, wantOut: pass},
		{name: "range_without_value", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for tc := range tests { t.Run(tc.name, fn) } }"}, wantOut: pass},
		{name: "range_named_key", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; " + strings.ReplaceAll(loop, "_, tc", "i, tc") + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "range_selects_distinct_Name", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; " + strings.ReplaceAll(loop, "tc.name", "tc.Name") + " }"}, wantOut: pass},
		{name: "range_nested_statement", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for _, tc := range tests { if ready { t.Run(tc.name, fn) } } }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "range_unrelated_closure", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for _, tc := range tests { _ = func() { t.Run(tc.name, fn) } } }"}, wantOut: pass},
		{name: "range_run_callback", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for _, tc := range tests { t.Run(\"outer\", func(t *testing.T) { t.Run(tc.name, fn) }) } }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "range_parenthesized_run_callback", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for _, tc := range tests { t.Run(\"outer\", ((func(t *testing.T) { t.Run(tc.name, fn) }))) } }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "range_scheduler_callback", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for _, tc := range tests { scheduler.Run(\"outer\", func() { t.Run(tc.name, fn) }) } }"}, wantOut: pass},
		{name: "range_shadowed_value", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for _, tc := range tests { tc := other; t.Run(tc.name, fn) } }"}, wantOut: pass},
		{name: "range_shadowed_receiver", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; for _, tc := range tests { t := scheduler; t.Run(tc.name, fn) } }"}, wantOut: pass},
		{name: "table_used_twice_reports_once", tracked: map[string]string{"a_test.go": start + "tests := " + table + "; " + loop + "; " + loop + " }"}, wantErr: "1 repeated", wantOut: repeat},
	}
	runCases(t, cases)
}

// TestRunHelperTables covers one-level helper returns and function resolution boundaries.
func TestRunHelperTables(t *testing.T) {
	t.Parallel()
	const pass = "subtestnames: 1 test file(s) without repeated names\n"
	const repeat = "a_test.go:4: subtest name \"a\" repeats line 3\n"
	const start = "package p; import \"testing\"; type Case struct{name string}\n"
	const table = "[]Case{\n{name: \"a\"},\n{name: \"a\"},\n}"
	const helper = "func helper() []Case { return " + table + " }\n"
	const test = "func TestX(t *testing.T) { "
	const loop = "for _, tc := range cases { t.Run(tc.name, fn) }"
	const direct = "for _, tc := range helper() { t.Run(tc.name, fn) }"
	cases := []runCase{
		{name: "helper_returned_table", tracked: map[string]string{"a_test.go": start + helper + test + "cases := helper(); " + loop + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "helper_ranged_directly", tracked: map[string]string{"a_test.go": start + helper + test + direct + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "helper_with_arguments", tracked: map[string]string{"a_test.go": start + "func helper(key string) []Case { return " + table + " }\n" + test + "cases := helper(key); " + loop + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "helper_returns_identifier", tracked: map[string]string{"a_test.go": start + "func helper() []Case { tests := " + table + "; return tests }\n" + test + direct + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "helper_returns_assigned_identifier", tracked: map[string]string{"a_test.go": start + "func helper() []Case { var tests []Case; tests = " + table + "; return tests }\n" + test + direct + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "helper_not_ranged_into_run", tracked: map[string]string{"a_test.go": start + helper + test + "cases := helper(); for _, tc := range cases { _ = tc.name } }"}, wantOut: pass},
		{name: "method_helper_out_of_scope", tracked: map[string]string{"a_test.go": start + "type maker struct{}; " + strings.Replace(helper, "func helper", "func (m maker) helper", 1) + test + "cases := maker{}.helper(); " + loop + " }"}, wantOut: pass},
		{name: "helper_shadowed_by_function_value", tracked: map[string]string{"a_test.go": start + helper + test + "helper := other; " + direct + " }"}, wantOut: pass},
		{name: "helper_function_value_alias", tracked: map[string]string{"a_test.go": start + helper + test + "f := helper; cases := f(); " + loop + " }"}, wantOut: pass},
		{name: "helper_declared_in_other_file", tracked: map[string]string{"a_test.go": start + helper, "b_test.go": "package p; import \"testing\"\n" + test + direct + " }"}, wantOut: "subtestnames: 2 test file(s) without repeated names\n"},
		{name: "helper_second_level_out_of_scope", tracked: map[string]string{"a_test.go": start + helper + "func outer() []Case { return helper() }\n" + test + "cases := outer(); " + loop + " }"}, wantOut: pass},
		{name: "helper_identifier_call_out_of_scope", tracked: map[string]string{"a_test.go": start + helper + "func outer() []Case { tests := helper(); return tests }\n" + test + "cases := outer(); " + loop + " }"}, wantOut: pass},
		{name: "helper_recursive_call_out_of_scope", tracked: map[string]string{"a_test.go": start + "func helper() []Case { return helper() }\n" + test + direct + " }"}, wantOut: pass},
		{name: "helper_closure_return_out_of_scope", tracked: map[string]string{"a_test.go": start + "func helper() []Case { _ = func() []Case { return " + table + " }; return nil }\n" + test + direct + " }"}, wantOut: pass},
		{name: "helper_returned_identifier_reassigned", tracked: map[string]string{"a_test.go": start + "func helper() []Case { tests := " + table + "; tests = other; return tests }\n" + test + direct + " }"}, wantOut: pass},
		{name: "helper_multiple_returns", tracked: map[string]string{"a_test.go": start + "func helper() []Case { if ready { return " + table + " }; return " + table + " }\n" + test + direct + " }"}, wantErr: "2 repeated", wantOut: repeat + "a_test.go:7: subtest name \"a\" repeats line 6\n"},
		{name: "helper_used_twice_reports_once", tracked: map[string]string{"a_test.go": start + helper + test + direct + "; " + direct + " }"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "helper_declared_after_caller", tracked: map[string]string{"a_test.go": start + test + direct + " }; " + helper}, wantErr: "1 repeated", wantOut: repeat},
		{name: "method_not_resolved_as_function", tracked: map[string]string{"a_test.go": start + "type maker struct{}; " + strings.Replace(helper, "func helper", "func (m maker) helper", 1) + test + direct + " }"}, wantOut: pass},
		{name: "helper_qualified_call_out_of_scope", tracked: map[string]string{"a_test.go": start + helper + test + "cases := pkg.helper(); " + loop + " }"}, wantOut: pass},
		{name: "helper_shadowed_by_parameter", tracked: map[string]string{"a_test.go": start + helper + "func TestX(t *testing.T, helper func() []Case) { " + direct + " }"}, wantOut: pass},
		{name: "helper_distinct_names", tracked: map[string]string{"a_test.go": start + strings.Replace(helper, "{name: \"a\"}", "{name: \"b\"}", 1) + test + direct + " }"}, wantOut: pass},
	}
	runCases(t, cases)
}
