package metadata_test

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
)

// assertNoKeyInChain fails the test when err or any error it wraps, through either Unwrap form, repeats key or is a *url.Error, whose text repeats the request URL.
func assertNoKeyInChain(t *testing.T, err error, key string) {
	t.Helper()
	stack := []error{err}
	for seen := 0; len(stack) > 0 && seen < 256; seen++ {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e == nil {
			continue
		}
		if strings.Contains(e.Error(), key) {
			t.Errorf("error chain leaks the key at cause %d: %v", seen, e)
		}
		switch w := e.(type) { //nolint:errorlint // Why: reads one cause at a time; the loop walks the rest.
		case *url.Error:
			t.Errorf("error chain keeps a *url.Error at cause %d: %v", seen, w)
		case interface{ Unwrap() error }:
			stack = append(stack, w.Unwrap())
		case interface{ Unwrap() []error }:
			stack = append(stack, w.Unwrap()...)
		}
	}
	if len(stack) > 0 {
		t.Errorf("error chain has more than 256 causes: %v", err)
	}
}

// redirectSeenKey keys the flag a redirectRecorder sets for one request.
type redirectSeenKey struct{}

// redirectRecorder passes each request to its base transport and flags the request when its response is the malformed redirect.
type redirectRecorder struct{ base http.RoundTripper }

// RoundTrip sends the request and sets the request's flag when the answer is a 302 whose Location carries the invalid escape.
func (r redirectRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := r.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	seen, ok := req.Context().Value(redirectSeenKey{}).(*atomic.Bool)
	if ok && resp.StatusCode == http.StatusFound && strings.HasPrefix(resp.Header.Get("Location"), "/%zz") {
		seen.Store(true)
	}
	return resp, nil
}

// redirectClient returns an HTTP client over a clone of the default transport that records the malformed redirect.
func redirectClient(t *testing.T) *http.Client {
	t.Helper()
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		t.Fatal("default transport is no *http.Transport")
	}
	transport := base.Clone()
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: redirectRecorder{base: transport}}
}

// wantRedirectRead fails the test unless the client read the redirect response and err is the withheld redirect error: no deadline, cancel, timeout, read error or EOF.
func wantRedirectRead(t *testing.T, answered bool, err error) {
	t.Helper()
	if !answered {
		t.Fatalf("client never received the malformed redirect response: %v", err)
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || (errors.As(err, &netErr) && netErr.Timeout()) {
		t.Fatalf("request ended by a deadline, cancel or timeout: %v", err)
	}
	// Why: a failed read after the first byte surfaces as a read error or EOF; only the malformed Location leaves the withheld error alone.
	var opErr *net.OpError
	if errors.As(err, &opErr) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("request failed while reading the response: %v", err)
	}
	if !strings.Contains(err.Error(), "cause withheld because it may repeat the request URL") {
		t.Fatalf("error is not the withheld redirect error: %v", err)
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
	c := metadata.NewBaseClient(srv.URL+"/?apikey="+key, "metadata", metadata.WithHTTPClient(redirectClient(t)))
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "raw", call: func(ctx context.Context) error {
			_, _, err := c.DoRaw(ctx, http.MethodGet, "", http.NoBody)
			return err
		}},
		{name: "raw-url", call: func(ctx context.Context) error {
			_, _, err := c.DoRawURL(ctx, http.MethodGet, srv.URL+"/?apikey="+key, http.NoBody)
			return err
		}},
		{name: "json", call: func(ctx context.Context) error {
			var out map[string]any
			return c.Get(ctx, "", &out)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			// Why: the transport sees the parsed 302 before the client follows it, so a deadline, a cancel or a truncated status line leaves the flag unset.
			var answered atomic.Bool
			ctx = context.WithValue(ctx, redirectSeenKey{}, &answered)
			err := tt.call(ctx)
			if err == nil {
				t.Fatal("expected a redirect error")
			}
			wantRedirectRead(t, answered.Load(), err)
			assertNoKeyInChain(t, err, key)
			if !strings.HasPrefix(err.Error(), "metadata: ") {
				t.Errorf("error lacks the module prefix: %v", err)
			}
		})
	}
}

// TestTransportErrorKeepsDialCause checks that a refused connection keeps its *net.OpError cause for callers.
func TestTransportErrorKeepsDialCause(t *testing.T) {
	t.Parallel()
	const key = "dial-probe-key-9b2d"
	// Why: port 0 never accepts a connection, while the port of a closed test server can be taken by a parallel test's server.
	closed := "http://127.0.0.1:0"
	c := metadata.NewBaseClient(closed+"/?apikey="+key, "metadata")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := func(ctx context.Context) error {
		_, _, err := c.DoRaw(ctx, http.MethodGet, "", http.NoBody)
		return err
	}(ctx)
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Errorf("error lost its dial cause: %v", err)
	}
	assertNoKeyInChain(t, err, key)
}

// TestTransportErrorKeepsDeadline checks that a request cut off by its deadline still matches context.DeadlineExceeded and reports a timeout.
func TestTransportErrorKeepsDeadline(t *testing.T) {
	t.Parallel()
	const key = "deadline-probe-key-7f3c"
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	c := metadata.NewBaseClient(srv.URL+"/?apikey="+key, "metadata")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := func(ctx context.Context) error {
		_, _, err := c.DoRaw(ctx, http.MethodGet, "", http.NoBody)
		return err
	}(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error lost its deadline cause: %v", err)
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Errorf("error lost its timeout signal: %v", err)
	}
	assertNoKeyInChain(t, err, key)
}

// TestTransportErrorKeepsPathQueryOut checks that a key in the query part of path stays out of the error chain.
func TestTransportErrorKeepsPathQueryOut(t *testing.T) {
	t.Parallel()
	const key = "path-probe-key-3e8a"
	// Why: port 0 never accepts a connection, while the port of a closed test server can be taken by a parallel test's server.
	closed := "http://127.0.0.1:0"
	c := metadata.NewBaseClient(closed, "metadata")
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "raw", call: func(ctx context.Context) error {
			_, _, err := c.DoRaw(ctx, http.MethodGet, "/items?apikey="+key, http.NoBody)
			return err
		}},
		{name: "json", call: func(ctx context.Context) error {
			var out map[string]any
			return c.Get(ctx, "/items?apikey="+key, &out)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := tt.call(ctx)
			if err == nil {
				t.Fatal("expected a transport error")
			}
			assertNoKeyInChain(t, err, key)
			if !strings.Contains(err.Error(), "/items") {
				t.Errorf("error lost the query-free path: %v", err)
			}
		})
	}
}
