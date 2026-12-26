package fixture

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
)

// contains reads the error text for a decision.
func (c *keyClient) contains(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return strings.Contains(err.Error(), "reset")
}

// andContains reads the error text behind a nil test.
func (c *keyClient) andContains(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return err != nil && strings.Contains(err.Error(), "x")
}

// osTimeout asks the os package.
func (c *keyClient) osTimeout(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return os.IsTimeout(err)
}

// assertOK keeps the outcome of a type assertion.
func (c *keyClient) assertOK(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	_, ok := err.(net.Error)
	return ok
}

// assertTimeout asks the asserted error.
func (c *keyClient) assertTimeout(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	ne, ok := err.(net.Error)
	return ok && ne.Timeout()
}

// isRetryable reports whether err allows a retry.
func isRetryable(err error) bool { return errors.Is(err, net.ErrClosed) }

// retryable passes the error to a predicate.
func (c *keyClient) retryable(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return isRetryable(err)
}

// unwrapped returns the cause, which holds no URL.
func (c *keyClient) unwrapped(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return errors.Unwrap(err)
}

// switchRedacted redacts in a switch without a tag, and its last return hands out nil.
func (c *keyClient) switchRedacted(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	switch {
	case err != nil:
		return c.redactError(err)
	}
	return err
}

// switchReturned returns the Do error from a switch without a tag.
func (c *keyClient) switchReturned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	switch {
	case err == nil:
		return err
	default:
		return err // $ Alert
	}
}

// succeeded returns only whether the Do call worked.
func (c *keyClient) succeeded(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	return err == nil
}

// timedOut returns only the kind of the Do error.
func (c *keyClient) timedOut(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	return errors.Is(err, context.DeadlineExceeded)
}

// switchTagFalse returns the Do error from a switch with a false tag.
func (c *keyClient) switchTagFalse(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	switch false {
	case err == nil:
		return err // $ Alert
	}
	return nil
}

// switchTagVariable returns the Do error after a switch with a variable tag.
func (c *keyClient) switchTagVariable(ctx context.Context, ok bool) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	switch ok {
	case err != nil:
		return nil
	}
	return err // $ Alert
}

// switchTagCall returns the Do error from a switch with a call in its tag.
func (c *keyClient) switchTagCall(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	switch ctx.Err() != nil {
	case err == nil:
		return err // $ Alert
	}
	return nil
}

// switchTagTrue redacts in a switch with a true tag, and its last return hands out nil.
func (c *keyClient) switchTagTrue(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	switch true {
	case err != nil:
		return c.redactError(err)
	}
	return err
}
