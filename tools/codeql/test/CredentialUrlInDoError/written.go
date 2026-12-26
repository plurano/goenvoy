package fixture

import (
	"context"
	"net/http"
	"net/url"
)

// queryWritten puts the key into the URL of a built request.
func (c *keyClient) queryWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.RawQuery = "key=" + c.apiKey
	_, err := c.http.Do(req)
	return err // $ Alert
}

// queryEncoded sets the key in the parsed query of a built request.
func (c *keyClient) queryEncoded(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	q := req.URL.Query()
	q.Set("key", c.apiKey)
	req.URL.RawQuery = q.Encode()
	_, err := c.http.Do(req)
	return err // $ Alert
}

// aliasWritten writes through a copy of the URL pointer.
func (c *keyClient) aliasWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	u := req.URL
	u.RawQuery = "key=" + c.apiKey
	_, err := c.http.Do(req)
	return err // $ Alert
}

// urlReplaced replaces the URL of a built request.
func (c *keyClient) urlReplaced(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	u, err := url.Parse(c.base + "?key=" + c.apiKey)
	if err != nil {
		return nil
	}
	req.URL = u
	_, err = c.http.Do(req)
	return err // $ Alert
}

// parsedWritten builds the request from a changed URL value.
func (c *keyClient) parsedWritten(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err = c.http.Do(req)
	return err // $ Alert
}

// literalURL builds the URL from a literal.
func (c *keyClient) literalURL(ctx context.Context) error {
	u := url.URL{Host: c.base, RawQuery: "key=" + c.apiKey}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// literalRequest builds the request from a literal.
func (c *keyClient) literalRequest() error {
	_, err := c.http.Do(&http.Request{URL: &url.URL{Host: c.base, Fragment: c.apiKey}})
	return err // $ Alert
}

// urlParts holds a credential in each other part that the Do error repeats.
func (c *keyClient) urlParts() error {
	u := &url.URL{Host: c.apiKey}
	u.Opaque = c.apiKey
	u.Path = c.apiKey
	u.RawPath = c.apiKey
	_, err := c.http.Do(&http.Request{URL: u})
	return err // $ Alert
}

// userName holds the key as the user name, which the Do error repeats.
func (c *keyClient) userName() error {
	_, err := c.http.Do(&http.Request{URL: &url.URL{Host: c.base, User: url.User(c.apiKey)}})
	return err // $ Alert
}

// userVariable writes a user name that a variable holds.
func (c *keyClient) userVariable(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	user := url.User(c.apiKey)
	req.URL.User = user
	_, err := c.http.Do(req)
	return err // $ Alert
}

// addKey writes the key into the URL of req.
func addKey(req *http.Request, key string) { req.URL.RawQuery = "key=" + key }

// helperWritten leaves the write to a helper.
func (c *keyClient) helperWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	addKey(req, c.apiKey)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// headersOnly holds the key in places that the Do error does not repeat.
func (c *keyClient) headersOnly(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header["Y"] = []string{c.apiKey}
	req.SetBasicAuth("me", c.userPassword)
	req.URL.User = url.UserPassword("me", c.userPassword)
	_, err := c.http.Do(req)
	return err
}

// userURL holds a password that the Do error hides.
func (c *keyClient) userURL(ctx context.Context) error {
	u, _ := url.Parse(c.base)
	user := url.UserPassword("me", c.userPassword)
	u.User = user
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// rebuilt sends another request than the changed one.
func (c *keyClient) rebuilt(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.RawQuery = "key=" + c.apiKey
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	_, err := c.http.Do(req)
	return err
}
