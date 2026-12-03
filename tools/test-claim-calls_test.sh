#!/usr/bin/env bash
# Why: planted fixtures check that Go calls satisfy claims and literal or comment text cannot.
set -euo pipefail

if [ "${BASH_VERSINFO[0]}" -lt 4 ]; then
  echo "test-claim-calls_test.sh: needs bash >= 4 (mapfile in testlib.sh); macOS: install a current bash" >&2
  exit 2
fi

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CHECKER="${1-$HERE/test-claim-calls.sh}"
if (( $# > 1 )) || [[ "$CHECKER" != /* ]]; then
  printf 'usage: %s [absolute-checker-path]\n' "$0" >&2
  exit 2
fi

# Why: the fixture repositories and their checker must ignore Git state inherited from the caller.
unset "${!GIT_@}"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
# shellcheck source=tools/testlib.sh
. "$HERE/testlib.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# Why: create a fixture repository and stage the test source read from stdin.
track_fixture() {
  local name="$1" file="$2"
  git -C "$WORK" init -q "$name"
  cat > "$WORK/$name/$file"
  git -C "$WORK/$name" add -- "$file"
}

SUT=(bash "$CHECKER")

# Why: one build serves every fixture; the build_path and go_failure cases below clear it to cover the checker's own build.
(cd "$HERE/go" && go build -o "$WORK/testclaimcalls" ./testclaimcalls)
export TESTCLAIMCALLS_BIN="$WORK/testclaimcalls"

track_fixture planted planted_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	carriesKey(nil)
}
GO
expect_status planted 1 'planted_test.go:3: comment claims redactError( but the function never calls redactError(' "${SUT[@]}" "$WORK/planted"

track_fixture fixed fixed_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	c.redactError(nil)
}
GO
expect_pass fixed "${SUT[@]}" "$WORK/fixed"

track_fixture body body_test.go <<'GO'
package example

func TestRedact(t *testing.T) {
	// Check that redactError(nil) returns nil.
	t.Run("nil", func(t *testing.T) {
		carriesKey(nil)
	})
}
GO
expect_status body 1 'body_test.go:4: comment claims redactError(' "${SUT[@]}" "$WORK/body"

track_fixture qualified_mismatch qualified_mismatch_test.go <<'GO'
package example

// TestMatch verifies that errors.Is(err, target) finds the wrapped error.
func TestMatch(t *testing.T) {
	Is(err, target)
}
GO
expect_status qualified_mismatch 1 'qualified_mismatch_test.go:3: comment claims errors.Is( but the function never calls errors.Is(' "${SUT[@]}" "$WORK/qualified_mismatch"

track_fixture qualified_match qualified_match_test.go <<'GO'
package example

// TestMatch verifies that errors.Is(err, target) finds the wrapped error.
func TestMatch(t *testing.T) {
	errors.Is(err, target)
	// Check that outer.errors.Is(err, target) finds the wrapped error.
	root.outer.errors.Is(err, target)
}
GO
expect_pass qualified_match "${SUT[@]}" "$WORK/qualified_match"

track_fixture qualified_chain_mismatch qualified_chain_mismatch_test.go <<'GO'
package example

// TestMatch verifies outer.errors.Is(err, target).
func TestMatch(t *testing.T) { other.errors.Is(err, target) }
GO
expect_status qualified_chain_mismatch 1 'qualified_chain_mismatch_test.go:3: comment claims outer.errors.Is(' "${SUT[@]}" "$WORK/qualified_chain_mismatch"

track_fixture qualified_dot_boundary qualified_dot_boundary_test.go <<'GO'
package example

// TestMatch verifies outer.errors.Is(err, target).
func TestMatch(t *testing.T) { xouter.errors.Is(err, target) }
GO
expect_status qualified_dot_boundary 1 'qualified_dot_boundary_test.go:3: comment claims outer.errors.Is(' "${SUT[@]}" "$WORK/qualified_dot_boundary"

track_fixture qualified_longer_claim qualified_longer_claim_test.go <<'GO'
package example

// TestMatch verifies a.outer.errors.Is(err, target).
func TestMatch(t *testing.T) { outer.errors.Is(err, target) }
GO
expect_status qualified_longer_claim 1 'qualified_longer_claim_test.go:3: comment claims a.outer.errors.Is(' "${SUT[@]}" "$WORK/qualified_longer_claim"

track_fixture type_args type_args_test.go <<'GO'
package example

// TestPick checks pick(0).
func TestPick(t *testing.T) { pick[int](0) }

// TestNested checks pick(nil).
func TestNested(t *testing.T) { pick[map[string]int](nil) }
GO
expect_pass type_args "${SUT[@]}" "$WORK/type_args"

track_fixture spaced_call spaced_call_test.go <<'GO'
package example

// TestHelper checks helper().
func TestHelper(t *testing.T) { helper /* note */ () }
GO
expect_pass spaced_call "${SUT[@]}" "$WORK/spaced_call"

track_fixture generic_missing generic_missing_test.go <<'GO'
package p

func TestMissing(t *testing.T) {
  // checks Map[int](
  Map[string](x)
  Map(x)
}
GO
expect_status generic_missing 1 'generic_missing_test.go:4: comment claims Map[int](' "${SUT[@]}" "$WORK/generic_missing"

track_fixture generic_satisfied generic_satisfied_test.go <<'GO'
package p

func TestSatisfied(t *testing.T) {
  // verifies pkg.Map[string, int](
  // checks that Map[string,int](
  pkg.Map[string,int](x)
}
GO
expect_pass generic_satisfied "${SUT[@]}" "$WORK/generic_satisfied"

track_fixture generic_nested generic_nested_test.go <<'GO'
package p

func TestNested(t *testing.T) {
  // ensures Wrap[map[string][]Box[Inner[int]], pkg.T](
  // tests Box[Inner[int]](
  a.Wrap [ map[string][]Box[Inner[int]] , pkg.T ] (v)
  Box[ Inner[int] ](v)
}
GO
expect_pass generic_nested "${SUT[@]}" "$WORK/generic_nested"

track_fixture generic_masked generic_masked_test.go <<'GO'
package p

func TestMasked(t *testing.T) {
  // checks Do[int](
  // checks Run[pkg.T, []int](
  Do[int] /* sep */ (x)
  Run /* a */ [pkg.T, []int] /* b */ (x)
}
GO
expect_pass generic_masked "${SUT[@]}" "$WORK/generic_masked"

track_fixture generic_decoy generic_decoy_test.go <<'GO'
package p

func TestDecoy(t *testing.T) {
  // checks Foo[int](
  s := `Foo[int](x)`
  // Foo[int](x)
  /* Foo[int](x) */
  Foo[string](x)
  foo[int](x)
  Foo(x)
}
GO
expect_status generic_decoy 1 'generic_decoy_test.go:4: comment claims Foo[int](' "${SUT[@]}" "$WORK/generic_decoy"

track_fixture generic_case generic_case_test.go <<'GO'
package p

func TestCase(t *testing.T) {
  // checks Pkg.Map[Int](
  pkg.Map[Int](x)
  Pkg.Map[int](x)
}
GO
expect_status generic_case 1 'generic_case_test.go:4: comment claims Pkg.Map[Int](' "${SUT[@]}" "$WORK/generic_case"

track_fixture index_review_indexed_function_value_call_in_index index_review_indexed_function_value_call_in_index_test.go <<'GO'
package p

// checks pick(x)
func run(x, y int) {
	handlers[pick(x)](y)
}
GO
expect_pass index_review_indexed_function_value_call_in_index "${SUT[@]}" "$WORK/index_review_indexed_function_value_call_in_index"

track_fixture index_review_indexed_function_value_missing_claim index_review_indexed_function_value_missing_claim_test.go <<'GO'
package p

// checks missing(x)
func run(x, y int) {
	handlers[pick(x)](y)
}
GO
expect_status index_review_indexed_function_value_missing_claim 1 'comment claims missing( but the function never calls missing(' "${SUT[@]}" "$WORK/index_review_indexed_function_value_missing_claim"

track_fixture index_review_indexed_function_value_nested_argument_call index_review_indexed_function_value_nested_argument_call_test.go <<'GO'
package p

// checks inner(y)
func run(x, y int) {
	handlers[pick(x)](outer(inner(y)))
}
GO
expect_pass index_review_indexed_function_value_nested_argument_call "${SUT[@]}" "$WORK/index_review_indexed_function_value_nested_argument_call"

track_fixture index_review_generic_qualified_claim_retained index_review_generic_qualified_claim_retained_test.go <<'GO'
package p

// checks Map[int](x)
func run(x int) {
	Map[int](x)
}
GO
expect_pass index_review_generic_qualified_claim_retained "${SUT[@]}" "$WORK/index_review_generic_qualified_claim_retained"

track_fixture member_review_type_literal_method_is_not_call member_review_type_literal_method_is_not_call_test.go <<'GO'
package sample

func run() {
	// checks Method()
	Lookup[interface{ Method() }](nil)
}
GO
expect_status member_review_type_literal_method_is_not_call 1 'comment claims Method( but the function never calls Method(' "${SUT[@]}" "$WORK/member_review_type_literal_method_is_not_call"

track_fixture member_review_nested_anonymous_type_method_is_not_call member_review_nested_anonymous_type_method_is_not_call_test.go <<'GO'
package sample

func run() {
	// checks Method()
	Lookup[struct{ F interface{ Method() } }](nil)
}
GO
expect_status member_review_nested_anonymous_type_method_is_not_call 1 'comment claims Method( but the function never calls Method(' "${SUT[@]}" "$WORK/member_review_nested_anonymous_type_method_is_not_call"

track_fixture member_review_real_call_after_type_literal_same_line member_review_real_call_after_type_literal_same_line_test.go <<'GO'
package sample

func run() {
	// checks Method()
	Lookup[interface{ Method() }](nil); Method()
}
GO
expect_pass member_review_real_call_after_type_literal_same_line "${SUT[@]}" "$WORK/member_review_real_call_after_type_literal_same_line"

track_fixture member_review_indexed_function_value_call member_review_indexed_function_value_call_test.go <<'GO'
package sample

func run() {
	// checks pick()
	handlers[pick(x)](y)
}
GO
expect_pass member_review_indexed_function_value_call "${SUT[@]}" "$WORK/member_review_indexed_function_value_call"

track_fixture member_review_nested_indexed_call member_review_nested_indexed_call_test.go <<'GO'
package sample

func run() {
	// checks inner()
	handlers[other[inner(x)](z)](y)
}
GO
expect_pass member_review_nested_indexed_call "${SUT[@]}" "$WORK/member_review_nested_indexed_call"

track_fixture context_review_uncalled_generic_instantiation_with_anonymous_interface context_review_uncalled_generic_instantiation_with_anonymous_interface_test.go <<'GO'
package sample

// TestLookup verifies that Method() runs.
func TestLookup(t *testing.T) {
	f := Lookup[interface{ Method() }]
	_ = f
}
GO
expect_status context_review_uncalled_generic_instantiation_with_anonymous_interface 1 'comment claims Method( but the function never calls Method(' "${SUT[@]}" "$WORK/context_review_uncalled_generic_instantiation_with_anonymous_interface"

track_fixture context_review_type_assertion_to_anonymous_interface_is_not_a_call context_review_type_assertion_to_anonymous_interface_is_not_a_call_test.go <<'GO'
package sample

// TestShape checks that Close() is invoked.
func TestShape(t *testing.T) {
	var v any
	if _, ok := v.(interface{ Close() }); !ok {
		t.Fatal("missing")
	}
}
GO
expect_status context_review_type_assertion_to_anonymous_interface_is_not_a_call 1 'comment claims Close( but the function never calls Close(' "${SUT[@]}" "$WORK/context_review_type_assertion_to_anonymous_interface_is_not_a_call"

track_fixture context_review_function_literal_parameter_anonymous_interface context_review_function_literal_parameter_anonymous_interface_test.go <<'GO'
package sample

// TestVisit verifies that Stop() runs.
func TestVisit(t *testing.T) {
	visit := func(s interface{ Stop() }) {}
	_ = visit
}
GO
expect_status context_review_function_literal_parameter_anonymous_interface 1 'comment claims Stop( but the function never calls Stop(' "${SUT[@]}" "$WORK/context_review_function_literal_parameter_anonymous_interface"

track_fixture context_review_generic_call_with_matching_anonymous_interface_argument context_review_generic_call_with_matching_anonymous_interface_argument_test.go <<'GO'
package sample

// TestLookup checks that Lookup[interface{ Method() }]( resolves.
func TestLookup(t *testing.T) {
	_ = Lookup[interface{ Method() }](x)
}
GO
expect_pass context_review_generic_call_with_matching_anonymous_interface_argument "${SUT[@]}" "$WORK/context_review_generic_call_with_matching_anonymous_interface_argument"

track_fixture context_review_generic_call_with_competing_anonymous_interface_argument context_review_generic_call_with_competing_anonymous_interface_argument_test.go <<'GO'
package sample

// TestLookup checks that Lookup[interface{ Method() }]( resolves.
func TestLookup(t *testing.T) {
	_ = Lookup[interface{ Other() }](x)
}
GO
expect_status context_review_generic_call_with_competing_anonymous_interface_argument 1 'comment claims Lookup[interface{Method()}]( but the function never calls Lookup[interface{Method()}](' "${SUT[@]}" "$WORK/context_review_generic_call_with_competing_anonymous_interface_argument"

track_fixture indexed_local_base indexed_local_base_test.go <<'GO'
package sample

// TestDispatch checks handlers(1).
func TestDispatch(t *testing.T, handlers map[string]func(int)) {
	handlers["a"](1)
}
GO
expect_status indexed_local_base 1 'indexed_local_base_test.go:3: comment claims handlers( but the function never calls handlers(' "${SUT[@]}" "$WORK/indexed_local_base"

track_fixture indexed_local_index indexed_local_index_test.go <<'GO'
package sample

// TestDispatch checks handlers(x).
func TestDispatch(t *testing.T) {
	for i := range 3 {
		handlers[i](x)
	}
}
GO
expect_status indexed_local_index 1 'indexed_local_index_test.go:3: comment claims handlers(' "${SUT[@]}" "$WORK/indexed_local_index"

track_fixture indexed_literal_index indexed_literal_index_test.go <<'GO'
package sample

// TestDispatch checks handlers(x).
func TestDispatch(t *testing.T) {
	handlers[0](x)
}
GO
expect_status indexed_literal_index 1 'indexed_literal_index_test.go:3: comment claims handlers(' "${SUT[@]}" "$WORK/indexed_literal_index"

track_fixture indexed_field_index indexed_field_index_test.go <<'GO'
package sample

// TestDispatch checks handlers(1).
func TestDispatch(t *testing.T) {
	check := func(s state) { handlers[s.mode](1) }
	check(state{})
}
GO
expect_status indexed_field_index 1 'indexed_field_index_test.go:3: comment claims handlers(' "${SUT[@]}" "$WORK/indexed_field_index"

track_fixture indexed_exact_claim indexed_exact_claim_test.go <<'GO'
package sample

// TestDispatch checks handlers[i](x) and checks handlers[0](x).
func TestDispatch(t *testing.T) {
	for i := range 3 {
		handlers[i](x)
	}
	handlers[0](x)
}
GO
expect_pass indexed_exact_claim "${SUT[@]}" "$WORK/indexed_exact_claim"

track_fixture generic_type_param generic_type_param_test.go <<'GO'
package sample

// run checks Map[T](x), checks Map(x), checks pkg.Lookup[pkg.Type](x) and checks Pair[K, V](x).
func run[T any, K comparable, V any](x T) {
	Map[T](x)
	pkg.Lookup[pkg.Type](x)
	Pair[K, V](x)
}
GO
expect_pass generic_type_param "${SUT[@]}" "$WORK/generic_type_param"

track_fixture multiline_type_literal_method multiline_type_literal_method_test.go <<'GO'
package sample

func run() {
	// checks Method()
	Lookup[interface {
		Method()
	}](nil)
}
GO
expect_status multiline_type_literal_method 1 'multiline_type_literal_method_test.go:4: comment claims Method( but the function never calls Method(' "${SUT[@]}" "$WORK/multiline_type_literal_method"

track_fixture multiline_calls multiline_calls_test.go <<'GO'
package sample

// TestMulti checks Map[int, string](x) and checks errors.Is(err, target).
func TestMulti(t *testing.T) {
	Map[
		int,
		string,
	](x)
	errors.
		Is(err, target)
}
GO
expect_pass multiline_calls "${SUT[@]}" "$WORK/multiline_calls"

track_fixture context_review_indexed_handler_call_keeps_inner_call context_review_indexed_handler_call_keeps_inner_call_test.go <<'GO'
package sample

// TestDispatch ensures pick( chooses the handler.
func TestDispatch(t *testing.T) {
	handlers[pick(x)](y)
}
GO
expect_pass context_review_indexed_handler_call_keeps_inner_call "${SUT[@]}" "$WORK/context_review_indexed_handler_call_keeps_inner_call"

track_fixture context_review_struct_composite_value_call_after_type_literal context_review_struct_composite_value_call_after_type_literal_test.go <<'GO'
package sample

// TestBuild tests that Build( feeds the struct.
func TestBuild(t *testing.T) {
	_ = struct{ Name string }{Name: Build()}
}
GO
expect_pass context_review_struct_composite_value_call_after_type_literal "${SUT[@]}" "$WORK/context_review_struct_composite_value_call_after_type_literal"

track_fixture scope_callback_param_after_call scope_callback_param_after_call_test.go <<'GO'
package sample

// run checks Map(0).
func run() {
	Map[int](0)
	_ = func(Map []func(int)) { Map[0](1) }
}
GO
expect_pass scope_callback_param_after_call "${SUT[@]}" "$WORK/scope_callback_param_after_call"

track_fixture scope_define_after_call scope_define_after_call_test.go <<'GO'
package sample

// run checks Map(0).
func run() {
	Map[int](0)
	Map := []func(int){}
	Map[k](1)
}
GO
expect_pass scope_define_after_call "${SUT[@]}" "$WORK/scope_define_after_call"

track_fixture scope_callback_param_inside scope_callback_param_inside_test.go <<'GO'
package sample

// run checks Map(1).
func run() {
	_ = func(Map []func(int)) { Map[k](1) }
}
GO
expect_status scope_callback_param_inside 1 'scope_callback_param_inside_test.go:3: comment claims Map( but the function never calls Map(' "${SUT[@]}" "$WORK/scope_callback_param_inside"

track_fixture scope_define_local_indexed scope_define_local_indexed_test.go <<'GO'
package sample

// run checks handlers(1).
func run() {
	handlers := map[string]func(int){}
	handlers[kind](1)
}
GO
expect_status scope_define_local_indexed 1 'scope_define_local_indexed_test.go:3: comment claims handlers( but the function never calls handlers(' "${SUT[@]}" "$WORK/scope_define_local_indexed"

track_fixture scope_var_local_indexed scope_var_local_indexed_test.go <<'GO'
package sample

// run checks table(1).
func run() {
	if ok {
		var table []func(int)
		table[pos](1)
	}
}
GO
expect_status scope_var_local_indexed 1 'scope_var_local_indexed_test.go:3: comment claims table( but the function never calls table(' "${SUT[@]}" "$WORK/scope_var_local_indexed"

track_fixture multiline_struct_type_arg multiline_struct_type_arg_test.go <<'GO'
package sample

// run checks Map[struct{a int; b int}](0).
func run() {
	Map[struct {
		a int
		b int
	}](0)
}
GO
expect_pass multiline_struct_type_arg "${SUT[@]}" "$WORK/multiline_struct_type_arg"

track_fixture paren_index_base paren_index_base_test.go <<'GO'
package sample

// run checks Map[int](0) and checks Pair[int, string](0).
func run() {
	(Map)[int](0)
	(Pair)[int, string](0)
}
GO
expect_pass paren_index_base "${SUT[@]}" "$WORK/paren_index_base"

track_fixture scope_block_end scope_block_end_test.go <<'GO'
package sample

// run checks Map(0).
func run() {
	{
		Map := f()
		_ = Map
	}
	Map[int](0)
}
GO
expect_pass scope_block_end "${SUT[@]}" "$WORK/scope_block_end"

track_fixture scope_if_init_end scope_if_init_end_test.go <<'GO'
package sample

// run checks Map(0).
func run() {
	if Map := f(); Map != nil {
	}
	Map[int](0)
}
GO
expect_pass scope_if_init_end "${SUT[@]}" "$WORK/scope_if_init_end"

track_fixture scope_range_end scope_range_end_test.go <<'GO'
package sample

// run checks Map(0).
func run(xs []int) {
	for _, Map := range xs {
		_ = Map
	}
	Map[int](0)
}
GO
expect_pass scope_range_end "${SUT[@]}" "$WORK/scope_range_end"

track_fixture scope_self_reference scope_self_reference_test.go <<'GO'
package sample

// run checks Map(0).
func run() {
	Map := Map[int](0)
	_ = Map
}
GO
expect_pass scope_self_reference "${SUT[@]}" "$WORK/scope_self_reference"

track_fixture scope_type_switch_end scope_type_switch_end_test.go <<'GO'
package sample

// run checks Map(0).
func run(v any) {
	switch Map := v.(type) {
	case int:
		_ = Map
	}
	Map[int](0)
}
GO
expect_pass scope_type_switch_end "${SUT[@]}" "$WORK/scope_type_switch_end"

track_fixture scope_type_switch_indexed scope_type_switch_indexed_test.go <<'GO'
package sample

// run checks handlers(1).
func run(v any) {
	switch handlers := v.(type) {
	case map[string]func(int):
		handlers[kind](1)
	}
}
GO
expect_status scope_type_switch_indexed 1 'scope_type_switch_indexed_test.go:3: comment claims handlers( but the function never calls handlers(' "${SUT[@]}" "$WORK/scope_type_switch_indexed"

track_fixture scope_select_indexed scope_select_indexed_test.go <<'GO'
package sample

// run checks handlers(1).
func run(ch chan map[string]func(int)) {
	select {
	case handlers := <-ch:
		handlers[kind](1)
	}
}
GO
expect_status scope_select_indexed 1 'scope_select_indexed_test.go:3: comment claims handlers( but the function never calls handlers(' "${SUT[@]}" "$WORK/scope_select_indexed"

track_fixture scope_if_else_indexed scope_if_else_indexed_test.go <<'GO'
package sample

// run checks handlers(1).
func run() {
	if handlers := f(); handlers == nil {
	} else {
		handlers[kind](1)
	}
}
GO
expect_status scope_if_else_indexed 1 'scope_if_else_indexed_test.go:3: comment claims handlers( but the function never calls handlers(' "${SUT[@]}" "$WORK/scope_if_else_indexed"

track_fixture type_arg_func_param_boundary type_arg_func_param_boundary_test.go <<'GO'
package sample

// run checks Map[func(a int)](0).
func run() {
	Map[func(aint)](0)
}
GO
expect_status type_arg_func_param_boundary 1 'type_arg_func_param_boundary_test.go:3: comment claims Map[func(a int)]( but the function never calls Map[func(a int)](' "${SUT[@]}" "$WORK/type_arg_func_param_boundary"

track_fixture type_arg_field_boundary type_arg_field_boundary_test.go <<'GO'
package sample

// run checks Map[struct{a; b}](0).
func run() {
	Map[struct{ ab }](0)
}
GO
expect_status type_arg_field_boundary 1 'type_arg_field_boundary_test.go:3: comment claims Map[struct{a;b}]( but the function never calls Map[struct{a;b}](' "${SUT[@]}" "$WORK/type_arg_field_boundary"

track_fixture paren_literal_index paren_literal_index_test.go <<'GO'
package sample

// run checks handlers(1).
func run() {
	handlers[(0)](1)
}
GO
expect_status paren_literal_index 1 'paren_literal_index_test.go:3: comment claims handlers( but the function never calls handlers(' "${SUT[@]}" "$WORK/paren_literal_index"

track_fixture paren_type_arg paren_type_arg_test.go <<'GO'
package sample

// run checks Map(0) and checks Map[(int)](0).
func run() {
	Map[(int)](0)
}
GO
expect_pass paren_type_arg "${SUT[@]}" "$WORK/paren_type_arg"

track_fixture inner_type_masks_value inner_type_masks_value_test.go <<'GO'
package sample

// run checks F(0) and checks F[T](0).
func run(T int) {
	{
		type T int
		F[T](0)
	}
}
GO
expect_pass inner_type_masks_value "${SUT[@]}" "$WORK/inner_type_masks_value"

track_fixture value_after_inner_type value_after_inner_type_test.go <<'GO'
package sample

// run checks F(0).
func run(T int) {
	{
		type T int
		_ = T(0)
	}
	F[T](0)
}
GO
expect_status value_after_inner_type 1 'value_after_inner_type_test.go:3: comment claims F( but the function never calls F(' "${SUT[@]}" "$WORK/value_after_inner_type"

track_fixture inner_value_masks_type inner_value_masks_type_test.go <<'GO'
package sample

// run checks F(0).
func run() {
	type T int
	{
		T := 1
		F[T](0)
	}
}
GO
expect_status inner_value_masks_type 1 'inner_value_masks_type_test.go:3: comment claims F( but the function never calls F(' "${SUT[@]}" "$WORK/inner_value_masks_type"

track_fixture type_after_use_in_block type_after_use_in_block_test.go <<'GO'
package sample

// run checks F(0).
func run(T int) {
	{
		F[T](0)
		type T int
		_ = T(0)
	}
}
GO
expect_status type_after_use_in_block 1 'type_after_use_in_block_test.go:3: comment claims F( but the function never calls F(' "${SUT[@]}" "$WORK/type_after_use_in_block"

track_fixture case_type_scope_ends case_type_scope_ends_test.go <<'GO'
package sample

// run checks F(0).
func run(T int) {
	switch {
	case true:
		type T int
		_ = T(0)
	}
	F[T](0)
}
GO
expect_status case_type_scope_ends 1 'case_type_scope_ends_test.go:3: comment claims F( but the function never calls F(' "${SUT[@]}" "$WORK/case_type_scope_ends"

track_fixture type_arg_embedded_fields type_arg_embedded_fields_test.go <<'GO'
package sample

// run checks Map[struct{a; b}](0).
func run() {
	Map[struct{ a b }](0)
}
GO
expect_status type_arg_embedded_fields 1 'type_arg_embedded_fields_test.go:3: comment claims Map[struct{a;b}]( but the function never calls Map[struct{a;b}](' "${SUT[@]}" "$WORK/type_arg_embedded_fields"

track_fixture type_arg_named_field type_arg_named_field_test.go <<'GO'
package sample

// run checks Map[struct{a b}](0).
func run() {
	Map[struct {
		a
		b
	}](0)
}
GO
expect_status type_arg_named_field 1 'type_arg_named_field_test.go:3: comment claims Map[struct{a b}]( but the function never calls Map[struct{a b}](' "${SUT[@]}" "$WORK/type_arg_named_field"

track_fixture type_arg_separator_once type_arg_separator_once_test.go <<'GO'
package sample

// run checks Map[struct{a; b c}](0).
func run() {
	Map[struct{ a; b; c }](0)
}
GO
expect_status type_arg_separator_once 1 'type_arg_separator_once_test.go:3: comment claims Map[struct{a;b c}]( but the function never calls Map[struct{a;b c}](' "${SUT[@]}" "$WORK/type_arg_separator_once"

track_fixture type_arg_and_not_boundary type_arg_and_not_boundary_test.go <<'GO'
package sample

// run checks Lookup[[A &^ B]int](0).
func run() {
	Lookup[[A & ^B]int](0)
}
GO
expect_status type_arg_and_not_boundary 1 'type_arg_and_not_boundary_test.go:3: comment claims Lookup[[A&^B]int]( but the function never calls Lookup[[A&^B]int](' "${SUT[@]}" "$WORK/type_arg_and_not_boundary"

track_fixture index_logical_and_boundary index_logical_and_boundary_test.go <<'GO'
package sample

// run checks handlers[a && b](1).
func run() {
	handlers[a & &b](1)
}
GO
expect_status index_logical_and_boundary 1 'index_logical_and_boundary_test.go:3: comment claims handlers[a&&b]( but the function never calls handlers[a&&b](' "${SUT[@]}" "$WORK/index_logical_and_boundary"

track_fixture operator_text_kept operator_text_kept_test.go <<'GO'
package sample

// run checks Lookup[[A &^ B]int](0), checks handlers[a && b](1) and checks Pair[[N - -1]int, string](0).
func run() {
	Lookup[[A&^B]int](0)
	handlers[a&&b](1)
	Pair[[N - - 1]int, string](0)
}
GO
expect_pass operator_text_kept "${SUT[@]}" "$WORK/operator_text_kept"

track_fixture multiline_embedded_fields multiline_embedded_fields_test.go <<'GO'
package sample

// run checks Map[struct{a; b}](0), checks Pair[interface{ M(); N() }](0) and checks Lookup[struct{a int;}](0).
func run() {
	Map[struct {
		a
		b
	}](0)
	Pair[interface {
		M()
		N()
	}](0)
	Lookup[struct{ a int }](0)
}
GO
expect_pass multiline_embedded_fields "${SUT[@]}" "$WORK/multiline_embedded_fields"

track_fixture paren_callee paren_callee_test.go <<'GO'
package sample

// run checks helper() and checks pkg.Map[int](0).
func run() {
	(helper)()
	((pkg.Map[int]))(0)
}
GO
expect_pass paren_callee "${SUT[@]}" "$WORK/paren_callee"

track_fixture selector_local_base selector_local_base_test.go <<'GO'
package sample

// TestDispatch checks handlers(1).
func (s *suite) TestDispatch(t *testing.T) {
	s.handlers[kind](1)
}
GO
expect_status selector_local_base 1 'selector_local_base_test.go:3: comment claims handlers( but the function never calls handlers(' "${SUT[@]}" "$WORK/selector_local_base"

track_fixture selector_package_base selector_package_base_test.go <<'GO'
package sample

// run checks Map(x).
func run(x int) {
	pkg.Map[kind](x)
}
GO
expect_pass selector_package_base "${SUT[@]}" "$WORK/selector_package_base"

track_fixture comment_in_type_args comment_in_type_args_test.go <<'GO'
package sample

// run checks Map[int](0), checks Lookup[map[string]int](0) and checks Pair[int, func(string)](0).
func run() {
	Map[/* explanation */ int](0)
	Lookup[map[ /* key */ string]int](0)
	Pair[int, func( // value
		string)](0)
}
GO
expect_pass comment_in_type_args "${SUT[@]}" "$WORK/comment_in_type_args"

track_fixture literal_text_kept literal_text_kept_test.go <<'GO'
package sample

// run checks handlers["ab"](1).
func run() {
	handlers["a b"](1)
}
GO
expect_status literal_text_kept 1 'literal_text_kept_test.go:3: comment claims handlers["ab"]( but the function never calls handlers["ab"](' "${SUT[@]}" "$WORK/literal_text_kept"

track_fixture declared_name declared_name_test.go <<'GO'
package example

// helper checks helper().
func helper() {}
GO
expect_status declared_name 1 'declared_name_test.go:3: comment claims helper(' "${SUT[@]}" "$WORK/declared_name"

track_fixture declared_name_method declared_name_method_test.go <<'GO'
package example

// helper checks helper().
func (r T) helper() {}
GO
expect_status declared_name_method 1 'declared_name_method_test.go:3: comment claims helper(' "${SUT[@]}" "$WORK/declared_name_method"

track_fixture declared_name_generic declared_name_generic_test.go <<'GO'
package example

// helper checks helper().
func helper[T any]() {}
GO
expect_status declared_name_generic 1 'declared_name_generic_test.go:3: comment claims helper(' "${SUT[@]}" "$WORK/declared_name_generic"

track_fixture nested_block_one_line nested_block_one_line_test.go <<'GO'
package example

func f() { if true {}
	// checks missing()
}
GO
expect_status nested_block_one_line 1 'nested_block_one_line_test.go:4: comment claims missing(' "${SUT[@]}" "$WORK/nested_block_one_line"

track_fixture closing_with_paren closing_with_paren_test.go <<'GO'
package example

func TestFirst(t *testing.T) {
	t.Run("claim", func(t *testing.T) {
		// checks helper()
	})
	t.Run("call", func(t *testing.T) {
		helper()
	}) }

// TestNext checks other().
func TestNext(t *testing.T) { other() }
GO
expect_pass closing_with_paren "${SUT[@]}" "$WORK/closing_with_paren"

track_fixture bodyless bodyless_test.go <<'GO'
package example

// f checks helper().
func f()
func other() { helper() }
GO
expect_status bodyless 1 'bodyless_test.go:3: comment claims helper(' "${SUT[@]}" "$WORK/bodyless"

track_fixture sig_chan_struct_inner sig_chan_struct_inner_test.go <<'GO'
package example

func waitDone(done chan struct{}) {
	// checks missing()
}
GO
expect_status sig_chan_struct_inner 1 'sig_chan_struct_inner_test.go:4: comment claims missing(' "${SUT[@]}" "$WORK/sig_chan_struct_inner"

track_fixture sig_chan_struct sig_chan_struct_test.go <<'GO'
package example

// waitDone checks helper().
func waitDone(done chan struct{}) {
	helper()
}
GO
expect_pass sig_chan_struct "${SUT[@]}" "$WORK/sig_chan_struct"

track_fixture sig_interface_result sig_interface_result_test.go <<'GO'
package example

// mk checks helper().
func mk() interface{ M() } {
	helper()
	return nil
}
GO
expect_pass sig_interface_result "${SUT[@]}" "$WORK/sig_interface_result"

track_fixture sig_type_param sig_type_param_test.go <<'GO'
package example

// pick checks helper().
func pick[T interface{ ~int }](v T) {
	helper()
}

// pickNested checks helper().
func pickNested[T interface
{
	M(struct { V interface{ N() } })
}](v T) {
	helper()
}
GO
expect_pass sig_type_param "${SUT[@]}" "$WORK/sig_type_param"

track_fixture sig_struct_result_one_line sig_struct_result_one_line_test.go <<'GO'
package example

func external() struct{}

// mk checks helper().
func mk() struct{} { helper() }

func externalInline() struct{}; var unrelated = func() {
	// checks missing()
}
GO
expect_pass sig_struct_result_one_line "${SUT[@]}" "$WORK/sig_struct_result_one_line"

track_fixture sig_struct_result_missing sig_struct_result_missing_test.go <<'GO'
package example

// mk checks helper().
func mk() struct{} { other() }
GO
expect_status sig_struct_result_missing 1 'sig_struct_result_missing_test.go:3: comment claims helper(' "${SUT[@]}" "$WORK/sig_struct_result_missing"

track_fixture multi_line_params multi_line_params_test.go <<'GO'
package example

// multi checks helper().
func multi(
	a int,
) {
	helper()
}
GO
expect_pass multi_line_params "${SUT[@]}" "$WORK/multi_line_params"

track_fixture non_ascii non_ascii_test.go <<'GO'
package example

// f checks café().
func f() {}
GO
expect_status non_ascii 1 'non_ascii_test.go:3: comment claims café( but the function never calls café(' "${SUT[@]}" "$WORK/non_ascii"

track_fixture non_ascii_met non_ascii_met_test.go <<'GO'
package example

// f checks café() and verifies Größe.Maß2(x).
func f() {
	café()
	s.Größe.Maß2(x)
}
GO
expect_pass non_ascii_met "${SUT[@]}" "$WORK/non_ascii_met"

track_fixture non_ascii_boundary non_ascii_boundary_test.go <<'GO'
package example

// f «checks café()».
func f() {}
GO
expect_status non_ascii_boundary 1 'non_ascii_boundary_test.go:3: comment claims café(' "${SUT[@]}" "$WORK/non_ascii_boundary"

track_fixture non_ascii_word non_ascii_word_test.go <<'GO'
package example

// f déverifies thé(), which is one word and no claim.
func f() {}
GO
expect_pass non_ascii_word "${SUT[@]}" "$WORK/non_ascii_word"

track_fixture prose prose_test.go <<'GO'
package example

// TestNil checks that a nil error never reports a key.
func TestNil(t *testing.T) {
	carriesKey(nil)
}
GO
expect_pass prose "${SUT[@]}" "$WORK/prose"

track_fixture non_test client.go <<'GO'
package example

// inspect checks that redactError(nil) returns nil.
func inspect() {
	carriesKey(nil)
}
GO
expect_pass non_test "${SUT[@]}" "$WORK/non_test"

track_fixture other_function other_function_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	wrapRedactError(nil)
}

func TestOther(t *testing.T) {
	c.redactError(nil)
}
GO
expect_status other_function 1 'other_function_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/other_function"

track_fixture comment_only comment_only_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	// Call redactError(nil) with a nil error.
	carriesKey(nil)
}
GO
expect_status comment_only 1 'comment_only_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/comment_only"

track_fixture string_message string_message_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	if carriesKey(nil) {
		t.Errorf("redactError(nil) left a key in the error")
	}
}
GO
expect_status string_message 1 'string_message_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/string_message"

track_fixture trailing_comment trailing_comment_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	carriesKey(nil) // Call redactError(nil) with a nil error.
}
GO
expect_status trailing_comment 1 'trailing_comment_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/trailing_comment"

track_fixture raw_string raw_string_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	t.Log(`first line
redactError(nil)
last line`)
}
GO
expect_status raw_string 1 'raw_string_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/raw_string"

track_fixture escaped_string_refusal escaped_string_refusal_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	t.Log("escaped quote: \" redactError(nil)")
}
GO
expect_status escaped_string_refusal 1 'escaped_string_refusal_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/escaped_string_refusal"

track_fixture escaped_rune_refusal escaped_rune_refusal_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	t.Log('\'', "a'", "redactError(nil)")
}
GO
expect_status escaped_rune_refusal 1 'escaped_rune_refusal_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/escaped_rune_refusal"

track_fixture escaped_literals escaped_literals_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	t.Log("// escaped quote: \" still a string", c.redactError(nil))
	t.Log('"', '\'', carriesKey(nil))
	// Check that carriesKey(nil) returns false.
}
GO
expect_pass escaped_literals "${SUT[@]}" "$WORK/escaped_literals"

track_fixture block_comment block_comment_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	carriesKey(nil) /* redactError(nil) */
}
GO
expect_status block_comment 1 'block_comment_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/block_comment"

track_fixture multiline_block_comment multiline_block_comment_test.go <<'GO'
package example

// TestRedact checks that redactError(nil) returns nil.
func TestRedact(t *testing.T) {
	/*
	redactError(nil)
	*/
	carriesKey(nil)
}
GO
expect_status multiline_block_comment 1 'multiline_block_comment_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/multiline_block_comment"

TESTCLAIMCALLS_BIN='' expect_status build_path 1 'planted_test.go:3: comment claims redactError(' "${SUT[@]}" "$WORK/planted"

mkdir "$WORK/go-bin"
cat > "$WORK/go-bin/go" <<'BASH'
#!/usr/bin/env bash
printf 'planted go failure\n' >&2
exit 1
BASH
chmod +x "$WORK/go-bin/go"
PATH="$WORK/go-bin:$PATH" TESTCLAIMCALLS_BIN='' expect_status go_failure 2 'planted go failure' "${SUT[@]}" "$WORK/fixed"

cat > "$WORK/go-bin/testclaimcalls" <<'BASH'
#!/usr/bin/env bash
printf 'planted checker crash\n' >&2
exit 7
BASH
chmod +x "$WORK/go-bin/testclaimcalls"
TESTCLAIMCALLS_BIN="$WORK/go-bin/testclaimcalls" expect_status checker_crash 2 'planted checker crash' "${SUT[@]}" "$WORK/fixed"

track_fixture missing_file missing_file_test.go <<'GO'
package example
GO
rm "$WORK/missing_file/missing_file_test.go"
expect_status missing_file 2 'missing_file_test.go' "${SUT[@]}" "$WORK/missing_file"

expect_status usage 2 'usage:' "${SUT[@]}" "$WORK/fixed" extra

echo 'test-claim-calls: all planted cases pass'
