package metadata_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
)

// TestRequestURLRedaction checks the shared raw and JSON request paths do not expose the embedded key or parse cause.
func TestRequestURLRedaction(t *testing.T) {
	t.Parallel()
	c := metadata.NewBaseClient("http://user:plain-key@h/%zz", "metadata")
	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "raw",
			call: func() error {
				_, _, err := c.DoRaw(context.Background(), http.MethodGet, "", nil)
				return err
			},
		},
		{
			name: "raw-url",
			call: func() error {
				_, _, err := c.DoRawURL(context.Background(), http.MethodGet, "http://user:plain-key@h/%zz", nil)
				return err
			},
		},
		{
			name: "json",
			call: func() error { return c.Get(context.Background(), "", nil) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertBaseURLRedacted(t, tt.call())
		})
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
