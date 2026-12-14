package fixture

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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
