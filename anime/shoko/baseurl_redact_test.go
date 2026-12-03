package shoko

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestBaseURLRedaction checks constructor and request errors hide the embedded key and wrapped parse cause.
func TestBaseURLRedaction(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"http://user:plain-key@h/%zz", "http://plain-key:80x", "ftp://plain-key"} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			_, err := New(raw)
			assertRedacted(t, err)
		})
	}
	c, err := New("http://user:plain-key@h")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("request", func(t *testing.T) {
		t.Parallel()
		assertRedacted(t, c.doRequest(context.Background(), http.MethodGet, "/%zz", nil, nil))
	})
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
