package fixture

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
)

// retried exercises a wrapped Do error that a retry loop stores and returns after the loop.
func (c *keyClient) retried(ctx context.Context) error {
	var last error
	for range 3 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		resp, err := c.http.Do(req)
		if err != nil {
			last = fmt.Errorf("attempt: %w", err)
			continue
		}
		return resp.Body.Close()
	}
	return last // $ Alert
}

// retriedBare exercises a bare Do error stored in a retry loop.
func (c *keyClient) retriedBare(ctx context.Context) error {
	var last error
	for range 3 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		resp, err := c.http.Do(req)
		if err != nil {
			last = err
			continue
		}
		return resp.Body.Close()
	}
	return last // $ Alert
}

// retriedJoined exercises a Do error joined and stored in a retry loop.
func (c *keyClient) retriedJoined(ctx context.Context) error {
	var last error
	for range 3 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		resp, err := c.http.Do(req)
		if err != nil {
			last = errors.Join(errors.New("attempt"), err)
			continue
		}
		return resp.Body.Close()
	}
	return last // $ Alert
}

// retriedText exercises the text of a Do error stored in a retry loop.
func (c *keyClient) retriedText(ctx context.Context) error {
	var last error
	for range 3 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		resp, err := c.http.Do(req)
		if err != nil {
			last = errors.New(err.Error())
			continue
		}
		return resp.Body.Close()
	}
	return last // $ Alert
}

// retriedList exercises Do errors collected in a retry loop.
func (c *keyClient) retriedList(ctx context.Context) error {
	var errs []error
	for range 3 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		resp, err := c.http.Do(req)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		return resp.Body.Close()
	}
	return errors.Join(errs...) // $ Alert
}

// retriedRedacted exercises a sanitized Do error stored in a retry loop.
func (c *keyClient) retriedRedacted(ctx context.Context) error {
	var last error
	for range 3 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		resp, err := c.http.Do(req)
		if err != nil {
			last = fmt.Errorf("attempt: %w", transportCause(err))
			continue
		}
		return resp.Body.Close()
	}
	return last
}

// retriedLater exercises a Do error that a retry loop stores and the return sanitizes.
func (c *keyClient) retriedLater(ctx context.Context) error {
	var last error
	for range 3 {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
		resp, err := c.http.Do(req)
		if err != nil {
			last = err
			continue
		}
		return resp.Body.Close()
	}
	return fmt.Errorf("request: %w", transportCause(last))
}

// logged exercises a wrapped Do error handed to a logger.
func (c *keyClient) logged(ctx context.Context, logf func(args ...any)) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if err != nil {
		return
	}
	resp, err := c.http.Do(req)
	if err != nil {
		logf(fmt.Errorf("request: %w", err)) // $ Alert
		return
	}
	if err := resp.Body.Close(); err != nil {
		logf("close response body")
	}
}

// statusToken exercises a credential and a response that are returned without the Do error.
func (c *keyClient) statusToken(ctx context.Context) (string, string, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", "", transportCause(err)
	}
	return c.accessToken, resp.Status, nil
}

// headerToken exercises a credential in a header beside the Do error, which holds no credential.
func (c *keyClient) headerToken(ctx context.Context) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	resp, err := c.http.Do(req)
	if err != nil {
		return c.accessToken, err
	}
	return "", resp.Body.Close()
}

// directDo returns the response and raw transport error together.
func (c *keyClient) directDo(ctx context.Context) (*http.Response, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return c.http.Do(req) // $ Alert
}

// directDoContext copies the credential-bearing request before sending it.
func (c *keyClient) directDoContext(ctx context.Context) (*http.Response, error) {
	req, err := newRequestWithContext(ctx, http.MethodGet, c.base+"/"+c.apiKey, nil)
	if err != nil {
		return nil, err
	}
	return c.http.Do(req.WithContext(ctx)) // $ Alert
}

// directDoHeader keeps credentials out of the URL in both return forms.
func (c *keyClient) directDoHeader(ctx context.Context, copyRequest bool) (*http.Response, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.Header.Set("X-Api-Key", c.apiKey)
	if copyRequest {
		return c.http.Do(req.WithContext(ctx))
	}
	return c.http.Do(req)
}

// logDo exercises package functions and logger methods with raw and sanitized errors.
func (c *keyClient) logDo(ctx context.Context, logger *log.Logger, structured *slog.Logger) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		log.Printf("request failed: %v", err) // $ Alert
		log.Printf("request failed: %v", transportCause(err))
		logger.Println("request failed", err) // $ Alert
		logger.Println("request failed")
		slog.Error("request failed", "error", err) // $ Alert
		slog.Error("request failed", "error", transportCause(err))
		structured.WarnContext(ctx, "request failed", "error", err) // $ Alert
		structured.WarnContext(ctx, "request failed", "error", transportCause(err))
		slog.Log(ctx, slog.LevelDebug, "request failed", "error", err) // $ Alert
		slog.Log(ctx, slog.LevelDebug, "request failed", "error", transportCause(err))
		return transportCause(err)
	}
	return resp.Body.Close()
}

// headerAssigned sends the key in a header map that replaces the request headers.
func (c *keyClient) headerAssigned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.Header = http.Header{"X-Api-Key": {c.apiKey}}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}
	return resp.Body.Close()
}

// headerVariable sends the key in a header map built before.
func (c *keyClient) headerVariable(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	header := http.Header{}
	header.Set("X-Api-Key", c.apiKey)
	req.Header = header
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}
	return resp.Body.Close()
}

// headerIndexed sends the key in one header entry.
func (c *keyClient) headerIndexed(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.Header["X-Api-Key"] = []string{c.apiKey}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}
	return resp.Body.Close()
}

// headerAndQuery sends the key in a header and in the URL.
func (c *keyClient) headerAndQuery(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	req.Header = http.Header{"X-Api-Key": {c.apiKey}}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("get: %w", err) // $ Alert
	}
	return resp.Body.Close()
}
