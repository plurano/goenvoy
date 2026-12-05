package mal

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
	_, err := c.buildGetRequest(ctx, "/%zz", nil)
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

// TestRequestURLRedaction checks token request errors do not expose the embedded key or parse cause.
func TestRequestURLRedaction(t *testing.T) {
	t.Parallel()
	c := New("", metadata.WithBaseURL("http://127.0.0.1"))
	c.SetAuthURL("http://user:plain-key@h/%zz")
	_, err := c.ExchangeCode(context.Background(), "code", &PKCEChallenge{CodeVerifier: "verifier"}, "")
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
