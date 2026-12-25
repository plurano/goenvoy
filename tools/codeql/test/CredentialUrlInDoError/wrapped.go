package fixture

import (
	"context"
	"net/http"
)

// causeError wraps an error in a struct field.
type causeError struct{ cause error }

func (e *causeError) Error() string { return e.cause.Error() }

// outcome wraps an error in a struct that is no error itself.
type outcome struct{ err error }

// hookClient logs through a function field.
type hookClient struct {
	keyClient
	logf func(string, ...any)
	next struct{ NextPageToken, SyncTokenSecret string }
}

// structWrapped returns the Do error inside its own error type.
func (c *keyClient) structWrapped(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if _, err := c.http.Do(req); err != nil {
		return &causeError{cause: err} // $ Alert
	}
	return nil
}

// structRedacted wraps only the redacted error.
func (c *keyClient) structRedacted(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if _, err := c.http.Do(req); err != nil {
		return &causeError{transportCause(err)}
	}
	return nil
}

// outcomeReturned returns the Do error in the field of a result struct.
func (c *keyClient) outcomeReturned(ctx context.Context) outcome {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return outcome{err} // $ Alert
}

// hookLogged hands the Do error to a function field.
func (c *hookClient) hookLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if _, err := c.http.Do(req); err != nil {
		c.logf("get: %v", err) // $ Alert
	}
}

// nextPage sends a page token, which is no credential.
func (c *hookClient) nextPage(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?page="+c.next.NextPageToken, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// syncSecret sends the secret that belongs to a sync token.
func (c *hookClient) syncSecret(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.next.SyncTokenSecret, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}
