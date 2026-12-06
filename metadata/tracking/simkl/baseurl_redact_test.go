package simkl

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
)

// TestBaseURLRedaction checks request builders reject malformed URLs without exposing the embedded key or parse cause.
func TestBaseURLRedaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := New("", metadata.WithBaseURL("http://user:plain-key@h"))
	for _, call := range []func() error{
		func() error { return c.doGet(ctx, "http://user:plain-key@h", "/%zz", nil, nil) },
		func() error {
			broken := New("", metadata.WithBaseURL("http://user:plain-key@h/%zz"))
			_, err := broken.buildWatchedRequest(ctx, nil, "")
			return err
		},
	} {
		assertRedacted(t, call())
	}
}

// TestRequestURLRedaction checks direct request errors do not expose the embedded key or parse cause.
func TestRequestURLRedaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := New("", metadata.WithBaseURL("http://user:plain-key@h/%zz"))
	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "post",
			call: func() error {
				_, err := c.ExchangeCode(ctx, "code", "")
				return err
			},
		},
		{
			name: "delete",
			call: func() error { return c.DeletePlayback(ctx, 1) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertRedacted(t, tt.call())
		})
	}
}

// assertRedacted fails the test unless err is non-nil, wraps no cause, and never prints the secret.
func assertRedacted(t *testing.T, err error) {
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
