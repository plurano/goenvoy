package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// attemptTimeout bounds one download, so a host that hangs leaves time for the next attempt.
const attemptTimeout = 10 * time.Second

// outagePauses are the waits before the retries of one run, about a minute together.
func outagePauses() []time.Duration {
	return []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second}
}

// retryBudget holds the pauses that all pins of one run share. A host that stays down uses them up
// once, and every later pin still gets one attempt before the deadline.
type retryBudget struct{ pauses []time.Duration }

// left returns the number of retries the run still has. A nil budget has none.
func (b *retryBudget) left() int {
	if b == nil {
		return 0
	}
	return len(b.pauses)
}

// next takes the next pause; the caller checks left first.
func (b *retryBudget) next() time.Duration {
	pause := b.pauses[0]
	b.pauses = b.pauses[1:]
	return pause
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

// fetch downloads and verifies the pinned file. It repeats a download that an outage stopped while
// the run has retries left; every other failure, another sha256 included, ends it at once.
func (c checker) fetch(ctx context.Context, p pin) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("not checked, the run has ended: %w", err)
	}
	data, err := c.download(ctx, p)
	attempts := 1
	for ; isOutage(err) && c.retries.left() > 0 && ctx.Err() == nil; attempts++ {
		pause := c.retries.next()
		if _, printErr := fmt.Fprintf(c.out, "upstreamspec: %s: attempt %d: %v; next in %s\n",
			p.Name, attempts, err, pause); printErr != nil {
			return nil, fmt.Errorf("write retry note: %w", printErr)
		}
		if waitErr := wait(ctx, pause); waitErr != nil {
			return nil, errors.Join(afterAttempts(err, attempts), waitErr)
		}
		data, err = c.download(ctx, p)
	}
	if err != nil && (attempts > 1 || isOutage(err)) {
		return nil, afterAttempts(err, attempts)
	}
	return data, err
}

// afterAttempts adds the number of attempts to the failure that ended the last one.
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
