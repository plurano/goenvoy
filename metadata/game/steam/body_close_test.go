package steam

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
)

// failingClose returns its error directly from the response body's Close method.
type failingClose struct{ err error }

// RoundTrip supplies a body that fails on both read and close.
func (b failingClose) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: b}, nil
}

// Read fails before any decoding.
func (failingClose) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// Close returns the injected error without wrapping it.
func (b failingClose) Close() error { return b.err }

// closeText carries the request key in a string value.
type closeText string

// Error returns the original close message.
func (e closeText) Error() string { return string(e) }

// sliceCloseError wraps EOF in a value that cannot be compared directly.
type sliceCloseError struct {
	data  []byte
	match bool
}

// Error returns the original close message.
func (e sliceCloseError) Error() string { return string(e.data) }

// Is optionally matches other slice values even when direct comparison fails.
func (e sliceCloseError) Is(target error) bool {
	_, ok := target.(sliceCloseError)
	return e.match && ok
}

// Unwrap exposes the wrapped sentinel.
func (sliceCloseError) Unwrap() error { return io.EOF }

// TestBodyCloseError checks formatting and sentinel matching through the public operation.
func TestBodyCloseError(t *testing.T) {
	t.Parallel()
	key := t.Name()
	text := closeText("close failed for " + key)
	sliceErr := sliceCloseError{data: []byte(text)}
	for _, tt := range []struct {
		name  string
		cause error
		match bool
	}{
		{"value quoting key", text, true},
		{"pointer quoting key", &text, true},
		{"wrapped sentinel", fmt.Errorf("close failed: %w", io.EOF), true},
		{"slice value", sliceErr, false},
		{"slice custom match", sliceCloseError{match: true}, true},
		{"slice pointer", &sliceErr, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := requestWithCloseError(t, key, tt.cause)
			var closeErr *bodyCloseError
			if !errors.As(err, &closeErr) {
				t.Fatal("missing response body close error")
			}
			checkCloseMatches(t, err, closeErr, tt.cause, tt.match)
			checkCloseTypes(t, err)
			checkCloseFormatting(t, closeErr, key)
		})
	}
}

// requestWithCloseError runs a public operation whose response body fails on close.
func requestWithCloseError(t *testing.T, key string, cause error) error {
	t.Helper()
	hc := &http.Client{Transport: failingClose{err: cause}}
	c := NewWithAPIKey(key, metadata.WithHTTPClient(hc))
	c.SetWebAPIURL("http://api.invalid")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := c.GetCurrentPlayers(ctx, 570)
	return err
}

// panicCloseUnwrap fails if traversal continues past this sentinel.
type panicCloseUnwrap struct{ error }

// Unwrap simulates a broken foreign wrapper.
func (*panicCloseUnwrap) Unwrap() error { panic("close Unwrap") }

// panicCloseIs fails if its custom matcher runs before a sibling identity wins.
type panicCloseIs struct{ error }

// Is simulates a broken foreign matcher.
func (panicCloseIs) Is(error) bool { panic("close Is") }

// TestBodyClosePanic checks sentinel identity independently of classifier recovery.
func TestBodyClosePanic(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("close sentinel")
	broken := &panicCloseUnwrap{errors.New("broken wrapper")}
	matcher := panicCloseIs{errors.New("broken matcher")}
	for _, tt := range []struct {
		name   string
		cause  error
		target error
		want   bool
	}{
		{"sentinel Unwrap panics", broken, broken, true},
		{"earlier Is panics", errors.Join(matcher, sentinel), sentinel, true},
		{"Unwrap panic without sentinel", broken, sentinel, false},
		{"Is panic without sentinel", matcher, sentinel, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := requestWithCloseError(t, t.Name(), tt.cause)
			var closeErr *bodyCloseError
			if !errors.As(err, &closeErr) {
				t.Fatal("missing response body close error")
			}
			if cause := errors.Unwrap(closeErr); cause.Error() != "connection failed" || errors.Unwrap(cause) != nil {
				t.Error("classifier did not discard partial results after panic")
			}
			if got := errors.Is(err, tt.target); got != tt.want {
				t.Errorf("errors.Is(err, target) = %v, want %v", got, tt.want)
			}
		})
	}
}

// checkCloseMatches checks the caller sentinel and the EOF match on the wrapper and its rebuilt cause.
func checkCloseMatches(t *testing.T, err error, closeErr *bodyCloseError, cause error, match bool) {
	t.Helper()
	if errors.Is(err, cause) != match {
		t.Errorf("close sentinel match, want %v", match)
	}
	wrapsEOF := errors.Is(cause, io.EOF)
	if errors.Is(closeErr, io.EOF) != wrapsEOF {
		t.Error("close error changed the EOF match")
	}
	if errors.Is(errors.Unwrap(closeErr), io.EOF) != wrapsEOF {
		t.Error("rebuilt close cause changed the EOF match")
	}
}

// checkCloseTypes rejects injected values and pointers anywhere in the public error.
func checkCloseTypes(t *testing.T, err error) {
	t.Helper()
	for _, target := range []any{new(closeText), new(*closeText), new(sliceCloseError), new(*sliceCloseError)} {
		if errors.As(err, target) {
			t.Errorf("close error exposed original via %T", target)
		}
	}
}

// TestBodyClosePrefix checks identity on either side of the visit limit.
func TestBodyClosePrefix(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("close sentinel")
	leaves := make([]error, 0, 64)
	for range 63 {
		leaves = append(leaves, errors.New("unrelated"))
	}
	first := errors.Join(append([]error{sentinel}, leaves...)...)
	last := errors.Join(append(leaves, sentinel)...)
	if !errors.Is(newBodyCloseError("test", first), sentinel) {
		t.Error("lost visited sentinel before truncation")
	}
	if errors.Is(newBodyCloseError("test", last), sentinel) {
		t.Error("matched sentinel beyond visit limit")
	}
	custom := errors.Join(append([]error{closeLeaf{}}, leaves...)...)
	if errors.Is(newBodyCloseError("test", custom), closeLeaf{v: "unseen"}) {
		t.Error("used a custom match on a truncated walk")
	}
}

// closeLeaf can hold a slice even though its static type is comparable.
type closeLeaf struct{ v any }

// Error returns fixed text.
func (closeLeaf) Error() string { return "close leaf" }

// Is lets only the empty sibling match a closeLeaf target.
func (e closeLeaf) Is(target error) bool {
	_, ok := target.(closeLeaf)
	return e.v == nil && ok
}

// TestBodyCloseLeaf checks that a failed comparison cannot mask a later match.
func TestBodyCloseLeaf(t *testing.T) {
	t.Parallel()
	leaf := closeLeaf{v: []byte("leaf")}
	target := closeLeaf{v: []byte("target")}
	if errors.Is(newBodyCloseError("test", leaf), target) {
		t.Error("slice leaf matched target")
	}
	if !errors.Is(newBodyCloseError("test", errors.Join(leaf, closeLeaf{})), target) {
		t.Error("slice leaf hid matching sibling")
	}
}

// checkCloseFormatting checks the extracted pointer and a copy of its value.
func checkCloseFormatting(t *testing.T, closeErr *bodyCloseError, key string) {
	t.Helper()
	for _, v := range []any{closeErr, *closeErr} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
			if strings.Contains(fmt.Sprintf(verb, v), key) {
				t.Errorf("%T formatted with %s exposed the key", v, verb)
			}
		}
	}
}
