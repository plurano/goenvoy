package fixture

import (
	"context"
	"errors"
	"log"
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

// callsRedacted returns the clean error of closeRedacted.
func (c *keyClient) callsRedacted(ctx context.Context) error {
	err := c.closeRedacted(ctx)
	return err
}

// closeRaw logs the Do error in the deferred closure.
func (c *keyClient) closeRaw(ctx context.Context) (err error) {
	defer func() {
		log.Print(err) // $ Alert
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

// requestHeld runs the closure while the captured request is held.
func (c *keyClient) requestHeld(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() error {
		_, err := c.http.Do(req)
		return err // $ Alert
	}
	if err := send(); err != nil {
		return c.redactError(err)
	}
	return nil
}

// nested sends the request from a closure inside a closure.
func (c *keyClient) nested(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return retry(func() error {
		return retry(func() error {
			_, err := c.http.Do(req)
			return err // $ Alert
		})
	})
}

// viaParam sends a request that is a captured parameter.
func (c *keyClient) viaParam(req *http.Request, retry func(func() error) error) error {
	return retry(func() error {
		_, err := c.http.Do(req)
		return err // $ Alert
	})
}

// startsParam hands a request with a credential to viaParam.
func (c *keyClient) startsParam(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return c.viaParam(req, retry)
}

// calledAndPassed passes the closure on before it replaces the request.
func (c *keyClient) calledAndPassed(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() error {
		_, err := c.http.Do(req)
		return err // $ Alert
	}
	if err := retry(send); err != nil {
		return nil
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	return send() // $ Alert
}

// writtenLater sets the request after it creates the closure.
func (c *keyClient) writtenLater(ctx context.Context) error {
	var req *http.Request
	send := func() error {
		_, err := c.http.Do(req)
		return err // $ Alert
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return send() // $ Alert
}

// immediate calls the closure where it stands.
func (c *keyClient) immediate(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	err := func() error {
		_, err := c.http.Do(req)
		return err // $ Alert
	}()
	return err // $ Alert
}

// bareReturn hands out the Do error through a return statement without results.
func (c *keyClient) bareReturn(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err = c.http.Do(req)
	return
} // $ Alert

// bareRedacted cleans the named result before the same kind of return.
func (c *keyClient) bareRedacted(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err = c.http.Do(req)
	err = c.redactError(err)
	return
}

// methodValue sends the request through a variable that holds Do.
func (c *keyClient) methodValue(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	do := c.http.Do
	_, err := do(req)
	return err // $ Alert
}

// otherValue calls a variable that holds another function of the same shape.
func (c *keyClient) otherValue(ctx context.Context, do func(*http.Request) (*http.Response, error)) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := do(req)
	return err
}

// methodValueCaptured calls Do through a variable that the closure captures.
func (c *keyClient) methodValueCaptured(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	do := c.http.Do
	return retry(func() error {
		_, err := do(req)
		return err // $ Alert
	})
}

// methodValueReplaced replaces the captured Do before the closure runs.
func (c *keyClient) methodValueReplaced(ctx context.Context, other func(*http.Request) (*http.Response, error)) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	do := c.http.Do
	send := func() error {
		_, err := do(req)
		return err
	}
	do = other
	return send()
}

// writtenInside returns the Do error that the closure left in its variable.
func (c *keyClient) writtenInside(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		_, last = c.http.Do(req)
	})
	return last // $ Alert
}

// redactedInside cleans the captured error before the closure ends.
func (c *keyClient) redactedInside(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		_, last = c.http.Do(req)
		if last != nil {
			last = c.redactError(last)
		}
	})
	return last
}

// oneBranchInside cleans the captured error on one path only.
func (c *keyClient) oneBranchInside(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		_, last = c.http.Do(req)
		if ctx.Err() == nil {
			last = c.redactError(last)
		}
	})
	return last // $ Alert
}

// requestReplacedInside replaces the captured request before the closure ends.
func (c *keyClient) requestReplacedInside(ctx context.Context, retry func(func())) error {
	var req *http.Request
	retry(func() {
		req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	})
	_, err := c.http.Do(req)
	return err
}

// loggedInside logs the error through another closure before it cleans it.
func (c *keyClient) loggedInside(ctx context.Context, retry func(func())) error {
	var last error
	show := func() {
		log.Print(last) // $ Alert
	}
	retry(func() {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		_, last = c.http.Do(req)
		show()
		last = c.redactError(last)
	})
	return last
}

// passedInside hands another closure on while the captured error is raw.
func (c *keyClient) passedInside(ctx context.Context, retry func(func())) error {
	var last error
	show := func() {
		log.Print(last) // $ Alert
	}
	retry(func() {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		_, last = c.http.Do(req)
		retry(show)
		last = c.redactError(last)
	})
	return last
}
