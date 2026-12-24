package fixture

import (
	"context"
	"errors"
	"net/http"
)

// closeRedacted joins a close error to a named result that never held the Do error.
func (c *keyClient) closeRedacted(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return c.redactError(err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, cerr)
		}
	}()
	return nil
}

// priorReplaced returns the Do error in place of its parameter.
func (c *keyClient) priorReplaced(ctx context.Context, prior error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if prior == nil {
		_, prior = c.http.Do(req)
	}
	return prior // $ Alert
}

// requestReplaced replaces the captured request before the closure runs.
func (c *keyClient) requestReplaced(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() error {
		_, err := c.http.Do(req)
		return err
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	return send()
}
