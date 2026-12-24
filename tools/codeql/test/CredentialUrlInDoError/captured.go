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

// callsRedacted returns the clean error of closeRedacted.
func (c *keyClient) callsRedacted(ctx context.Context) error {
	err := c.closeRedacted(ctx)
	return err
}

// closeRaw joins the Do error in the deferred closure.
func (c *keyClient) closeRaw(ctx context.Context) (err error) {
	defer func() {
		err = errors.Join(err, errors.New("closed")) // $ Alert
	}()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err = c.http.Do(req)
	return err // $ Alert
}

// requestCaptured sends a request from outside the closure.
func (c *keyClient) requestCaptured(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return retry(func() error {
		_, err := c.http.Do(req)
		return err // $ Alert
	})
}

// urlCaptured builds the request in the closure from a URL outside it.
func (c *keyClient) urlCaptured(ctx context.Context, retry func(func() error) error) error {
	target := c.base + "?key=" + c.apiKey
	return retry(func() error {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
		_, err := c.http.Do(req)
		return err // $ Alert
	})
}
