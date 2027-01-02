package fixture

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// newRequestWithContext stands for the module-local request constructor.
func newRequestWithContext(ctx context.Context, method, raw string, _ any) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, method, raw, http.NoBody)
}

// sendFailure exercises the URL in the error of a failed request.
func sendFailure(ctx context.Context, client *http.Client, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := client.Do(req)
	if err != nil {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s: %w", raw, err)
	}
	if resp.StatusCode != http.StatusOK {
		// ruleid: request-url-in-later-error
		return errors.New("get " + raw + ": " + resp.Status)
	}
	return resp.Body.Close()
}

// assigned exercises the assignment form and a transformed URL.
func assigned(ctx context.Context, raw string) error {
	var req *http.Request
	var err error
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, strings.TrimSpace(raw))
}

// helper exercises the module-local request constructor.
func helper(ctx context.Context, raw string) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, raw)
}

// helperAssigned exercises the assignment form of the module-local constructor.
func helperAssigned(ctx context.Context, raw string) error {
	var req *http.Request
	var err error
	req, err = newRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, raw)
}

// named exercises an error that names the operation, not the URL.
func named(ctx context.Context, client *http.Client, base, path string) error {
	raw := base + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := client.Do(req)
	if err != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("get %s: %w", path, err)
	}
	return resp.Body.Close()
}

// urlField exercises error text built from the URL field of the request.
func urlField(ctx context.Context, hc *http.Client, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := hc.Do(req)
	if err != nil {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s: failed", req.URL)
	}
	if resp.StatusCode != http.StatusOK {
		// ruleid: request-url-in-later-error
		return errors.New("bad status from " + req.URL.String())
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("get %s: status %d", req.Method, resp.StatusCode)
}

// aliased exercises the URL under another name.
func aliased(ctx context.Context, client *http.Client, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := client.Do(req)
	if err != nil {
		saved := raw
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s", saved)
	}
	return resp.Body.Close()
}

// fieldAliased exercises the URL field of the request under another name.
func fieldAliased(ctx context.Context, client *http.Client, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := client.Do(req)
	if err != nil {
		saved := req.URL
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s", saved)
	}
	return resp.Body.Close()
}

// reassigned exercises a URL variable that holds other text by then.
func reassigned(ctx context.Context, client *http.Client, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := client.Do(req)
	if err != nil {
		raw = "GET items"
		// ok: request-url-in-later-error
		return fmt.Errorf("get %s", raw)
	}
	return resp.Body.Close()
}

// parsed exercises the parsed URL whose text built the request.
func parsed(ctx context.Context, client *http.Client, u *url.URL) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := client.Do(req)
	if err != nil {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %v: failed", u)
	}
	return resp.Body.Close()
}

// expression exercises a URL expression that the error repeats.
func expression(ctx context.Context, client *http.Client, base, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/"+path, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := client.Do(req)
	if err != nil {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s: failed", base+"/"+path)
	}
	return resp.Body.Close()
}

// authClient stands for a client that keeps its token URL in a field.
type authClient struct {
	authURL string
	parsed  *url.URL
	http    *http.Client
}

// httpClient returns the HTTP client.
func (c *authClient) httpClient() *http.Client { return c.http }

// fieldURL exercises a URL kept in a client field: the field is URL text, an error from a call on the client is not.
func (c *authClient) fieldURL(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.authURL, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("token request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("token request to %s: status %d", c.authURL, resp.StatusCode)
	}
	return resp.Body.Close()
}

// helperParsed exercises the parsed URL and the request URL field after the module-local constructor, and its error.
func helperParsed(ctx context.Context, client *http.Client, u *url.URL) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("build: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %v: failed", u)
	}
	if resp.StatusCode != http.StatusOK {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s: status %d", req.URL, resp.StatusCode)
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("get: status %d", resp.StatusCode)
}

// helperExpression exercises a URL expression after the module-local constructor.
func helperExpression(ctx context.Context, base, path string) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, base+"/"+path, nil)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, base+"/"+path)
}

// buildFailure exercises the constructor's own error, which request-url-error-in-message reads.
func buildFailure(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ok: request-url-in-later-error
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// link is a value with a URL field that belongs to no request.
type link struct{ URL string }

// otherField exercises a URL field of a value that is no request.
func otherField(l link) error {
	// ok: request-url-in-later-error
	return fmt.Errorf("link %s is dead", l.URL)
}

// measured exercises numbers and yes-or-no answers read from the URL, which do not repeat it.
func measured(ctx context.Context, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	size := len(raw)
	secure := strings.HasPrefix(raw, "https://")
	empty := raw == ""
	set := raw != ""
	if req.ContentLength > 0 {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s", strings.ToLower(raw))
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("url size %d, secure %t, empty %t, set %t", size, secure, empty, set)
}

// savedBefore copies the URL before building the request.
func savedBefore(ctx context.Context, raw string) error {
	saved := raw
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if req.ContentLength == 0 {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s", saved)
	}
	saved = "GET items"
	// ok: request-url-in-later-error
	return fmt.Errorf("%s failed", saved)
}

// helperSavedBefore copies the URL into an existing variable before the helper call.
func helperSavedBefore(ctx context.Context, raw string) error {
	var saved string
	saved = raw
	req, err := newRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// fieldReassigned replaces a URL with an operation name or another request URL.
func (c *authClient) fieldReassigned(ctx context.Context, other string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.authURL, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if req.ContentLength == 0 {
		c.authURL = "GET items"
		// ok: request-url-in-later-error
		return fmt.Errorf("%s failed", c.authURL)
	}
	next, err := newRequestWithContext(ctx, http.MethodGet, other, nil)
	if err != nil {
		return err
	}
	c.authURL = other
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s failed", next.Method, c.authURL)
}

// describe returns a label for a client operation.
func (c *authClient) describe(value string) string { return "send " + value }

// helperFieldURL keeps a copy of the original URL when the client field changes.
func (c *authClient) helperFieldURL(ctx context.Context, endpoint, operation string) error {
	c.authURL = endpoint
	req, err := newRequestWithContext(ctx, http.MethodPost, c.authURL, nil)
	if err != nil {
		return err
	}
	saved := c.authURL
	resp, err := c.httpClient().Do(req)
	if err != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("send: %w", err)
	}
	c.authURL = operation
	if err := resp.Body.Close(); err != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("%s: %w", c.describe(c.authURL), err)
	}
	if resp.StatusCode != http.StatusOK {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("%s failed", c.describe(saved))
	}
	return nil
}

// parsedFieldURL distinguishes a parsed URL field from a call on its owner.
func (c *authClient) parsedFieldURL(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.parsed.String(), nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if c.httpClient().Timeout <= 0 {
		// ok: request-url-in-later-error
		return fmt.Errorf("%s: invalid timeout %v", req.Method, c.httpClient().Timeout)
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("get %v failed", c.parsed)
}

// savedThenReplaced copies an operation label, then replaces the variable with the request URL.
func savedThenReplaced(ctx context.Context, operation, endpoint string) error {
	saved := operation
	operation = endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, operation, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if req.ContentLength == 0 {
		// ok: request-url-in-later-error
		return fmt.Errorf("%s failed", saved)
	}
	return nil
}

// helperSavedThenReplaced does the same through the helper constructor.
func helperSavedThenReplaced(ctx context.Context, operation, endpoint string) error {
	saved := operation
	operation = endpoint
	req, err := newRequestWithContext(ctx, http.MethodGet, operation, nil)
	if err != nil {
		return err
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s failed", req.Method, saved)
}

// copyBuilds builds the request from the copy and reports the original.
func copyBuilds(ctx context.Context, raw string) error {
	saved := raw
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, saved, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if req.ContentLength == 0 {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s", raw)
	}
	raw = "GET items"
	// ok: request-url-in-later-error
	return fmt.Errorf("%s failed", raw)
}

// helperCopyBuilds builds the request from the copy through the helper constructor.
func helperCopyBuilds(ctx context.Context, raw string) error {
	saved := raw
	req, err := newRequestWithContext(ctx, http.MethodGet, saved, nil)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, raw)
}

// copyReplacedFirst replaces the copy before it builds the request.
func copyReplacedFirst(ctx context.Context, raw, endpoint string) error {
	saved := raw
	saved = endpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, saved, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, raw)
}

// parsedSavedBefore copies the parsed URL text before building the request from it.
func parsedSavedBefore(ctx context.Context, u *url.URL) error {
	saved := u.String()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if req.ContentLength == 0 {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s", saved)
	}
	saved = "GET items"
	// ok: request-url-in-later-error
	return fmt.Errorf("%s failed", saved)
}

// helperParsedAliasBefore aliases the parsed URL before the helper builds the request from its text.
func helperParsedAliasBefore(ctx context.Context, u *url.URL) error {
	saved := u
	req, err := newRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %v", req.Method, saved)
}

// parsedAliasBefore aliases the parsed URL before building the request from its text.
func parsedAliasBefore(ctx context.Context, u *url.URL) error {
	saved := u
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %v", req.Method, saved)
}

// helperParsedSavedBefore copies the parsed URL text before the helper builds the request.
func helperParsedSavedBefore(ctx context.Context, u *url.URL) error {
	saved := u.String()
	req, err := newRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// fieldCopyBuilds builds the request from a copy of a field URL and reports the field.
func (c *authClient) fieldCopyBuilds(ctx context.Context) error {
	saved := c.authURL
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, saved, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, c.authURL)
}

// compoundSavedBefore copies compound URL text before a request built from the same text.
func compoundSavedBefore(ctx context.Context, base, path string) error {
	saved := base + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// buildURL stands for a helper that turns an operation label into a request URL.
func buildURL(operation string) (string, error) { return "https://example.invalid/" + operation, nil }

// tupleReplaced replaces the constructor input in a tuple assignment after the copy.
func tupleReplaced(ctx context.Context, operation string) error {
	saved := operation
	operation, err := buildURL(operation)
	if err != nil {
		return errors.New("build: invalid operation")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, operation, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s failed", req.Method, saved)
}

// compoundPartReplaced rewrites a part of the compound text between the copy and the call.
func compoundPartReplaced(ctx context.Context, base, path string) error {
	saved := base + path
	base = "https://example.invalid"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// tripleReplaced replaces the constructor input in a three-value assignment after the copy.
func tripleReplaced(ctx context.Context, operation string) error {
	saved := operation
	operation, _, err := splitURL(operation)
	if err != nil {
		return errors.New("build: invalid operation")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, operation, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s failed", req.Method, saved)
}

// secondReplaced replaces the constructor input as the second value of an assignment.
func secondReplaced(ctx context.Context, operation string) error {
	saved := operation
	err, operation := checkURL(operation)
	if err != nil {
		return errors.New("build: invalid operation")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, operation, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s failed", req.Method, saved)
}

// swapped swaps the constructor input with another value after the copy.
func swapped(ctx context.Context, operation, endpoint string) error {
	saved := operation
	operation, endpoint = endpoint, operation
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, operation, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if endpoint == "" {
		return errors.New("no endpoint")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s failed", req.Method, saved)
}

// splitURL stands for a helper with three results.
func splitURL(operation string) (string, string, error) { return operation, "", nil }

// checkURL stands for a helper that returns the error first.
func checkURL(operation string) (error, string) { return nil, operation }

// parsedQueryChanged changes the parsed URL after the snapshot, so the snapshot no longer holds the request text.
func parsedQueryChanged(ctx context.Context, u *url.URL) error {
	saved := u.String()
	u.RawQuery = "v=1"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// parsedAliasChanged keeps a pointer alias, which sees the field write.
func parsedAliasChanged(ctx context.Context, u *url.URL) error {
	saved := u
	u.RawQuery = "v=1"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// compoundUnrelatedWrite writes an unrelated value between the copy and the call.
func compoundUnrelatedWrite(ctx context.Context, base, path string) error {
	saved := base + path
	n := 0
	_ = n
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// compoundLastPartReplaced rewrites the last part of a three-part compound text.
func compoundLastPartReplaced(ctx context.Context, base, path string) error {
	saved := base + "?q=" + path
	path = "items"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?q="+path, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// requestReplaced replaces the request before it is sent, so req.URL no longer holds the constructor text.
func requestReplaced(ctx context.Context, hc *http.Client, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req = &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "health"}}
	resp, err := hc.Do(req)
	if err != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("get %s: failed", req.URL)
	}
	return resp.Body.Close()
}

// chainedReceiverChanged changes the parsed URL behind a chained snapshot.
func chainedReceiverChanged(ctx context.Context, u *url.URL, p string) error {
	saved := u.JoinPath(p).String()
	u.Path = "items"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.JoinPath(p).String(), nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// compoundPartTupleReplaced rewrites a part of the compound text in a tuple assignment.
func compoundPartTupleReplaced(ctx context.Context, base, path string) error {
	saved := base + path
	path, _ = strings.CutPrefix(path, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("%s %s", req.Method, saved)
}

// requestWithContext derives a request with the same URL, which stays URL text.
func requestWithContext(ctx, sendCtx context.Context, hc *http.Client, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req = req.WithContext(sendCtx)
	resp, err := hc.Do(req)
	if err != nil {
		// ruleid: request-url-in-later-error
		return fmt.Errorf("get %s: failed", req.URL)
	}
	return resp.Body.Close()
}

// requestRebuilt replaces the request and then builds a new one, whose URL is URL text again.
func requestRebuilt(ctx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req = &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "health"}}
	if ctx.Err() != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("get %s", req.URL)
	}
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("get %s", req.URL)
}

// helperRequestRebuilt does the same through the helper constructor.
func helperRequestRebuilt(ctx context.Context, target string) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return err
	}
	req = &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "health"}}
	req, err = newRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return err
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("get %s", req.URL)
}

// replacedWithContext derives a request from the replacement, which never held the constructor text.
func replacedWithContext(ctx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req = &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "health"}}
	req = req.WithContext(ctx)
	// ok: request-url-in-later-error
	return fmt.Errorf("get %s", req.URL)
}

// helperReplacedWithContext does the same through the helper constructor.
func helperReplacedWithContext(ctx context.Context, target string) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return err
	}
	req = &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "health"}}
	req = req.WithContext(ctx)
	// ok: request-url-in-later-error
	return fmt.Errorf("get %s", req.URL)
}

// requestWithContextTwice derives the request twice, which keeps its URL.
func requestWithContextTwice(ctx, sendCtx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req = req.WithContext(ctx)
	req = req.WithContext(sendCtx)
	// ruleid: request-url-in-later-error
	return fmt.Errorf("get %s", req.URL)
}

// helperRequestWithContextTwice does the same through the helper constructor.
func helperRequestWithContextTwice(ctx, sendCtx context.Context, target string) error {
	req, err := newRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return err
	}
	req = req.WithContext(ctx)
	req = req.WithContext(sendCtx)
	// ruleid: request-url-in-later-error
	return fmt.Errorf("get %s", req.URL)
}

// requestCloned clones the request into another variable, which keeps the URL.
func requestCloned(ctx, sendCtx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	sent := req.Clone(sendCtx)
	// ruleid: request-url-in-later-error
	return fmt.Errorf("get %s", sent.URL)
}

// requestMethod reports another field of the request, which holds no URL text.
func requestMethod(ctx context.Context, hc *http.Client, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := hc.Do(req)
	if err != nil {
		// ok: request-url-in-later-error
		return fmt.Errorf("%s failed: %w", req.Method, err)
	}
	// ok: request-url-in-later-error
	return fmt.Errorf("status %d", resp.StatusCode)
}

// methodJoined joins the request method with the URL in one argument.
func methodJoined(ctx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	// ruleid: request-url-in-later-error
	return errors.New(req.Method + " " + target)
}

// statusBesideURL reports the response status beside the URL.
func statusBesideURL(ctx context.Context, hc *http.Client, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := hc.Do(req)
	if err != nil {
		return errors.New("get: failed")
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("%s from %s", resp.Status, target)
}

// requestURLText formats the text of the request URL.
func requestURLText(ctx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	text := req.URL.String()
	// ruleid: request-url-in-later-error
	return errors.New("get " + text)
}

// hostOfRequestURL names only the host of the request URL.
func hostOfRequestURL(ctx context.Context, u *url.URL) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	if req.Method != http.MethodGet {
		// ok: request-url-in-later-error
		return fmt.Errorf("get from %s: unexpected method", req.URL.Host)
	}
	if req.Close {
		// ok: request-url-in-later-error
		return fmt.Errorf("get from %s port %s: closed", u.Hostname(), u.Port())
	}
	// ruleid: request-url-in-later-error
	return fmt.Errorf("get %s: failed", req.URL.Path)
}
