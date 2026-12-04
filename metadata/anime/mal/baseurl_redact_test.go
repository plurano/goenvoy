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
