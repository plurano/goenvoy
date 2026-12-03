package queue

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// TestBaseURLRedaction checks malformed Transmission base URLs are rejected without exposing the embedded key or parse cause.
func TestBaseURLRedaction(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"http://user:plain-key@h/%zz", "http://plain-key:80x"} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			_, _, err := transmissionTarget(raw)
			if err == nil {
				t.Fatal("expected error")
			}
			if errors.Unwrap(err) != nil {
				t.Error("error retains cause")
			}
			if strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), "plain-key") {
				t.Error("error leaks key")
			}
		})
	}
	if _, _, err := transmissionTarget("http://127.0.0.1"); err != nil {
		t.Fatal(err)
	}
}
