package navidrome_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/mediaserver/navidrome/v2"
)

// assertNoAuthInText checks one cause for the username, token and salt sent with the request.
func assertNoAuthInText(t *testing.T, text string, query url.Values, seen int) {
	t.Helper()
	if text == "" {
		t.Fatalf("error chain has an empty cause at cause %d", seen)
	}
	if seen == 0 && !strings.Contains(text, "navidrome: ") {
		t.Fatalf("error chain root lacks module prefix: %q", text)
	}
	if strings.Contains(text, "://") {
		t.Fatalf("error chain leaks a URL at cause %d", seen)
	}
	for _, name := range []string{"u", "t", "s"} {
		value := query.Get(name)
		if value == "" {
			t.Fatalf("request missing authentication parameter %s", name)
		}
		if strings.Contains(text, value) {
			t.Fatalf("error chain leaks parameter %s at cause %d", name, seen)
		}
	}
}

// isEmptySyntaxError reports a JSON syntax error without text: the client keeps only its offset.
func isEmptySyntaxError(err error) bool {
	syntax, ok := err.(*json.SyntaxError) //nolint:errorlint // Why: judges this one cause, not the ones it wraps.
	return ok && syntax.Error() == ""
}

// assertNoKeyInChain checks both Unwrap forms for request credentials and *url.Error values.
func assertNoKeyInChain(t *testing.T, err error, username string, query url.Values) {
	t.Helper()
	if query.Get("u") != username {
		t.Fatal("request missing the expected username")
	}
	stack := []error{err}
	for seen := 0; len(stack) > 0 && seen < 256; seen++ {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e == nil {
			continue
		}
		if isEmptySyntaxError(e) {
			continue
		}
		assertNoAuthInText(t, e.Error(), query, seen)
		switch w := e.(type) { //nolint:errorlint // Why: reads one cause at a time; the loop walks the rest.
		case *url.Error:
			t.Fatalf("error chain keeps a *url.Error at cause %d", seen)
		case interface{ Unwrap() error }:
			stack = append(stack, w.Unwrap())
		case interface{ Unwrap() []error }:
			stack = append(stack, w.Unwrap()...)
		}
	}
	if len(stack) > 0 {
		t.Fatal("error chain has more than 256 causes")
	}
}

// requestRecordKey identifies the record for a single request.
type requestRecordKey struct{}

// requestRecord holds the outgoing query and whether the client received the malformed redirect.
type requestRecord struct {
	query    url.Values
	answered bool
}

// recordingTransport records the request query even when the connection fails.
type recordingTransport struct{ base http.RoundTripper }

// RoundTrip records the query before sending the request and checks the response for the malformed redirect.
func (r recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	record, ok := req.Context().Value(requestRecordKey{}).(*requestRecord)
	if ok {
		record.query = req.URL.Query()
	}
	resp, err := r.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if ok && resp.StatusCode == http.StatusFound && strings.HasPrefix(resp.Header.Get("Location"), "/%zz") {
		record.answered = true
	}
	return resp, nil
}

// recordingClient returns a client that records each request over a clone of the default transport.
func recordingClient(t *testing.T) *http.Client {
	t.Helper()
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		t.Fatal("default transport is no *http.Transport")
	}
	transport := base.Clone()
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: recordingTransport{base: transport}}
}

// wantRedirectRead checks that a confirmed malformed redirect reports a protocol error.
func wantRedirectRead(t *testing.T, answered bool, err error) {
	t.Helper()
	if !answered {
		t.Fatal("client never received the malformed redirect response")
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || (errors.As(err, &netErr) && netErr.Timeout()) {
		t.Fatal("request ended by a deadline, cancel or timeout")
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal("request failed while reading the response")
	}
	if !strings.HasSuffix(err.Error(), ": protocol error") {
		t.Fatal("expected a redirect protocol error")
	}
}

// TestRedirectErrorKeepsKeyOut checks that a malformed redirect Location repeating the request query keeps the username, token and salt out of the error chain.
func TestRedirectErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "redirect-probe-key-5c1e"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Why: an invalid percent escape makes the client fail to parse Location, and net/http quotes Location in that error.
		w.Header().Set("Location", "/%zz?"+r.URL.RawQuery)
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	c, err := navidrome.New(srv.URL, key, "password", navidrome.WithHTTPClient(recordingClient(t)))
	if err != nil {
		t.Fatal("client creation failed")
	}
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "genres", call: func(ctx context.Context) error {
			_, err := c.GetGenres(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			// Why: the transport sees the parsed 302 before the client follows it, so a deadline, a cancel or a truncated status line leaves the flag unset.
			var record requestRecord
			ctx = context.WithValue(ctx, requestRecordKey{}, &record)
			err := tt.call(ctx)
			if err == nil {
				t.Fatal("expected a redirect error")
			}
			wantRedirectRead(t, record.answered, err)
			assertNoKeyInChain(t, err, key, record.query)
			if !strings.HasPrefix(err.Error(), "navidrome: ") {
				t.Errorf("error lacks the module prefix: %v", err)
			}
		})
	}
}

// TestTransportErrorKeepsDialCause checks that a refused connection keeps its *net.OpError cause for callers.
func TestTransportErrorKeepsDialCause(t *testing.T) {
	t.Parallel()
	const key = "dial-probe-user"
	// Why: port 0 never accepts a connection, while the port of a closed test server can be taken by a parallel test's server.
	closed := "http://127.0.0.1:0"
	c, err := navidrome.New(closed, key, "password", navidrome.WithHTTPClient(recordingClient(t)))
	if err != nil {
		t.Fatal("client creation failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var record requestRecord
	ctx = context.WithValue(ctx, requestRecordKey{}, &record)
	err = func(ctx context.Context) error {
		_, err := c.GetGenres(ctx)
		return err
	}(ctx)
	var opErr *net.OpError
	if !errors.As(err, &opErr) {
		t.Error("error lost its dial cause")
	}
	assertNoKeyInChain(t, err, key, record.query)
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
	c, err := navidrome.New(srv.URL, key, "password", navidrome.WithHTTPClient(recordingClient(t)))
	if err != nil {
		t.Fatal("client creation failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	var record requestRecord
	ctx = context.WithValue(ctx, requestRecordKey{}, &record)
	err = func(ctx context.Context) error {
		_, err := c.GetGenres(ctx)
		return err
	}(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Error("error lost its deadline cause")
	}
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Error("error lost its timeout signal")
	}
	assertNoKeyInChain(t, err, key, record.query)
}
