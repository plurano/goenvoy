package fixture

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// declaredResults declares both Do results with var, which hides the error from the rule.
func (c *keyClient) declaredResults(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	var resp, doErr = c.http.Do(req)
	if doErr != nil {
		return fmt.Errorf("get: %w", doErr) // $ Alert
	}
	return resp.Body.Close()
}

// namedAliasReturned copies the Do error from another variable into the named result and returns it by name.
func (c *keyClient) namedAliasReturned(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	resp, doErr := c.http.Do(req)
	if doErr != nil {
		err = doErr
		return nil, err // $ Alert
	}
	return resp, nil
}

// namedAliasRedacted sanitizes the copied Do error before it returns it by name.
func (c *keyClient) namedAliasRedacted(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	resp, doErr := c.http.Do(req)
	if doErr != nil {
		err = transportCause(doErr)
		return nil, err
	}
	return resp, nil
}

// namedJoinReturned joins the Do error into the named result.
func (c *keyClient) namedJoinReturned(ctx context.Context) (err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, doErr := c.http.Do(req)
	if doErr != nil {
		err = errors.Join(errors.New("request"), doErr) // $ Alert
		return err                                      // $ Alert
	}
	return resp.Body.Close()
}

// namedRestoredReturned redacts the Do error and then puts the raw one back.
func (c *keyClient) namedRestoredReturned(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	resp, err = c.http.Do(req)
	if err != nil {
		raw := err
		err = transportCause(err)
		if ctx.Err() == nil {
			err = raw
		}
		return nil, err // $ Alert
	}
	return resp, nil
}

// namedRetryReturned keeps the last Do error of a retry loop in the named result.
func (c *keyClient) namedRetryReturned(ctx context.Context) (resp *http.Response, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	for range 3 {
		got, doErr := c.http.Do(req)
		if doErr == nil {
			return got, nil
		}
		err = doErr
	}
	return nil, err // $ Alert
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
