package letterboxd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
)

// TestRequestURLRedaction checks token request errors do not expose the embedded key or parse cause.
func TestRequestURLRedaction(t *testing.T) {
	t.Parallel()
	c := NewWithClientCredentials("client", "secret", metadata.WithBaseURL("http://user:plain-key@h/%zz"))
	_, err := c.GetFilm(context.Background(), "film")
	assertBaseURLRedacted(t, err)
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
