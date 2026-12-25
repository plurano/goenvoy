package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// attemptTimeout bounds one download, so a host that hangs leaves time for the next attempt.
const attemptTimeout = 20 * time.Second

// outagePauses are the waits between the attempts of one download: six attempts within about a minute.
func outagePauses() []time.Duration {
	return []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second}
}

// outageError marks a failure of the host or the network, which says nothing about the pinned file.
type outageError struct{ err error }

// Error returns the text of the wrapped failure.
func (e outageError) Error() string { return e.err.Error() }

// Unwrap returns the wrapped failure.
func (e outageError) Unwrap() error { return e.err }

// isOutage reports whether err is a failure that a later attempt may not meet.
func isOutage(err error) bool {
	var outage outageError
	return errors.As(err, &outage)
}

// outageStatus reports whether an HTTP status blames the host or its rate limit, not the address.
func outageStatus(status int) bool {
	return status >= http.StatusInternalServerError || status == http.StatusTooManyRequests
}

// fetch downloads and verifies the pinned file. It repeats a download that an outage stopped, once
// after each of c.pauses; every other failure, another sha256 included, ends it at once.
func (c checker) fetch(ctx context.Context, p pin) ([]byte, error) {
	data, err := c.download(ctx, p)
	for i, pause := range c.pauses {
		if !isOutage(err) {
			return data, err
		}
		if ctx.Err() != nil {
			return nil, afterAttempts(err, i+1)
		}
		if _, printErr := fmt.Fprintf(c.out, "upstreamspec: %s: attempt %d of %d: %v; next in %s\n",
			p.Name, i+1, len(c.pauses)+1, err, pause); printErr != nil {
			return nil, fmt.Errorf("write retry note: %w", printErr)
		}
		if waitErr := wait(ctx, pause); waitErr != nil {
			return nil, errors.Join(afterAttempts(err, i+1), waitErr)
		}
		data, err = c.download(ctx, p)
	}
	if isOutage(err) {
		return nil, afterAttempts(err, len(c.pauses)+1)
	}
	return data, err
}

// afterAttempts adds the number of attempts to the outage that ended the last one.
func afterAttempts(err error, n int) error {
	return fmt.Errorf("%w (attempts: %d)", err, n)
}

// wait pauses for d, or until ctx ends.
func wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for the next attempt: %w", ctx.Err())
	}
}
