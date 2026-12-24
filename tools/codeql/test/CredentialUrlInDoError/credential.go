package fixture

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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

// querySet exercises the hash of a credential, set under a parameter name no list guesses.
func (c *keyClient) querySet(ctx context.Context, params url.Values) error {
	sum := sha256.Sum256([]byte(c.apiKey))
	params.Set("y", hex.EncodeToString(sum[:]))
	u := c.base + "/x?" + params.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err) // $ Alert
	}
	return resp.Body.Close()
}

// redacted exercises an error that is wrapped before the module redactor, and a later error that holds no URL.
func (c *keyClient) redacted(ctx context.Context, params url.Values) ([]byte, error) {
	params.Set("apikey", c.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+params.Encode(), http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", c.redactError(fmt.Errorf("send: %w", errors.Join(err))))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	return body, nil
}

type passThrough struct{}

// redactError has the name of a redactor and keeps the URL.
func (passThrough) redactError(err error) error {
	return err // $ Alert
}

// namesake hands the Do error to an unrelated method with the name of the redactor.
func (c *keyClient) namesake(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return passThrough{}.redactError(err) // $ Alert
}

// guarded tests the request for nil, and hands out the Do error through named results.
func (c *keyClient) guarded(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if req == nil {
		return nil, nil
	}
	return c.http.Do(req) // $ Alert
}

// tailCaller returns the error of a method with named results.
func (c *keyClient) tailCaller(ctx context.Context) error {
	_, err := c.guarded(ctx)
	return err // $ Alert
}
