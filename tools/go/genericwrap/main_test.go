package main

import (
	"context"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/tools/go/internal/gitout"
)

// header is the package clause and imports every case body follows, so a body's func line is line
// 12.
const header = "package p\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/x/arr/v2\"\n\th \"example.com/x/helper\"\n)\n\nvar _ = fmt.Sprint\n\n"

// findingCase is a function body and the findings fileFindings returns for it, each "line:col
// call via line".
type findingCase struct {
	name, body string
	want       []string
}

// TestFileFindings checks which returns pass a generic call's error on unwrapped.
func TestFileFindings(t *testing.T) {
	t.Parallel()
	checkFindings(t, basicFindingCases())
	checkFindings(t, deferAndResultCases())
}

// basicFindingCases returns the direct, assignment, switch and branch cases for TestFileFindings.
func basicFindingCases() []findingCase {
	return []findingCase{
		{"direct generic return", "func F() (*int, error) {\n\treturn arr.GetOne[int]()\n}\n", []string{"13:2 arr.GetOne via 0"}},
		{"two type arguments", "func F() (*int, error) {\n\treturn arr.Pair[int, string]()\n}\n", []string{"13:2 arr.Pair via 0"}},
		{"renamed import", "func F() error {\n\treturn h.Do[int]()\n}\n", []string{"13:2 h.Do via 0"}},
		{"error returned after assignment", "func F() (*int, error) {\n\tv, err := arr.GetOne[int]()\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\treturn v, nil\n}\n", []string{"15:3 arr.GetOne via 13"}},
		{"var declaration", "func F() error {\n\tvar _, err = arr.GetOne[int]()\n\treturn err\n}\n", []string{"14:2 arr.GetOne via 13"}},
		{"function literal", "func F() {\n\t_ = func() error {\n\t\treturn h.Do[int]()\n\t}\n}\n", []string{"14:3 h.Do via 0"}},
		{"wrapped", "func F() (*int, error) {\n\tv, err := arr.GetOne[int]()\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"p: get: %w\", err)\n\t}\n\treturn v, nil\n}\n", nil},
		{"reassigned before return", "func F() error {\n\t_, err := arr.GetOne[int]()\n\terr = h.Plain()\n\treturn err\n}\n", nil},
		{"generic call among several right-hand sides", "func F() error {\n\tv, err := 1, h.Do[int]()\n\t_ = v\n\treturn err\n}\n", []string{"15:2 h.Do via 13"}},
		{"generic call on another right-hand side", "func F() error {\n\tv, err := h.Do[int](), h.Plain()\n\t_ = v\n\treturn err\n}\n", nil},
		{"var declaration with several values", "func F() error {\n\tvar v, err = 1, h.Do[int]()\n\t_ = v\n\treturn err\n}\n", []string{"15:2 h.Do via 13"}},
		{"value before the error of a single call", "func F() error {\n\tv, err := arr.GetOne[int]()\n\t_ = err\n\treturn v\n}\n", nil},
		{"error discarded", "func F() error {\n\tv, _ := arr.GetOne[int]()\n\t_ = v\n\treturn nil\n}\n", nil},
		{"no type arguments", "func F() (*int, error) {\n\treturn arr.GetOne()\n}\n", nil},
		{"same package generic", "func F() (*int, error) {\n\treturn getOne[int]()\n}\n", nil},
		{"local value indexed", "func F(fs []func() error) error {\n\treturn fs[0]()\n}\n", nil},
		{"no error result", "func F() *int {\n\tv, _ := arr.GetOne[int]()\n\treturn v\n}\n", nil},
		{"bare return", "func F() (err error) {\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"14:2 arr.GetOne via 13"}},
		{"bare return with a named value", "func F() (v *int, err error) {\n\tv, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"14:2 arr.GetOne via 13"}},
		{"bare return after a wrap", "func F() (err error) {\n\t_, err = arr.GetOne[int]()\n\tif err != nil {\n\t\terr = fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn\n}\n", nil},
		{"bare return of a literal's own result", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tg := func() (err error) {\n\t\treturn\n\t}\n\t_ = g\n\treturn fmt.Errorf(\"p: %w\", err)\n}\n", nil},
		{"bare return of a blank result", "func F() (_ error) {\n\t_, _ = arr.GetOne[int]()\n\treturn\n}\n", nil},
		{"outer error in literal", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tg := func() error {\n\t\treturn nil\n\t}\n\t_ = g\n\treturn fmt.Errorf(\"p: %w\", err)\n}\n", nil},
		{"shadowed inner declaration", "func F(base error, cond bool) error {\n\terr := fmt.Errorf(\"load: %w\", base)\n\tif cond {\n\t\t_, err := arr.GetOne[int]()\n\t\tif err != nil {\n\t\t\treturn fmt.Errorf(\"load: %w\", err)\n\t\t}\n\t}\n\treturn err\n}\n", nil},
		{"same declaration in a nested block", "func F(c bool) error {\n\tif c {\n\t\t_, err := arr.GetOne[int]()\n\t\treturn err\n\t}\n\treturn nil\n}\n", []string{"15:3 arr.GetOne via 14"}},
		{"conditional overwrite", "func F(c bool) error {\n\t_, err := arr.GetOne[int]()\n\tif c {\n\t\terr = nil\n\t}\n\treturn err\n}\n", []string{"17:2 arr.GetOne via 13"}},
		{"unconditional overwrite", "func F() error {\n\t_, err := arr.GetOne[int]()\n\terr = nil\n\treturn err\n}\n", nil},
		{"nil guard that wraps", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif err != nil {\n\t\terr = fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"nil guard that returns", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif err != nil {\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"guard without overwrite", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif err != nil {\n\t\th.Note(err)\n\t}\n\treturn err\n}\n", []string{"17:2 arr.GetOne via 13"}},
		{"guard in a conditional block", "func F(c bool) error {\n\t_, err := arr.GetOne[int]()\n\tif c {\n\t\tif err != nil {\n\t\t\treturn fmt.Errorf(\"p: %w\", err)\n\t\t}\n\t}\n\treturn err\n}\n", []string{"19:2 arr.GetOne via 13"}},
		{"overwrite in a for body", "func F(c bool) error {\n\t_, err := arr.GetOne[int]()\n\tfor c {\n\t\terr = nil\n\t}\n\treturn err\n}\n", []string{"17:2 arr.GetOne via 13"}},
		{"overwrite in a for post statement", "func F(n int) error {\n\t_, err := arr.GetOne[int]()\n\tfor i := 0; i < n; i, err = i+1, nil {\n\t}\n\treturn err\n}\n", []string{"16:2 arr.GetOne via 13"}},
		{"overwrite in a case clause", "func F(k int) error {\n\t_, err := arr.GetOne[int]()\n\tswitch k {\n\tcase 1:\n\t\terr = nil\n\t}\n\treturn err\n}\n", []string{"18:2 arr.GetOne via 13"}},
		{"overwrite before a return in the same case clause", "func F(k int) error {\n\t_, err := arr.GetOne[int]()\n\tswitch k {\n\tcase 1:\n\t\terr = nil\n\t\treturn err\n\t}\n\treturn nil\n}\n", nil},
		{"nil case of a tagged switch", "func F() error {\n\terr := h.Do[int]()\n\tswitch err {\n\tcase nil:\n\t\treturn err\n\tdefault:\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n}\n", nil},
		{"non-nil case of a tagged switch", "func F() error {\n\terr := h.Do[int]()\n\tswitch err {\n\tcase nil:\n\t\treturn nil\n\tdefault:\n\t\treturn err\n\t}\n}\n", []string{"18:3 h.Do via 13"}},
		{"nil among several case values", "func F(e error) error {\n\terr := h.Do[int]()\n\tswitch err {\n\tcase nil, e:\n\t\treturn err\n\t}\n\treturn nil\n}\n", []string{"16:3 h.Do via 13"}},
		{"nil case of a switch on another variable", "func F(e error) error {\n\terr := h.Do[int]()\n\tswitch e {\n\tcase nil:\n\t\treturn err\n\t}\n\treturn nil\n}\n", []string{"16:3 h.Do via 13"}},
	}
}

// deferAndResultCases returns the defer and result-type cases for TestFileFindings.
func deferAndResultCases() []findingCase {
	return []findingCase{
		{"deferred wrap of the named result", "func F() (err error) {\n\tdefer func() {\n\t\tif err != nil {\n\t\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t\t}\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", nil},
		{"deferred wrap on one path", "func F(c bool) (err error) {\n\tdefer func() {\n\t\tif c {\n\t\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t\t}\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"19:2 arr.GetOne via 18"}},
		{"deferred literal that returns early", "func F(c bool) (err error) {\n\tdefer func() {\n\t\tif c {\n\t\t\treturn\n\t\t}\n\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"20:2 arr.GetOne via 19"}},
		{"defer registered on one path", "func F(c bool) (err error) {\n\tif c {\n\t\tdefer func() {\n\t\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t\t}()\n\t}\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"19:2 arr.GetOne via 18"}},
		{"defer on one path beside one on every path", "func F(c bool) (err error) {\n\tdefer func() {\n\t\th.Note(err)\n\t}()\n\tif c {\n\t\tdefer func() {\n\t\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t\t}()\n\t}\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"22:2 arr.GetOne via 21"}},
		{"return before the defer", "func F(c bool) (err error) {\n\t_, err = arr.GetOne[int]()\n\tif c {\n\t\treturn\n\t}\n\tdefer func() {\n\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t}()\n\treturn\n}\n", []string{"15:3 arr.GetOne via 13"}},
		{"deferred wrap of a returned variable", "func F() (err error) {\n\tdefer func() {\n\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t}()\n\t_, e := arr.GetOne[int]()\n\treturn e\n}\n", nil},
		{"deferred wrap of a direct generic return", "func F() (err error) {\n\tdefer func() {\n\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t}()\n\treturn h.Do[int]()\n}\n", nil},
		{"defer that keeps a direct generic return", "func F() (err error) {\n\tdefer func() {\n\t\th.Note(err)\n\t}()\n\treturn h.Do[int]()\n}\n", []string{"16:2 h.Do via 0"}},
		{"defer that copies a stored error into the result", "func F() (err error) {\n\t_, saved := arr.GetOne[int]()\n\tdefer func() {\n\t\terr = saved\n\t}()\n\treturn nil\n}\n", []string{"17:2 arr.GetOne via 13"}},
		{"deferred literal with arguments", "func F() (err error) {\n\tdefer func(p string) {\n\t\terr = fmt.Errorf(p+\": %w\", err)\n\t}(\"p\")\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"17:2 arr.GetOne via 16"}},
		{"defer without a named result", "func F() error {\n\tvar err error\n\tdefer func() {\n\t\terr = fmt.Errorf(\"p: %w\", err)\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn err\n}\n", []string{"18:2 arr.GetOne via 17"}},
		{"restore on one path after a wrap on every path", "func F(c bool) (err error) {\n\tsaved := h.Do[int]()\n\tif c {\n\t\tdefer func() {\n\t\t\terr = saved\n\t\t}()\n\t}\n\tdefer func() {\n\t\terr = fmt.Errorf(\"p: %w\", err)\n\t}()\n\treturn saved\n}\n", []string{"22:2 h.Do via 13"}},
		{"restore registered after an early return", "func F(c bool) (err error) {\n\tsaved := h.Do[int]()\n\tif c {\n\t\treturn nil\n\t}\n\tdefer func() {\n\t\terr = saved\n\t}()\n\treturn fmt.Errorf(\"p: %w\", saved)\n}\n", []string{"20:2 h.Do via 13"}},
		{"nested defer that restores the result", "func F() (err error) {\n\t_, saved := arr.GetOne[int]()\n\tdefer func() {\n\t\tdefer func() {\n\t\t\terr = saved\n\t\t}()\n\t\terr = fmt.Errorf(\"p: %w\", err)\n\t}()\n\treturn saved\n}\n", []string{"20:2 arr.GetOne via 13"}},
		{"deferred wrap beside a nested defer", "func F() (err error) {\n\tdefer func() {\n\t\tdefer h.Note(err)\n\t\terr = fmt.Errorf(\"p: %w\", err)\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"18:2 arr.GetOne via 17"}},
		{"alias error result", "type E = error\nfunc F() E {\n\treturn h.Do[int]()\n}\n", []string{"14:2 h.Do via 0"}},
		{"named error interface result", "type E interface{ error }\nfunc F() E {\n\treturn h.Do[int]()\n}\n", []string{"14:2 h.Do via 0"}},
		{"imported error type result", "func F() h.Error {\n\treturn h.Do[int]()\n}\n", []string{"13:2 h.Do via 0"}},
		{"concrete error type result", "type T struct{}\nfunc (T) Error() string {\n\treturn \"\"\n}\nfunc F() *T {\n\treturn h.Do[int]()\n}\n", nil},
		{"non-error last result", "func F() (int, string) {\n\treturn 0, h.Name[int]()\n}\n", nil},
		{"wraps registered on exclusive branches", "func F(c bool) (err error) {\n\tif c {\n\t\tdefer func() {\n\t\t\terr = fmt.Errorf(\"p: a: %w\", err)\n\t\t}()\n\t} else {\n\t\tdefer func() {\n\t\t\terr = fmt.Errorf(\"p: b: %w\", err)\n\t\t}()\n\t}\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n", []string{"23:2 arr.GetOne via 22"}},
	}
}

// TestFileFindingsFollowsPaths checks that a return reports each generic call's error that reaches
// it along some path through the function, and none that a nil test, an overwrite or an earlier
// return stops on every path.
func TestFileFindingsFollowsPaths(t *testing.T) {
	t.Parallel()
	checkFindings(t, []findingCase{
		{"guard with an init statement", "func F() (err error) {\n\tif _, err = arr.GetOne[int](); err != nil {\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"guard with an else branch", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif err != nil {\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t} else {\n\t\th.Note(nil)\n\t}\n\treturn err\n}\n", nil},
		{"every reaching source", "func F(c bool) error {\n\terr := h.Do[int]()\n\tif c {\n\t\t_, err = arr.GetOne[int]()\n\t}\n\treturn err\n}\n", []string{"17:2 h.Do via 13", "17:2 arr.GetOne via 15"}},
		{"source in a branch that returns", "func F(c bool) (err error) {\n\tif c {\n\t\t_, err = arr.GetOne[int]()\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"overwrite in the branch of the source", "func F(c bool) (err error) {\n\tif c {\n\t\t_, err = arr.GetOne[int]()\n\t\terr = nil\n\t}\n\treturn err\n}\n", nil},
		{"wrap in the branch of the source", "func F(c bool) (err error) {\n\tif c {\n\t\t_, err = arr.GetOne[int]()\n\t\tif err != nil {\n\t\t\terr = fmt.Errorf(\"p: %w\", err)\n\t\t}\n\t}\n\treturn err\n}\n", nil},
		{"guard that assigns the error to itself", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif err != nil {\n\t\terr = err\n\t}\n\treturn err\n}\n", []string{"17:2 arr.GetOne via 13"}},
		{"copy to another variable", "func F() error {\n\t_, err := arr.GetOne[int]()\n\te := err\n\treturn e\n}\n", []string{"15:2 arr.GetOne via 13"}},
		{"copies around a loop", "func F(c bool) error {\n\t_, err := arr.GetOne[int]()\n\tvar e error\n\tfor c {\n\t\te = err\n\t\tc = e == nil\n\t\terr = e\n\t}\n\treturn err\n}\n", []string{"20:2 arr.GetOne via 13"}},
		{"select receive on one case", "func F(ch chan error) error {\n\t_, err := arr.GetOne[int]()\n\tselect {\n\tcase err = <-ch:\n\tdefault:\n\t}\n\treturn err\n}\n", []string{"18:2 arr.GetOne via 13"}},
		{"guard that panics", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif err != nil {\n\t\tpanic(err)\n\t}\n\treturn err\n}\n", nil},
		{"guard in a switch without a tag", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tswitch {\n\tcase err != nil:\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"return where the error equals nil", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif err == nil {\n\t\treturn err\n\t}\n\treturn fmt.Errorf(\"p: %w\", err)\n}\n", nil},
		{"guard with nil on the left", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif nil != err {\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"loop while the error is set", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tfor err != nil {\n\t\terr = fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"range value overwrite before a return", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tfor _, err = range []error{nil} {\n\t\treturn err\n\t}\n\treturn fmt.Errorf(\"p: %w\", err)\n}\n", nil},
		{"range key overwrite before a return", "func F(ch chan error) error {\n\t_, err := arr.GetOne[int]()\n\tfor err = range ch {\n\t\treturn err\n\t}\n\treturn nil\n}\n", nil},
		{"range overwrite on a path that skips the loop", "func F(xs []error) error {\n\t_, err := arr.GetOne[int]()\n\tfor _, err = range xs {\n\t\th.Note(err)\n\t}\n\treturn err\n}\n", []string{"17:2 arr.GetOne via 13"}},
	})
}

// TestFileFindingsSeesThroughParentheses checks that parentheses around a call, its callee, its
// function, a returned or copied error, an assignment target or a nil test change no finding.
func TestFileFindingsSeesThroughParentheses(t *testing.T) {
	t.Parallel()
	checkFindings(t, []findingCase{
		{"returned error", "func F() error {\n\t_, err := arr.GetOne[int]()\n\treturn (err)\n}\n", []string{"14:2 arr.GetOne via 13"}},
		{"copied error", "func F() error {\n\t_, err := arr.GetOne[int]()\n\te := (err)\n\treturn e\n}\n", []string{"15:2 arr.GetOne via 13"}},
		{"returned call", "func F() error {\n\treturn (h.Do[int]())\n}\n", []string{"13:2 h.Do via 0"}},
		{"callee", "func F() error {\n\treturn (h.Do[int])()\n}\n", []string{"13:2 h.Do via 0"}},
		{"function", "func F() error {\n\treturn (h.Do)[int]()\n}\n", []string{"13:2 h.Do via 0"}},
		{"assigned call", "func F() error {\n\t_, err := (arr.GetOne[int]())\n\treturn err\n}\n", []string{"14:2 arr.GetOne via 13"}},
		{"assignment target", "func F() error {\n\t_, err := arr.GetOne[int]()\n\t(err) = nil\n\treturn err\n}\n", nil},
		{"nil test operands", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif (err) != (nil) {\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
		{"nil test", "func F() error {\n\t_, err := arr.GetOne[int]()\n\tif (err != nil) {\n\t\treturn fmt.Errorf(\"p: %w\", err)\n\t}\n\treturn err\n}\n", nil},
	})
}

// checkFindings runs fileFindings on each case in a parallel subtest and compares its findings, in
// order, with those the case wants.
func checkFindings(t *testing.T, cases []findingCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			found, err := fileFindings("p.go", []byte(header+tc.body), false)
			if err != nil {
				t.Fatal(err)
			}
			if got := describe(found); strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// describe formats each finding as "line:col call via line".
func describe(found []finding) []string {
	got := make([]string, 0, len(found))
	for _, f := range found {
		got = append(got, strings.Join([]string{strconv.Itoa(f.line) + ":" + strconv.Itoa(f.col), f.call, "via", strconv.Itoa(f.via)}, " "))
	}
	return got
}

// changedCase is a function body, a set of changed line numbers and the findings changedFindings
// returns for them.
type changedCase struct {
	name, body string
	lines      []int
	want       []string
}

// TestChangedFindingsMatchStatementLines checks that a finding counts as changed when a line of
// its return, of its store, of a copy, of a governing guard header or of a registered deferred
// literal that uses the named error result changed, and not when only another line of the function
// did.
func TestChangedFindingsMatchStatementLines(t *testing.T) {
	t.Parallel()
	stored := "func F() (*int, error) {\n\tv, cause :=\n\t\tarr.GetOne[int]()\n\terr := cause\n\te := err\n\th.Note(nil)\n\treturn v,\n\t\te\n}\n"
	declared := "func F() (*int, error) {\n\tvar v, cause =\n\t\tarr.GetOne[int]()\n\th.Note(nil)\n\treturn v, cause\n}\n"
	direct := "func F() error {\n\th.Note(nil)\n\treturn h.Do[int](\n\t\t1,\n\t)\n}\n"
	guarded := "func F() (*int, error) {\n\tv, err := arr.GetOne[int]()\n\tif err != nil && v == nil {\n\t\treturn nil, fmt.Errorf(\"p: %w\", err)\n\t}\n\th.Note(nil)\n\treturn v, err\n}\n"
	enclosing := "func F(c bool) (*int, error) {\n\tif c {\n\t\tv, err := arr.GetOne[int]()\n\t\treturn v, err\n\t}\n\treturn nil, nil\n}\n"
	clause := "func F(k int) (*int, error) {\n\tv, err := arr.GetOne[int]()\n\tswitch k {\n\tcase 1:\n\t\treturn v, err\n\t}\n\treturn v, nil\n}\n"
	deferGuard := "func F(c bool) (err error) {\n\tdefer func() {\n\t\tif err != nil && c {\n\t\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t\t}\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n"
	deferWrapAll := "func F(c bool) (err error) {\n\tdefer func() {\n\t\tif err != nil {\n\t\t\terr = fmt.Errorf(\"p: F: %w\", err)\n\t\t}\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n"
	deferUnrelated := "func F() (err error) {\n\tdefer func() {\n\t\th.Note(nil)\n\t}()\n\t_, err = arr.GetOne[int]()\n\treturn\n}\n"
	deferLate := "func F(c bool) (err error) {\n\t_, err = arr.GetOne[int]()\n\tif c {\n\t\treturn\n\t}\n\tdefer func() {\n\t\th.Note(err)\n\t}()\n\treturn\n}\n"
	checkChangedFindings(t, []changedCase{
		{"first line of the store", stored, []int{13}, []string{"18:2 arr.GetOne via 13"}},
		{"continuation line of the store", stored, []int{14}, []string{"18:2 arr.GetOne via 13"}},
		{"first copy", stored, []int{15}, []string{"18:2 arr.GetOne via 13"}},
		{"second copy", stored, []int{16}, []string{"18:2 arr.GetOne via 13"}},
		{"first line of the return", stored, []int{18}, []string{"18:2 arr.GetOne via 13"}},
		{"continuation line of the return", stored, []int{19}, []string{"18:2 arr.GetOne via 13"}},
		{"another line of the function", stored, []int{17}, nil},
		{"lines around the statements", stored, []int{12, 20}, nil},
		{"continuation line of a generic return", direct, []int{15}, []string{"14:2 h.Do via 0"}},
		{"closing line of a generic return", direct, []int{16}, []string{"14:2 h.Do via 0"}},
		{"line before a generic return", direct, []int{13}, nil},
		{"first line of a variable declaration", declared, []int{13}, []string{"16:2 arr.GetOne via 13"}},
		{"continuation line of a variable declaration", declared, []int{14}, []string{"16:2 arr.GetOne via 13"}},
		{"line after a variable declaration", declared, []int{15}, nil},
		{"changed guard between the store and the return", guarded, []int{14}, []string{"18:2 arr.GetOne via 13"}},
		{"changed line inside a guard's body", guarded, []int{15}, nil},
		{"changed line after the guard", guarded, []int{17}, nil},
		{"changed guard that encloses the return", enclosing, []int{13}, []string{"15:3 arr.GetOne via 14"}},
		{"changed case clause that encloses the return", clause, []int{15}, []string{"16:3 arr.GetOne via 13"}},
		{"changed guard inside a registered deferred literal", deferGuard, []int{14}, []string{"19:2 arr.GetOne via 18"}},
		{"changed wrap inside a registered deferred literal", deferGuard, []int{15}, []string{"19:2 arr.GetOne via 18"}},
		{"changed defer line", deferGuard, []int{13}, []string{"19:2 arr.GetOne via 18"}},
		{"deferred wrap of every non-nil result", deferWrapAll, []int{13, 14, 15, 16, 17, 18, 19}, nil},
		{"changed deferred literal that does not use the result", deferUnrelated, []int{14}, nil},
		{"changed deferred literal registered after an early return", deferLate, []int{18}, []string{"20:2 arr.GetOne via 13"}},
	})
}

// TestUsesObject checks that usesObject matches reads and writes of the target object and ignores
// unrelated identifiers and inner declarations that shadow its name.
func TestUsesObject(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, lit string
		want      bool
	}{
		{"assigns object", "err = nil", true},
		{"reads object in call argument", "h.Note(err)", true},
		{"does not name object", "h.Note(nil)", false},
		{"shadows object name in inner scope", "err := fmt.Errorf(\"x\")\n\t\t_ = err", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := deferUsesResult(t, tc.lit); got != tc.want {
				t.Errorf("usesObject(%q) = %v, want %v", tc.lit, got, tc.want)
			}
		})
	}
}

// deferUsesResult parses a function whose deferred literal has lit as its body and reports whether
// usesObject finds a reference to the function's named error result in that literal.
func deferUsesResult(t *testing.T, lit string) bool {
	t.Helper()
	src := header + "func F() (err error) {\n\tdefer func() {\n\t\t" + lit + "\n\t}()\n\treturn nil\n}\n"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := declarations(fset, file)
	fns := errorFuncs(file, info)
	if len(fns) != 1 {
		t.Fatalf("got %d functions with an error result, want 1", len(fns))
	}
	fl := collect(fns[0].body, anyCall, info, fns[0].named)
	if len(fl.defers) != 1 {
		t.Fatalf("got %d defers, want 1", len(fl.defers))
	}
	return usesObject(fl.defers[0].lit.Body, info, fl.named)
}

// checkChangedFindings runs changedFindings on each case in a parallel subtest and compares its
// findings with want.
func checkChangedFindings(t *testing.T, cases []changedCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			write(t, root, "p.go", header+tc.body)
			set := &lineSet{lines: map[int]bool{}}
			for _, line := range tc.lines {
				set.lines[line] = true
			}
			found, err := changedFindings(root, "p.go", set)
			if err != nil {
				t.Fatal(err)
			}
			if got := describe(found); strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// TestFileFindingsRejectsInvalidGo checks that a parse error fails the run.
func TestFileFindingsRejectsInvalidGo(t *testing.T) {
	t.Parallel()
	if _, err := fileFindings("bad.go", []byte("package p\nfunc {"), false); err == nil {
		t.Fatal("want a parse error")
	}
}

// TestFindingsStopsAtItsBound checks that the fixed-point iteration fails once it has used every
// pass its bound allows, and returns no error for a body that settles within them.
func TestFindingsStopsAtItsBound(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body, wantErr string
	}{
		{"settles in one pass", "func F() error {\n\t_, err := arr.GetOne[int]()\n\treturn err\n}\n", ""},
		{"settles in exactly two passes", "func F(c bool) error {\n\terr := h.Do[int]()\n\tif c {\n\t\t_, err = arr.GetOne[int]()\n\t}\n\treturn err\n}\n", ""},
		{"needs a third pass", "func F(c bool) error {\n\tvar err error\n\tfor {\n\t\tif c {\n\t\t\tbreak\n\t\t}\n\t\t_, err = arr.GetOne[int]()\n\t}\n\treturn err\n}\n", "no fixed point after 2 passes"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := findingsInTwoPasses(t, tc.body)
			if tc.wantErr == "" && err != nil {
				t.Fatalf("got error %v, want none", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("got error %v, want one containing %q", err, tc.wantErr)
			}
		})
	}
}

// findingsInTwoPasses runs findings on the one function of body with a bound of two passes and
// returns its error.
func findingsInTwoPasses(t *testing.T, body string) error {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", header+body, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := declarations(fset, file)
	fns := errorFuncs(file, info)
	if len(fns) != 1 {
		t.Fatalf("got %d functions with an error result, want 1", len(fns))
	}
	fl := collect(fns[0].body, genericSource(importNames(file)), info, fns[0].named)
	// Why: zero facts leaves a bound of two passes, so the cases measure the bound itself.
	fl.facts = 0
	_, err = fl.findings(fset)
	return err
}

// TestParseDiff checks hunk headers, deletions, quoted paths, the tab git appends to a path with a
// space, /dev/null, and an added line that reads like a +++ header.
func TestParseDiff(t *testing.T) {
	t.Parallel()
	diff := strings.Join([]string{
		"diff --git a/a.go b/a.go",
		"--- a/a.go",
		"+++ b/a.go",
		"@@ -1,0 +2,3 @@ func F() {",
		"@@ -9 +12 @@",
		"@@ -20,2 +22,0 @@",
		"diff --git \"a/q\\tx.go\" \"b/q\\tx.go\"",
		"--- \"a/q\\tx.go\"",
		"+++ \"b/q\\tx.go\"",
		"@@ -0,0 +1 @@",
		"diff --git a/sp ace.go b/sp ace.go",
		"--- a/sp ace.go\t",
		"+++ b/sp ace.go\t",
		"@@ -1,0 +2 @@ a",
		"+++ b/ghost.go",
		"diff --git \"a/a b\\tc.go\" \"b/a b\\tc.go\"",
		"--- /dev/null",
		"+++ \"b/a b\\tc.go\"\t",
		"@@ -0,0 +1 @@",
		"diff --git a/gone.go b/gone.go",
		"--- a/gone.go",
		"+++ /dev/null",
		"@@ -1,4 +0,0 @@",
	}, "\n")
	got, err := parseDiff(diff)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]int{"a.go": {2, 3, 4, 12}, "q\tx.go": {1}, "sp ace.go": {2}, "a b\tc.go": {1}}
	if len(got) != len(want) {
		t.Fatalf("files: got %d, want %d", len(got), len(want))
	}
	for name, lines := range want {
		set := got[name]
		if set == nil || len(set.lines) != len(lines) {
			t.Fatalf("%s: got %v, want %v", name, set, lines)
		}
		for _, line := range lines {
			if !set.has(line) {
				t.Errorf("%s: line %d not marked", name, line)
			}
		}
	}
}

// TestParseDiffRejectsMalformedHeaders checks each refused header shape.
func TestParseDiffRejectsMalformedHeaders(t *testing.T) {
	t.Parallel()
	for _, diff := range []string{
		"+++ c/a.go",
		"+++ \"b/a.go",
		"+++ b/a.go\n@@ -1 @@",
		"+++ b/a.go\n@@ -1 +x @@",
		"+++ b/a.go\n@@ -1 +1,y @@",
		"+++ b/a.go\n@@ -1 +1,-1 @@",
	} {
		if _, err := parseDiff(diff); err == nil {
			t.Errorf("%q: want an error", diff)
		}
	}
}

// TestChecked checks which paths the command parses.
func TestChecked(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"arr/a.go": true, "a_test.go": false, "a/testdata/b.go": false, "a.md": false, "testdata.go": true,
	} {
		if got := checked(name); got != want {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
}

// TestRun checks the command against a repository with a base commit and later edits.
func TestRun(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	git(t, root, "init", "-q", "--template=")
	old := header + "func Old() (*int, error) {\n\treturn arr.GetOne[int]()\n}\n"
	write(t, root, "p/p.go", old)
	write(t, root, "p/p_test.go", "package p\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "base")
	git(t, root, "branch", "-q", "base")

	var out strings.Builder
	if err := run(context.Background(), []string{"-C", root, "-base", "base"}, &out); err != nil || out.Len() != 0 {
		t.Fatalf("unchanged: err %v, output %q", err, out.String())
	}

	write(t, root, "p/p.go", old+"\nfunc New() (*int, error) {\n\treturn arr.GetOne[int]()\n}\n")
	write(t, root, "p/fresh.go", header+"func Fresh() error {\n\treturn h.Do[int]()\n}\n")
	write(t, root, "p/p_test.go", "package p\n\nfunc t() error {\n\treturn arr.Do[int]()\n}\n")
	out.Reset()
	err := run(context.Background(), []string{"-C", root, "-base", "base"}, &out)
	if !errors.Is(err, errFindings) {
		t.Fatalf("changed: got %v, want errFindings", err)
	}
	want := "p/fresh.go:13:2: error from h.Do[...] returned unwrapped; wrap it with fmt.Errorf(\"<module>: <op>: %w\", err)\n" +
		"p/p.go:17:2: error from arr.GetOne[...] returned unwrapped; wrap it with fmt.Errorf(\"<module>: <op>: %w\", err)\n"
	if out.String() != want {
		t.Errorf("changed: got %q, want %q", out.String(), want)
	}
}

// TestRunUntrackedNames checks that an untracked file is read under its own name when git would quote
// that name: a non-ASCII byte or a tab.
func TestRunUntrackedNames(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"p/plain.go", "p/\u00e4.go", "p/t\tab.go"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if runtime.GOOS == "windows" && strings.Contains(name, "\t") {
				t.Skip("Windows file names cannot hold a tab")
			}
			root := t.TempDir()
			git(t, root, "init", "-q", "--template=")
			write(t, root, "p/p.go", header+"func Old() error {\n\treturn nil\n}\n")
			git(t, root, "add", "-A")
			git(t, root, "commit", "-q", "-m", "base")
			git(t, root, "branch", "-q", "base")
			write(t, root, name, header+"func Fresh() error {\n\treturn h.Do[int]()\n}\n")

			var out strings.Builder
			err := run(context.Background(), []string{"-C", root, "-base", "base"}, &out)
			if !errors.Is(err, errFindings) {
				t.Fatalf("got %v, want errFindings", err)
			}
			want := name + ":13:2: error from h.Do[...] returned unwrapped; wrap it with fmt.Errorf(\"<module>: <op>: %w\", err)\n"
			if out.String() != want {
				t.Errorf("got %q, want %q", out.String(), want)
			}
		})
	}
}

// TestRunIgnoresTextconv checks that a textconv driver set for Go files does not hide a changed return.
func TestRunIgnoresTextconv(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("head"); err != nil {
		t.Skipf("head not in PATH: %v", err)
	}
	root := t.TempDir()
	git(t, root, "init", "-q", "--template=")
	git(t, root, "config", "diff.first.textconv", "head -n 1")
	write(t, root, ".gitattributes", "*.go diff=first\n")
	old := header + "func Old() error {\n\treturn nil\n}\n"
	write(t, root, "p/p.go", old)
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "base")
	git(t, root, "branch", "-q", "base")
	write(t, root, "p/p.go", old+"\nfunc New() error {\n\treturn h.Do[int]()\n}\n")

	var out strings.Builder
	err := run(context.Background(), []string{"-C", root, "-base", "base"}, &out)
	if !errors.Is(err, errFindings) {
		t.Fatalf("got %v, want errFindings", err)
	}
	want := "p/p.go:17:2: error from h.Do[...] returned unwrapped; wrap it with fmt.Errorf(\"<module>: <op>: %w\", err)\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// TestRunRejectsBadInput checks flag, argument and revision errors.
func TestRunRejectsBadInput(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	git(t, root, "init", "-q", "--template=")
	for _, args := range [][]string{{"-nope"}, {"extra"}, {"-C", root, "-base", "no-such-ref"}} {
		if err := run(context.Background(), args, &strings.Builder{}); err == nil || errors.Is(err, errFindings) {
			t.Errorf("%q: got %v, want an input error", args, err)
		}
	}
}

// TestRunRejectsOptionBase checks that a -base starting with "-" stops before git reads it as an option.
func TestRunRejectsOptionBase(t *testing.T) {
	t.Parallel()
	err := run(context.Background(), []string{"-C", t.TempDir(), "-base", "--output=planted"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "want a revision") {
		t.Errorf("got %v, want a -base revision error", err)
	}
}

// TestGitIgnoresCallerRepository checks that the git fixture helper writes to its own directory, not
// to a repository a calling hook names in GIT_DIR, GIT_WORK_TREE and GIT_INDEX_FILE.
func TestGitIgnoresCallerRepository(t *testing.T) {
	decoy, root := t.TempDir(), t.TempDir()
	git(t, decoy, "init", "-q", "--template=")
	t.Setenv("GIT_DIR", filepath.Join(decoy, ".git"))
	t.Setenv("GIT_WORK_TREE", decoy)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(decoy, ".git", "index"))
	git(t, root, "init", "-q", "--template=")
	write(t, root, "p/a.go", "package p\n")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "fixture")
	if out, err := gitout.Output(t.Context(), decoy, time.Minute, "rev-list", "--all"); err != nil || out != "" {
		t.Errorf("decoy repository: got %q (%v), want no commits", out, err)
	}
	if out, err := gitout.Output(t.Context(), root, time.Minute, "rev-list", "--count", "HEAD"); err != nil || out != "1\n" {
		t.Errorf("fixture repository: got %q (%v), want one commit", out, err)
	}
}

// git runs git in dir with a fixed identity, no user configuration and none of the caller's repository-location variables.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	env, err := gitout.Environ(t.Context(), dir, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	env = append(env, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// TestReadBounded checks regular files up to the byte limit and refuses larger, non-regular and
// missing paths.
func TestReadBounded(t *testing.T) {
	t.Parallel()
	const limit = 8
	dir := t.TempDir()
	write(t, dir, "under", "hello")
	write(t, dir, "exact", "12345678")
	write(t, dir, "over", "123456789")
	write(t, dir, "sub/file", "x")
	link := filepath.Join(dir, "link")
	symlinkErr := os.Symlink("under", link)
	for _, tc := range []struct {
		name, path, want string
		wantErr          bool
	}{
		{"under limit", filepath.Join(dir, "under"), "hello", false},
		{"exact limit", filepath.Join(dir, "exact"), "12345678", false},
		{"limit+1", filepath.Join(dir, "over"), "", true},
		{"symlink", link, "", true},
		{"directory", filepath.Join(dir, "sub"), "", true},
		{"missing", filepath.Join(dir, "missing"), "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.path == link && symlinkErr != nil {
				skipWindowsSymlink(t, symlinkErr)
			}
			checkReadBounded(t, tc.path, tc.want, limit, tc.wantErr)
		})
	}
}

// checkReadBounded runs readBounded on path with limit and checks the returned bytes or error.
func checkReadBounded(t *testing.T, path, want string, limit int64, wantErr bool) {
	t.Helper()
	got, err := readBounded(path, limit)
	if (err != nil) != wantErr {
		t.Fatalf("readBounded(%q): err = %v, wantErr %v", path, err, wantErr)
	}
	if !wantErr && string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// skipWindowsSymlink skips t when os.Symlink fails on Windows and fails t on any other platform.
func skipWindowsSymlink(t *testing.T, err error) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skipf("symlink unavailable on Windows: %v", err)
	}
	t.Fatal(err)
}

// write creates name below root with content.
func write(t *testing.T, root, name, content string) {
	t.Helper()
	target := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestAnyCall checks that anyCall matches direct, parenthesised, selector and generic calls and
// rejects non-call expressions.
func TestAnyCall(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, expr, want string
		wantOK           bool
	}{
		{"plain call", "f(x)", "f", true},
		{"parenthesised call", "(f(x))", "f", true},
		{"selector call", "h.Read(x)", "h.Read", true},
		{"generic call", "arr.GetOne[int](x)", "arr.GetOne[int]", true},
		{"identifier", "err", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			expr, err := parser.ParseExpr(tc.expr)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := anyCall(expr)
			if ok != tc.wantOK || got != tc.want {
				t.Errorf("anyCall(%s) = (%q, %v), want (%q, %v)", tc.expr, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

// wrapcheckCase is one report payload, changed-line map and expected result for TestWrapcheckIssues.
type wrapcheckCase struct {
	name    string
	changed map[string]*lineSet
	report  string
	want    []string
	wantErr string
}

// TestWrapcheckIssues checks JSON decoding, path resolution and changed-flow filtering for
// wrapcheck reports.
func TestWrapcheckIssues(t *testing.T) {
	t.Parallel()
	const body = header + "func F() error {\n\tv, err := h.Read()\n\t_ = v\n\treturn err\n}\n"
	root, outside := t.TempDir(), t.TempDir()
	write(t, root, "p/p.go", body)
	write(t, root, "p/b.go", body)
	write(t, root, "p/unchanged.go", body)
	write(t, root, "p/p_test.go", body)
	write(t, outside, "other.go", "package other\n")
	for _, tc := range append(wrapcheckKeepCases(root), wrapcheckErrorCases(root, outside)...) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkWrapcheckCase(t, root, tc)
		})
	}
}

// wrapcheckKeepCases returns the kept, dropped, empty and sorted cases for TestWrapcheckIssues.
func wrapcheckKeepCases(root string) []wrapcheckCase {
	const msg = "error returned from external package is unwrapped"
	pFile := filepath.Join(root, "p", "p.go")
	bFile := filepath.Join(root, "p", "b.go")
	uFile := filepath.Join(root, "p", "unchanged.go")
	tFile := filepath.Join(root, "p", "p_test.go")
	wantLine := "p/p.go:15:9: " + msg + " (wrapcheck)"
	return []wrapcheckCase{
		{"kept because the issue line changed", map[string]*lineSet{"p/p.go": linesAt(15)}, reportJSON(issueJSON("wrapcheck", pFile, 15, 9, msg)), []string{wantLine}, ""},
		{"kept because only the assignment line changed", map[string]*lineSet{"p/p.go": linesAt(13)}, reportJSON(issueJSON("wrapcheck", pFile, 15, 9, msg)), []string{wantLine}, ""},
		{"dropped because nothing of its flow changed", map[string]*lineSet{"p/p.go": linesAt(14)}, reportJSON(issueJSON("wrapcheck", pFile, 15, 9, msg)), nil, ""},
		{"dropped because its file is unchanged", map[string]*lineSet{"p/p.go": linesAt(15)}, reportJSON(issueJSON("wrapcheck", uFile, 15, 9, msg)), nil, ""},
		{"dropped for a _test.go file", map[string]*lineSet{"p/p_test.go": {all: true}}, reportJSON(issueJSON("wrapcheck", tFile, 15, 9, msg)), nil, ""},
		{"Issues null", map[string]*lineSet{"p/p.go": linesAt(15)}, `{"Issues":null,"Report":{"Linters":[{"Name":"wrapcheck"}]}}`, nil, ""},
		{"Issues empty", map[string]*lineSet{"p/p.go": linesAt(15)}, `{"Issues":[],"Report":{"Linters":[{"Name":"wrapcheck"}]}}`, nil, ""},
		{
			"sorts numerically by path, line and column",
			map[string]*lineSet{"p/b.go": {all: true}, "p/p.go": {all: true}},
			reportJSON(
				issueJSON("wrapcheck", pFile, 15, 10, msg),
				issueJSON("wrapcheck", pFile, 15, 2, msg),
				issueJSON("wrapcheck", pFile, 9, 1, msg),
				issueJSON("wrapcheck", bFile, 15, 9, msg),
			),
			[]string{
				"p/b.go:15:9: " + msg + " (wrapcheck)",
				"p/p.go:9:1: " + msg + " (wrapcheck)",
				"p/p.go:15:2: " + msg + " (wrapcheck)",
				"p/p.go:15:10: " + msg + " (wrapcheck)",
			},
			"",
		},
	}
}

// wrapcheckErrorCases returns the malformed, out-of-root and wrong-linter cases for TestWrapcheckIssues.
func wrapcheckErrorCases(root, outside string) []wrapcheckCase {
	pFile := filepath.Join(root, "p", "p.go")
	extFile := filepath.Join(outside, "other.go")
	changed := map[string]*lineSet{"p/p.go": linesAt(15)}
	return []wrapcheckCase{
		{"Filename relative", changed, reportJSON(issueJSON("wrapcheck", "p/p.go", 15, 9, "unwrapped")), nil, "absolute"},
		{"Filename outside root", changed, reportJSON(issueJSON("wrapcheck", extFile, 1, 1, "unwrapped")), nil, "outside the repository"},
		{"FromLinter typecheck", changed, reportJSON(issueJSON("typecheck", pFile, 15, 9, "undefined: x")), nil, "typecheck"},
		{"missing Issues key", changed, `{"Report":{}}`, nil, "Issues"},
		{"missing Report key", changed, `{"Issues":[]}`, nil, "Report"},
		{"Report.Error set", changed, `{"Issues":[],"Report":{"Error":"can't load package"}}`, nil, "can't load package"},
		{"malformed JSON", changed, `{"Issues":`, nil, "decode"},
		{"invalid Line", changed, reportJSON(issueJSON("wrapcheck", pFile, 0, 1, "unwrapped")), nil, "invalid position"},
		{"invalid Column", changed, reportJSON(issueJSON("wrapcheck", pFile, 1, -1, "unwrapped")), nil, "invalid position"},
	}
}

// checkWrapcheckCase writes tc.report to a temp file and checks wrapcheckIssues against tc.
func checkWrapcheckCase(t *testing.T, root string, tc wrapcheckCase) {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "report.json", tc.report)
	got, err := wrapcheckIssues(root, tc.changed, []string{filepath.Join(dir, "report.json")})
	if tc.wantErr != "" {
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Fatalf("got err %v, want one containing %q", err, tc.wantErr)
		}
		return
	}
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Join(got, "|") != strings.Join(tc.want, "|") {
		t.Errorf("got %q, want %q", got, tc.want)
	}
}

// issueJSON encodes one golangci-lint JSON issue object.
func issueJSON(linter, file string, line, col int, text string) string {
	return `{"FromLinter":` + strconv.Quote(linter) +
		`,"Text":` + strconv.Quote(text) +
		`,"Pos":{"Filename":` + strconv.Quote(file) +
		`,"Line":` + strconv.Itoa(line) +
		`,"Column":` + strconv.Itoa(col) + `}}`
}

// reportJSON wraps raw issue objects in a golangci-lint JSON report envelope.
func reportJSON(issues ...string) string {
	return `{"Issues":[` + strings.Join(issues, ",") + `],"Report":{"Linters":[{"Name":"wrapcheck"}]}}`
}

// linesAt returns a lineSet marking lines as changed.
func linesAt(lines ...int) *lineSet {
	set := &lineSet{lines: map[int]bool{}}
	for _, line := range lines {
		set.lines[line] = true
	}
	return set
}

// TestRunWrapcheck checks that run prints wrapcheck issues tied to changed assignments and refuses
// more than maxWrapcheckFiles report flags.
func TestRunWrapcheck(t *testing.T) {
	t.Parallel()
	root, reports := t.TempDir(), t.TempDir()
	git(t, root, "init", "-q", "--template=")
	baseBody := header + "func local() (int, error) { return 0, nil }\n\nfunc F() (int, error) {\n\tv, err := local()\n\treturn v, err\n}\n"
	write(t, root, "p/p.go", baseBody)
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "base")
	git(t, root, "branch", "-q", "base")

	changedBody := header + "func local() (int, error) { return 0, nil }\n\nfunc F() (int, error) {\n\tv, err := h.Read()\n\treturn v, err\n}\n"
	write(t, root, "p/p.go", changedBody)
	text := "error returned from external package is unwrapped"
	write(t, reports, "wrapcheck.json", reportJSON(issueJSON("wrapcheck", filepath.Join(root, "p", "p.go"), 16, 12, text)))
	report := filepath.Join(reports, "wrapcheck.json")

	var out strings.Builder
	err := run(context.Background(), []string{"-C", root, "-base", "base", "-wrapcheck", report}, &out)
	if !errors.Is(err, errFindings) {
		t.Fatalf("got %v, want errFindings", err)
	}
	want := "p/p.go:16:12: " + text + " (wrapcheck)\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}

	many := make([]string, 0, 4+2*(maxWrapcheckFiles+1))
	many = append(many, "-C", root, "-base", "base")
	for range maxWrapcheckFiles + 1 {
		many = append(many, "-wrapcheck", report)
	}
	if err := run(context.Background(), many, &strings.Builder{}); err == nil || errors.Is(err, errFindings) {
		t.Errorf("401 -wrapcheck flags: got %v, want a flag error", err)
	}
}
