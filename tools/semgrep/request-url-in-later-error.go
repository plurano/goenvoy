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
