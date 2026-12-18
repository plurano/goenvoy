package navidrome_test

import (
	"bytes"
	"cmp"
	"compress/flate"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/textproto"
	"net/url"
	"os"
	"os/exec"
	"reflect"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/mediaserver/navidrome/v2"
)

// roundTripFunc answers every request through f.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f.
func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// timeoutError is a timeout cause whose text repeats the request URL.
type timeoutError struct{ text string }

// Error returns the text.
func (e timeoutError) Error() string { return e.text }

// Timeout reports true.
func (timeoutError) Timeout() bool { return true }

// Temporary reports true.
func (timeoutError) Temporary() bool { return true }

// urlAddr is a network address whose text repeats the request URL.
type urlAddr string

// Network returns tcp.
func (urlAddr) Network() string { return "tcp" }

// String returns the address text.
func (a urlAddr) String() string { return string(a) }

// networkCase is one failing transport answer and the check its error must pass.
type networkCase struct {
	key     string
	body    string
	respond roundTripFunc
	name    string
	cause   func(r *http.Request) error
	check   func(t *testing.T, err error)
	isolate bool
}

// roundTrip produces the case's response or transport error.
func (c networkCase) roundTrip(r *http.Request) (*http.Response, error) {
	if c.body != "" {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(c.body))}, nil
	}
	if c.respond != nil {
		return c.respond(r)
	}
	return nil, c.cause(r)
}

// run executes a network case in parallel, isolating potential stack overflows in a child process.
func (c networkCase) run(t *testing.T, test func(*testing.T)) {
	t.Helper()
	t.Run(c.name, func(t *testing.T) {
		t.Parallel()
		if c.isolate && runNetworkChild(t) {
			return
		}
		test(t)
	})
}

// runNetworkChild isolates a fatal stack overflow and reports whether the parent ran the case.
func runNetworkChild(t *testing.T) bool {
	t.Helper()
	const flag = "GOENVOY_NETWORK_CHILD"
	if os.Getenv(flag) == "1" {
		debug.SetMaxStack(1 << 20)
		return false
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(cmd.Environ(), flag+"=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("network child: %v\n%.1200s", err, out)
	}
	return true
}

// suppliedError exposes a network failure only through As.
type suppliedError struct {
	text  string
	cause interface{ Timeout() bool }
}

// Error returns the request URL.
func (e suppliedError) Error() string { return e.text }

// As supplies the same cause for interface and concrete matches.
func (e suppliedError) As(target any) bool {
	var ok bool
	switch p := target.(type) {
	case *net.Error:
		*p, ok = e.cause.(net.Error)
	case *interface{ Timeout() bool }:
		*p, ok = e.cause, true
	case **net.OpError:
		*p, ok = e.cause.(*net.OpError)
	case **os.SyscallError:
		*p, ok = e.cause.(*os.SyscallError)
	}
	return ok
}

// countedView records traversal of a supplied timeout-only cycle.
type countedView struct {
	calls int
	cause *net.OpError
}

// Timeout delegates to the cyclic dial.
func (v *countedView) Timeout() bool { return v.cause.Timeout() }

// Unwrap counts inspections of the supplied view.
func (v *countedView) Unwrap() error {
	v.calls++
	return v.cause
}

// suppliedCases checks cycles hidden from the original unwrap walk and the delegation limit.
func suppliedCases(key string) []networkCase {
	op := &net.OpError{}
	op.Err = op
	embedded := &net.OpError{Op: key}
	embedded.Err = embedError{embedded}
	view := &countedView{cause: embedded}
	call := &os.SyscallError{}
	call.Err = call
	body := func(cause interface{ Timeout() bool }) roundTripFunc {
		return func(r *http.Request) (*http.Response, error) {
			b := &failedBody{err: suppliedError{text: r.URL.String(), cause: cause}}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(b)}, nil
		}
	}
	chain := &net.OpError{Err: timeoutError{}}
	for range 62 {
		chain = &net.OpError{Err: chain}
	}
	dial := allOf(wantClass("connection failed"), wantNetTemporary(false), wantDial, dialFlags(false, false))
	return []networkCase{
		{name: "transport As dial cycle", isolate: true, cause: func(r *http.Request) error {
			return suppliedError{text: r.URL.String(), cause: op}
		}, check: dial},
		{name: "transport embedded dial cycle", isolate: true, cause: func(r *http.Request) error {
			cycle := &net.OpError{Op: r.URL.String()}
			cycle.Err = embedError{cycle}
			return cycle
		}, check: dial},
		{name: "transport As embedded dial cycle", isolate: true, cause: func(r *http.Request) error {
			return suppliedError{text: r.URL.String(), cause: embedded}
		}, check: dial},
		{name: "body embedded dial cycle", isolate: true, respond: failedRead(embedded), check: dial},
		{name: "body As embedded dial cycle", isolate: true, respond: body(embedded), check: dial},
		{name: "body As timeout view cycle", isolate: true, respond: body(view), check: func(t *testing.T, err error) {
			t.Helper()
			compareFlags(t, "bounded timeout view", networkLeaf{}, err)
			if view.calls == 0 {
				t.Error("skipped supplied timeout view")
			}
		}},
		{name: "body As dial cycle", isolate: true, respond: body(op), check: dial},
		{name: "body As syscall cycle", isolate: true, respond: body(call), check: allOf(wantClass("connection failed"), wantFlagsLike(networkLeaf{}), wantNoSyscallTimeout)},
		{name: "body As timeout at node 64", respond: body(chain), check: allOf(wantBothFlags, dialFlags(true, true))},
		{name: "body As timeout at node 65", respond: body(&net.OpError{Err: chain}), check: allOf(wantNetTemporary(false), dialFlags(true, true))},
	}
}

// callerError carries the caller's network answers alongside a recognizable cause.
type callerError struct{ timeoutError }

// Unwrap exposes a sentinel through the caller's network error.
func (callerError) Unwrap() error { return io.ErrUnexpectedEOF }

// failedRead returns a response whose body fails with the supplied error.
func failedRead(err error) roundTripFunc {
	return func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(&failedBody{err: err})}, nil
	}
}

// wantMatch checks that a target still matches after sanitization.
func wantMatch(target error) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		if !errors.Is(err, target) {
			t.Errorf("missing match for %T", target)
		}
	}
}

// wantBothFlags checks timeout and temporary on the same extracted network error.
func wantBothFlags(t *testing.T, err error) {
	t.Helper()
	var network net.Error
	if !errors.As(err, &network) || !network.Timeout() {
		t.Fatal("expected a network timeout")
	}
	var asker temporaryAsker = network
	if !asker.Temporary() {
		t.Error("expected a temporary error")
	}
}

// wantSyntaxOffset checks that the decoder exposes only the position of malformed JSON.
func wantSyntaxOffset(t *testing.T, err error) {
	t.Helper()
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) || syntax == nil {
		t.Fatal("missing JSON syntax error")
	}
	if syntax.Offset != 1 || syntax.Error() != "" || strings.Contains(err.Error(), "{") {
		t.Error("expected only the JSON syntax offset")
	}
}

// wantJSONMismatch checks the rebuilt type error and both public error strings.
func wantJSONMismatch(t *testing.T, err error, kind, marker string) *json.UnmarshalTypeError {
	t.Helper()
	var mismatch *json.UnmarshalTypeError
	if !errors.As(err, &mismatch) || mismatch == nil {
		t.Fatal("missing JSON type error")
	}
	if mismatch.Value != kind || mismatch.Struct != "" || mismatch.Field != "" {
		t.Errorf("expected JSON kind %q and empty Struct and Field", kind)
	}
	if strings.Contains(mismatch.Error(), marker) || strings.Contains(err.Error(), marker) {
		t.Error("JSON error text retained response data")
	}
	return mismatch
}

// echoTarget simulates a custom decoder echoing response data in both field names.
type echoTarget struct{}

// UnmarshalJSON returns a type mismatch with untrusted names.
func (*echoTarget) UnmarshalJSON(body []byte) error {
	err := json.Unmarshal(body, new(int))
	var mismatch *json.UnmarshalTypeError
	if errors.As(err, &mismatch) {
		mismatch.Struct, mismatch.Field = string(body), string(body)
	}
	return err
}

// typeTarget returns a caller-selected decoder error.
type typeTarget struct{ err error }

// UnmarshalJSON supplies a custom cause without formatting it.
func (d *typeTarget) UnmarshalJSON([]byte) error { return d.err }

// suppliedSyntax exposes a decoder error only through As.
type suppliedSyntax struct {
	syntax *json.SyntaxError
	calls  int
}

// Error returns a marker that must stay private.
func (*suppliedSyntax) Error() string { return "foreign-decoder-marker" }

// As counts every call and panics on a syntax lookup when no value is configured.
func (e *suppliedSyntax) As(target any) bool {
	e.calls++
	p, ok := target.(**json.SyntaxError)
	if ok {
		if e.syntax == nil {
			panic("syntax lookup")
		}
		*p = e.syntax
	}
	return ok
}

// checkJSONAs checks custom decoder matches, incomplete walks and panic recovery.
func checkJSONAs(t *testing.T, classify func(error, any) error, decode func(string, any) error) {
	t.Helper()
	t.Run("JSON custom As", func(t *testing.T) {
		t.Parallel()
		foreign := &suppliedSyntax{syntax: &json.SyntaxError{Offset: 37}}
		err := decode("{}", &typeTarget{err: foreign})
		var got *json.SyntaxError
		if !errors.As(err, &got) || got == nil {
			t.Fatal("missing custom JSON syntax match")
		}
		if got == foreign.syntax || got.Offset != 0 || got.Error() != "" {
			t.Error("expected a fresh syntax error without a custom offset")
		}
		checkTypeText(t, err, foreign.Error())
	})
	t.Run("JSON cyclic As", func(t *testing.T) {
		t.Parallel()
		foreign := &suppliedSyntax{syntax: &json.SyntaxError{Offset: 37}}
		// Why: json.Unmarshal itself can follow the cycle before the classifier runs.
		err := classify(errors.Join(foreign, &singleCycle{}), new(int))
		if errors.As(err, new(*json.SyntaxError)) || foreign.calls != 0 {
			t.Error("incomplete walk consulted or exposed a custom match")
		}
	})
	t.Run("JSON panicking As", func(t *testing.T) {
		t.Parallel()
		err := classify(&suppliedSyntax{}, new(int))
		wantCauseFree(t, err)
	})
}

// checkJSONTypes exercises runtime types, foreign implementations and both sides of the walk limit.
func checkJSONTypes(t *testing.T, classify func(error, any) error, decode func(string, any) error) {
	t.Helper()
	const marker = "response-tag-marker"
	type foreign struct {
		reflect.Type
		Data []byte
	}
	type named struct{ Inner struct{} }
	type namedArray [2]int
	text := reflect.TypeOf("")
	tagged := reflect.StructOf([]reflect.StructField{{Name: "A", Type: text, Tag: `json:"` + marker + `"`}})
	args := make([]reflect.Type, 64)
	for i := range args {
		args[i] = text
	}
	for _, tc := range []struct {
		name string
		typ  reflect.Type
		keep bool
	}{
		{"tag", tagged, false},
		{"array", reflect.ArrayOf(49321, text), false},
		{"nested array", reflect.TypeFor[map[string][]*[49321]byte](), false},
		{"nil", nil, false},
		{"embedded nil", foreign{}, false},
		{"foreign runtime wrapper", foreign{Type: text}, false},
		{"typed nil", (*foreign)(nil), false},
		{"nil runtime pointer", reflect.Zero(reflect.TypeOf(text)).Interface().(reflect.Type), false},
		{"map key", reflect.MapOf(tagged, text), false},
		{"map value", reflect.MapOf(text, reflect.PointerTo(tagged)), false},
		{"func input", reflect.FuncOf([]reflect.Type{text, reflect.SliceOf(tagged)}, nil, false), false},
		{"func output", reflect.FuncOf(nil, []reflect.Type{text, reflect.ChanOf(reflect.BothDir, reflect.ArrayOf(1, tagged))}, false), false},
		{"named", reflect.TypeOf(named{}), true},
		{"named array", reflect.TypeFor[namedArray](), true},
		{"pointer", reflect.TypeOf(&named{}), true},
		{"string", text, true},
		{"slice", reflect.TypeOf([]named{}), true},
		{"map", reflect.TypeOf(map[string]named{}), true},
		{"64 nodes", reflect.FuncOf(args[:63], nil, false), true},
		{"65 nodes", reflect.FuncOf(args, nil, false), false},
	} {
		t.Run("JSON type "+tc.name, func(t *testing.T) {
			t.Parallel()
			raw := &json.UnmarshalTypeError{Type: tc.typ}
			wantNoJSONType(t, decode(`"`+marker+`"`, &typeTarget{err: raw}), marker)
			var dst any = new(int)
			if reflect.TypeOf(tc.typ) == reflect.TypeOf(text) && !reflect.ValueOf(tc.typ).IsNil() {
				dst = reflect.New(tc.typ).Interface()
			}
			err := classify(raw, dst)
			if !tc.keep {
				wantNoJSONType(t, err, marker)
				return
			}
			wantRebuiltMismatch(t, err, raw, "", marker)
		})
	}
	checkOtherJSONTypes(t, decode, tagged)
}

// checkTypeText checks both direct and formatted error text.
func checkTypeText(t *testing.T, err error, marker string) {
	t.Helper()
	for _, text := range []string{err.Error(), fmt.Sprintf("%v", err), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err)} {
		if strings.Contains(text, marker) || strings.Contains(text, "PANIC") {
			t.Error("unsafe JSON error formatting")
		}
	}
}

// checkOtherJSONTypes checks suppression in both remaining type-bearing JSON causes.
func checkOtherJSONTypes(t *testing.T, decode func(string, any) error, tagged reflect.Type) {
	t.Helper()
	t.Run("JSON invalid type", func(t *testing.T) {
		t.Parallel()
		dst := &typeTarget{err: &json.InvalidUnmarshalError{Type: tagged}}
		wantNoJSONType(t, decode("{}", dst), "response-tag-marker")
	})
	t.Run("JSON field type", func(t *testing.T) {
		t.Parallel()
		dst := &typeTarget{err: &json.UnmarshalFieldError{Type: tagged, Key: "marker", Field: tagged.Field(0)}} //nolint:staticcheck // Why: simulate a legacy custom decoder.
		wantNoJSONType(t, decode("{}", dst), "response-tag-marker")
	})
}

// wantNoJSONType rejects all three public type channels and checks every text form.
func wantNoJSONType(t *testing.T, err error, marker string) {
	t.Helper()
	if err == nil {
		t.Fatal("missing decode error")
	}
	checkTypeText(t, err, marker)
	checkTypeText(t, err, "49321")
	var mismatch *json.UnmarshalTypeError
	var field *json.UnmarshalFieldError //nolint:staticcheck // Why: legacy custom decoders can still supply this type.
	var invalid *json.InvalidUnmarshalError
	for _, target := range []any{&mismatch, &field, &invalid} {
		if errors.As(err, target) {
			t.Errorf("unexpected JSON type match for %T", target)
			cause := reflect.ValueOf(target).Elem().Interface().(error)
			checkTypeText(t, cause, marker)
			checkTypeText(t, cause, "49321")
		}
	}
}

// arrayTarget encodes a response number in a runtime type or offset.
type arrayTarget struct{ kind string }

// UnmarshalJSON builds a diagnostic from a numeric response.
func (a *arrayTarget) UnmarshalJSON(body []byte) error {
	n, err := strconv.Atoi(string(body))
	if err != nil || n != 49321 {
		return errors.New("unexpected test input")
	}
	typ := reflect.ArrayOf(n, reflect.TypeFor[byte]())
	switch a.kind {
	case "field":
		return &json.UnmarshalFieldError{Type: typ} //nolint:staticcheck // Why: exercise a legacy custom decoder.
	case "invalid":
		return &json.InvalidUnmarshalError{Type: typ}
	case "syntax":
		return &json.SyntaxError{Offset: int64(n)}
	}
	return &json.UnmarshalTypeError{Type: typ}
}

// textTarget accepts the same number through the text decoder.
type textTarget struct{}

// UnmarshalText returns a type built from the unquoted input.
func (*textTarget) UnmarshalText(body []byte) error { return new(arrayTarget).UnmarshalJSON(body) }

// checkJSONDecoders plants runtime array lengths, struct tags and syntax offsets.
func checkJSONDecoders(t *testing.T, decode func(string, any) error) {
	t.Helper()
	const marker = "response-tag-marker"
	tagged := reflect.StructOf([]reflect.StructField{{Name: "X", Type: reflect.TypeFor[int](), Tag: `json:"` + marker + `"`}})
	for _, tc := range []struct {
		name, body string
		dst        any
	}{
		{"P1 array", "49321", new(arrayTarget)},
		{"P1 text", `"49321"`, new(textTarget)},
		{"P1 struct", `{"X":49321}`, new(struct{ X arrayTarget })},
		{"P1 slice", "[49321]", new([]arrayTarget)},
		{"P1 map", `{"x":49321}`, new(map[string]arrayTarget)},
		{"P1 pointer", "49321", new(*arrayTarget)},
		{"P1 field", "49321", &arrayTarget{kind: "field"}},
		{"P1 invalid", "49321", &arrayTarget{kind: "invalid"}},
		{"P2 tag", "true", reflect.New(tagged).Interface()},
		{"unnamed struct", "true", new(struct{ X int })},
		{"unnamed array", "true", new([49321]byte)},
	} {
		t.Run("JSON "+tc.name, func(t *testing.T) {
			t.Parallel()
			err := decode(tc.body, tc.dst)
			wantNoJSONType(t, err, marker)
			if err.Error() != "protocol error" && err.Error() != "metadata: decode response: protocol error" {
				t.Errorf("unexpected decode text %q", err)
			}
		})
	}
	t.Run("JSON custom syntax", func(t *testing.T) {
		t.Parallel()
		err := decode("49321", &arrayTarget{kind: "syntax"})
		var syntax *json.SyntaxError
		if !errors.As(err, &syntax) || syntax == nil || syntax.Offset != 0 {
			t.Fatal("expected syntax match with zero offset")
		}
		checkTypeText(t, err, "49321")
		checkTypeText(t, syntax, "49321")
	})
}

// checkJSONDestinations isolates decoder detection from membership and formatting.
func checkJSONDestinations(t *testing.T, classify func(error, any) error) {
	t.Helper()
	for _, tc := range []struct {
		name string
		dst  any
	}{
		{"JSON pointer receiver", new(struct {
			X int
			Y arrayTarget
		})},
		{"nested slice", new(struct {
			X int
			Y []arrayTarget
		})},
		{"nested array", new(struct {
			X int
			Y [1]arrayTarget
		})},
		{"map value", new(map[int]arrayTarget)},
		{"map key", new(map[textTarget]int)},
		{"nested pointer", new(struct {
			X int
			Y **arrayTarget
		})},
		{"nil", nil},
	} {
		t.Run("JSON destination "+tc.name, func(t *testing.T) {
			t.Parallel()
			typ := reflect.TypeFor[int]()
			raw := errors.Join(&json.UnmarshalTypeError{Type: typ}, &json.InvalidUnmarshalError{Type: typ}, &json.UnmarshalFieldError{Type: typ}) //nolint:staticcheck // Why: legacy custom decoders can still supply field errors.
			wantNoJSONType(t, classify(raw, tc.dst), "marker")
		})
	}
	t.Run("JSON interface type outside destination", func(t *testing.T) {
		t.Parallel()
		dst := new(any)
		raw := &json.UnmarshalTypeError{Type: reflect.TypeFor[float64](), Value: "bool"}
		wantNoJSONType(t, classify(raw, dst), "marker")
		raw = &json.UnmarshalTypeError{Type: reflect.TypeFor[float64](), Value: "number 49321"}
		wantNoJSONType(t, classify(raw, new(int)), "marker")
	})
	checkJSONBounds(t, classify)
}

// checkJSONBounds covers exact membership, recursive types and the traversal limit.
func checkJSONBounds(t *testing.T, classify func(error, any) error) {
	t.Helper()
	t.Run("JSON v2 decoder", func(t *testing.T) {
		t.Parallel()
		if _, ok := reflect.TypeFor[*json.Number]().MethodByName("UnmarshalJSONFrom"); ok {
			raw := jsonMismatch(t)
			wantNoJSONType(t, classify(raw, new(struct {
				X int
				N json.Number
			})), "marker")
		}
	})
	t.Run("JSON unrelated type", func(t *testing.T) {
		t.Parallel()
		typ := reflect.TypeFor[string]()
		err := errors.Join(&json.UnmarshalTypeError{Type: typ}, &json.InvalidUnmarshalError{Type: typ}, &json.UnmarshalFieldError{Type: typ}) //nolint:staticcheck // Why: exercise all three type-bearing causes.
		wantNoJSONType(t, classify(err, new(int)), "marker")
	})
	t.Run("JSON recursive destination", func(t *testing.T) {
		t.Parallel()
		raw := jsonMismatch(t)
		type recursive struct {
			Next *recursive
			X    int
		}
		wantRebuiltMismatch(t, classify(raw, new(recursive)), raw, "object", "marker")
	})
	t.Run("JSON wide destination", func(t *testing.T) {
		t.Parallel()
		fields := make([]reflect.StructField, 254)
		for i := range fields {
			fields[i] = reflect.StructField{Name: "F" + strconv.Itoa(i), Type: reflect.TypeFor[int]()}
		}
		dst := reflect.New(reflect.StructOf(fields)).Interface()
		wantNoJSONType(t, classify(jsonMismatch(t), dst), "marker")
	})
	t.Run("JSON destination bound", func(t *testing.T) {
		t.Parallel()
		typ := reflect.TypeFor[int]()
		for range 253 {
			typ = reflect.SliceOf(typ)
		}
		raw := jsonMismatch(t)
		wantRebuiltMismatch(t, classify(raw, reflect.New(typ).Interface()), raw, "object", "marker")
		dst := reflect.New(reflect.SliceOf(typ)).Interface()
		wantNoJSONType(t, classify(raw, dst), "marker")
		var syntax *json.SyntaxError
		if !errors.As(classify(&json.SyntaxError{Offset: 49321}, dst), &syntax) || syntax.Offset != 0 {
			t.Fatal("expected zero offset at destination bound")
		}
	})
}

// checkRealJSONTypes compares rebuilt causes with encoding/json for ordinary destinations.
func checkRealJSONTypes(t *testing.T, decode func(string, any) error) {
	t.Helper()
	type record struct{ X int }
	type standard struct {
		Time time.Time
		Raw  json.RawMessage
		X    int
	}
	for _, tc := range []struct {
		name, body, kind string
		dst              any
	}{
		{"string", "true", "bool", new(string)},
		{"number", `"x"`, "string", new(int)},
		{"bool", "[]", "array", new(bool)},
		{"slice", "{}", "object", new([]string)},
		{"map", "[]", "array", new(map[string]int)},
		{"map key", `{"bad":1}`, "", new(map[int]int)},
		{"named struct", "true", "bool", new(record)},
		{"nested field", `{"Y":{"X":true}}`, "bool", new(struct{ Y record })},
		{"pointer field", `{"X":true}`, "bool", new(struct{ X *int })},
		{"overflow", "49321", "", new(int8)},
		{"interface overflow", "1e9999", "", new(any)},
		{"standard decoders", `{"X":true}`, "bool", new(standard)},
	} {
		t.Run("JSON real "+tc.name, func(t *testing.T) {
			t.Parallel()
			var raw *json.UnmarshalTypeError
			if !errors.As(json.Unmarshal([]byte(tc.body), tc.dst), &raw) {
				t.Fatal("expected a decoder type mismatch")
			}
			wantRebuiltMismatch(t, decode(tc.body, tc.dst), raw, tc.kind, "49321")
		})
	}
}

// checkJSONTargets exercises destinations unavailable through typed service endpoints.
func checkJSONTargets(t *testing.T, classify func(error, any) error, decode func(string, any) error) {
	t.Helper()
	t.Run("JSON map key mismatch", mapKeyMismatch(classify))
	t.Run("JSON joined errors", joinedJSONErrors(classify))
	t.Run("JSON kinds", jsonKinds(classify))
	if decode == nil {
		decode = func(body string, dst any) error {
			return classify(json.Unmarshal([]byte(body), dst), dst)
		}
	}
	t.Run("JSON typed nil before close timeout", func(t *testing.T) {
		t.Parallel()
		var raw *json.SyntaxError
		err := decode("{}", &typeTarget{err: raw})
		compareSyntax(t, t.Name(), raw, err)
		compareRaw(errors.Join(raw, timeoutError{}), wantBothFlags)(t, errors.Join(err, timeoutError{}))
	})
	t.Run("JSON dropped nil before close timeout", func(t *testing.T) {
		t.Parallel()
		err := classify((*os.SyscallError)(nil), new(int))
		wantCauseFree(t, err)
		if errors.As(err, new(*os.SyscallError)) {
			t.Fatal("expected a connection failure without a syscall error")
		}
		wantBothFlags(t, errors.Join(err, timeoutError{}))
	})
	t.Run("JSON typed nil matches", func(t *testing.T) {
		t.Parallel()
		checkNilJSON[*json.SyntaxError](t, classify)
		checkNilJSON[*json.UnmarshalTypeError](t, classify)
		checkNilJSON[*json.UnmarshalFieldError](t, classify) //nolint:staticcheck // Why: legacy custom decoders can return this type.
		checkNilJSON[*json.InvalidUnmarshalError](t, classify)
	})
	checkDecodeFlags(t, decode)
	checkJSONAs(t, classify, decode)
	checkJSONTypes(t, classify, decode)
	checkJSONDecoders(t, decode)
	checkJSONDestinations(t, classify)
	checkRealJSONTypes(t, decode)
	t.Run("JSON custom destination", func(t *testing.T) {
		t.Parallel()
		const marker = "response-marker"
		err := decode(`{"`+marker+`":1}`, &echoTarget{})
		wantNoJSONType(t, err, marker)
	})
	t.Run("JSON invalid destination", func(t *testing.T) {
		t.Parallel()
		err := decode("{}", 42)
		var invalid *json.InvalidUnmarshalError
		if !errors.As(err, &invalid) || invalid == nil {
			t.Fatal("missing invalid destination error")
		}
		if invalid.Type == nil || invalid.Type.String() != "int" {
			t.Error("lost invalid destination type")
		}
	})
}

// checkNilJSON requires a nil match without calling the nil receiver during formatting.
func checkNilJSON[T interface {
	*V
	error
}, V any](t *testing.T, classify func(error, any) error) {
	t.Helper()
	var raw T
	got := T(new(V))
	err := classify(raw, new(int))
	want := "protocol error"
	// Why: JSON v2 adds Unwrap to UnmarshalTypeError, whose nil receiver was classified as a dropped leaf.
	if _, unwraps := any(raw).(interface{ Unwrap() error }); unwraps {
		want = "connection failed"
	}
	if !errors.As(err, &got) || got != nil || err.Error() != want {
		t.Errorf("typed nil %T: got %q, want nil match with %q", raw, err.Error(), want)
	}
}

// jsonMismatch obtains a real destination type from the decoder.
func jsonMismatch(t *testing.T) *json.UnmarshalTypeError {
	t.Helper()
	var mismatch *json.UnmarshalTypeError
	if !errors.As(json.Unmarshal([]byte("{}"), new(int)), &mismatch) {
		t.Fatal("expected JSON type mismatch")
	}
	return mismatch
}

// wantRebuiltMismatch checks that the original type error was copied without its text.
func wantRebuiltMismatch(t *testing.T, err error, raw *json.UnmarshalTypeError, kind, marker string) *json.UnmarshalTypeError {
	t.Helper()
	got := wantJSONMismatch(t, err, kind, marker)
	if got == raw || got.Type != raw.Type || got.Offset != raw.Offset {
		t.Error("expected rebuilt type error with original type and offset")
	}
	return got
}

// jsonKinds checks exact kind matches, including values containing a literal.
func jsonKinds(decode func(error, any) error) func(*testing.T) {
	return func(t *testing.T) {
		t.Parallel()
		mismatch := jsonMismatch(t)
		for _, kind := range []string{"bool", "number", "string", "array", "object", "null", "number marker", "marker"} {
			t.Run(kind, func(t *testing.T) {
				t.Parallel()
				raw := &json.UnmarshalTypeError{Value: kind, Type: mismatch.Type, Offset: 9}
				want := kind
				if strings.Contains(kind, "marker") {
					want = ""
				}
				wantRebuiltMismatch(t, decode(raw, new(int)), raw, want, "marker")
			})
		}
	}
}

// wantFieldCopy requires a new field error holding only the original type.
func wantFieldCopy(t *testing.T, err error, field *json.UnmarshalFieldError, marker string) error { //nolint:staticcheck // Why: exercise legacy decoder compatibility.
	t.Helper()
	var rebuilt *json.UnmarshalFieldError //nolint:staticcheck // Why: verify compatibility with legacy decoders.
	if !errors.As(err, &rebuilt) || rebuilt == nil {
		t.Fatal("missing JSON field error")
	}
	if rebuilt == field || rebuilt.Type != field.Type || rebuilt.Key != "" || rebuilt.Field.Name != "" || strings.Contains(rebuilt.Error(), marker) {
		t.Error("expected only the JSON field type")
	}
	return rebuilt
}

// joinedJSONErrors checks the closed set of public causes independently of identity matching.
func joinedJSONErrors(decode func(error, any) error) func(*testing.T) {
	return func(t *testing.T) {
		t.Parallel()
		const marker = "response-marker"
		mismatch := jsonMismatch(t)
		mismatch.Value = "number " + marker
		field := &json.UnmarshalFieldError{Key: marker, Type: mismatch.Type} //nolint:staticcheck // Why: simulate a legacy custom decoder.
		field.Field.Name = marker
		dns := &net.DNSError{Name: marker}
		err := decode(errors.Join(dns, mismatch, field), new(int))
		if !errors.Is(err, dns) || errors.As(err, new(*net.DNSError)) {
			t.Error("non-JSON cause must match privately")
		}
		rebuilt := wantFieldCopy(t, err, field, marker)
		got := wantRebuiltMismatch(t, err, mismatch, "", marker)
		first, second := joinedPair(t, errors.Unwrap(err))
		if first != got || second != rebuilt { //nolint:errorlint // Why: only the two exact rebuilt pointers may be public.
			t.Error("unexpected public JSON causes")
		}
	}
}

// mapKeyMismatch checks that a server-chosen map key cannot escape through a JSON field path.
func mapKeyMismatch(decode func(error, any) error) func(*testing.T) {
	return func(t *testing.T) {
		t.Parallel()
		const marker = "server-map-key"
		type result struct {
			Counts map[string]int `json:"Counts"`
		}
		body := []byte(`{"Counts":{"` + marker + `":"wrong"}}`)
		dst := &result{}
		var raw *json.UnmarshalTypeError
		if !errors.As(json.Unmarshal(body, dst), &raw) || raw == nil {
			t.Fatal("expected JSON type mismatch")
		}
		injected := *raw
		injected.Field = marker
		mismatch := wantJSONMismatch(t, decode(&injected, dst), "string", marker)
		if mismatch.Offset != raw.Offset || mismatch.Type != raw.Type {
			t.Error("changed JSON offset or type")
		}
		if mismatch.Type == nil || mismatch.Type.String() != "int" {
			t.Error("lost JSON map value type")
		}
	}
}

// decodeCases checks that JSON errors keep location and destination details without body text.
func decodeCases(module, prefix, suffix, fieldType string) []networkCase {
	message := func(t *testing.T, err error) {
		t.Helper()
		if err.Error() != module+": decode response: protocol error" {
			t.Error("unexpected public decode message")
		}
	}
	const marker = "823156798231567982315679"
	return []networkCase{
		{name: "JSON largest response", body: "[", check: allOf(message, wantSyntaxOffset)},
		{name: "JSON syntax", body: "{", check: allOf(message, wantSyntaxOffset)},
		{name: "JSON number mismatch", body: prefix + marker + suffix, check: func(t *testing.T, err error) {
			t.Helper()
			message(t, err)
			kind := "number"
			if fieldType == "int" {
				// Why: integer overflow includes the rejected literal in Value.
				kind = ""
			}
			mismatch := wantJSONMismatch(t, err, kind, marker)
			if mismatch.Type == nil || mismatch.Type.String() != fieldType {
				t.Fatal("lost JSON destination type")
			}
			if mismatch.Offset != int64(len(prefix)+len(marker)) {
				t.Errorf("unexpected JSON offset %d", mismatch.Offset)
			}
		}},
	}
}

// joinedPair requires exactly two direct children.
func joinedPair(t *testing.T, err error) (error, error) {
	t.Helper()
	join, ok := err.(interface{ Unwrap() []error })
	if !ok {
		t.Fatal("missing join")
	}
	pair := join.Unwrap()
	if len(pair) != 2 {
		t.Fatalf("got %d joined causes, want two", len(pair))
	}
	return pair[0], pair[1]
}

// retryFlag implements only Temporary.
type retryFlag bool

// Error returns fixed text.
func (retryFlag) Error() string { return "retry flag" }

// Temporary returns the configured answer.
func (f retryFlag) Temporary() bool { return bool(f) }

// networkFlags supplies both answers, including on a typed nil receiver.
type networkFlags struct{ timeout, temporary bool }

// Error returns fixed text.
func (*networkFlags) Error() string { return "network flags" }

// Timeout reports a timeout for a nil receiver.
func (f *networkFlags) Timeout() bool { return f == nil || f.timeout }

// Temporary reports a retryable failure for a nil receiver.
func (f *networkFlags) Temporary() bool { return f == nil || f.temporary }

// errnoMatcher matches a refusal without reporting network flags.
type errnoMatcher struct{}

// Error returns fixed text.
func (errnoMatcher) Error() string { return "refused" }

// Is matches only the refusal sentinel.
func (errnoMatcher) Is(target error) bool { return target == syscall.ECONNREFUSED }

// flagKind names a raw error in the comparison matrix.
type flagKind struct {
	name string
	err  error
}

// flagKinds covers each method set, both values and independent custom matches.
func flagKinds() []flagKind {
	return []flagKind{
		{"plain", io.ErrUnexpectedEOF},
		{"timeout-true", timeoutOnlyError{}},
		{"timeout-false", networkLeaf{}},
		{"temporary-true", temporaryOnly{}},
		{"temporary-false", retryFlag(false)},
		{"network-ff", &networkFlags{}},
		{"network-ft", &networkFlags{temporary: true}},
		{"network-tf", &networkFlags{timeout: true}},
		{"network-tt", &networkFlags{timeout: true, temporary: true}},
		{"dns", &net.DNSError{}},
		{"deadline", context.DeadlineExceeded},
		{"refused", syscall.ECONNREFUSED},
		{"timed-out", syscall.ETIMEDOUT},
		{"reset", syscall.ECONNRESET},
		{"EMFILE", syscall.EMFILE},
		{"EACCES", syscall.EACCES},
		{"syscall-reset", &os.SyscallError{Err: syscall.ECONNRESET}},
		{"syntax", &json.SyntaxError{Offset: 3}},
		{"syntax-nil", prefixJoin{(*json.SyntaxError)(nil)}},
		{"typed-nil", (*networkFlags)(nil)},
		{"syscall-plain", &os.SyscallError{Err: io.ErrUnexpectedEOF}},
		{"projected-network", suppliedError{cause: timeoutError{}}},
		{"projected-temporary", suppliedTemporary{temporaryOnly{}}},
		{"custom-refusal", errnoMatcher{}},
		{"syscall-custom", &os.SyscallError{Err: errnoMatcher{}}},
	}
}

// flagResult records the observable answers of one errors.As lookup.
type flagResult struct{ found, timeout, temporary bool }

// callerNetwork requests the same methods through a caller-defined interface.
type callerNetwork interface{ net.Error }

// networkAnswer records only the promised net.Error lookup and its two answers.
func networkAnswer(err error) flagResult {
	network, ok := errors.AsType[net.Error](err)
	if !ok {
		return flagResult{}
	}
	var retry temporaryAsker = network
	return flagResult{found: true, timeout: network.Timeout(), temporary: retry.Temporary()}
}

// lookupFlags asks each interface independently, including when its answer is false.
func lookupFlags(err error) [4]flagResult {
	var result [4]flagResult
	result[0] = networkAnswer(err)
	var timer interface{ Timeout() bool }
	if errors.As(err, &timer) {
		result[1] = flagResult{found: true, timeout: timer.Timeout()}
	}
	var retry interface{ Temporary() bool }
	if errors.As(err, &retry) {
		result[2] = flagResult{found: true, temporary: retry.Temporary()}
	}
	var caller callerNetwork
	if errors.As(err, &caller) {
		var temporary temporaryAsker = caller
		result[3] = flagResult{found: true, timeout: caller.Timeout(), temporary: temporary.Temporary()}
	}
	return result
}

// compareFlags checks the raw and classified branches in the order callers receive them.
func compareFlags(t *testing.T, name string, raw, classified error) {
	t.Helper()
	want, got := lookupFlags(raw), lookupFlags(classified)
	for i, lookup := range []string{"net.Error", "Timeout", "Temporary", "callerNetwork"} {
		if got[i] != want[i] {
			t.Errorf("%s %s: got %+v, want %+v", name, lookup, got[i], want[i])
		}
	}
	if errors.Is(raw, context.DeadlineExceeded) != errors.Is(classified, context.DeadlineExceeded) {
		t.Errorf("%s context.DeadlineExceeded match changed", name)
	}
	compareErrno(t, name, raw, classified)
}

// compareErrno checks the first errno and its identity match.
func compareErrno(t *testing.T, name string, raw, classified error) {
	t.Helper()
	var want, got syscall.Errno
	found := errors.As(raw, &want)
	if found && errors.Is(raw, want) != errors.Is(classified, want) {
		t.Errorf("%s syscall.Errno: changed Is match for %d", name, want)
	}
	if errors.As(classified, &got) != found || got != want {
		t.Errorf("%s syscall.Errno: got %d, want %d (match %t)", name, got, want, found)
	}
}

// compareSyntax checks the first decoder match independently of any close error.
func compareSyntax(t *testing.T, name string, raw, classified error) {
	t.Helper()
	var want, got *json.SyntaxError
	if errors.As(raw, &want) != errors.As(classified, &got) || (want == nil) != (got == nil) {
		t.Errorf("%s *json.SyntaxError match or nil value changed", name)
	}
}

// wantFlagsLike requires the same interfaces and values as the expected cause.
func wantFlagsLike(raw error) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		compareFlags(t, t.Name(), raw, err)
	}
}

// checkFlagShapes enumerates every single error and both ordered pair shapes.
func checkFlagShapes(check func(string, error, error)) {
	kinds := flagKinds()
	for _, a := range kinds {
		check("single "+a.name, a.err, nil)
		for _, b := range kinds {
			check("join "+a.name+" "+b.name, errors.Join(a.err, b.err), nil)
			check("with-close "+a.name+" "+b.name, a.err, b.err)
		}
	}
}

// checkFlagMatrix compares single, joined and separately classified failures on each path.
func checkFlagMatrix(t *testing.T, transport func(error, bool) error, decode func(error, any) error, closeCause func(error) error) {
	t.Helper()
	for _, path := range []string{"request", "read", "decode"} {
		classifyClose := closeCause
		if path == "request" || classifyClose == nil {
			classifyClose = func(err error) error { return fmt.Errorf("close: %w", transport(err, false)) }
		}
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			check := func(name string, raw, closeErr error) {
				t.Helper()
				var classified error
				switch path {
				case "request":
					raw = &url.Error{Err: raw}
					classified = transport(raw, true)
				case "read":
					classified = transport(raw, false)
				case "decode":
					classified = decode(raw, nil)
					compareSyntax(t, name, raw, classified)
				}
				raw = fmt.Errorf("%s: %w", path, raw)
				classified = fmt.Errorf("%s: %w", path, classified)
				if closeErr != nil {
					raw = errors.Join(raw, fmt.Errorf("close: %w", closeErr))
					classified = errors.Join(classified, classifyClose(closeErr))
				}
				compareFlags(t, path+" "+name, raw, classified)
			}
			checkFlagShapes(check)
		})
	}
}

// checkPublicFields scans nested fields, including unexported strings and byte slices.
func checkPublicFields(t *testing.T, err error, key string) {
	t.Helper()
	pending := []reflect.Value{reflect.ValueOf(err)}
	for i := 0; i < len(pending); i++ {
		v := pending[i]
		if !v.IsValid() {
			continue
		}
		checkFieldText(t, v, key)
		pending = checkField(t, pending, v, key)
		if len(pending) > 1024 {
			t.Fatal("unbounded error fields")
		}
	}
}

// checkFieldText examines printable errors and string fields even inside private wrappers.
func checkFieldText(t *testing.T, v reflect.Value, key string) {
	t.Helper()
	if v.Kind() == reflect.String && strings.Contains(v.String(), key) {
		t.Fatal("error field contains marker")
	}
	if v.CanInterface() {
		if cause, ok := v.Interface().(error); ok && strings.Contains(fmt.Sprintf("%v %+v %#v", cause, cause, cause), key) {
			t.Fatalf("formatted %T contains marker", cause)
		}
	}
}

// checkField checks byte slices as text and queues nested values.
func checkField(t *testing.T, pending []reflect.Value, v reflect.Value, key string) []reflect.Value {
	t.Helper()
	switch {
	case v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer:
		pending = append(pending, v.Elem())
	case v.Kind() == reflect.Struct:
		for j := range v.NumField() {
			pending = append(pending, v.Field(j))
		}
	case v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8:
		if bytes.Contains(v.Bytes(), []byte(key)) {
			t.Fatal("error bytes contain marker")
		}
	case v.Kind() == reflect.Slice:
		for j := range min(v.Len(), 1025) {
			pending = append(pending, v.Index(j))
		}
	}
	return pending
}

// compareCause compares only the presence of a promised type and returns its two matches.
func compareCause[T error](t *testing.T, raw, classified error) (T, T) {
	t.Helper()
	want, found := errors.AsType[T](raw)
	got, ok := errors.AsType[T](classified)
	if ok != found {
		t.Errorf("%T match: got %t, want %t", want, ok, found)
	}
	if ok && got.Error() == "" {
		t.Errorf("empty message for %T", got)
	}
	return want, got
}

// compareTrust checks value types, printable certificates and the wrapper's own child.
func compareTrust(t *testing.T, raw, classified error, key string) {
	t.Helper()
	compareCertificates(t, raw, classified)
	want, got := compareCause[*tls.CertificateVerificationError](t, raw, classified)
	if got == nil {
		return
	}
	if got.UnverifiedCertificates != nil || got.Err == nil {
		t.Fatal("verification error kept certificates or lost its cause")
	}
	if want != nil {
		compareCertificates(t, want.Err, got.Err)
	}
	checkPublicFields(t, got, key)
}

// compareCertificates checks that each certificate error retains only its defined reason.
func compareCertificates(t *testing.T, raw, classified error) {
	t.Helper()
	_, unknown := compareCause[x509.UnknownAuthorityError](t, raw, classified)
	_, host := compareCause[x509.HostnameError](t, raw, classified)
	before, invalid := compareCause[x509.CertificateInvalidError](t, raw, classified)
	if unknown != (x509.UnknownAuthorityError{}) || host.Host != "" || invalid.Detail != "" || before.Reason != invalid.Reason {
		t.Error("unsafe trust fields or changed invalidity reason")
	}
	if _, ok := errors.AsType[x509.CertificateInvalidError](classified); ok && invalid.Cert == nil {
		t.Error("missing empty certificate")
	}
	for _, cert := range []*x509.Certificate{host.Certificate, invalid.Cert} {
		if cert != nil && !reflect.DeepEqual(cert, &x509.Certificate{}) {
			t.Error("retained certificate contents")
		}
	}
}

// compareContract checks only the promised matches against the standard library failure.
func compareContract(raw error, key string) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		for _, target := range []error{context.Canceled, context.DeadlineExceeded, io.EOF, io.ErrUnexpectedEOF} {
			if errors.Is(raw, target) != errors.Is(err, target) {
				t.Errorf("changed match for %v", target)
			}
		}
		if networkAnswer(raw) != networkAnswer(err) {
			t.Error("net.Error match or flags changed")
		}
		compareCause[*net.OpError](t, raw, err)
		compareCause[*net.DNSError](t, raw, err)
		compareErrno(t, t.Name(), raw, err)
		compareTrust(t, raw, err, key)
		checkPublicFields(t, err, key)
	}
}

// requestFailure captures the original Do error and replays its transport cause through the client.
func requestFailure(t *testing.T, parent context.Context, name, url, key string, tr *http.Transport, target error) networkCase {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/"+key+"?key="+key, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Marker", key)
	defer tr.CloseIdleConnections()
	resp, raw := (&http.Client{Transport: tr}).Do(req)
	if raw == nil {
		defer resp.Body.Close()
		t.Fatalf("%s: expected request failure", name)
	}
	if tr.ResponseHeaderTimeout != 0 && ctx.Err() != nil {
		t.Fatalf("%s: request context ended: %v", name, ctx.Err())
	}
	if target != nil && !errors.Is(raw, target) {
		t.Fatalf("%s: unexpected failure %v", name, raw)
	}
	return networkCase{name: name, cause: func(*http.Request) error { return errors.Unwrap(raw) }, check: compareContract(raw, key)}
}

// trustServer serves a throwaway certificate with the marker in both the subject and SAN.
func trustServer(t *testing.T, host string) *httptest.Server {
	t.Helper()
	signer, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	leaf := &x509.Certificate{DNSNames: []string{host}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)}
	leaf.Subject.CommonName = host
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, &signer.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: signer}}}
	server.StartTLS()
	t.Cleanup(server.Close)
	return server
}

// trustCases requires each handshake to fail for its intended reason.
func trustCases(t *testing.T, ctx context.Context, key string) []networkCase {
	t.Helper()
	host := key + ".invalid"
	server := trustServer(t, host)
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	expired := func() time.Time { return server.Certificate().NotAfter.Add(time.Hour) }
	cases := make([]networkCase, 0, 3)
	for _, tc := range []struct {
		name   string
		config *tls.Config
		child  error
	}{
		{"TLS untrusted", &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: x509.NewCertPool(), ServerName: host}, x509.UnknownAuthorityError{}},
		{"TLS hostname", &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: "wrong." + host}, x509.HostnameError{}},
		{"TLS expired", &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: host, Time: expired}, x509.CertificateInvalidError{Reason: x509.Expired}},
	} {
		c := requestFailure(t, ctx, tc.name, server.URL, key, &http.Transport{TLSClientConfig: tc.config}, nil)
		verification, ok := errors.AsType[*tls.CertificateVerificationError](c.cause(nil))
		if !ok || reflect.TypeOf(verification.Err) != reflect.TypeOf(tc.child) {
			t.Fatalf("%s: unexpected TLS failure %v", tc.name, c.cause(nil))
		}
		if invalid, ok := errors.AsType[x509.CertificateInvalidError](verification); ok && invalid.Reason != x509.Expired {
			t.Fatalf("unexpected invalidity reason %d", invalid.Reason)
		}
		c.check = allOf(c.check, wantClass("protocol error"))
		cases = append(cases, c)
	}
	return cases
}

// truncatedCase captures the read error from a response shorter than its advertised length.
func truncatedCase(t *testing.T, parent context.Context, url, key string) networkCase {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/short/"+key+"?key="+key, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Marker", key)
	resp, err := (&http.Client{Transport: &http.Transport{}}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, raw := io.ReadAll(resp.Body)
	if string(body) != key || !errors.Is(raw, io.ErrUnexpectedEOF) {
		t.Fatalf("expected marked short body, got %v", raw)
	}
	header := resp.Header
	return networkCase{name: "truncated body", respond: func(*http.Request) (*http.Response, error) {
		reader := io.MultiReader(bytes.NewReader(body), &failedBody{err: raw})
		return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(reader)}, nil
	}, check: compareContract(raw, key)}
}

// standardCases collects loopback failures before replaying them through each client.
func standardCases(t *testing.T, key string) []networkCase {
	t.Helper()
	ctx := t.Context()
	cases := trustCases(t, ctx, key)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/short/"):
			w.Header().Set("Content-Length", strconv.Itoa(len(key)+1))
			w.Header().Set("X-Marker", key)
			io.WriteString(w, key)
		case strings.HasPrefix(r.URL.Path, "/wait/"):
			<-r.Context().Done()
		default:
			panic(http.ErrAbortHandler)
		}
	}))
	defer server.Close()
	stopped, stop := context.WithCancel(ctx)
	stop()
	past, done := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer done()
	cases = append(cases,
		truncatedCase(t, ctx, server.URL, key),
		requestFailure(t, ctx, "closed before response", server.URL, key, &http.Transport{}, io.EOF),
		requestFailure(t, ctx, "response header timeout", server.URL+"/wait", key, &http.Transport{ResponseHeaderTimeout: 20 * time.Millisecond}, context.DeadlineExceeded),
		requestFailure(t, past, "context deadline", server.URL, key, &http.Transport{}, context.DeadlineExceeded),
		requestFailure(t, stopped, "context cancel", server.URL, key, &http.Transport{}, context.Canceled),
	)
	for _, tc := range []struct {
		name  string
		errno syscall.Errno
	}{{"EMFILE", syscall.EMFILE}, {"EACCES", syscall.EACCES}} {
		tr := &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) {
			return nil, &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "socket", Err: tc.errno}}
		}}
		cases = append(cases, requestFailure(t, ctx, "socket "+tc.name, server.URL, key, tr, tc.errno))
	}
	refused := requestFailure(t, ctx, "refused port", "http://127.0.0.1:0", key, &http.Transport{}, nil)
	if _, ok := errors.AsType[syscall.Errno](refused.cause(nil)); !ok {
		t.Fatalf("expected OS refusal, got %v", refused.cause(nil))
	}
	return append(cases, refused)
}

// trustProjection offers a marked verification error and its child through As only.
type trustProjection struct {
	failure *tls.CertificateVerificationError
}

// Error returns fixed text independent of the projected fields.
func (trustProjection) Error() string { return "verification" }

// As supplies the concrete matches without adding them to the unwrap tree.
func (p trustProjection) As(target any) bool {
	switch value := target.(type) {
	case **tls.CertificateVerificationError:
		*value = p.failure
	case *x509.CertificateInvalidError:
		*value, _ = errors.AsType[x509.CertificateInvalidError](p.failure.Err)
	default:
		return false
	}
	return true
}

// trustBoundaryCases checks unwrapped values, visit order, unknown reasons and unrelated children.
func trustBoundaryCases(key string) []networkCase {
	cert := &x509.Certificate{DNSNames: []string{key}}
	cert.Subject.CommonName = key
	bad := x509.CertificateInvalidError{Cert: cert, Detail: key, Reason: x509.NoValidChains}
	wrapped := &tls.CertificateVerificationError{UnverifiedCertificates: []*x509.Certificate{cert}, Err: bad}
	cases := make([]networkCase, 0, 13)
	for _, raw := range []error{
		x509.UnknownAuthorityError{Cert: cert},
		x509.HostnameError{Certificate: cert, Host: key},
		bad,
		trustProjection{wrapped},
		errors.Join(x509.CertificateInvalidError{Cert: cert, Reason: x509.Expired}, wrapped),
		errors.Join(wrapped, x509.CertificateInvalidError{Cert: cert, Reason: x509.Expired}),
	} {
		cases = append(cases, networkCase{name: fmt.Sprintf("trust %d %T", len(cases), raw), respond: failedRead(raw), check: compareContract(raw, key)})
	}
	for _, child := range []error{&url.Error{URL: key, Err: io.EOF}, &net.AddrError{Addr: key}, flate.CorruptInputError(7), textproto.ProtocolError(key), &time.ParseError{Value: key}} {
		raw := &tls.CertificateVerificationError{Err: child}
		cases = append(cases, networkCase{name: fmt.Sprintf("TLS child %T", child), respond: failedRead(raw), check: func(t *testing.T, err error) {
			t.Helper()
			got, ok := errors.AsType[*tls.CertificateVerificationError](err)
			if !ok || got.Err == nil || got.Err.Error() != "certificate verification failed" {
				t.Fatal("missing fixed verification cause")
			}
			wantNoChildren(t, got.Err)
			if errors.As(err, reflect.New(reflect.TypeOf(child)).Interface()) {
				t.Errorf("exposed TLS child %T", child)
			}
			checkPublicFields(t, got, key)
		}})
	}
	for _, reason := range []x509.InvalidReason{0x6b6579, -7} {
		raw := x509.CertificateInvalidError{Reason: reason, Detail: key}
		cases = append(cases, networkCase{name: fmt.Sprintf("unknown certificate reason %d", reason), respond: failedRead(raw), check: wantUnknownReason})
	}
	return cases
}

// wantUnknownReason checks that an undefined reason becomes a fixed unknown error.
func wantUnknownReason(t *testing.T, err error) {
	t.Helper()
	got, ok := errors.AsType[x509.CertificateInvalidError](err)
	if !ok || got.Reason != -1 || got.Detail != "" || got.Error() != "x509: unknown error" {
		t.Fatal("expected a scrubbed unknown certificate reason")
	}
}

// checkProjectionMisses checks that failed lookups leave caller-owned pointers untouched.
func checkProjectionMisses(t *testing.T, transport func(error, bool) error) {
	t.Helper()
	dial := suppliedError{cause: &net.OpError{Op: "dial", Net: "tcp", Err: io.EOF}}
	for _, err := range []error{dial, transport(dial, false)} {
		wantDial(t, err)
		dns := &net.DNSError{}
		got := dns
		if errors.As(err, &got) || got != dns {
			t.Errorf("%T projecting dial changed preset *net.DNSError", err)
		}
	}
	lookup := (*nilMatcher)(nil)
	for _, err := range []error{lookup, transport(lookup, false)} {
		wantDNSCause(t, err)
		op, call := &net.OpError{}, &os.SyscallError{}
		gotOp, gotCall := op, call
		if errors.As(err, &gotOp) || gotOp != op {
			t.Errorf("%T projecting DNS changed preset *net.OpError", err)
		}
		if errors.As(err, &gotCall) || gotCall != call {
			t.Errorf("%T projecting DNS changed preset *os.SyscallError", err)
		}
	}
}

// checkDecodeFlags compares independent decoder matches with the original error.
func checkDecodeFlags(t *testing.T, decode func(string, any) error) {
	t.Helper()
	t.Run("JSON temporary only", func(t *testing.T) {
		t.Parallel()
		err := decode("{}", &typeTarget{err: temporaryOnly{}})
		wantTemporaryOnly(t, err)
		if errors.As(err, new(net.Error)) || errors.As(err, new(timeouter)) {
			t.Error("added a decoder timeout interface")
		}
	})
	t.Run("JSON timeout only", func(t *testing.T) {
		t.Parallel()
		err := decode("{}", &typeTarget{err: timeoutOnlyError{}})
		wantTimeout(true)(t, err)
		if errors.As(err, new(net.Error)) || errors.As(err, new(temporaryAsker)) {
			t.Error("added a decoder temporary interface")
		}
	})
	t.Run("JSON network", func(t *testing.T) {
		t.Parallel()
		wantBothFlags(t, decode("{}", &typeTarget{err: timeoutError{}}))
	})
}

// exposesErrno scans every public branch without using private Is matches.
func exposesErrno(err error, v syscall.Errno) bool {
	pending := []error{err}
	for range 256 {
		if len(pending) == 0 {
			return false
		}
		node := pending[0]
		pending = pending[1:]
		if node == v { //nolint:errorlint // Why: check the exact public value independently of Is.
			return true
		}
		if join, ok := node.(interface{ Unwrap() []error }); ok {
			pending = append(pending, join.Unwrap()...)
		} else if child := errors.Unwrap(node); child != nil {
			pending = append(pending, child)
		}
	}
	return true
}

// dialFlags checks both answers on the extracted dial.
func dialFlags(timeout, temporary bool) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var op *net.OpError
		if !errors.As(err, &op) || op == nil {
			t.Fatal("missing dial")
		}
		var retry temporaryAsker = op
		if op.Timeout() != timeout || retry.Temporary() != temporary {
			t.Errorf("want dial timeout %v temporary %v", timeout, temporary)
		}
	}
}

// wantRebuiltPair checks both sanitized pointers on a truncated walk.
func wantRebuiltPair(dial *net.OpError, call *os.SyscallError) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantDial(t, err)
		wantSyscallCause(t, err)
		var op *net.OpError
		var got *os.SyscallError
		if !errors.As(err, &op) || op == dial || !errors.As(err, &got) || got == call {
			t.Error("expected fresh dial and syscall")
		}
	}
}

// panicTimer retains a custom cancellation match when Timeout panics.
type panicTimer struct{ cancelMatcher }

// Timeout simulates a broken caller method.
func (panicTimer) Timeout() bool { panic("timeout") }

// panicRetry retains a custom cancellation match when Temporary panics.
type panicRetry struct{ cancelMatcher }

// Temporary simulates a broken caller method.
func (panicRetry) Temporary() bool { panic("temporary") }

// recoveredCase compares the custom match to the original read wrapper.
func recoveredCase(name string, raw, flags error) networkCase {
	return networkCase{name: name, respond: failedRead(raw), check: func(t *testing.T, err error) {
		t.Helper()
		original := fmt.Errorf("read response: %w", raw)
		wantCanceled(t, original)
		wantCanceled(t, err)
		wantCauseFree(t, errors.Unwrap(err))
		compareFlags(t, name, flags, err)
	}}
}

// nilView supplies a timeout without implementing error.
type nilView struct{}

// Timeout reports an independent answer on a nil receiver.
func (*nilView) Timeout() bool { return true }

// Unwrap supplies a child whose own methods panic.
func (*nilView) Unwrap() error { return (*os.SyscallError)(nil) }

// nilMatcher supplies independent matches even on a nil receiver.
type nilMatcher struct{}

// Error returns fixed text.
func (*nilMatcher) Error() string { return "nil matcher" }

// Is matches cancellation without inspecting the receiver.
func (*nilMatcher) Is(target error) bool { return target == context.Canceled }

// Unwrap supplies a distinct sentinel without inspecting the receiver.
func (*nilMatcher) Unwrap() error { return io.EOF }

// As supplies a diagnostic through a nil receiver.
func (*nilMatcher) As(target any) bool {
	p, ok := target.(**net.DNSError)
	if ok {
		*p = &net.DNSError{Err: "lookup failed", IsNotFound: true}
	}
	return ok
}

// compareRaw checks the same observable answer before and after classification.
func compareRaw(raw error, check func(*testing.T, error)) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		check(t, raw)
		check(t, err)
	}
}

// branchCases checks independent matches on original and projected causes.
func branchCases() []networkCase {
	request := func(name string, raw error, check func(*testing.T, error)) networkCase {
		return networkCase{name: name, cause: func(*http.Request) error { return raw }, check: compareRaw(&url.Error{Err: raw}, check)}
	}
	nilJoin := prefixJoin{context.Canceled, (*os.SyscallError)(nil), io.EOF}
	call := &os.SyscallError{Err: os.ErrDeadlineExceeded}
	dial := &net.OpError{Err: errors.Join(syscall.ECONNRESET, &os.SyscallError{Err: syscall.ETIMEDOUT})}
	view := suppliedError{cause: &nilView{}}
	broken := suppliedError{cause: &net.OpError{Err: (*os.SyscallError)(nil)}}
	projected := suppliedError{cause: &net.OpError{Err: errors.Join((*os.SyscallError)(nil), syscall.ETIMEDOUT)}}
	split := errors.Join(timeoutOnlyError{}, temporaryError{})
	return []networkCase{
		request("timeout wrapper over cancel and typed nil dial error", wrapError{err: errors.Join(context.Canceled, (*net.OpError)(nil)), timeout: true}, allOf(wantCancelTimeout(true), wantNotTemporary)),
		request("typed nil Timeout", (*loopError)(nil), wantNetAnswer(true)),
		request("typed nil Is", (*nilMatcher)(nil), wantCanceled),
		request("typed nil As", (*nilMatcher)(nil), wantDNSCause),
		request("typed nil Unwrap", (*nilMatcher)(nil), wantEOF),
		request("URL before typed nil and timeout", errors.Join((*net.OpError)(nil), timeoutError{}), wantNetAnswer(false)),
		{name: "transport typed nil sibling", cause: func(*http.Request) error { return nilJoin }, check: allOf(wantCanceled, wantEOF)},
		{name: "body typed nil sibling", respond: failedRead(nilJoin), check: allOf(wantCanceled, wantEOF, wantMatch((*os.SyscallError)(nil)))},
		{name: "body typed nil before matcher", respond: failedRead(prefixJoin{(*net.OpError)(nil), cancelMatcher{}}), check: wantCanceled},
		{name: "body separate timeout answer", respond: failedRead(split), check: allOf(wantTimeout(true), wantNetTemporary(true))},
		{name: "body joined dial children", respond: failedRead(dial), check: wantDialChildren},
		branchErrnoCase(),
		{name: "body direct syscall", respond: failedRead(&net.OpError{Err: call}), check: deadlinePair(true, true)},
		{name: "body wrapped syscall", respond: failedRead(&net.OpError{Err: fmt.Errorf("wrapped: %w", call)}), check: deadlinePair(false, true)},
		{name: "body wrapped OS deadline", respond: failedRead(&net.OpError{Err: &os.SyscallError{Err: fmt.Errorf("wrapped: %w", os.ErrDeadlineExceeded)}}), check: deadlinePair(false, false)},
		{name: "body dial wrapped OS deadline", respond: failedRead(&net.OpError{Err: fmt.Errorf("wrapped: %w", os.ErrDeadlineExceeded)}), check: allOf(dialFlags(false, false), wantDialDeadline)},
		dnsDeadlineCase("body DNS deadline", true),
		dnsDeadlineCase("body DNS sibling deadline", false),
		projectionCase("body projected syscall", false),
		{name: "body projected syscall under dial", respond: failedRead(&net.OpError{Err: suppliedError{cause: &os.SyscallError{Err: syscall.ECONNREFUSED}}}), check: wantProjectedChild},
		{name: "body projected timeout view over dropped nil", respond: failedRead(view), check: compareRaw(view, wantTimeout(true))},
		{name: "body projected dial panic beside cancel", respond: failedRead(errors.Join(broken, context.Canceled)), check: allOf(wantCanceled, wantClass("canceled"))},
		{name: "body projected dial over dropped nil", respond: failedRead(projected), check: compareRaw(projected, allOf(wantNetAnswer(false), dialFlags(false, false)))},
		{name: "body nil flag panic before timeout", respond: failedRead(prefixJoin{(*timeoutError)(nil), timeoutError{}}), check: wantBothFlags},
		{name: "body typed nil beside timeout", respond: failedRead(prefixJoin{(*net.OpError)(nil), timeoutError{}}), check: wantBothFlags},
		projectionCase("body projected dial", true),
		visitedPair(syscall.ECONNREFUSED, false), visitedPair(syscall.ECONNREFUSED, true),
		visitedPair(syscall.ETIMEDOUT, false), visitedPair(syscall.ETIMEDOUT, true),
	}
}

// branchErrnoCase compares visit order inside both rebuilt network branches.
func branchErrnoCase() networkCase {
	pair := errors.Join(syscall.ETIMEDOUT, syscall.ECONNREFUSED)
	dial := &net.OpError{Err: errors.Join(syscall.ECONNRESET, &os.SyscallError{Err: pair})}
	return networkCase{name: "body branch errno order", respond: failedRead(dial), check: func(t *testing.T, err error) {
		t.Helper()
		var op *net.OpError
		var call *os.SyscallError
		if !errors.As(err, &op) || !errors.As(op, &call) {
			t.Fatal("missing nested syscall")
		}
		compareErrno(t, "dial", dial, op)
		compareErrno(t, "syscall", pair, call)
		for _, branch := range []error{op, call} {
			wantMatch(syscall.ETIMEDOUT)(t, branch)
			wantMatch(syscall.ECONNREFUSED)(t, branch)
		}
		if errors.Is(call, syscall.ECONNRESET) {
			t.Error("syscall inherited dial-only errno")
		}
	}}
}

// wantDialChildren checks membership independently on both typed causes.
func wantDialChildren(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	var call *os.SyscallError
	if !errors.As(err, &op) || !errors.As(op, &call) {
		t.Fatal("missing nested syscall")
	}
	wantMatch(syscall.ECONNRESET)(t, op)
	wantMatch(syscall.ETIMEDOUT)(t, op)
	if op.Timeout() || !call.Timeout() || errors.Is(call, syscall.ECONNRESET) {
		t.Error("joined dial changed syscall ownership or timeout")
	}
}

// wantDialDeadline requires the OS sentinel on the extracted dial.
func wantDialDeadline(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	if !errors.As(err, &op) || !errors.Is(op, os.ErrDeadlineExceeded) {
		t.Error("missing dial deadline")
	}
}

// deadlinePair checks each timeout independently of the OS deadline match.
func deadlinePair(dial, sys bool) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantDialDeadline(t, err)
		var op *net.OpError
		var call *os.SyscallError
		if !errors.As(err, &op) || !errors.As(op, &call) {
			t.Fatal("missing nested syscall")
		}
		if op.Timeout() != dial || call.Timeout() != sys || !errors.Is(call, os.ErrDeadlineExceeded) {
			t.Error("changed deadline answers")
		}
	}
}

// visitedPair places a complete branch before an optional cutoff.
func visitedPair(errno syscall.Errno, cut bool) networkCase {
	call := &os.SyscallError{Err: errno}
	op := &net.OpError{Err: call}
	join := prefixJoin{op}
	if cut {
		join = append(join, &singleCycle{})
	}
	return networkCase{name: fmt.Sprintf("body visited pair %d cut %t", errno, cut), respond: failedRead(join), check: func(t *testing.T, err error) {
		t.Helper()
		wantRebuiltPair(op, call)(t, err)
		var got *net.OpError
		var nested, outer *os.SyscallError
		if !errors.As(err, &got) || !errors.As(got, &nested) || !errors.As(err, &outer) {
			t.Fatal("lost visited pair")
		}
		for _, cause := range []error{got, nested, outer} {
			wantMatch(errno)(t, cause)
			wantTimeout(errno.Timeout())(t, cause)
		}
	}}
}

// dnsDeadlineCase keeps a deadline only on its own DNS branch.
func dnsDeadlineCase(name string, own bool) networkCase {
	dns := &net.DNSError{IsNotFound: true, Name: "private", Server: "private"}
	var raw error = dns
	if own {
		dns.UnwrapErr = fmt.Errorf("lookup: %w", context.DeadlineExceeded)
	} else {
		raw = errors.Join(dns, context.DeadlineExceeded)
	}
	return networkCase{name: name, respond: failedRead(raw), check: func(t *testing.T, err error) {
		t.Helper()
		wantDNSCause(t, err)
		wantMatch(context.DeadlineExceeded)(t, err)
		var got *net.DNSError
		if !errors.As(err, &got) || errors.Is(got, context.DeadlineExceeded) != own {
			t.Error("wrong DNS deadline ownership")
		}
	}}
}

// wantProjectedChild checks the dial's own custom lookup without promoting a match.
func wantProjectedChild(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	if !errors.As(err, &op) {
		t.Fatal("missing dial")
	}
	wantSyscallCause(t, op)
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(op, syscall.ECONNREFUSED) {
		t.Error("projected child added a refusal match")
	}
}

// projectionCase keeps a typed diagnostic separate from request matches.
func projectionCase(name string, dial bool) networkCase {
	raw := suppliedError{cause: &os.SyscallError{Err: syscall.ECONNREFUSED}}
	if dial {
		raw.cause = &net.OpError{Err: syscall.ECONNREFUSED}
	}
	return networkCase{name: name, respond: failedRead(raw), check: func(t *testing.T, err error) {
		t.Helper()
		if dial {
			wantDial(t, err)
		} else {
			wantSyscallCause(t, err)
		}
		if errors.Is(err, syscall.ECONNREFUSED) != errors.Is(raw, syscall.ECONNREFUSED) {
			t.Error("projected refusal became a request match")
		}
	}}
}

// countedMatcher records even unsuccessful private matches.
type countedMatcher struct {
	cancelMatcher
	calls int
}

// Is counts every target before delegating.
func (m *countedMatcher) Is(target error) bool {
	m.calls++
	return m.cancelMatcher.Is(target)
}

// discardedCloseBody fails independently on read and close.
type discardedCloseBody struct {
	*failedBody
	closed bool
}

// Close supplies a timeout which the client discards.
func (b *discardedCloseBody) Close() error {
	b.closed = true
	return context.DeadlineExceeded
}

// discardedCloseCase verifies that only the read failure reaches callers.
func discardedCloseCase() networkCase {
	body := &discardedCloseBody{failedBody: &failedBody{err: io.ErrUnexpectedEOF}}
	return networkCase{name: "discarded close deadline", respond: func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: body}, nil
	}, check: func(t *testing.T, err error) {
		t.Helper()
		if !body.closed {
			t.Error("response body was not closed")
		}
		wantMatch(io.ErrUnexpectedEOF)(t, err)
		compareFlags(t, "discarded close", io.ErrUnexpectedEOF, err)
	}}
}

// joinedCases exercises independent read, decode and close answers on clients that join failures.
func joinedCases(key string, body func(io.Reader, error) io.ReadCloser) []networkCase {
	if body == nil {
		return []networkCase{discardedCloseCase()}
	}
	response := func(reader io.Reader, cause error) roundTripFunc {
		return func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: body(reader, cause)}, nil
		}
	}
	readCase := func(name string, read, closeErr error) networkCase {
		return networkCase{name: name, respond: response(&failedBody{err: read}, closeErr), check: wantJoinedFlags(read, closeErr)}
	}
	decode := func(name string, cause error) networkCase {
		return networkCase{name: "JSON syntax with close " + name, respond: response(strings.NewReader("{"), cause), check: allOf(wantSyntaxOffset, wantMatch(cause), wantCloseFlags(cause))}
	}
	sentinel := errors.New("close failed")
	closeCase := func(name string, cause error, class string, match bool) networkCase {
		return networkCase{name: name, respond: response(&failedBody{err: io.ErrUnexpectedEOF}, cause), check: func(t *testing.T, err error) {
			t.Helper()
			wantClass("close response body: "+class)(t, err)
			if !errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, sentinel) != match {
				t.Error("unexpected read or close sentinel match")
			}
		}}
	}
	dns := &net.DNSError{Err: key, Name: key, IsTimeout: true, IsNotFound: true}
	quoted := closeCase("close quotes key", errors.Join(sentinel, dns), "timeout", true)
	quoted.check = allOf(quoted.check, wantDNSCause, wantBothFlags, wantCloseFlags(dns))
	matcher := &countedMatcher{}
	truncated := closeCase("close truncated matcher", errors.Join(matcher, &singleCycle{}), "protocol error", false)
	truncated.check = allOf(truncated.check, func(t *testing.T, err error) {
		t.Helper()
		_, closeErr := joinedPair(t, err)
		compareFlags(t, "truncated close", nil, closeErr)
		if errors.Is(err, context.Canceled) || matcher.calls != 0 {
			t.Error("called truncated matcher")
		}
	})
	return []networkCase{
		quoted, truncated,
		decode("deadline", context.DeadlineExceeded),
		decode("timeout", timeoutOnlyError{}),
		{name: "read typed nil before close timeout", respond: response(&failedBody{err: (*json.SyntaxError)(nil)}, timeoutError{}), check: compareRaw(errors.Join((*json.SyntaxError)(nil), timeoutError{}), wantBothFlags)},
		{name: "read dropped nil before close timeout", respond: response(&failedBody{err: (*os.SyscallError)(nil)}, timeoutError{}), check: wantBothFlags},
		{name: "read Is panic before close timeout", respond: response(&failedBody{err: (*cancelMatcher)(nil)}, timeoutError{}), check: allOf(wantBothFlags, wantMatch((*cancelMatcher)(nil)), wantCloseFlags(timeoutError{}))},
		{name: "read 65 wrappers before close timeout", respond: response(&failedBody{err: longPlainError()}, timeoutError{}), check: allOf(wantBothFlags, wantCloseFlags(timeoutError{}))},
		readCase("read temporary before close deadline", temporaryOnly{}, context.DeadlineExceeded),
		readCase("read network before close timeout", temporaryError{}, &timeoutError{}),
		{name: "plain read before close As temporary", respond: response(&failedBody{err: io.ErrUnexpectedEOF}, suppliedTemporary{temporaryOnly{}}), check: wantCloseFlags(temporaryOnly{})},
		closeCase("close typed nil sibling", prefixJoin{(*os.SyscallError)(nil), sentinel}, "protocol error", true),
		closeCase("close Is panic", (*cancelMatcher)(nil), "connection failed", false),
		closeCase("close Unwrap panic", (*net.OpError)(nil), "connection failed", false),
		closeCase("close unwrap cycle", errors.Join(sentinel, &singleCycle{}), "protocol error", true),
	}
}

// wantJoinedFlags checks each direct child and the first answers across the join.
func wantJoinedFlags(read, closeErr error) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		first, second := joinedPair(t, err)
		compareFlags(t, "read", read, first)
		wantMatch(closeErr)(t, second)
		compareFlags(t, "close", closeErr, second)
		compareFlags(t, "joined", errors.Join(read, closeErr), err)
	}
}

// wantCloseFlags verifies which branch supplied the public network answer.
func wantCloseFlags(raw error) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		first, last := joinedPair(t, err)
		if errors.As(first, new(net.Error)) {
			t.Error("plain failure masked close flags")
		}
		compareFlags(t, "close", raw, last)
		compareFlags(t, "joined close", raw, err)
	}
}

// temporaryOnly reports a retryable read failure without implementing net.Error.
type temporaryOnly struct{}

// Error returns fixed text.
func (temporaryOnly) Error() string { return "retry read" }

// Temporary reports a retryable failure.
func (temporaryOnly) Temporary() bool { return true }

// suppliedTemporary provides a Temporary match without exposing it through Unwrap.
type suppliedTemporary struct{ value interface{ Temporary() bool } }

// Error returns fixed text.
func (suppliedTemporary) Error() string { return "read failed" }

// As supplies the independent temporary answer.
func (e suppliedTemporary) As(target any) bool {
	p, ok := target.(*interface{ Temporary() bool })
	if ok {
		*p = e.value
	}
	return ok
}

// wantTemporaryOnly checks the caller's independent Temporary answer.
func wantTemporaryOnly(t *testing.T, err error) {
	t.Helper()
	var temporary interface{ Temporary() bool }
	if !errors.As(err, &temporary) || !temporary.Temporary() {
		t.Error("lost temporary-only read failure")
	}
}

// responseCases checks client sentinels and caller-provided network answers.
func responseCases(key string) []networkCase {
	caller := callerError{timeoutError{text: key}}
	check := allOf(wantBothFlags, wantMatch(io.ErrUnexpectedEOF))
	return []networkCase{
		{name: "transport caller network flags", cause: func(*http.Request) error { return caller }, check: check},
		{name: "body As temporary only", respond: failedRead(suppliedTemporary{temporaryOnly{}}), check: wantFlagsLike(temporaryOnly{})},
		{name: "body As temporary cycle", respond: failedRead(suppliedTemporary{struct {
			temporaryOnly
			*singleCycle
		}{singleCycle: &singleCycle{}}}), check: wantFlagsLike(retryFlag(false))},
		{name: "body temporary only", respond: failedRead(temporaryOnly{}), check: wantFlagsLike(temporaryOnly{})},
		{name: "body caller network flags", respond: failedRead(caller), check: check},
		{name: "body closed connection", respond: failedRead(net.ErrClosed), check: wantMatch(net.ErrClosed)},
		{name: "body read after close", respond: failedRead(http.ErrBodyReadAfterClose), check: wantMatch(http.ErrBodyReadAfterClose)},
		{name: "body closed file", respond: failedRead(os.ErrClosed), check: wantMatch(os.ErrClosed)},
		{name: "body gzip checksum", respond: failedRead(gzip.ErrChecksum), check: wantMatch(gzip.ErrChecksum)},
		{name: "body gzip header", respond: failedRead(gzip.ErrHeader), check: wantMatch(gzip.ErrHeader)},
		{name: "body closed pipe", respond: failedRead(io.ErrClosedPipe), check: wantMatch(io.ErrClosedPipe)},
		{name: "transport scheme mismatch", cause: func(*http.Request) error { return http.ErrSchemeMismatch }, check: wantMatch(http.ErrSchemeMismatch)},
	}
}

// identityCases exercises caller errors and standard matches outside the rebuilt causes.
func identityCases(key string) []networkCase {
	stop := errors.New("caller stopped request")
	private := timeoutError{text: key}
	return []networkCase{
		{name: "transport caller cancel cause", respond: func(r *http.Request) (*http.Response, error) {
			ctx, cancel := context.WithCancelCause(r.Context())
			cancel(stop)
			return (&http.Transport{}).RoundTrip(r.WithContext(ctx))
		}, check: wantMatch(stop)},
		dialErrnoCase("dial EACCES", syscall.EACCES, wantMatch(os.ErrPermission)),
		dialErrnoCase("dial EPIPE", syscall.EPIPE),
		dialErrnoCase("dial EADDRNOTAVAIL", syscall.EADDRNOTAVAIL),
		{name: "body line too long", respond: failedRead(http.ErrLineTooLong), check: wantMatch(http.ErrLineTooLong)},
		{name: "body refusal via Is", respond: failedRead(errnoMatcher{}), check: allOf(wantClass("connection failed"), wantMatch(syscall.ECONNREFUSED), wantFlagsLike(errnoMatcher{}))},
		{name: "body custom Is", respond: failedRead(http.ErrNotSupported), check: wantMatch(errors.ErrUnsupported)},
		{name: "body private identity", respond: failedRead(prefixJoin{private, &private}), check: func(t *testing.T, err error) {
			t.Helper()
			wantMatch(private)(t, err)
			if !errors.Is(err, &private) || errors.Is(err, &timeoutError{text: key}) {
				t.Error("expected only the original pointer to match")
			}
			cause := errors.Unwrap(err)
			if errors.As(err, new(timeoutError)) || errors.As(err, new(*timeoutError)) || errors.Unwrap(cause) != nil {
				t.Error("exposed the private cause")
			}
			if strings.Contains(fmt.Sprintf("%#v", cause), key) {
				t.Error("formatted the private cause")
			}
		}},
	}
}

// dialErrnoCase checks the request match independently of the rebuilt dial and syscall.
func dialErrnoCase(name string, errno syscall.Errno, checks ...func(*testing.T, error)) networkCase {
	checks = append(checks, wantDial, wantSyscallCause, wantMatch(errno), func(t *testing.T, err error) {
		t.Helper()
		compareErrno(t, name, errno, err)
		if call, ok := errors.AsType[*os.SyscallError](err); ok {
			compareErrno(t, name, errno, call)
		}
	})
	return networkCase{name: name, cause: func(*http.Request) error {
		return &net.OpError{Op: "dial", Err: &os.SyscallError{Syscall: "connect", Err: errno}}
	}, check: allOf(checks...)}
}

// singleCycle unwraps to itself without consulting Error.
type singleCycle struct{}

// Error panics if the classifier tries to format the cycle.
func (*singleCycle) Error() string { panic("formatted a foreign error") }

// Unwrap repeats the same cause.
func (e *singleCycle) Unwrap() error { return e }

// listCycle places a readable sentinel before a cycle and another after it.
type listCycle struct{}

// Error returns a fixed message.
func (*listCycle) Error() string { return "list cycle" }

// Unwrap leaves EOF beyond every finite depth-first prefix.
func (e *listCycle) Unwrap() []error { return []error{context.Canceled, e, io.EOF} }

// networkLeaf holds a slice behind an interface and reports a timeout.
type networkLeaf struct{ v any }

// Error returns fixed text.
func (networkLeaf) Error() string { return "network leaf" }

// Timeout reports a timeout without implementing net.Error.
func (e networkLeaf) Timeout() bool { return e.v != nil }

// prefixJoin keeps earlier HTTP wrappers from formatting the children before classification.
type prefixJoin []error

// Error returns a fixed message.
func (prefixJoin) Error() string { return "network failure" }

// Unwrap exposes the original branches to the classifier.
func (j prefixJoin) Unwrap() []error { return j }

// forbiddenMethods fails the test if a truncated walk invokes any foreign method after Unwrap.
type forbiddenMethods struct{ t *testing.T }

// Error reports unexpected formatting.
func (e forbiddenMethods) Error() string { e.t.Error("called Error"); return "unexpected" }

// Is reports unexpected matching.
func (e forbiddenMethods) Is(error) bool { e.t.Error("called Is"); return false }

// As reports unexpected type matching.
func (e forbiddenMethods) As(any) bool { e.t.Error("called As"); return false }

// Timeout reports unexpected timeout delegation.
func (e forbiddenMethods) Timeout() bool { e.t.Error("called Timeout"); return true }

// Temporary reports unexpected temporary delegation.
func (e forbiddenMethods) Temporary() bool { e.t.Error("called Temporary"); return true }

// prefixCases exercises the trusted flags and identities available before a cutoff.
func prefixCases(t *testing.T, extra int) []networkCase {
	t.Helper()
	foreign := forbiddenMethods{t}
	cut := func(leaf error) roundTripFunc {
		return failedRead(prefixJoin{foreign, leaf, &singleCycle{}})
	}
	call := &os.SyscallError{Syscall: "connect", Err: syscall.EACCES}
	dial := &net.OpError{Op: "dial", Err: call}
	visited := errors.New("visited")
	unseen := errors.New("unseen")
	wide := make(prefixJoin, 64)
	for i := range wide {
		wide[i] = io.EOF
	}
	last := errors.New("last visited")
	wide[0], wide[1], wide[62-extra], wide[63-extra] = foreign, visited, last, unseen
	aliases := prefixJoin{syscall.EEXIST, syscall.ENOENT, syscall.ENOSYS}
	var fallback error
	if extra != 0 {
		// Why: OMDb classifies DoRawURL failures as request failures.
		fallback = &networkFlags{}
	}
	return []networkCase{
		recoveredCase("body recovered Timeout matcher", panicTimer{}, fallback),
		recoveredCase("body recovered Temporary matcher", panicRetry{}, fallback),
		{name: "cut with errno aliases", respond: cut(aliases), check: allOf(wantMatch(os.ErrExist), wantMatch(os.ErrNotExist), wantMatch(errors.ErrUnsupported))},
		{name: "cut with dial identity", respond: cut(dial), check: allOf(wantMatch(dial), wantMatch(call), wantMatch(syscall.EACCES), wantMatch(os.ErrPermission), wantNoCustomCancel, wantRebuiltPair(dial, call))},
		{name: "cut with caller identity", respond: failedRead(wide), check: func(t *testing.T, err error) {
			t.Helper()
			if !errors.Is(err, visited) || !errors.Is(err, last) || errors.Is(err, unseen) {
				t.Error("caller match crossed the visit limit")
			}
		}},
		{name: "cut before foreign methods", respond: cut(io.EOF), check: allOf(wantEOF, wantFlagsLike(fallback))},
		{name: "cut with negative errno flags", respond: cut(syscall.Errno(12345)), check: wantNetTemporary(false)},
		{name: "cut with errno", respond: cut(syscall.ETIMEDOUT), check: allOf(wantBothFlags, wantMatch(syscall.ETIMEDOUT))},
		{name: "cut with dns", respond: cut(&net.DNSError{IsTemporary: true}), check: allOf(wantNetTemporary(true), wantDNSTemporary)},
		{name: "cut with os deadline", respond: cut(os.ErrDeadlineExceeded), check: allOf(wantBothFlags, wantOSDeadline)},
		{name: "cut with context deadline", respond: cut(context.DeadlineExceeded), check: allOf(wantBothFlags, wantMatch(context.DeadlineExceeded))},
		{name: "cut after short dial branch", respond: failedRead(prefixJoin{&net.OpError{Err: foreign}, &singleCycle{}}), check: allOf(wantDial, wantNetTemporary(false))},
	}
}

// longPlainError exceeds the walk limit before reaching any flag source.
func longPlainError() error {
	var err error = timeoutError{}
	for range 65 {
		err = fmt.Errorf("wrapped: %w", err)
	}
	return err
}

// boundaryCases exercises both cyclic forms and the separation of matching from exposure.
func boundaryCases() []networkCase {
	return []networkCase{
		{name: "timeout leaf with slice field", respond: func(*http.Request) (*http.Response, error) {
			body := &failedBody{err: networkLeaf{v: []byte("leaf")}}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}, nil
		}, check: allOf(wantClass("timeout"), wantFlagsLike(timeoutOnlyError{}))},
		{name: "request Is panic", cause: func(*http.Request) error { return (*cancelMatcher)(nil) }, check: wantFailure},
		{name: "request 65 wrappers", cause: func(*http.Request) error { return longPlainError() }, check: wantNetTemporary(false)},
		{name: "single unwrap cycle", cause: func(*http.Request) error {
			return &singleCycle{}
		}, check: wantClass("protocol error")},
		{name: "list unwrap cycle", cause: func(*http.Request) error {
			return &listCycle{}
		}, check: func(t *testing.T, err error) {
			t.Helper()
			wantCanceled(t, err)
			wantClass("canceled")(t, err)
			if errors.Is(err, io.EOF) {
				t.Error("kept EOF beyond the cycle")
			}
		}},
		{name: "allowed errnos and unexpected eof", cause: func(*http.Request) error {
			return errors.Join(syscall.Errno(12345), syscall.ECONNRESET, syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ETIMEDOUT, io.ErrUnexpectedEOF)
		}, check: func(t *testing.T, err error) {
			t.Helper()
			wantPrivateErrno(12345, true)(t, err)
			wantClass("timeout")(t, err)
			for _, target := range []error{syscall.ECONNRESET, syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ETIMEDOUT, io.ErrUnexpectedEOF} {
				if !errors.Is(err, target) {
					t.Errorf("missing cause %v", target)
				}
			}
		}},
	}
}

// wantClass checks that the public message ends in the expected fixed class.
func wantClass(class string) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		if !strings.HasSuffix(err.Error(), ": "+class) {
			t.Errorf("expected class %q, got %v", class, err)
		}
	}
}

// directTimeout delegates to a network error held in a named field.
type directTimeout struct{ cause net.Error }

// Error returns a fixed message.
func (directTimeout) Error() string { return "network failure" }

// Timeout asks the cause, which may be a typed nil.
func (e directTimeout) Timeout() bool { return e.cause.Timeout() }

// failedBody records whether the client read the response before returning an error.
type failedBody struct {
	err  error
	read bool
}

// Read reports the injected failure without returning data.
func (b *failedBody) Read([]byte) (int, error) {
	b.read = true
	return 0, b.err
}

// bodyReadCase checks that the read failure quotes the request carrying the expected key.
func bodyReadCase(key, param, prefix string) networkCase {
	var body failedBody
	var hasKey bool
	return networkCase{name: "body read quotes request query", respond: func(r *http.Request) (*http.Response, error) {
		hasKey = r.URL.Query().Get(param) == key
		if param == "" {
			hasKey = strings.HasPrefix(r.URL.Path, "/"+key+"/")
		}
		body.err = errors.New("malformed trailer " + r.URL.String())
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(&body)}, nil
	}, check: func(t *testing.T, err error) {
		t.Helper()
		if !body.read {
			t.Error("client did not read the response body")
		}
		if !hasKey {
			t.Error("request missing the expected key")
		}
		if !strings.HasPrefix(err.Error(), prefix) {
			t.Error("wrong operation for response read failure")
		}
		wantClass("protocol error")(t, err)
	}}
}

// limitCase counts the client wrappers before placing EOF and unexpected EOF at nodes 64 and 65.
func limitCase(clientWrappers int) networkCase {
	return networkCase{name: "cause limit at node 64", cause: func(*http.Request) error {
		err := errors.Join(io.EOF, io.ErrUnexpectedEOF)
		for range 62 - clientWrappers {
			err = wrapError{err: err}
		}
		return err
	}, check: func(t *testing.T, err error) {
		t.Helper()
		wantEOF(t, err)
		if errors.Is(err, io.ErrUnexpectedEOF) {
			t.Error("kept sentinel at node 65")
		}
	}}
}

// typedCases exercises timeout selection, independent typed causes and sequential unwrapping.
func typedCases() []networkCase {
	return []networkCase{
		{name: "body timeout without temporary", respond: func(r *http.Request) (*http.Response, error) {
			body := &failedBody{err: wrapError{err: errors.New(r.URL.String()), timeout: true}}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}, nil
		}, check: allOf(wantClass("timeout"), wantFlagsLike(timeoutOnlyError{}))},
		{name: "body prefers network error", respond: func(*http.Request) (*http.Response, error) {
			body := &failedBody{err: wrapError{err: temporaryError{}, timeout: true}}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(body)}, nil
		}, check: wantNetTemporary(true)},
		{name: "separate dial and syscall errnos", cause: func(*http.Request) error {
			return errors.Join(&net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, &os.SyscallError{Syscall: "read", Err: syscall.ETIMEDOUT})
		}, check: wantSeparateErrnos},
		{name: "dial after unrelated syscall", cause: func(*http.Request) error {
			other := &os.SyscallError{Syscall: "read", Err: syscall.ECONNRESET}
			nested := &os.SyscallError{Syscall: "connect", Err: syscall.ETIMEDOUT}
			dial := &net.OpError{Op: "dial", Err: errors.Join(nested, syscall.ECONNREFUSED)}
			return errors.Join(other, dial)
		}, check: wantNestedErrno},
		{name: "dial and syscall keep dns timeout", cause: func(r *http.Request) error {
			dns := &net.DNSError{Name: r.URL.String(), IsTimeout: true}
			return &net.OpError{Op: "dial", Err: &os.SyscallError{Syscall: "connect", Err: dns}}
		}, check: allOf(wantDNSTimeout(true, true), wantTypedTimeout)},
		{name: "dial and syscall keep dns timeout over refusal and deadline", cause: func(r *http.Request) error {
			dns := &net.DNSError{Name: r.URL.String(), IsTimeout: true, UnwrapErr: errors.Join(syscall.ECONNREFUSED, context.DeadlineExceeded)}
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: dns}}
		}, check: allOf(wantRefused, wantSyscallCause, wantExtractedTimeoutRefused)},
		{name: "dial keeps os deadline", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Err: os.ErrDeadlineExceeded}
		}, check: allOf(wantDial, wantDialOSDeadline)},
		contextDialCase("dial with wrapped context deadline", func(*http.Request) error {
			return &net.OpError{Op: "dial", Err: fmt.Errorf("dial: %w", context.DeadlineExceeded)}
		}),
		contextDialCase("dial with expired context", func(r *http.Request) error {
			ctx, cancel := context.WithDeadline(r.Context(), time.Unix(0, 0))
			defer cancel()
			var dialer net.Dialer
			conn, err := dialer.DialContext(ctx, "tcp", "127.0.0.1:1")
			if err == nil {
				return errors.Join(errors.New("unexpected successful dial"), conn.Close())
			}
			return err
		}),
		{name: "unwrap joined sentinels", cause: func(*http.Request) error {
			return errors.Join(io.EOF, context.Canceled)
		}, check: allOf(wantCanceled, wantEOF, wantJoined)},
	}
}

// wantNestedErrno checks the first syscall and the dial's nested syscall independently.
func wantNestedErrno(t *testing.T, err error) {
	t.Helper()
	var first, nested *os.SyscallError
	if !errors.As(err, &first) {
		t.Fatal("missing first syscall")
	}
	wantOnlyErrno(t, first, syscall.ECONNRESET, syscall.ETIMEDOUT, syscall.ECONNREFUSED)
	var op *net.OpError
	if !errors.As(err, &op) || !errors.As(op, &nested) {
		t.Fatal("missing dial or nested syscall")
	}
	if errors.Is(op, syscall.ECONNRESET) {
		t.Error("dial borrowed the first syscall's reset errno")
	}
	wantOnlyErrno(t, nested, syscall.ETIMEDOUT, syscall.ECONNRESET, syscall.ECONNREFUSED)
	if op.Timeout() || !nested.Timeout() || !errors.Is(op, syscall.ECONNREFUSED) {
		t.Error("dial lost its sibling refusal or changed a timeout")
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		t.Error("request lost the sibling refusal")
	}
}

// wantOnlyErrno checks that a syscall keeps its own errno and rejects its siblings.
func wantOnlyErrno(t *testing.T, call *os.SyscallError, want, other, sibling syscall.Errno) {
	t.Helper()
	if !errors.Is(call, want) || errors.Is(call, other) || errors.Is(call, sibling) {
		t.Errorf("expected only %v on syscall, got %v", want, call)
	}
}

// wantDialOSDeadline checks the OS deadline and timeout on the extracted dial.
func wantDialOSDeadline(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	if !errors.As(err, &op) || !errors.Is(op, os.ErrDeadlineExceeded) || !op.Timeout() {
		t.Error("dial lost OS deadline or its timeout")
	}
}

// contextDialCase compares dial timeouts and checks the request's context deadline.
func contextDialCase(name string, dial func(*http.Request) error) networkCase {
	var original error
	return networkCase{name: name, cause: func(r *http.Request) error {
		original = dial(r)
		return original
	}, check: func(t *testing.T, err error) {
		t.Helper()
		wantDial(t, err)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Error("request lost context deadline")
		}
		var before, after *net.OpError
		if !errors.As(original, &before) || !errors.As(err, &after) {
			t.Fatal("missing original or rebuilt dial")
		}
		if got, want := after.Timeout(), before.Timeout(); got != want {
			t.Errorf("rebuilt dial timeout = %v, want %v", got, want)
		}
	}}
}

// wantNotTemporary checks that a timeout alone does not imply a temporary failure.
func wantNotTemporary(t *testing.T, err error) {
	t.Helper()
	var asker temporaryAsker
	if !errors.As(err, &asker) || asker.Temporary() {
		t.Error("expected a non-temporary failure")
	}
}

// wantSeparateErrnos rejects cross-branch errno matches and unrelated syscall nesting.
func wantSeparateErrnos(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	var call *os.SyscallError
	if !errors.As(err, &op) || !errors.As(err, &call) {
		t.Fatal("missing dial or syscall error")
	}
	var nested *os.SyscallError
	if !errors.Is(op, syscall.ECONNREFUSED) || errors.Is(op, syscall.ETIMEDOUT) || errors.As(op, &nested) {
		t.Error("dial borrowed a sibling cause")
	}
	if !errors.Is(call, syscall.ETIMEDOUT) || errors.Is(call, syscall.ECONNREFUSED) || !call.Timeout() {
		t.Error("syscall lost its own timeout errno")
	}
}

// wantTypedTimeout checks both parent timeouts while the DNS error remains a separate cause.
func wantTypedTimeout(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	var call *os.SyscallError
	if !errors.As(err, &op) || !errors.As(op, &call) {
		t.Fatal("missing nested dial and syscall errors")
	}
	if !op.Timeout() {
		t.Error("dial lost its timeout")
	}
	if !call.Timeout() {
		t.Error("nested syscall lost its timeout")
	}
	if !errors.As(err, &call) || !call.Timeout() {
		t.Error("outer syscall lost its timeout")
	}
	var dns *net.DNSError
	if errors.As(op, &dns) {
		t.Error("dial duplicated the DNS cause")
	}
}

// wantJoined checks the join and its immediate children after two single unwraps.
func wantJoined(t *testing.T, err error) {
	t.Helper()
	joined, ok := errors.Unwrap(errors.Unwrap(err)).(interface{ Unwrap() []error })
	if !ok {
		t.Fatal("sequential unwrap missed the joined causes")
	}
	causes := joined.Unwrap()
	if len(causes) != 2 || causes[0] != context.Canceled || causes[1] != io.EOF { //nolint:errorlint // Why: require the exact children in order.
		t.Error("unexpected joined cause order")
	}
}

// refusedRedirect redirects to a credential-bearing port and simulates a refused dial there.
func refusedRedirect(r *http.Request) (*http.Response, error) {
	const host = "127.0.0.1:49321"
	if r.URL.Host == host {
		return nil, &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 49321}, Err: syscall.ECONNREFUSED}
	}
	return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"http://" + host}}, Body: http.NoBody}, nil
}

// plantedCases exercises unsafe foreign methods, copied words and numeric credentials.
func plantedCases() []networkCase {
	return []networkCase{
		{name: "direct typed nil network field", cause: func(*http.Request) error {
			return directTimeout{cause: (*net.DNSError)(nil)}
		}, check: wantFailure},
		{name: "operation equals key", key: "write", cause: func(*http.Request) error {
			return &net.OpError{Op: "write", Net: "tcp", Err: syscall.ECONNREFUSED}
		}, check: allOf(wantRefused, wantClass("connection failed"))},
		{name: "redirect to numeric key port", key: "49321", respond: refusedRedirect, check: wantRefused},
	}
}

// wantCauseFree checks fixed text and rejects children exposed by either form of Unwrap.
func wantCauseFree(t *testing.T, err error) {
	t.Helper()
	if err == nil || err.Error() != "connection failed" {
		t.Fatal("expected a connection failure without causes")
	}
	wantNoChildren(t, err)
}

// wantNoChildren rejects causes exposed by either form of Unwrap.
func wantNoChildren(t *testing.T, err error) {
	t.Helper()
	if errors.Unwrap(err) != nil {
		t.Fatal("unexpected wrapped cause")
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok && len(joined.Unwrap()) != 0 {
		t.Error("unexpected joined causes")
	}
}

// wantFailure checks the cause-free request fallback after a panic.
func wantFailure(t *testing.T, err error) {
	t.Helper()
	failure, ok := errors.Unwrap(err).(interface { //nolint:errorlint // Why: require the direct cause of the public operation.
		net.Error
		Unwrap() error
	})
	if !ok || failure.Error() != "connection failed" || failure.Unwrap() != nil {
		t.Fatalf("expected a connection failure without causes: %v", err)
	}
	wantNetTemporary(false)(t, err)
}

// checkCaseNames catches repeated names before t.Run silently renames them.
func checkCaseNames(t *testing.T, cases []networkCase) {
	t.Helper()
	names := make(map[string]bool, len(cases))
	for _, tt := range cases {
		if names[tt.name] {
			t.Fatalf("case name %q repeats", tt.name)
		}
		names[tt.name] = true
	}
}

// networkCases returns network errors that name the request URL or a host built from key.
func networkCases(key string) []networkCase {
	return []networkCase{
		{name: "dns host in dial error", cause: func(*http.Request) error {
			// Why: a redirect to a host built from the request query makes the failed lookup name the key.
			return &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: key + ".invalid", IsNotFound: true}}
		}, check: wantDNSCause},
		{name: "dns host alone", cause: func(*http.Request) error {
			return &net.DNSError{Err: "no such host", Name: key + ".invalid", IsNotFound: true}
		}, check: wantDNSCause},
		{name: "url in dial error", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: fmt.Errorf("refused %s", r.URL)}
		}, check: func(t *testing.T, err error) {
			t.Helper()
			var opErr *net.OpError
			if !errors.As(err, &opErr) {
				t.Errorf("error lost its dial cause: %v", err)
			}
		}},
		{name: "url in dial address", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: urlAddr(r.URL.String()), Err: &os.SyscallError{Syscall: "connect", Err: errors.New("connection refused")}}
		}, check: func(t *testing.T, err error) {
			t.Helper()
			var sysErr *os.SyscallError
			if !errors.As(err, &sysErr) {
				t.Errorf("error lost its syscall cause: %v", err)
			}
		}},
		{name: "url in timeout", cause: func(r *http.Request) error {
			return timeoutError{text: "handshake timeout for " + r.URL.String()}
		}, check: func(t *testing.T, err error) {
			t.Helper()
			var netErr net.Error
			if !errors.As(err, &netErr) || !netErr.Timeout() {
				t.Errorf("error lost its timeout signal: %v", err)
			}
		}},
	}
}

// TestNetworkErrorKeepsKeyOut checks that network errors naming the request URL or a key-bearing host keep the key out of the error chain while safe causes stay reachable; it fails when two cases share a name.
func TestNetworkErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const defaultKey = "network-probe-key-2b6e"
	cases := allCases(defaultKey)
	cases = append(cases, standardCases(t, defaultKey)...)
	cases = append(cases, trustBoundaryCases(defaultKey)...)
	cases = append(cases, joinedCases(defaultKey, nil)...)
	checkFlagMatrix(t, navidrome.TransportCauseForTest, navidrome.DecodeCauseForTest, nil)
	t.Run("projection misses", func(t *testing.T) {
		t.Parallel()
		checkProjectionMisses(t, navidrome.TransportCauseForTest)
	})
	checkJSONTargets(t, navidrome.DecodeCauseForTest, nil)
	cases = append(cases, decodeCases("navidrome", `{"subsonic-response":{"genres":{"genre":[{"songCount":`, `}]}}}`, "int")...)
	cases = append(cases, prefixCases(t, 0)...)
	cases = append(cases, bodyReadCase(defaultKey, "u", "navidrome: read response: "), limitCase(1))
	cases = append(cases, valueCases()...)
	cases = append(cases, pointerCases()...)
	cases = append(cases, interfaceCases()...)
	for _, param := range []string{"t", "s"} {
		cases = append(cases, networkCase{
			name: "timeout with only " + param,
			cause: func(r *http.Request) error {
				return timeoutError{text: r.URL.Query().Get(param)}
			},
			check: wantNetAnswer(true),
		})
	}
	checkCaseNames(t, cases)
	for _, tt := range cases {
		tt.run(t, func(t *testing.T) {
			t.Helper()
			key := cmp.Or(tt.key, defaultKey)
			var query url.Values
			hc := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if query == nil {
					query = r.URL.Query()
				}
				return tt.roundTrip(r)
			})}
			c, err := navidrome.New("http://api.invalid", key, "password", navidrome.WithHTTPClient(hc))
			if err != nil {
				t.Fatal("client creation failed")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err = func(ctx context.Context) error {
				_, err := c.GetGenres(ctx)
				return err
			}(ctx)
			if err == nil {
				t.Fatal("expected a transport error")
			}
			assertNoKeyInChain(t, err, key, query)
			tt.check(t, err)
		})
	}
}

// wantDNSCause fails the test unless err still holds a not-found DNS error.
func wantDNSCause(t *testing.T, err error) {
	t.Helper()
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || dnsErr == nil || !dnsErr.IsNotFound || dnsErr.Err != "lookup failed" || dnsErr.Name != "" || dnsErr.Server != "" {
		t.Errorf("error lost its DNS cause: %v", err)
	}
}

// fieldCases returns network errors whose string fields repeat the request URL, as a custom transport may build them.
func fieldCases() []networkCase {
	return []networkCase{
		{name: "url in dial op", cause: func(r *http.Request) error {
			return &net.OpError{Op: r.URL.String(), Net: "tcp", Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
		{name: "url in dial network", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: r.URL.String(), Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
		{name: "url in dns text", cause: func(r *http.Request) error {
			return &net.DNSError{Err: "no such host " + r.URL.String(), Name: "api.invalid", IsNotFound: true}
		}, check: wantDNSCause},
		{name: "url in dns server", cause: func(r *http.Request) error {
			return &net.DNSError{Err: "no such host", Name: "api.invalid", Server: r.URL.String(), IsNotFound: true}
		}, check: wantDNSCause},
		{name: "url in syscall name", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: r.URL.String(), Err: syscall.ECONNREFUSED}}
		}, check: wantRefused},
		{name: "url in syscall cause", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: fmt.Errorf("refused %s", r.URL)}}
		}, check: wantSyscallCause},
	}
}

// wantRefused fails the test unless err still holds a dial error and its connection-refused errno.
func wantRefused(t *testing.T, err error) {
	t.Helper()
	wantDial(t, err)
	if !errors.Is(err, syscall.ECONNREFUSED) {
		t.Errorf("error lost its refused dial cause: %v", err)
	}
}

// wantExtractedTimeoutRefused checks the timeout answer and the refusal on the extracted dial and syscall, without the deadline.
func wantExtractedTimeoutRefused(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	var call *os.SyscallError
	if !errors.As(err, &op) || op == nil || !errors.As(err, &call) || call == nil {
		t.Fatalf("missing dial or syscall error: %v", err)
	}
	wantTimeoutRefusedNoDeadline(t, "dial", op, op.Timeout())
	wantTimeoutRefusedNoDeadline(t, "syscall", call, call.Timeout())
}

// wantTimeoutRefusedNoDeadline checks one extracted error for its timeout answer and the refusal, without the deadline.
func wantTimeoutRefusedNoDeadline(t *testing.T, kind string, got error, timeout bool) {
	t.Helper()
	if !timeout {
		t.Errorf("extracted %s lost its timeout answer", kind)
	}
	if !errors.Is(got, syscall.ECONNREFUSED) {
		t.Errorf("extracted %s lost the refusal", kind)
	}
	if errors.Is(got, context.DeadlineExceeded) {
		t.Errorf("extracted %s kept the context deadline", kind)
	}
}

// wantSyscallCause checks for a connect syscall without the request context deadline.
func wantSyscallCause(t *testing.T, err error) {
	t.Helper()
	var sysErr *os.SyscallError
	if !errors.As(err, &sysErr) || sysErr == nil || sysErr.Syscall != "connect" {
		t.Errorf("error lost its syscall cause: %v", err)
	} else if errors.Is(sysErr, context.DeadlineExceeded) {
		t.Error("rebuilt syscall kept context deadline")
	}
}

// timeoutOnlyError is a timeout cause without a Temporary method whose text repeats the request URL.
type timeoutOnlyError struct{ text string }

// Error returns the text.
func (e timeoutOnlyError) Error() string { return e.text }

// Timeout reports true.
func (timeoutOnlyError) Timeout() bool { return true }

// wrapError wraps err and reports timeout as its own timeout result.
type wrapError struct {
	err     error
	timeout bool
}

// Error returns the wrapped text.
func (e wrapError) Error() string { return "wrapped: " + e.err.Error() }

// Unwrap returns the wrapped error.
func (e wrapError) Unwrap() error { return e.err }

// Timeout returns the timeout result set for the wrapper.
func (e wrapError) Timeout() bool { return e.timeout }

// embedError embeds a dial error, which can be nil, and answers Error itself.
type embedError struct{ *net.OpError }

// Error returns a fixed text.
func (embedError) Error() string { return "embedded dial error" }

// timeouter answers the timeout question.
type timeouter interface{ Timeout() bool }

// embedTimeout embeds a timeouter, which can be nil, and answers Error itself.
type embedTimeout struct{ timeouter }

// Error returns a fixed text.
func (embedTimeout) Error() string { return "embedded timeout answer" }

// loopError can embed itself and reports a timeout.
type loopError struct{ *loopError }

// Error returns a fixed text.
func (*loopError) Error() string { return "embedded loop" }

// Timeout reports true.
func (*loopError) Timeout() bool { return true }

// timeoutField holds a cause and answers Timeout from it through a pointer method, without an Unwrap method.
type timeoutField struct{ cause error }

// Timeout reports the timeout flag of the DNS error in the cause; it panics when that DNS error is a typed nil.
func (f *timeoutField) Timeout() bool {
	dnsErr, ok := f.cause.(*net.DNSError) //nolint:errorlint // Why: reads the cause itself, as a careless custom error does.
	return ok && dnsErr.IsTimeout
}

// embedTimeoutField embeds a timeoutField by value, whose Timeout method only its pointer promotes.
type embedTimeoutField struct{ timeoutField }

// Error returns a fixed text.
func (*embedTimeoutField) Error() string { return "embedded timeout field" }

// netTimeoutField holds a network cause behind a narrower interface than error.
type netTimeoutField struct{ cause net.Error }

// Timeout delegates to the network cause, which can be a typed nil.
func (f *netTimeoutField) Timeout() bool { return f.cause != nil && f.cause.Timeout() }

// embedNetTimeoutField promotes the pointer method of its embedded value.
type embedNetTimeoutField struct{ netTimeoutField }

// Error returns a fixed text.
func (*embedNetTimeoutField) Error() string { return "embedded network timeout field" }

// details is optional data without methods that an error can embed.
type details struct{ code int }

// namedDetails is optional data whose Is method has a signature errors.Is never calls.
type namedDetails struct{ name string }

// Is reports whether the name matches; errors.Is never calls it.
func (d *namedDetails) Is(name string) bool { return d.name == name }

// namedDetailedError embeds optional named details, which may be nil, and unwraps to context.Canceled.
type namedDetailedError struct{ *namedDetails }

// Error returns a fixed text.
func (namedDetailedError) Error() string { return "named detailed error" }

// Unwrap returns context.Canceled.
func (namedDetailedError) Unwrap() error { return context.Canceled }

// detailedError embeds optional details, which may be nil, and unwraps to context.Canceled.
type detailedError struct{ *details }

// Error returns a fixed text, with the code when details are set.
func (e detailedError) Error() string {
	if e.details == nil {
		return "detailed error"
	}
	return fmt.Sprintf("detailed error %d", e.code)
}

// Unwrap returns context.Canceled.
func (detailedError) Unwrap() error { return context.Canceled }

// netCause is a net.Error under a name that does not clash with its Error method.
type netCause interface{ net.Error }

// embedNetError embeds a net.Error, answers Error and Timeout itself and promotes Temporary.
type embedNetError struct{ netCause }

// Error returns a fixed text.
func (embedNetError) Error() string { return "embedded net error" }

// Timeout reports false.
func (embedNetError) Timeout() bool { return false }

// embedCases returns embedded values with live, nil and self-referential fields.
func embedCases() []networkCase {
	return []networkCase{
		{name: "struct over nil dial error", cause: func(*http.Request) error {
			return embedError{}
		}, check: wantNetAnswer(false)},
		{name: "cancel beside pointer to struct over nil dial error", cause: func(*http.Request) error {
			return errors.Join(context.Canceled, &embedError{})
		}, check: wantFailure},
		{name: "struct over nil timeout answer in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: embedTimeout{}}
		}, check: wantFailure},
		{name: "cancel beside struct over live dial error", cause: func(*http.Request) error {
			return errors.Join(context.Canceled, embedError{&net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}})
		}, check: wantRefusedAndCancel},
		{name: "struct over interface that holds a nil dial error", cause: func(*http.Request) error {
			var opErr *net.OpError
			return embedTimeout{opErr}
		}, check: wantNetAnswer(false)},
		{name: "struct over dial error with typed nil syscall cause", cause: func(*http.Request) error {
			var sysErr *os.SyscallError
			return embedNetError{&net.OpError{Op: "dial", Net: "tcp", Err: sysErr}}
		}, check: wantNetTemporary(false)},
		{name: "struct over dial error with typed nil syscall cause in dial error", cause: func(*http.Request) error {
			var sysErr *os.SyscallError
			return &net.OpError{Op: "dial", Net: "tcp", Err: embedNetError{&net.OpError{Op: "dial", Net: "tcp", Err: sysErr}}}
		}, check: wantFailure},
		{name: "struct over temporary dns error without a cause", cause: func(*http.Request) error {
			return embedNetError{&net.DNSError{Err: "server misbehaving", IsTemporary: true}}
		}, check: wantNetTemporary(true)},
		{name: "struct over nil field without methods", cause: func(*http.Request) error {
			return detailedError{}
		}, check: wantCanceled},
		{name: "struct over nil field with a method of another signature", cause: func(*http.Request) error {
			return namedDetailedError{}
		}, check: wantCanceled},
		{name: "pointer to struct over value with typed nil cause", cause: func(*http.Request) error {
			var dnsErr *net.DNSError
			return &embedTimeoutField{timeoutField{cause: dnsErr}}
		}, check: wantNetAnswer(false)},
		{name: "pointer to struct over value with typed nil net.Error cause", cause: func(*http.Request) error {
			var dnsErr *net.DNSError
			return &embedNetTimeoutField{netTimeoutField{cause: dnsErr}}
		}, check: wantNetAnswer(false)},
		{name: "pointer to struct over value with live net.Error cause", cause: func(*http.Request) error {
			return &embedNetTimeoutField{netTimeoutField{cause: &net.DNSError{IsTimeout: true}}}
		}, check: wantNetAnswer(true)},
		{name: "struct over itself", cause: func(*http.Request) error {
			loop := &loopError{}
			loop.loopError = loop
			return loop
		}, check: wantNetAnswer(true)},
	}
}

// classCases checks address removal, request timeouts and context matches.
func classCases(key string) []networkCase {
	return []networkCase{
		{name: "key in address zone", cause: func(*http.Request) error {
			// Why: a redirect to a scoped IPv6 literal puts its zone into the dial address.
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.ParseIP("fe80::1"), Port: 80, Zone: key}, Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
		{name: "url in timeout without temporary", cause: func(r *http.Request) error {
			return timeoutOnlyError{text: "timeout for " + r.URL.String()}
		}, check: wantTimeout(true)},
		{name: "deadline joined with cancel", cause: func(*http.Request) error {
			return errors.Join(context.DeadlineExceeded, context.Canceled)
		}, check: wantDeadlineAndCancel},
		{name: "timeout wrapper over dns error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "no such host", Name: key + ".invalid", IsNotFound: true}, timeout: true}}
		}, check: wantTimeout(true)},
		{name: "plain wrapper over dns timeout", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "i/o timeout", Name: key + ".invalid", IsTimeout: true}, timeout: false}}
		}, check: wantTimeout(false)},
		{name: "key in dns server port", cause: func(*http.Request) error {
			// Why: net.SplitHostPort accepts any port text, so an IP host alone does not make the server address safe.
			return &net.DNSError{Err: "no such host", Name: "api.invalid", Server: "192.0.2.53:" + key, IsNotFound: true}
		}, check: wantDNSCause},
	}
}

// allCases collects the network cases shared by every client.
func allCases(key string) []networkCase {
	cases := append(networkCases(key), plantedCases()...)
	cases = append(cases, suppliedCases(key)...)
	cases = append(cases, responseCases(key)...)
	cases = append(cases, identityCases(key)...)
	cases = append(cases, boundaryCases()...)
	cases = append(cases, typedCases()...)
	cases = append(cases, branchCases()...)
	cases = append(cases, fieldCases()...)
	cases = append(cases, classCases(key)...)
	cases = append(cases, nilAndWrapCases()...)
	cases = append(cases, methodCases()...)
	cases = append(cases, siblingCases()...)
	cases = append(cases, embedCases()...)
	cases = append(cases, temporaryCases(key)...)
	return append(cases, addressCases(key)...)
}

// wantTimeout returns a check that err reports a timeout exactly when want is true.
func wantTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var timeout interface{ Timeout() bool }
		if !errors.As(err, &timeout) {
			t.Fatalf("error holds no Timeout method: %v", err)
		}
		if got := timeout.Timeout(); got != want {
			t.Errorf("timeout = %v, want %v: %v", got, want, err)
		}
	}
}

// wantDeadlineAndCancel fails the test unless err still matches both context sentinels.
func wantDeadlineAndCancel(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, context.Canceled) {
		t.Errorf("error lost a context cause: %v", err)
	}
}

// nilAndWrapCases returns typed nil causes, which must not panic, and wrapped causes whose timeout answer or context match the rebuilt cause must keep.
func nilAndWrapCases() []networkCase {
	return []networkCase{
		{name: "typed nil dial error", cause: func(*http.Request) error {
			var opErr *net.OpError
			return opErr
		}, check: wantTimeout(false)},
		{name: "typed nil dns error", cause: func(*http.Request) error {
			var dnsErr *net.DNSError
			return dnsErr
		}, check: wantTimeout(false)},
		{name: "typed nil syscall error in dial error", cause: func(*http.Request) error {
			// Why: errors.As panics when it unwraps past a typed nil, before any field read.
			var sysErr *os.SyscallError
			return &net.OpError{Op: "dial", Net: "tcp", Err: sysErr}
		}, check: wantTimeout(false)},
		{name: "timeout wrapper over refused dial", cause: func(*http.Request) error {
			return wrapError{err: &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}, timeout: true}
		}, check: wantRefusedTimeout(true)},
		{name: "timeout wrapper inside syscall error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: wrapError{err: syscall.ECONNREFUSED, timeout: true}}}
		}, check: wantSyscallTimeout(true)},
		{name: "plain refused syscall error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}
		}, check: wantSyscallTimeout(false)},
		{name: "refused joined with cancel", cause: func(*http.Request) error {
			return errors.Join(syscall.ECONNREFUSED, context.Canceled)
		}, check: wantRefusedAndCancel},
	}
}

// wantRefusedTimeout returns a check that err still holds the refused dial and reports a timeout exactly when want is true.
func wantRefusedTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantRefused(t, err)
		wantTimeout(want)(t, err)
	}
}

// wantRefusedAndCancel fails the test unless err still matches the connection-refused errno and context.Canceled.
func wantRefusedAndCancel(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, syscall.ECONNREFUSED) || !errors.Is(err, context.Canceled) {
		t.Errorf("error lost a refused or cancel cause: %v", err)
	}
}

// methodCases exercises matching, timeout answers and independent causes in joins.
func methodCases() []networkCase {
	return []networkCase{
		{name: "timeout wrapper over cancel", cause: func(*http.Request) error {
			return wrapError{err: context.Canceled, timeout: true}
		}, check: wantCancelTimeout(true)},
		{name: "deadline and cancel in syscall error", cause: func(*http.Request) error {
			return &os.SyscallError{Syscall: "connect", Err: errors.Join(context.DeadlineExceeded, context.Canceled)}
		}, check: allOf(wantDeadlineCancelNoTimeout, wantNoSyscallTimeout)},
		{name: "cancel matcher on truncated walk", cause: func(*http.Request) error {
			// Why: the url error, the join, the matcher and 62 more causes pass the 64-cause budget after the matcher was read.
			causes := make([]error, 0, 63)
			causes = append(causes, cancelMatcher{})
			for i := range 62 {
				causes = append(causes, errors.New("cause "+strconv.Itoa(i)))
			}
			return errors.Join(causes...)
		}, check: wantNoCustomCancel},
		{name: "timeout wrapper keeps dns flag", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "no such host", Name: "api.invalid", IsNotFound: true}, timeout: true}}
		}, check: wantDNSTimeout(true, false)},
		{name: "plain wrapper keeps dns timeout flag", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: &net.DNSError{Err: "i/o timeout", Name: "api.invalid", IsTimeout: true}, timeout: false}}
		}, check: wantDNSTimeout(false, true)},
		{name: "read deadline keeps os sentinel", cause: func(*http.Request) error {
			return &net.OpError{Op: "read", Net: "tcp", Err: os.ErrDeadlineExceeded}
		}, check: allOf(wantOSDeadline, wantClass("deadline"))},
		{name: "dns and syscall errors joined", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true}
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(dnsErr, &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED})}
		}, check: allOf(wantDNSCause, wantRefused, wantSyscallCause)},
		{name: "errno and dns error joined", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true}
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(syscall.ECONNREFUSED, dnsErr)}
		}, check: allOf(wantDNSCause, wantRefused)},
		{name: "timeout wrapper over joined dns timeout and refusal", cause: func(*http.Request) error {
			joined := errors.Join(&net.DNSError{Err: "i/o timeout", Name: "api.invalid", IsTimeout: true}, syscall.ECONNREFUSED)
			return &net.OpError{Op: "dial", Net: "tcp", Err: wrapError{err: joined, timeout: true}}
		}, check: allOf(wantDNSTimeout(true, true), wantRefused)},
		{name: "timeout wrapper over joined sentinels in syscall error", cause: func(*http.Request) error {
			joined := errors.Join(context.DeadlineExceeded, context.Canceled)
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: wrapError{err: joined, timeout: true}}}
		}, check: allOf(wantNetAnswer(true), wantDial, wantSyscallCause, wantDeadlineAndCancel)},
		{name: "syscall error over dns timeout", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "i/o timeout", Name: r.URL.String(), IsTimeout: true, UnwrapErr: context.DeadlineExceeded}
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: dnsErr}}
		}, check: wantDNSUnderSyscall},
		{name: "errno beyond the bound before a valid one", cause: func(r *http.Request) error {
			dnsErr := &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true}
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(dnsErr, syscall.Errno(1<<16), syscall.ECONNREFUSED)}
		}, check: allOf(wantDNSCause, wantRefused, wantPrivateErrno(syscall.Errno(1<<16), true))},
		{name: "dns error over errno", cause: func(r *http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true, UnwrapErr: syscall.ECONNREFUSED}}
		}, check: allOf(wantDNSCause, wantRefused)},
	}
}

// siblingCases exercises joined and individually wrapped network failures.
func siblingCases() []networkCase {
	slow := &net.DNSError{IsTimeout: true}
	failed := &net.DNSError{IsNotFound: true}
	return []networkCase{
		{name: "body EAGAIN first", respond: failedRead(errors.Join(syscall.EAGAIN, syscall.ECONNREFUSED)), check: allOf(wantClass("timeout"), wantNetAnswer(true))},
		{name: "body EAGAIN last", respond: failedRead(errors.Join(syscall.ECONNREFUSED, syscall.EAGAIN)), check: allOf(wantClass("timeout"), wantNetAnswer(false))},
		{name: "body deadline first", respond: failedRead(errors.Join(context.DeadlineExceeded, syscall.ECONNREFUSED)), check: allOf(wantClass("deadline"), wantNetAnswer(true))},
		{name: "body deadline last", respond: failedRead(errors.Join(syscall.ECONNREFUSED, context.DeadlineExceeded)), check: allOf(wantClass("deadline"), wantNetAnswer(false))},
		{name: "body caller timeout first", respond: failedRead(errors.Join(timeoutError{}, syscall.ECONNREFUSED)), check: allOf(wantClass("timeout"), wantNetAnswer(true))},
		{name: "body caller timeout last", respond: failedRead(errors.Join(syscall.ECONNREFUSED, timeoutError{})), check: allOf(wantClass("timeout"), wantNetAnswer(false))},
		{name: "body supplied timeout first", respond: failedRead(errors.Join(suppliedError{cause: timeoutError{}}, syscall.ECONNREFUSED)), check: allOf(wantClass("timeout"), wantNetAnswer(true))},
		{name: "body supplied timeout last", respond: failedRead(errors.Join(syscall.ECONNREFUSED, suppliedError{cause: timeoutError{}})), check: allOf(wantClass("timeout"), wantNetAnswer(false))},
		{name: "body DNS timeout first", respond: failedRead(errors.Join(slow, failed)), check: allOf(wantClass("timeout"), wantBothFlags)},
		{name: "body DNS timeout last", respond: failedRead(errors.Join(failed, slow)), check: allOf(wantClass("timeout"), wantNetTemporary(false))},
		{name: "dns error beside a dial error", cause: func(r *http.Request) error {
			dial := &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}
			return errors.Join(dial, &net.DNSError{Err: "no such host", Name: r.URL.String(), IsNotFound: true})
		}, check: allOf(wantDNSCause, wantRefused, wantSyscallCause)},
		{name: "errno beside a syscall error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: errors.Join(&os.SyscallError{Syscall: "connect", Err: context.Canceled}, syscall.ECONNREFUSED)}
		}, check: allOf(wantRefused, wantSyscallCause, wantCanceled)},
		{name: "syscall error over cancel", cause: func(*http.Request) error {
			return &os.SyscallError{Syscall: "connect", Err: context.Canceled}
		}, check: allOf(wantSyscallCause, wantCancelTimeout(false), wantNetAnswer(false))},
		{name: "dial error alone in a join", cause: func(*http.Request) error {
			return errors.Join(&net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}})
		}, check: allOf(wantRefused, wantSyscallCause)},
		{name: "plain wrapper adds no join", cause: func(*http.Request) error {
			return wrapError{err: &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}}
		}, check: allOf(wantRefused, wantSyscallCause)},
	}
}

// wantNetAnswer returns a check that err holds a net.Error, as the url.Error it replaces does, and that it reports a timeout exactly when want is true.
func wantNetAnswer(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var netErr net.Error
		if !errors.As(err, &netErr) {
			t.Fatalf("error holds no net.Error: %v", err)
		}
		if netErr.Timeout() != want {
			t.Errorf("net.Error timeout = %v, want %v: %v", netErr.Timeout(), want, err)
		}
	}
}

// wantNoCustomCancel rejects matches supplied only by a foreign Is on an incomplete walk.
func wantNoCustomCancel(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, context.Canceled) {
		t.Error("used custom Is on a truncated walk")
	}
	wantNetTemporary(false)(t, err)
}

// cancelMatcher matches context.Canceled through its Is method only.
type cancelMatcher struct{}

// Error returns a fixed text.
func (cancelMatcher) Error() string { return "canceled by matcher" }

// Is reports whether target is context.Canceled.
func (cancelMatcher) Is(target error) bool { return target == context.Canceled }

// wantDial checks the fixed dial fields and excludes the request context deadline.
func wantDial(t *testing.T, err error) {
	t.Helper()
	var op *net.OpError
	if !errors.As(err, &op) || op == nil || op.Op != "dial" || op.Net != "tcp" || op.Addr != nil || op.Source != nil {
		t.Errorf("missing or unsafe dial error: %v", err)
	} else if errors.Is(op, context.DeadlineExceeded) {
		t.Error("rebuilt dial kept context deadline")
	}
}

// wantDNSTimeout checks the request timeout independently of the DNS flag.
func wantDNSTimeout(request, dns bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantDial(t, err)
		wantNetAnswer(request)(t, err)
		var dnsErr *net.DNSError
		if !errors.As(err, &dnsErr) || dnsErr == nil || dnsErr.IsTimeout != dns {
			t.Errorf("expected DNS timeout flag %v: %v", dns, err)
		}
	}
}

// wantSyscallTimeout checks the fixed dial and syscall chain independently of the request timeout.
func wantSyscallTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantNetAnswer(want)(t, err)
		wantRefused(t, err)
		var op *net.OpError
		if !errors.As(err, &op) || op == nil {
			t.Fatal("missing dial error")
		}
		wantSyscallCause(t, op)
		var call *os.SyscallError
		if !errors.As(op, &call) || call.Timeout() != want || op.Timeout() != want {
			t.Error("wrong extracted timeout")
		}
		if !errors.Is(op, syscall.ECONNREFUSED) {
			t.Errorf("dial lost its refused syscall: %v", op)
		}
	}
}

// wantDNSUnderSyscall checks the typed causes and the request's deadline.
func wantDNSUnderSyscall(t *testing.T, err error) {
	t.Helper()
	wantDNSTimeout(true, true)(t, err)
	wantSyscallCause(t, err)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error lost its deadline: %v", err)
	}
}

// allOf returns a check that runs every check in checks.
func allOf(checks ...func(t *testing.T, err error)) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		for _, check := range checks {
			check(t, err)
		}
	}
}

// wantOSDeadline fails the test unless err reports a timeout and matches os.ErrDeadlineExceeded but not context.DeadlineExceeded.
func wantOSDeadline(t *testing.T, err error) {
	t.Helper()
	wantTimeout(true)(t, err)
	wantNetAnswer(true)(t, err)
	osDeadline, ctxDeadline := errors.Is(err, os.ErrDeadlineExceeded), errors.Is(err, context.DeadlineExceeded)
	if !osDeadline || ctxDeadline {
		t.Errorf("deadline matches: os %v, context %v, want true, false: %v", osDeadline, ctxDeadline, err)
	}
}

// wantCancelTimeout returns a check that err matches context.Canceled and reports a timeout, through a Timeout method and through net.Error, exactly when want is true.
func wantCancelTimeout(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error lost its cancel cause: %v", err)
		}
		wantTimeout(want)(t, err)
		wantNetAnswer(want)(t, err)
	}
}

// wantNoSyscallTimeout checks that the syscall retains neither the joined context deadline nor a timeout.
func wantNoSyscallTimeout(t *testing.T, err error) {
	t.Helper()
	var call *os.SyscallError
	if !errors.As(err, &call) || call == nil {
		t.Fatal("missing syscall error")
	}
	if errors.Is(call, context.DeadlineExceeded) {
		t.Error("rebuilt syscall kept context deadline")
	}
	if call.Timeout() {
		t.Error("expected a syscall without a timeout")
	}
}

// wantDeadlineCancelNoTimeout fails the test unless err matches both context sentinels and reports no timeout, through a Timeout method or through net.Error.
func wantDeadlineCancelNoTimeout(t *testing.T, err error) {
	t.Helper()
	wantDeadlineAndCancel(t, err)
	wantTimeout(false)(t, err)
	wantNetAnswer(false)(t, err)
}

// addressCases returns dial and DNS errors whose TCP or UDP IP of any length, DNS server or errno holds key bytes, a valid address whose IP must be withheld and a port outside the TCP range.
func addressCases(key string) []networkCase {
	var head [16]byte
	copy(head[:], key)
	return []networkCase{
		{name: "key bytes as dial address ip", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IP(key), Port: 80}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(key)},
		{name: "key bytes as source ip", cause: func(*http.Request) error {
			return &net.OpError{Op: "read", Net: "udp", Source: &net.UDPAddr{IP: net.IP(key), Port: 53}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(key)},
		{name: "key bytes as valid ipv6 address", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IP(head[:]), Port: 443}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(string(head[:]))},
		{name: "key bytes as ipv4 dial address", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IP(head[:4]), Port: 443}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(string(head[:4]))},
		{name: "key bytes as udp addresses", cause: func(*http.Request) error {
			return &net.OpError{Op: "read", Net: "udp", Source: &net.UDPAddr{IP: net.IP(head[:4]), Port: 53}, Addr: &net.UDPAddr{IP: net.IP(head[:]), Port: 53}, Err: syscall.ECONNREFUSED}
		}, check: wantNoKeyBytes(string(head[:4]))},
		{name: "key bytes as valid dns server", cause: func(*http.Request) error {
			return &net.DNSError{Err: "no such host", Name: "api.invalid", Server: netip.AddrPortFrom(netip.AddrFrom16(head), 53).String(), IsNotFound: true}
		}, check: wantNoDNSServer},
		{name: "valid address ip withheld", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 65535}, Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
		{name: "key bytes as errno", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.Errno(0x6b6579)}}
		}, check: wantPrivateErrno(0x6b6579, false)},
		{name: "port above tcp range", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 65536}, Err: syscall.ECONNREFUSED}
		}, check: wantRefused},
	}
}

// addrIP returns the IP of a TCP or UDP address, else nil.
func addrIP(addr net.Addr) net.IP {
	switch a := addr.(type) {
	case *net.TCPAddr:
		return a.IP
	case *net.UDPAddr:
		return a.IP
	}
	return nil
}

// wantNoKeyBytes returns a check that err keeps its refused dial while neither address holds the key bytes and the text does not show them in hex.
func wantNoKeyBytes(key string) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantRefused(t, err)
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			return
		}
		for _, addr := range []net.Addr{opErr.Source, opErr.Addr} {
			if bytes.Contains(addrIP(addr), []byte(key)) {
				t.Errorf("address keeps the key bytes: %v", err)
			}
		}
		if bytes.Contains([]byte(err.Error()), []byte(fmt.Sprintf("%x", key))) {
			t.Errorf("error text shows the key bytes in hex: %v", err)
		}
	}
}

// wantNoDNSServer fails the test unless err still holds a not-found DNS error without a server address.
func wantNoDNSServer(t *testing.T, err error) {
	t.Helper()
	wantDNSCause(t, err)
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && dnsErr.Server != "" {
		t.Errorf("DNS error keeps server %q: %v", dnsErr.Server, err)
	}
}

// wantPrivateErrno requires identity matching without exposing the number in rebuilt causes or text.
func wantPrivateErrno(v syscall.Errno, mixed bool) func(*testing.T, error) {
	return func(t *testing.T, err error) {
		t.Helper()
		wantMatch(v)(t, err)
		var got syscall.Errno
		if errors.As(err, &got) && (!mixed || got == v) {
			t.Error("private errno exposed by As")
		}
		if exposesErrno(err, v) {
			t.Error("rebuilt cause exposes a private errno")
		}
		if bytes.Contains([]byte(err.Error()), []byte(strconv.FormatUint(uint64(v), 10))) {
			t.Errorf("error text shows errno %d: %v", uint64(v), err)
		}
	}
}

// temporaryError is a temporary cause that is no timeout and whose text is withheld.
type temporaryError struct{}

// Error returns a fixed text.
func (temporaryError) Error() string { return "try again" }

// Timeout reports false.
func (temporaryError) Timeout() bool { return false }

// Temporary reports true.
func (temporaryError) Temporary() bool { return true }

// temporaryCases checks request and DNS temporary flags and wrapped sentinels.
func temporaryCases(key string) []networkCase {
	temporaryDNS := func() *net.DNSError {
		return &net.DNSError{Err: "server misbehaving", Name: key + ".invalid", IsTemporary: true}
	}
	return []networkCase{
		{name: "plain wrapper over temporary dns error", cause: func(*http.Request) error {
			return fmt.Errorf("lookup: %w", temporaryDNS())
		}, check: allOf(wantNetTemporary(false), wantNetAnswer(false), wantDNSTemporary)},
		{name: "temporary dns error alone", cause: func(*http.Request) error {
			return temporaryDNS()
		}, check: allOf(wantNetTemporary(true), wantDNSTemporary)},
		{name: "plain wrapper over temporary dns error in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: fmt.Errorf("lookup: %w", temporaryDNS())}
		}, check: allOf(wantDial, wantNetTemporary(false), wantDNSTemporary, dialFlags(false, false))},
		{name: "temporary dns error in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: temporaryDNS()}
		}, check: allOf(wantDial, wantNetTemporary(true), wantDNSTemporary, dialFlags(false, true))},
		{name: "withheld temporary error", cause: func(*http.Request) error {
			return temporaryError{}
		}, check: wantNetTemporary(true)},
		{name: "withheld temporary error in dial error", cause: func(*http.Request) error {
			return &net.OpError{Op: "dial", Net: "tcp", Err: temporaryError{}}
		}, check: allOf(wantNetTemporary(true), wantDial)},
		{name: "plain wrapper over eof", cause: func(*http.Request) error {
			return fmt.Errorf("read: %w", io.EOF)
		}, check: allOf(wantEOF, wantSequentialEOF)},
		{name: "cancel matcher beside refused errno", cause: func(*http.Request) error {
			return errors.Join(cancelMatcher{}, syscall.ECONNREFUSED)
		}, check: wantRefusedAndCancel},
	}
}

// temporaryAsker is the Temporary method of a net.Error, whose own interface marks it deprecated.
type temporaryAsker interface{ Temporary() bool }

// wantNetTemporary returns a check that the first net.Error in err answers Temporary as want and reports no timeout.
func wantNetTemporary(want bool) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var netErr net.Error
		if !errors.As(err, &netErr) {
			t.Fatalf("error holds no net.Error: %v", err)
		}
		var asker temporaryAsker = netErr
		if got := asker.Temporary(); got != want {
			t.Errorf("net.Error temporary = %v, want %v: %v", got, want, err)
		}
		if netErr.Timeout() {
			t.Errorf("net.Error reports a timeout: %v", err)
		}
	}
}

// wantDNSTemporary fails the test unless the DNS error in err keeps its own IsTemporary flag.
func wantDNSTemporary(t *testing.T, err error) {
	t.Helper()
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || !dnsErr.IsTemporary {
		t.Errorf("error lost the IsTemporary flag of its DNS cause: %v", err)
	}
}

// wantSequentialEOF checks that successive single unwraps reach the exact sentinel.
func wantSequentialEOF(t *testing.T, err error) {
	t.Helper()
	if errors.Unwrap(errors.Unwrap(err)) != io.EOF { //nolint:errorlint // Why: errors.Is also follows joins.
		t.Error("sequential unwrap missed EOF")
	}
}

// wantEOF checks the EOF sentinel across either form of Unwrap.
func wantEOF(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, io.EOF) {
		t.Errorf("error lost EOF: %v", err)
	}
}

// wantCanceled fails the test unless err still matches context.Canceled.
func wantCanceled(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error lost its cancel cause: %v", err)
	}
}
