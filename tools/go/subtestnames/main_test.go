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
	return "package p\nvar cases = []struct{name string}{\n" + rows + "\n}\n"
}

// callSource builds a function whose first statement begins on line 3.
func callSource(statements string) string {
	return "package p\nfunc TestCases(t *T) {\n" + statements + "\n}\n"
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
		{name: "map_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = map[int]Case{\n0: {name: \"a\"},\n1: {name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "indexed_rows", tracked: map[string]string{"a_test.go": tableSource("0: {name: \"a\"},\n1: {name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "array_rows", tracked: map[string]string{"a_test.go": strings.ReplaceAll(tableSource("{name: \"a\"},\n{name: \"a\"},"), "[]struct", "[2]struct")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "elided_nested_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = map[string][]Case{\"x\": {\n{name: \"a\"},\n{name: \"a\"},\n}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "pointer_to_slice_elements", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = map[string]*[]Case{\"x\": {\n{name: \"a\"},\n{name: \"a\"},\n}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "pointer_to_map_elements", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []*map[string]Case{{\n\"x\": {name: \"a\"},\n\"y\": {name: \"a\"},\n}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "nested_slice_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = [][]Case{{\n{name: \"a\"},\n{name: \"a\"},\n}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "deep_mixed_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []map[string][][]Case{{\"x\": {{\n{name: \"a\"},\n{name: \"a\"},\n}}}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "elided_map_identifier_keys", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []map[int]Case{{\nx: {name: \"a\"},\ny: {name: \"a\"},\n}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "explicit_nested_table_once", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = [][]Case{[]Case{\n{name: \"a\"},\n{name: \"a\"},\n}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "separate_elided_tables", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = [][]Case{{{name: \"a\"}}, {{name: \"a\"}}}\n"}, wantOut: pass},
		{name: "struct_row", tracked: map[string]string{"a_test.go": "package p\ntype Item struct{ Name string }; type Case struct{ name string; input, want Item }; var row = Case{name: \"u\", input: Item{Name: \"same\"}, want: Item{Name: \"same\"}}\n"}, wantOut: pass},
		{name: "elided_struct_row", tracked: map[string]string{"a_test.go": "package p\ntype Item struct{ Name string }; var cases = []struct{ name string; input, want Item }{{name: \"u\", input: Item{Name: \"same\"}, want: Item{Name: \"same\"}}}\n"}, wantOut: pass},
		{name: "elided_positional_struct_row", tracked: map[string]string{"a_test.go": "package p\ntype Item struct{ Name string }; type Case struct{ input, want Item }; var cases = []Case{{Item{Name: \"same\"}, Item{Name: \"same\"}}}\n"}, wantOut: pass},
		{name: "elided_row_of_struct_slice", tracked: map[string]string{"a_test.go": "package p\ntype Item struct{ Name string }; type Case struct { name string; items []Item }; var cases = []Case{{name: \"a\", items: []Item{{Name: \"same\"}}}, {name: \"b\", items: []Item{{Name: \"same\"}}}}\n"}, wantOut: pass},
		{name: "pointer_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []*Case{\n&Case{name: \"a\"},\n&Case{name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "indexed_pointer_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []*Case{\n0: &Case{name: \"a\"},\n1: &Case{name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "map_pointer_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = map[string]*Case{\n\"x\": &Case{name: \"a\"},\n\"y\": &Case{name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "elided_pointer_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = map[string][]*Case{\"x\": {\n&Case{name: \"a\"},\n&Case{name: \"a\"},\n}}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "both_name_fields", tracked: map[string]string{"a_test.go": tableSource("{name: \"x\", Name: \"a\"},\n{Name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "computed_first_name_field", tracked: map[string]string{"a_test.go": tableSource("{name: prefix, Name: \"a\"},\n{Name: \"a\"},")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "both_name_fields_repeated", tracked: map[string]string{"a_test.go": tableSource("{Name: \"a\", name: \"x\"},\n{name: \"x\", Name: \"a\"},")}, wantErr: "2 repeated", wantOut: "a_test.go:4: subtest name \"x\" repeats line 3\n" + repeat},
		{name: "separate_tables", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var x = []Case{{name: \"a\"}}\nvar y = []Case{{name: \"a\"}}\n"}, wantOut: pass},
		{name: "distinct_names", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},\n{name: \"b\"},")}, wantOut: pass},
		{name: "single_row", tracked: map[string]string{"a_test.go": tableSource("{name: \"a\"},")}, wantOut: pass},
		{name: "empty_table", tracked: map[string]string{"a_test.go": tableSource("")}, wantOut: pass},
		{name: "positional_fields", tracked: map[string]string{"a_test.go": tableSource("{\"a\"},\n{\"a\"},")}, wantOut: pass},
		{name: "computed_fields", tracked: map[string]string{"a_test.go": tableSource("{name: prefix + \"a\"},\n{name: prefix + \"a\"},")}, wantOut: pass},
		{name: "other_field", tracked: map[string]string{"a_test.go": tableSource("{label: \"a\"},\n{label: \"a\"},")}, wantOut: pass},
		{name: "non_string_fields", tracked: map[string]string{"a_test.go": tableSource("{name: 1},\n{name: 1},")}, wantOut: pass},
		{name: "non_literal_rows", tracked: map[string]string{"a_test.go": tableSource(strings.Repeat("row,", 2))}, wantOut: pass},
		{name: "map_string_keys", tracked: map[string]string{"a_test.go": "package p\nvar x = []map[string]string{{\"name\": \"a\"}, {\"name\": \"a\"}}\n"}, wantOut: pass},
		{name: "pointer_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"\nvar data = []*map[string]string{&map[string]string{name: \"same\"}, &map[string]string{name: \"same\"}}\n"}, wantOut: pass},
		{name: "elided_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"\nvar data = []map[string]string{{name: \"same\"}, {name: \"same\"}}\n"}, wantOut: pass},
		{name: "elided_pointer_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"\nvar data = []*map[string]string{{name: \"same\"}, {name: \"same\"}}\n"}, wantOut: pass},
		{name: "explicit_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"\nvar data = []any{map[string]string{name: \"same\"}, map[string]string{name: \"same\"}}\n"}, wantOut: pass},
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
		{name: "named_map_rows_with_ident_keys", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; type labels map[string]string; var data = []labels{{name: \"same\"}, {name: \"same\"}}\n"}, wantOut: pass},
		{name: "named_struct_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []Case{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_struct_pointer_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []*Case{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "mixed_struct_pointer_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []*Case{\n{name: \"a\"},\n&Case{name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "local_type_declaration", tracked: map[string]string{"a_test.go": "package p\nfunc TestCases(t *T) { type Case struct{ name string }; cases := []Case{\n" + rows + "}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "alias_chain", tracked: map[string]string{"a_test.go": "package p\ntype A = B; type B struct{ name string }; var cases = []A{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "unresolved_row_type", tracked: map[string]string{"a_test.go": "package p\nvar cases = []Case{\n" + rows}, wantOut: pass},
		{name: "qualified_row_type", tracked: map[string]string{"a_test.go": "package p\nvar cases = []other.Case{\n" + rows}, wantOut: pass},
		{name: "generic_row_type", tracked: map[string]string{"a_test.go": "package p\ntype Case[T any] struct{ name string }; var cases = []Case[int]{\n" + rows}, wantOut: pass},
		{name: "generic_multi_argument_row_type", tracked: map[string]string{"a_test.go": "package p\ntype Case[T, U any] struct{ name string }; var cases = []Case[int, string]{\n" + rows}, wantOut: pass},
		{name: "alias_to_generic_row_type", tracked: map[string]string{"a_test.go": "package p\ntype Case[T any] struct{ name string }; type Alias = Case[int]; var cases = []Alias{\n" + rows}, wantOut: pass},
		{name: "parenthesized_pointer_row_type", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = [](*Case){\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "explicit_struct_rows", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; var cases = []any{\nCase{name: \"a\"},\n&Case{name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "explicit_unknown_rows", tracked: map[string]string{"a_test.go": "package p\nvar cases = []any{\nCase{name: \"a\"},\nCase{name: \"a\"},\n}\n"}, wantOut: pass},
		{name: "explicit_named_map_rows", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; type labels map[string]string; var data = []any{labels{name: \"same\"}, labels{name: \"same\"}}\n"}, wantOut: pass},
		{name: "named_slice_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; type Cases []Case; var cases = Cases{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_array_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; type Cases [2]Case; var cases = Cases{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_map_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; type Cases map[int]Case; var cases = Cases{\n0: {name: \"a\"},\n1: {name: \"a\"},\n}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_elided_nested_table", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; type Cases []Case; var cases = []Cases{{\n" + strings.TrimSuffix(rows, "\n") + "}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_explicit_nested_table_once", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }; type Cases []Case; var cases = []Cases{Cases{\n" + strings.TrimSuffix(rows, "\n") + "}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "grouped_type_declarations", tracked: map[string]string{"a_test.go": "package p\ntype ( A = B; B struct{ name string } ); var cases = []A{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "cyclic_row_type", tracked: map[string]string{"a_test.go": "package p\ntype A = B; type B = A; var cases = []A{\n" + rows}, wantOut: pass},
		{name: "cyclic_pointer_row_type", tracked: map[string]string{"a_test.go": "package p\ntype A *A; var cases = []A{\n" + rows}, wantOut: pass},
		{name: "type_resolution_at_limit", tracked: map[string]string{"a_test.go": "package p\ntype Case = " + strings.Repeat("*", 14) + "struct{ name string }; var cases = []Case{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "type_resolution_over_limit", tracked: map[string]string{"a_test.go": "package p\ntype Case = " + strings.Repeat("*", 15) + "struct{ name string }; var cases = []Case{\n" + rows}, wantOut: pass},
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
		{name: "shadowed_local_types", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; func mapRows() { type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}} }; func structRows() { type labels struct{ name string }; _ = labels{} }\n"}, wantOut: pass},
		{name: "local_struct_shadows_top_level_map", tracked: map[string]string{"a_test.go": "package p\ntype labels map[string]string; func rows() { type labels struct{ name string }; _ = []labels{\n" + rows + "}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "local_type_used_before_declaration", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; type labels map[string]string; func rows() { _ = []labels{\n" + rows + "type labels struct{ name string }; _ = labels{} }\n"}, wantOut: pass},
		{name: "nested_map_scope_ends", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; func rows() { type labels struct{ name string }; { type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}} }; _ = []labels{\n" + rows + "}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "sibling_block_types", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; func rows() { { type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}} }; { type labels struct{ name string }; _ = []labels{\n" + rows + "} }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "local_map_does_not_shadow_file", tracked: map[string]string{"a_test.go": "package p\ntype labels struct{ name string }; func rows() { type labels map[string]string; _ = labels{} }; var cases = []labels{\n" + rows}, wantErr: "1 repeated", wantOut: repeat},
		{name: "alias_resolves_at_declaration", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; type labels map[string]string; type alias = labels; func rows() { type labels struct{ name string }; _ = labels{}; _ = []alias{\n" + rows + "}\n"}, wantOut: pass},
		{name: "alias_before_local_declaration", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; type labels map[string]string; func rows() { type alias = labels; type labels struct{ name string }; _ = labels{}; _ = []alias{\n" + rows + "}\n"}, wantOut: pass},
		{name: "alias_chain_reuses_type_name", tracked: map[string]string{"a_test.go": "package p\ntype labels struct{ name string }; type alias = labels; func rows() { type labels alias; _ = []labels{\n" + rows + "}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "named_collection_keeps_element_scope", tracked: map[string]string{"a_test.go": "package p\ntype labels struct{ name string }; type cases []labels; func rows() { type labels map[string]string; _ = labels{}; _ = cases{\n" + rows + "}\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "switch_clause_types", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; func rows(n int) { switch n { case 0: type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}}; default: type labels struct{ name string }; _ = []labels{\n" + rows + "} }\n"}, wantErr: "1 repeated", wantOut: repeat},
		{name: "select_clause_types", tracked: map[string]string{"a_test.go": "package p\nconst name = \"label\"; func rows(ch chan int) { select { case <-ch: type labels map[string]string; _ = []labels{{name: \"same\"}, {name: \"same\"}}; default: type labels struct{ name string }; _ = []labels{\n" + rows + "} }\n"}, wantErr: "1 repeated", wantOut: repeat},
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
		{name: "multiline_literal_receivers", tracked: map[string]string{"a_test.go": callSource("[]*testing.T{t}[0].Run(\"a\", fn)\n[]*testing.T{\n\tt,\n}[0].Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: "a_test.go:6: subtest name \"a\" repeats line 3\n"},
		{name: "same_literal_receivers", tracked: map[string]string{"a_test.go": callSource("[]*testing.T{t}[0].Run(\"a\", fn)\n[]*testing.T{t}[0].Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: repeat},
		{name: "different_blocks", tracked: map[string]string{"a_test.go": callSource("{ t.Run(\"a\", fn) }\n{ t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "nested_block", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\n{ t.Run(\"a\", fn) }")}, wantOut: pass},
		{name: "distinct_call_names", tracked: map[string]string{"a_test.go": callSource("t.Run(\"a\", fn)\nt.Run(\"b\", fn)")}, wantOut: pass},
		{name: "computed_call_names", tracked: map[string]string{"a_test.go": callSource("t.Run(name, fn)\nt.Run(name, fn)")}, wantOut: pass},
		{name: "no_arguments", tracked: map[string]string{"a_test.go": callSource(strings.Repeat("t.Run()\n", 2))}, wantOut: pass},
		{name: "other_method", tracked: map[string]string{"a_test.go": callSource(strings.Repeat("t.Log(\"a\")\n", 2))}, wantOut: pass},
		{name: "free_function", tracked: map[string]string{"a_test.go": callSource("Run(\"a\", fn)\nRun(\"a\", fn)")}, wantOut: pass},
		{name: "non_identifier_receiver", tracked: map[string]string{"a_test.go": callSource("suite.t.Run(\"a\", fn)\nsuite.t.Run(\"a\", fn)")}, wantErr: "1 repeated", wantOut: repeat},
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
		{name: "type_declared_in_other_file", tracked: map[string]string{"a_test.go": "package p\ntype Case struct{ name string }\n", "b_test.go": "package p\nvar cases = []Case{{name: \"a\"}, {name: \"a\"}}\n"}, wantOut: "subtestnames: 2 test file(s) without repeated names\n"},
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
