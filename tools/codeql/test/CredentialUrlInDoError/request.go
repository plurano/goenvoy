package fixture

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// authParams returns the credential query parameters.
func (c *keyClient) authParams() url.Values { return url.Values{"t": {c.userPassword}} }

// newRequestWithContext stands for the module-local request constructor.
func newRequestWithContext(ctx context.Context, method, raw string, body io.Reader) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, method, raw, body)
}

// queryAdd exercises url.Values.Add and the assignment form.
func (c *keyClient) queryAdd(ctx context.Context) (*http.Response, error) {
	params := url.Values{}
	params.Add("pw", c.userPassword)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+params.Encode(), http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	var resp *http.Response
	resp, err = c.http.Do(req)
	if err != nil {
		return nil, err // $ Alert
	}
	return resp, nil
}

// pathKey exercises a credential in the URL path.
func (c *keyClient) pathKey(ctx context.Context, endpoint string) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/"+c.apiKey+"/"+endpoint, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return errors.Join(errors.New("request"), err) // $ Alert
	}
	return resp.Body.Close()
}

// appended exercises a credential appended under a condition and the error text.
func (c *keyClient) appended(ctx context.Context, path string) error {
	u := c.base + path
	if c.accessToken != "" {
		u += "?access_token=" + url.QueryEscape(c.accessToken)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return errors.New("request: " + err.Error()) // $ Alert
	}
	return resp.Body.Close()
}

// helperParams exercises credentials from the authParams helper and an error-only return.
func (c *keyClient) helperParams(ctx context.Context) error {
	u := c.base + "?" + c.authParams().Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return err // $ Alert
	}
	return resp.Body.Close()
}

// headerKey exercises credentials in headers, which a transport error does not repeat.
func (c *keyClient) headerKey(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Add("Authorization", "Bearer "+c.accessToken)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	return resp.Body.Close()
}

// formBody exercises a credential in a form body.
func (c *keyClient) formBody(ctx context.Context) error {
	form := url.Values{}
	form.Set("client_secret", c.clientSecret)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.base, strings.NewReader(form.Encode()))
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("token request: %w", err)
	}
	return resp.Body.Close()
}

// buffers exercises a credential in a byte or buffer body.
func (c *keyClient) buffers(ctx context.Context) error {
	secret := []byte(c.userPassword)
	for _, body := range []io.Reader{bytes.NewReader(secret), bytes.NewBuffer(secret), bytes.NewBufferString(c.userPassword)} {
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.base, body)
		if _, err := c.http.Do(req); err != nil {
			return fmt.Errorf("login: %w", err)
		}
	}
	return nil
}

// bufferedURL exercises a credential that passes through a buffer into the URL.
func (c *keyClient) bufferedURL(ctx context.Context) error {
	u := c.base + "/" + bytes.NewBufferString(c.apiKey).String()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// aliasReturned exercises a Do error returned through another variable.
func (c *keyClient) aliasReturned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	saved := err
	return saved // $ Alert
}

// aliasWrapped exercises an alias that is wrapped beside a nil result.
func (c *keyClient) aliasWrapped(ctx context.Context) (*http.Response, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		wrapped := fmt.Errorf("request: %w", err)
		return nil, wrapped // $ Alert
	}
	return resp, nil
}

// transportCause stands for the transport sanitizer.
func transportCause(error) error { return errors.New("withheld") }

// aliasRedacted exercises an alias of the sanitized error.
func (c *keyClient) aliasRedacted(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		cause := transportCause(err)
		return fmt.Errorf("request: %w", cause)
	}
	return resp.Body.Close()
}

// wrapperBody exercises a credential in the body argument of the request helper that redacts URL errors.
func (c *keyClient) wrapperBody(ctx context.Context) error {
	req, err := newRequestWithContext(ctx, http.MethodPost, c.base, bytes.NewReader([]byte(c.apiKey)))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("login: %w", err)
	}
	return resp.Body.Close()
}
