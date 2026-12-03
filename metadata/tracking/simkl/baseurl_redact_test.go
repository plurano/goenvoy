package simkl

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/metadata"
)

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
