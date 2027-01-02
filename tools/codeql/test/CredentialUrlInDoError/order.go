package fixture

import (
	"context"
	"net/http"
	"net/url"
)

// setKey writes key into the query of u.
func setKey(u *url.URL, key string) { u.RawQuery = "key=" + key }

// requestURLCaptured writes the request URL before a closure sends the request.
func (c *keyClient) requestURLCaptured(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.RawQuery = "key=" + c.apiKey
	return retry(func() error { _, err := c.http.Do(req); return err }) // $ Alert
}

// parsedURLCaptured writes a URL value before a closure builds and sends the request.
func (c *keyClient) parsedURLCaptured(ctx context.Context, retry func(func() error) error) error {
	u, parseErr := url.Parse(c.base)
	if parseErr != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	return retry(func() error {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
		_, err := c.http.Do(req)
		return err // $ Alert
	})
}

// urlHelperWritten passes the request URL to a helper that writes the key.
func (c *keyClient) urlHelperWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	setKey(req.URL, c.apiKey)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// assignedURLWritten assigns a URL to the request before writing the key to that URL.
func (c *keyClient) assignedURLWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	req.URL = u
	u.RawQuery = "key=" + c.apiKey
	_, err = c.http.Do(req)
	return err // $ Alert
}

// aliasWrittenBeforeSend writes the key through a URL alias before sending the request.
func (c *keyClient) aliasWrittenBeforeSend(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	u := req.URL
	u.RawQuery = "key=" + c.apiKey
	_, err := c.http.Do(req)
	return err // $ Alert
}

// writtenInLoop writes the key after the first send of a loop that sends the request again.
func (c *keyClient) writtenInLoop(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	u := req.URL
	var last error
	for range 2 {
		_, last = c.http.Do(req)
		u.RawQuery = "key=" + c.apiKey
	}
	return last // $ Alert
}

// aliasWrittenAfterSend writes the key through a URL alias after sending the request.
func (c *keyClient) aliasWrittenAfterSend(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	u := req.URL
	_, err := c.http.Do(req)
	u.RawQuery = "key=" + c.apiKey
	return err
}

// capturedRequestReplaced replaces the written request before the closure runs.
func (c *keyClient) capturedRequestReplaced(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	other, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.RawQuery = "key=" + c.apiKey
	send := func() error { _, err := c.http.Do(req); return err }
	req = other
	return retry(send)
}

// otherURLHelperWritten passes another request URL to the helper before sending a clean request.
func (c *keyClient) otherURLHelperWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	other, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	setKey(other.URL, c.apiKey)
	_, err := c.http.Do(req)
	return err
}

// nilTestedURL writes the key to a URL that is compared with nil before the request is built.
func (c *keyClient) nilTestedURL(ctx context.Context, u *url.URL) error {
	u.RawQuery = "key=" + c.apiKey
	if u == nil {
		return nil
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}
