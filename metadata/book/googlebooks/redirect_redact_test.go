package googlebooks_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/book/googlebooks/v2"
)

// assertNoKeyInChain fails the test when err or any error it wraps repeats key.
func assertNoKeyInChain(t *testing.T, err error, key string) {
	t.Helper()
	for i, e := 0, err; e != nil && i < 32; i, e = i+1, errors.Unwrap(e) {
		if strings.Contains(e.Error(), key) {
			t.Errorf("error chain leaks the key at depth %d: %v", i, e)
		}
	}
}

// TestRedirectErrorKeepsKeyOut checks that a malformed redirect Location repeating the request query never puts the key into the error chain.
func TestRedirectErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "redirect-probe-key-5c1e"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Why: an invalid percent escape makes the client fail to parse Location, and net/http quotes Location in that error.
		w.Header().Set("Location", "/%zz?"+r.URL.RawQuery)
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	c := googlebooks.New(key, metadata.WithBaseURL(srv.URL))
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "search", call: func(ctx context.Context) error {
			_, err := c.Search(ctx, "dune")
			return err
		}},
		{name: "post", call: func(ctx context.Context) error {
			return c.AddVolumeToBookshelf(ctx, 1, "vol1")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := tt.call(ctx)
			if err == nil {
				t.Fatal("expected a redirect error")
			}
			assertNoKeyInChain(t, err, key)
			if !strings.HasPrefix(err.Error(), "googlebooks: ") {
				t.Errorf("error lacks the module prefix: %v", err)
			}
		})
	}
}

// TestTransportErrorKeepsDialCause checks that a refused connection keeps its *net.OpError cause for callers.
func TestTransportErrorKeepsDialCause(t *testing.T) {
	t.Parallel()
	const key = "dial-probe-key-9b2d"
	srv := httptest.NewServer(http.NotFoundHandler())
	closed := srv.URL
	srv.Close()
	c := googlebooks.New(key, metadata.WithBaseURL(closed))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := func(ctx context.Context) error {
		_, err := c.Search(ctx, "dune")
		return err
	}(ctx)
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Errorf("error lost its dial cause: %v", err)
	}
	assertNoKeyInChain(t, err, key)
}
