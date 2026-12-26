package fixture

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
)

// temporary returns a retry decision read from the Do error.
func (c *keyClient) temporary(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	var netErr net.Error
	retry := errors.As(err, &netErr) && netErr.Timeout()
	return retry
}

// retryDecision returns a retry decision beside the redacted error.
func (c *keyClient) retryDecision(ctx context.Context) (bool, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	retry := err != nil
	if err != nil {
		return retry, transportCause(err)
	}
	return false, nil
}

// decisionAndError returns the plain Do error beside a yes-or-no value.
func (c *keyClient) decisionAndError(ctx context.Context) (bool, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	return err == nil, err // $ Alert
}

// checkedThenReturned returns the plain Do error after a check of its kind.
func (c *keyClient) checkedThenReturned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	if errors.Is(err, context.Canceled) {
		return err // $ Alert
	}
	return nil
}

// redactedInBranch redacts every error that is not nil.
func (c *keyClient) redactedInBranch(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	if err != nil {
		err = transportCause(err)
	}
	return err
}

// report stands for a hook that receives an error and may pass it on.
func (c *keyClient) report(err error) error { return err } // $ Alert

// reportedBeforeCompare wraps the Do error in a call and compares the stored result.
func (c *keyClient) reportedBeforeCompare(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	reported := c.report(fmt.Errorf("get: %w", err))
	return reported != nil
}

// reportedInNotEqual wraps the Do error inside an operand of !=.
func (c *keyClient) reportedInNotEqual(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	return c.report(fmt.Errorf("get: %w", err)) != nil
}

// reportedInEqual wraps the Do error inside an operand of ==.
func (c *keyClient) reportedInEqual(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	return c.report(fmt.Errorf("get: %w", err)) == context.Canceled
}

// reportedInErrorsIs wraps the Do error inside an argument of errors.Is.
func (c *keyClient) reportedInErrorsIs(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	return errors.Is(c.report(fmt.Errorf("get: %w", err)), context.Canceled)
}

// reportedInErrorsAs wraps the Do error inside an argument of errors.As.
func (c *keyClient) reportedInErrorsAs(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	var netErr net.Error
	return errors.As(c.report(fmt.Errorf("get: %w", err)), &netErr)
}

// loggedInOperand logs the Do error in a function that runs inside an operand.
func (c *keyClient) loggedInOperand(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err == nil {
		defer resp.Body.Close()
	}
	return func() error {
		slog.Error("get failed", "error", err) // $ Alert
		return nil
	}() == nil
}
