package arr

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestBaseURLRedaction checks malformed base URLs are rejected without exposing the embedded key or parse cause.
func TestBaseURLRedaction(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"http://user:plain-key@h/%zz", "http://plain-key:80x"} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			_, err := NewBaseClient(raw, "")
			assertBaseURLRedacted(t, err)
		})
	}
	raw := "http://127.0.0.1"
	if _, err := NewBaseClient(raw, ""); err != nil {
		t.Fatal(err)
	}
}

// assertBaseURLRedacted fails unless err is non-nil, wraps no cause, and never prints the secret.
func assertBaseURLRedacted(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	if errors.Unwrap(err) != nil {
		t.Error("error retains cause")
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), "plain-key") {
		t.Error("error leaks key")
	}
}

// TestRequestURLRedaction checks malformed request URLs do not expose the embedded key or parse cause.
func TestRequestURLRedaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c, err := NewBaseClient("http://user:plain-key@h", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []func() error{
		func() error { return c.Head(ctx, "http://user:plain-key@h/%zz") },
		func() error { _, e := c.GetRaw(ctx, "http://user:plain-key@h/%zz"); return e },
		func() error {
			return c.Upload(ctx, "http://user:plain-key@h/%zz", "file", "file", strings.NewReader(""))
		},
		func() error { return c.Get(ctx, "http://user:plain-key@h/%zz", nil) },
	} {
		assertBaseURLRedacted(t, call())
	}
}
