package fixture

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

// redact returns an error unchanged for the wrapped-redactor fixture.
func redact(err error) error { return err }

// build exercises the context request constructor with a wrapped error.
func build(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ruleid: request-url-error-in-message
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// buildAssign exercises assignment from the context request constructor.
func buildAssign(ctx context.Context, raw string) (*http.Request, error) {
	var req *http.Request
	var err error
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ruleid: request-url-error-in-message
		return nil, fmt.Errorf("build: %v", err)
	}
	return req, nil
}

// join exercises joining the request constructor error.
func join(ctx context.Context, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ruleid: request-url-error-in-message
		return errors.Join(err)
	}
	_ = req
	return nil
}

// errorString exercises converting the request constructor error to text.
func errorString(ctx context.Context, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ruleid: request-url-error-in-message
		return errors.New(err.Error())
	}
	_ = req
	return nil
}

// bare exercises returning the request constructor error directly.
func bare(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ruleid: request-url-error-in-message
		return nil, err
	}
	return req, nil
}

// bareError exercises returning the request constructor error from an error-only function.
func bareError(ctx context.Context, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ruleid: request-url-error-in-message
		return err
	}
	_ = req
	return nil
}

// fixed exercises the guarded fixed-message shape and fallback wrapping.
func fixed(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ok: request-url-error-in-message
			return nil, errors.New("build: invalid request URL")
		}
		// ok: request-url-error-in-message
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// urlArgInsideGuard exercises a replacement message that repeats the URL argument.
func urlArgInsideGuard(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ruleid: request-url-error-in-message
			return nil, fmt.Errorf("build %s: invalid request URL", raw)
		}
	}
	return req, nil
}

// urlArgErrorsNew exercises errors.New with a URL argument in its message.
func urlArgErrorsNew(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ruleid: request-url-error-in-message
			return nil, errors.New("build " + raw + ": invalid request URL")
		}
	}
	return req, nil
}

// urlArgFallback exercises a URL argument in an unwrapped fallback message.
func urlArgFallback(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ok: request-url-error-in-message
			return nil, errors.New("build: invalid request URL")
		}
		// ruleid: request-url-error-in-message
		return nil, fmt.Errorf("build %s: failed", raw)
	}
	return req, nil
}

// fixedWithPrefix exercises a fixed replacement message with a separate prefix.
func fixedWithPrefix(ctx context.Context, raw, prefix string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ok: request-url-error-in-message
			return nil, fmt.Errorf("%s: invalid request URL", prefix)
		}
		// ok: request-url-error-in-message
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// conditionalGuard exercises a guard that returns only on one conditional path.
func conditionalGuard(ctx context.Context, raw string, strict bool) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			if strict {
				return nil, errors.New("build: invalid request URL")
			}
			log.Print("lenient")
		}
		// ruleid: request-url-error-in-message
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// urlFieldInsideGuard exercises including the matched URL field inside the guard.
func urlFieldInsideGuard(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ruleid: request-url-error-in-message
			return nil, fmt.Errorf("build %s: invalid request URL", urlErr.URL)
		}
	}
	return req, nil
}

// longGuard exercises a guard body that the rule accepts only when it has one statement.
func longGuard(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			log.Print("bad request URL")
			return nil, errors.New("build: invalid request URL")
		}
		// ruleid: request-url-error-in-message
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// wrapInsideGuard exercises wrapping the request error inside the URL guard.
func wrapInsideGuard(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ruleid: request-url-error-in-message
			return nil, fmt.Errorf("build: %w", err)
		}
	}
	return req, nil
}

// urlErrInsideGuard exercises returning the matched URL error inside the guard.
func urlErrInsideGuard(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// ruleid: request-url-error-in-message
			return nil, urlErr
		}
	}
	return req, nil
}

// openGuard exercises a URL guard without a terminating return.
func openGuard(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			_ = urlErr
		}
		// ruleid: request-url-error-in-message
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// leakBeforeGuard exercises a request error leak before a terminating URL guard.
func leakBeforeGuard(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ruleid: request-url-error-in-message
		msg := err.Error()
		_ = msg
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return nil, errors.New("build: invalid request URL")
		}
		return nil, fmt.Errorf("build: %w", err)
	}
	return req, nil
}

// wrappedRedactor exercises wrapping an error returned by a redactor.
func wrappedRedactor(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ok: request-url-error-in-message
		return nil, fmt.Errorf("x: %w", redact(err))
	}
	return req, nil
}

// fixedMessage exercises a fixed request failure message without the cause.
func fixedMessage(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ok: request-url-error-in-message
		return nil, errors.New("build: invalid request URL")
	}
	return req, nil
}

// unrelated exercises wrapping a different error assigned after the request check.
func unrelated(ctx context.Context, raw string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		// ok: request-url-error-in-message
		return nil, errors.New("build: invalid request URL")
	}
	err = errors.New("unrelated")
	// ok: request-url-error-in-message
	return nil, fmt.Errorf("unrelated: %w", err)
}
