package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// answers serves one handler per request, the last one for every request after it, and counts requests.
func answers(t *testing.T, handlers ...http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	count := new(atomic.Int32)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(count.Add(1))
		handlers[min(n, len(handlers))-1](w, r)
	}))
	t.Cleanup(server.Close)
	return server, count
}

// status answers with code and no body.
func status(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

// content answers 200 with text.
func content(text string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(text)) }
}

// hang answers nothing until the client gives up.
func hang(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }

// truncated announces more bytes than it sends, so the client sees the connection break.
func truncated(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Length", "1000")
	_, _ = w.Write([]byte("{"))
}

// shortRetries allows three retries with short pauses.
func shortRetries() *retryBudget {
	return &retryBudget{pauses: []time.Duration{time.Millisecond, 2 * time.Millisecond, 3 * time.Millisecond}}
}

// fetchOnce checks the sample pin against base with three short pauses and returns the retry notes.
func fetchOnce(t *testing.T, base string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var out bytes.Buffer
	c := checker{
		client: &http.Client{Timeout: 2 * time.Second}, base: base, out: &out,
		retries: shortRetries(),
	}
	err := c.one(ctx, samplePin(digest([]byte(sampleSpec))))
	return out.String(), err
}

// matches reports whether err holds want, or is nil when want is empty.
func matches(err error, want string) bool {
	if want == "" {
		return err == nil
	}
	return err != nil && strings.Contains(err.Error(), want)
}

// TestFetchRetriesOnlyOutages plants each kind of answer and checks the verdict and the number of requests.
func TestFetchRetriesOnlyOutages(t *testing.T) {
	t.Parallel()
	good := content(sampleSpec)
	tests := []struct {
		name     string
		answers  []http.HandlerFunc
		requests int32
		want     string // part of the error; empty for none
	}{
		{"503 twice, then the file", []http.HandlerFunc{status(503), status(503), good}, 3, ""},
		{"503 up to the last attempt, then the file", []http.HandlerFunc{status(503), status(503), status(503), good}, 4, ""},
		{"503 on every attempt", []http.HandlerFunc{status(503)}, 4, "HTTP 503 (attempts: 4)"},
		{"500 once, then the file", []http.HandlerFunc{status(500), good}, 2, ""},
		{"502 once, then the file", []http.HandlerFunc{status(502), good}, 2, ""},
		{"504 once, then the file", []http.HandlerFunc{status(504), good}, 2, ""},
		{"599 once, then the file", []http.HandlerFunc{status(599), good}, 2, ""},
		{"600 is no outage", []http.HandlerFunc{status(600), good}, 1, "HTTP 600"},
		{"499 is no outage", []http.HandlerFunc{status(499), good}, 1, "HTTP 499"},
		{"429 once, then the file", []http.HandlerFunc{status(429), good}, 2, ""},
		{"a timeout once, then the file", []http.HandlerFunc{hang, good}, 2, ""},
		{"a broken reply once, then the file", []http.HandlerFunc{truncated, good}, 2, ""},
		{"other content", []http.HandlerFunc{content("{}"), good}, 1, "has sha256"},
		{"503 once, then other content", []http.HandlerFunc{status(503), content("{}"), good}, 2, digest([]byte(sampleSpec)) + " (attempts: 2)"},
		{"404", []http.HandlerFunc{status(404), good}, 1, "HTTP 404"},
		{"503 once, then 404", []http.HandlerFunc{status(503), status(404), good}, 2, "HTTP 404 (attempts: 2)"},
		{"a file above the size bound", []http.HandlerFunc{content(strings.Repeat(" ", maxSpecBytes+1)), good}, 1, "larger than"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			server, count := answers(t, test.answers...)
			notes, err := fetchOnce(t, server.URL)
			if !matches(err, test.want) {
				t.Errorf("one = %v, want an error with %q (empty for none)", err, test.want)
			}
			if got := count.Load(); got != test.requests {
				t.Errorf("requests = %d, want %d", got, test.requests)
			}
			if got := strings.Count(notes, "attempt "); got != int(test.requests)-1 {
				t.Errorf("retry notes = %d, want %d: %q", got, test.requests-1, notes)
			}
		})
	}
}

// TestFetchStopsWaitingWhenTheRunEnds checks that a pause does not outlive the run and that the
// error still names the outage.
func TestFetchStopsWaitingWhenTheRunEnds(t *testing.T) {
	t.Parallel()
	server, count := answers(t, status(503))
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	c := checker{client: server.Client(), base: server.URL, out: new(bytes.Buffer), retries: &retryBudget{pauses: []time.Duration{time.Hour}}}
	err := c.one(ctx, samplePin(someSHA256))
	if err == nil || !strings.Contains(err.Error(), "HTTP 503 (attempts: 1)") || !strings.Contains(err.Error(), "wait for the next attempt") {
		t.Errorf("one = %v, want the 503 and the ended wait", err)
	}
	if got := count.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

// TestOutageLeavesEveryPinAnAttempt checks that a host that stays down cannot use up the run on the
// first pin: each pin asks at least once and names the status it got.
func TestOutageLeavesEveryPinAnAttempt(t *testing.T) {
	t.Parallel()
	server, count := answers(t, status(503))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	first, second, third := samplePin(someSHA256), samplePin(someSHA256), samplePin(someSHA256)
	first.Name, second.Name, third.Name = "first", "second", "third"
	c := checker{client: server.Client(), base: server.URL, out: new(bytes.Buffer), retries: shortRetries()}
	err := c.all(ctx, []pin{first, second, third})
	want := "first: get src/openapi.json: HTTP 503 (attempts: 4)\n" +
		"second: get src/openapi.json: HTTP 503 (attempts: 1)\n" +
		"third: get src/openapi.json: HTTP 503 (attempts: 1)"
	if err == nil || err.Error() != want {
		t.Errorf("all = %v, want %s", err, want)
	}
	if got := count.Load(); got != 6 {
		t.Errorf("requests = %d, want 6", got)
	}
}

// TestFetchAfterTheRunEnded checks that a pin nobody asked for does not claim an attempt.
func TestFetchAfterTheRunEnded(t *testing.T) {
	t.Parallel()
	server, count := answers(t, status(503))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := checker{client: server.Client(), base: server.URL, out: new(bytes.Buffer), retries: shortRetries()}
	err := c.one(ctx, samplePin(someSHA256))
	if err == nil || !strings.HasPrefix(err.Error(), "not checked") || strings.Contains(err.Error(), "attempts") {
		t.Errorf("one = %v, want not checked and no attempt count", err)
	}
	if got := count.Load(); got != 0 {
		t.Errorf("requests = %d, want 0", got)
	}
}

// TestRealRunFitsItsDeadline checks the values of a real run: five growing pauses, and a deadline
// that holds even if every attempt on every pin of the manifest times out.
func TestRealRunFitsItsDeadline(t *testing.T) {
	t.Parallel()
	pins, err := readManifest("../../../upstream/specs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c := newChecker(new(bytes.Buffer), rawBase)
	pauses := c.retries.pauses
	if len(pauses) != 5 {
		t.Errorf("pauses = %v, want five", pauses)
	}
	if c.client.Timeout <= 0 {
		t.Fatal("the client of a real run has no timeout")
	}
	worst := time.Duration(len(pins)+len(pauses)) * c.client.Timeout
	var last time.Duration
	for _, pause := range pauses {
		if pause <= last {
			t.Errorf("pauses = %v, want each longer than the one before", pauses)
		}
		last = pause
		worst += pause
	}
	if worst >= deadline {
		t.Errorf("a run can take %s, want less than the deadline %s", worst, deadline)
	}
}

// TestCommandsRideOutAnOutage checks that both commands run with the retries of a real run.
func TestCommandsRideOutAnOutage(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"check", "endpoints"} {
		t.Run(command, func(t *testing.T) {
			t.Parallel()
			server, count := answers(t, status(503), content(fixtureSpec))
			root := setupTestRoot(t, "func (c *Client) Fetch(ctx context.Context) error { return c.Get(ctx, \"/items\") }\n", "")
			manifest := filepath.Join(root, "specs.yaml")
			writeManifest(t, manifest, digest([]byte(fixtureSpec)), "testmod")
			args := []string{command, "-manifest", manifest}
			if command == "endpoints" {
				args = append(args, "-root", root)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := run(ctx, args, new(bytes.Buffer), server.URL); err != nil {
				t.Errorf("run = %v, want the second attempt to pass", err)
			}
			if got := count.Load(); got != 2 {
				t.Errorf("requests = %d, want 2", got)
			}
		})
	}
}

// TestEndpointsChecksPinsAfterAnUnreadOne checks that a pin that cannot be read neither hides the
// next pin nor makes the allow entry of its own module look unused.
func TestEndpointsChecksPinsAfterAnUnreadOne(t *testing.T) {
	t.Parallel()
	server, _ := answers(t, status(404), content(fixtureSpec))
	root := setupTestRoot(t, "func (c *Client) Fetch(ctx context.Context) error { return c.Get(ctx, \"/wrong\") }\n", "")
	lost, read := samplePin(someSHA256), samplePin(digest([]byte(fixtureSpec)))
	lost.Name, lost.Module = "lost", "lostmod"
	read.Name, read.Module = "read", "testmod"
	allow := []allowEntry{{Module: "lostmod", Func: "Old"}, {Module: "testmod", Func: "Unused"}}
	c := endpointsChecker{root: root, checker: checker{client: server.Client(), base: server.URL, out: new(bytes.Buffer)}}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := c.all(ctx, []pin{lost, read}, allow)
	for _, want := range []string{"lost: get src/openapi.json: HTTP 404", "/wrong", "allow entry testmod Unused"} {
		if !matches(err, want) {
			t.Errorf("all = %v, want an error with %q", err, want)
		}
	}
	if matches(err, "allow entry lostmod") {
		t.Errorf("all = %v, want no verdict on the entry of the unread pin", err)
	}
}
