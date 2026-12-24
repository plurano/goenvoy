package fixture

import (
	"context"
	"net/http"
)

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
