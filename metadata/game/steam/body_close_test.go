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
			hc := &http.Client{Transport: failingClose{err: tt.cause}}
			c := NewWithAPIKey(key, metadata.WithHTTPClient(hc))
			c.SetWebAPIURL("http://api.invalid")
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			_, err := c.GetCurrentPlayers(ctx, 570)
			var closeErr *bodyCloseError
			if !errors.As(err, &closeErr) {
				t.Fatal("missing response body close error")
			}
			if errors.Is(err, tt.cause) != tt.match {
				t.Errorf("close sentinel match, want %v", tt.match)
			}
			if errors.Is(closeErr, io.EOF) != errors.Is(tt.cause, io.EOF) {
				t.Error("close error changed the EOF match")
			}
			checkCloseFormatting(t, closeErr, key)
		})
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
