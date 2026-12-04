package hasheous

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
)

// TestRequestURLRedaction checks GET and POST request errors do not expose the embedded key or parse cause.
func TestRequestURLRedaction(t *testing.T) {
	t.Parallel()
	c := New(metadata.WithBaseURL("http://user:plain-key@h/%zz"))
	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "get",
			call: func() error {
				_, err := c.LookupByMD5(context.Background(), "hash")
				return err
			},
		},
		{
			name: "post",
			call: func() error {
				_, err := c.LookupByHash(context.Background(), &HashLookupRequest{}, false)
				return err
			},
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
