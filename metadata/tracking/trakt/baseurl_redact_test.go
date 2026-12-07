package trakt

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
)

// TestBaseURLRedaction checks request errors do not expose the embedded key or parse cause.
func TestBaseURLRedaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := New("", metadata.WithBaseURL("http://user:plain-key@h"))
	_, err := c.get(ctx, "/%zz", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	var urlErr *url.Error
	var escErr url.EscapeError
	if errors.As(err, &urlErr) || errors.As(err, &escErr) {
		t.Error("error retains cause")
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), "plain-key") {
		t.Error("error leaks key")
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
				_, err := c.CreateList(ctx, nil)
				return err
			},
		},
		{
			name: "delete",
			call: func() error { return c.DeleteList(ctx, "list") },
		},
		{
			name: "put",
			call: func() error { return c.UpdateList(ctx, "list", nil) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertRedacted(t, tt.call())
		})
	}
}

// assertRedacted fails the test unless err is non-nil, carries no URL error in its chain, and never prints the secret.
func assertRedacted(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	var urlErr *url.Error
	var escErr url.EscapeError
	if errors.As(err, &urlErr) || errors.As(err, &escErr) {
		t.Error("error retains cause")
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), "plain-key") {
		t.Error("error leaks key")
	}
}
