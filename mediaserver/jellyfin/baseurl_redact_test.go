package jellyfin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestBaseURLRedaction(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"http://user:plain-key@h/%zz", "http://plain-key:80x", "ftp://plain-key"} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()
			_, err := New(raw)
			assertBaseURLRedacted(t, err)
		})
	}
	raw := "http://127.0.0.1"
	if _, err := New(raw); err != nil {
		t.Fatal(err)
	}
}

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

func TestRequestURLRedaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c, err := New("http://user:plain-key@h")
	if err != nil {
		t.Fatal(err)
	}
	err = c.doRequest(ctx, "GET", "/%zz", nil, nil)
	assertBaseURLRedacted(t, err)
	_, err = c.get(ctx, "/%zz", nil)
	assertBaseURLRedacted(t, err)
}
