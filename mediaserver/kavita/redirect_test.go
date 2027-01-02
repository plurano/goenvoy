package kavita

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
)

// TestAuthenticateNeedsUser checks that an answer without a user is no proof of a valid key.
func TestAuthenticateNeedsUser(t *testing.T) {
	t.Parallel()

	for name, body := range map[string]string{
		"login page": "<html><body>Sign in</body></html>",
		"no user":    "{}",
		"ID zero":    `{"id":0}`,
		"empty":      "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })
			if err := c.Authenticate(context.Background()); err == nil {
				t.Error("Authenticate passed without a user in the answer")
			}
		})
	}
}

// TestRedirectToOtherOrigin checks that the key does not follow a redirect to another host, port or scheme.
func TestRedirectToOtherOrigin(t *testing.T) {
	t.Parallel()

	for name, start := range map[string]func(http.Handler) *httptest.Server{
		"other port":    httptest.NewServer,
		"HTTPS to HTTP": httptest.NewTLSServer,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var reached atomic.Bool
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				reached.Store(true)
				_, _ = w.Write([]byte("[]"))
			}))
			t.Cleanup(other.Close)
			server := start(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
			t.Cleanup(server.Close)

			follow := *server.Client()
			follow.CheckRedirect = func(*http.Request, []*http.Request) error { return nil }
			assertRedirectRefused(t, server.URL, server.Client())
			assertRedirectRefused(t, server.URL, &follow)
			if reached.Load() {
				t.Error("the other server got a request")
			}
		})
	}
}

// assertRedirectRefused checks that a request through hc ends with a refused redirect and an error without the key.
func assertRedirectRefused(t *testing.T, baseURL string, hc *http.Client) {
	t.Helper()
	c, err := New(baseURL, "secret-key", WithHTTPClient(hc))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = c.GetLibraries(context.Background())
	if err == nil || !strings.Contains(err.Error(), "refused") || strings.Contains(err.Error(), "secret-key") {
		t.Errorf("err = %v, want a refused redirect without the key", err)
	}
}

// TestRedirectToLookalikeHost checks that a host name that only Unicode lower-casing makes equal gets no request.
func TestRedirectToLookalikeHost(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.RedirectHandler("http://kav%C4%B0ta.test/x", http.StatusTemporaryRedirect))
	t.Cleanup(server.Close)
	var dialed []string
	hc := &http.Client{Transport: &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			dialed = append(dialed, addr)
			return new(net.Dialer).DialContext(ctx, network, server.Listener.Addr().String())
		},
	}}
	assertRedirectRefused(t, "http://kavita.test", hc)
	if len(dialed) != 1 || dialed[0] != "kavita.test:80" {
		t.Errorf("dialed %v, want only kavita.test:80", dialed)
	}
}

// TestRedirectWithinOrigin checks that a redirect on the same server works and that an endless one stops.
func TestRedirectWithinOrigin(t *testing.T) {
	t.Parallel()

	var endless atomic.Int32
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/Library/libraries":
			http.Redirect(w, r, "/new", http.StatusFound)
		case "/new":
			_, _ = w.Write([]byte("[]"))
		default:
			endless.Add(1)
			http.Redirect(w, r, "/endless", http.StatusFound)
		}
	})
	if _, err := c.GetLibraries(context.Background()); err != nil {
		t.Errorf("redirect on the same server: %v", err)
	}
	if _, err := c.GetUsers(context.Background()); err == nil || !strings.Contains(err.Error(), "stopped after 10 redirects") {
		t.Errorf("err = %v, want a stop of the endless redirect", err)
	}
	if got := endless.Load(); got != maxRedirects {
		t.Errorf("requests = %d, want %d", got, maxRedirects)
	}
}

// TestRedirectKeepsCustomPolicy checks that the policy of a custom client decides on redirects on the same server.
func TestRedirectKeepsCustomPolicy(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.RedirectHandler("/new", http.StatusFound))
	t.Cleanup(server.Close)
	errPolicy := errors.New("no redirects here")
	custom := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return errPolicy }}
	c, err := New(server.URL, "key", WithHTTPClient(custom))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := c.GetLibraries(context.Background()); !errors.Is(err, errPolicy) {
		t.Errorf("err = %v, want the error of the custom policy", err)
	}
}

// TestOrigin checks that only another scheme, host or port makes another origin.
func TestOrigin(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		a, b string
		same bool
	}{
		{"http://kavita.test/a", "http://KAVITA.test:80/b", true},
		{"https://kavita.test", "https://kavita.test:443", true},
		{"http://[::1]:5000", "http://[::1]:5000/x", true},
		{"http://kavita.test", "https://kavita.test", false},
		{"http://kavita.test:5000", "https://kavita.test:5000", false},
		{"https://kavita.test", "https://kavita.test.example", false},
		{"http://kavita.test:5000", "http://kavita.test:5001", false},
		{"http://kavita.test", "http://kav%C4%B0ta.test", false},
		{"http://kavita.test", "http://kav\u0130ta.test", false},
		{"http://kav\u00efta.test", "http://KAV\u00efTA.test", true},
	} {
		a, errA := url.Parse(tc.a)
		b, errB := url.Parse(tc.b)
		if err := errors.Join(errA, errB); err != nil {
			t.Fatal(err)
		}
		if got := origin(a) == origin(b); got != tc.same {
			t.Errorf("%s and %s: same origin = %v, want %v", tc.a, tc.b, got, tc.same)
		}
	}
}
