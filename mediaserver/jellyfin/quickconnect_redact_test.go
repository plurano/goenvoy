package jellyfin_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/mediaserver/jellyfin/v3"
)

const (
	// quickConnectKey stands in for the Quick Connect secret and code.
	quickConnectKey = "quick-connect-probe-4d9a"
	// closedServer is port 0, which never accepts a connection.
	closedServer = "http://base-user:base-word@127.0.0.1:0"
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
		if text := e.Error(); strings.Contains(text, key) || strings.Contains(text, "://") {
			t.Fatalf("error chain leaks the key or a URL at cause %d", seen)
		}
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

// quickConnectCall sends one request that carries the Quick Connect secret or code in its query.
type quickConnectCall struct {
	name, param, operation string
	send                   func(ctx context.Context, c *jellyfin.Client) error
}

// quickConnectCalls returns every call that carries the secret or the code.
func quickConnectCalls() []quickConnectCall {
	return []quickConnectCall{
		{
			name: "state", param: "secret", operation: "jellyfin: GET /QuickConnect/Connect: ",
			send: func(ctx context.Context, c *jellyfin.Client) error {
				_, err := c.GetQuickConnectState(ctx, quickConnectKey)
				return err
			},
		},
		{
			name: "authorize", param: "code", operation: "jellyfin: POST /QuickConnect/Authorize: ",
			send: func(ctx context.Context, c *jellyfin.Client) error {
				_, err := c.AuthorizeQuickConnect(ctx, quickConnectKey, "user-1")
				return err
			},
		},
	}
}

// failQuickConnect sends one call to a base URL and returns its error after the checks every failure shares.
func failQuickConnect(ctx context.Context, t *testing.T, call quickConnectCall, baseURL string) error {
	t.Helper()
	c, err := jellyfin.New(baseURL)
	if err != nil {
		t.Fatal("client creation failed")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = call.send(ctx, c)
	if err == nil {
		t.Fatal("expected an error")
	}
	assertNoKeyInChain(t, err, quickConnectKey)
	assertNoKeyInChain(t, err, "base-")
	return err
}

// TestQuickConnectRefusedKeepsKeyOut checks that a refused connection names the operation without its query and keeps the dial cause.
func TestQuickConnectRefusedKeepsKeyOut(t *testing.T) {
	t.Parallel()
	for _, call := range quickConnectCalls() {
		t.Run(call.name, func(t *testing.T) {
			t.Parallel()
			err := failQuickConnect(context.Background(), t, call, closedServer)
			if want := call.operation + "connection failed"; err.Error() != want {
				t.Errorf("got %q, want %q", err, want)
			}
			var opErr *net.OpError
			if !errors.As(err, &opErr) {
				t.Error("error lost its dial cause")
			}
		})
	}
}

// TestQuickConnectCanceledKeepsKeyOut checks that a canceled call still matches context.Canceled.
func TestQuickConnectCanceledKeepsKeyOut(t *testing.T) {
	t.Parallel()
	for _, call := range quickConnectCalls() {
		t.Run(call.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			err := failQuickConnect(ctx, t, call, closedServer)
			if want := call.operation + "canceled"; err.Error() != want {
				t.Errorf("got %q, want %q", err, want)
			}
			if !errors.Is(err, context.Canceled) {
				t.Error("error lost context.Canceled")
			}
		})
	}
}

// TestQuickConnectRedirectKeepsKeyOut checks redirects whose target repeats the request query and then fails.
func TestQuickConnectRedirectKeepsKeyOut(t *testing.T) {
	t.Parallel()
	targets := []struct{ name, location, class string }{
		// Why: net/http quotes a Location it fails to parse in its error.
		{name: "malformed target", location: "/%zz?", class: "protocol error"},
		{name: "refused target", location: "http://127.0.0.1:0/?", class: "connection failed"},
	}
	for _, call := range quickConnectCalls() {
		for _, target := range targets {
			t.Run(call.name+" "+target.name, func(t *testing.T) {
				t.Parallel()
				var redirected atomic.Bool
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					redirected.Store(r.URL.Query().Get(call.param) == quickConnectKey)
					w.Header().Set("Location", target.location+r.URL.RawQuery)
					w.WriteHeader(http.StatusFound)
				}))
				t.Cleanup(srv.Close)
				err := failQuickConnect(context.Background(), t, call, srv.URL)
				if !redirected.Load() {
					t.Fatal("server never saw the key in the query")
				}
				if want := call.operation + target.class; err.Error() != want {
					t.Errorf("got %q, want %q", err, want)
				}
			})
		}
	}
}

// TestQuickConnectReadKeepsKeyOut checks that a response cut short or a body of the wrong type reports fixed text.
func TestQuickConnectReadKeepsKeyOut(t *testing.T) {
	t.Parallel()
	for _, call := range quickConnectCalls() {
		t.Run(call.name+" cut short", func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", "64")
				_, _ = w.Write([]byte("{"))
			}))
			t.Cleanup(srv.Close)
			err := failQuickConnect(context.Background(), t, call, srv.URL)
			if !strings.HasPrefix(err.Error(), "jellyfin: read response: ") {
				t.Errorf("unexpected operation in %q", err)
			}
		})
		t.Run(call.name+" wrong type", func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`["` + r.URL.Query().Get(call.param) + `"]`))
			}))
			t.Cleanup(srv.Close)
			err := failQuickConnect(context.Background(), t, call, srv.URL)
			if !strings.HasPrefix(err.Error(), "jellyfin: decode ") || !strings.HasSuffix(err.Error(), ": protocol error") {
				t.Errorf("unexpected text %q", err)
			}
		})
	}
}

// TestQuickConnectRequestUnchanged checks the request headers and that an empty authorize response still reports false without an error.
func TestQuickConnectRequestUnchanged(t *testing.T) {
	t.Parallel()
	contentTypes := make(chan string, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentTypes <- r.Method + " " + r.Header.Get("Content-Type")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"Authenticated":true}`))
		}
	}))
	t.Cleanup(srv.Close)
	c, err := jellyfin.New(srv.URL)
	if err != nil {
		t.Fatal("client creation failed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	state, err := c.GetQuickConnectState(ctx, quickConnectKey)
	if err != nil || !state.Authenticated {
		t.Errorf("unexpected state answer, error %v", err)
	}
	authorized, err := c.AuthorizeQuickConnect(ctx, quickConnectKey, "")
	if err != nil || authorized {
		t.Errorf("empty authorize response gave %t, error %v", authorized, err)
	}
	for _, want := range []string{"GET ", "POST application/json"} {
		if got := <-contentTypes; got != want {
			t.Errorf("got request %q, want %q", got, want)
		}
	}
}
