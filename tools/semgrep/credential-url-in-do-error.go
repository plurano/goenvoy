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

// keyClient stands for a client that holds credentials.
type keyClient struct {
	base         string
	apiKey       string
	userPassword string
	clientSecret string
	accessToken  string
	http         *http.Client
}

// authParams returns the credential query parameters.
func (c *keyClient) authParams() url.Values { return url.Values{"t": {c.userPassword}} }

// redactError stands for a module redactor.
func (c *keyClient) redactError(error) error { return errors.New("withheld") }

// querySet exercises a credential set under a parameter name no list guesses.
func (c *keyClient) querySet(ctx context.Context, params url.Values) error {
	params.Set("y", c.apiKey)
	u := c.base + "/x?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return fmt.Errorf("request: %w", err)
	}
	return resp.Body.Close()
}

// queryAdd exercises url.Values.Add, the assignment form and a bare return.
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
		// ruleid: credential-url-in-do-error
		return nil, err
	}
	return resp, nil
}

// pathKey exercises a credential in the URL path.
func (c *keyClient) pathKey(ctx context.Context, endpoint string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/"+c.apiKey+"/"+endpoint, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return errors.Join(errors.New("request"), err)
	}
	return resp.Body.Close()
}

// appended exercises a credential appended under a condition and the error text.
func (c *keyClient) appended(ctx context.Context, path string) error {
	u := c.base + path
	if c.accessToken != "" {
		u += "?access_token=" + url.QueryEscape(c.accessToken)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return errors.New("request: " + err.Error())
	}
	return resp.Body.Close()
}

// helperParams exercises credentials from the authParams helper and an error-only return.
func (c *keyClient) helperParams(ctx context.Context) error {
	u := c.base + "?" + c.authParams().Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		return err
	}
	return resp.Body.Close()
}

// redacted exercises an error that passes through the module redactor, and a later error that holds no URL.
func (c *keyClient) redacted(ctx context.Context, params url.Values) ([]byte, error) {
	params.Set("apikey", c.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+params.Encode(), http.NoBody)
	if err != nil {
		return nil, errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return nil, fmt.Errorf("request: %w", c.redactError(err))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		// ok: credential-url-in-do-error
		return nil, fmt.Errorf("read: %w", err)
	}
	return body, nil
}

// headerKey exercises credentials in headers, which a transport error does not repeat.
func (c *keyClient) headerKey(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Add("Authorization", "Bearer "+c.accessToken)
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("request: %w", err)
	}
	return resp.Body.Close()
}

// formBody exercises a credential in a form body.
func (c *keyClient) formBody(ctx context.Context) error {
	form := url.Values{}
	form.Set("client_secret", c.clientSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, strings.NewReader(form.Encode()))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("token request: %w", err)
	}
	return resp.Body.Close()
}

// bytesBody exercises a credential in a byte body.
func (c *keyClient) bytesBody(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, bytes.NewReader([]byte(c.userPassword)))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("login: %w", err)
	}
	return resp.Body.Close()
}

// bufferBody exercises a credential in a buffer body.
func (c *keyClient) bufferBody(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, bytes.NewBufferString(c.userPassword))
	if err != nil {
		return errors.New("build: invalid request URL")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// ok: credential-url-in-do-error
		return fmt.Errorf("login: %w", err)
	}
	return resp.Body.Close()
}
