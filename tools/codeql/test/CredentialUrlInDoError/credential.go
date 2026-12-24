package fixture

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

// redactError stands for a module redactor.
func (c *keyClient) redactError(error) error { return errors.New("withheld") }

// querySet exercises a credential set under a parameter name no list guesses.
func (c *keyClient) querySet(ctx context.Context, params url.Values) error {
	params.Set("y", c.apiKey)
	u := c.base + "/x?" + params.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err) // $ Alert
	}
	return resp.Body.Close()
}

// redacted exercises an error that passes through the module redactor, and a later error that holds no URL.
func (c *keyClient) redacted(ctx context.Context, params url.Values) ([]byte, error) {
	params.Set("apikey", c.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+params.Encode(), http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", c.redactError(err))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	return body, nil
}
