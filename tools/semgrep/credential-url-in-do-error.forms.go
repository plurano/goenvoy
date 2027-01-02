package fixture

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

// Why: each accepted form and each leaking form of the bare-return sink stands alone here, so a change to one pattern fails the test.

// formSafe0 is accepted: assignment, results (resp *http.Response, err error), after Do: err = transportCause(err).
func (c *keyClient) formSafe0(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	err = transportCause(err)
	return
}

// formSafe1 is accepted: error branch, results (resp *http.Response, err error), after Do: err = transportCause(err).
func (c *keyClient) formSafe1(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
	}
	return
}

// formSafe2 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = transportCause(err).
func (c *keyClient) formSafe2(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = transportCause(err)
	}
	return
}

// formSafe3 is accepted: error branch, results (resp *http.Response, err error), after Do: err = transportCause(err); return.
func (c *keyClient) formSafe3(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
		return
	}
	return
}

// formSafe4 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = transportCause(err); return.
func (c *keyClient) formSafe4(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = transportCause(err)
		return
	}
	return
}

// formSafe5 is accepted: error branch, results (resp *http.Response, err error), after Do: err = transportCause(err); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe5(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe6 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = transportCause(err); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe6(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = transportCause(err)
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe7 is accepted: error branch, results (resp *http.Response, err error), after Do: err = transportCause(err); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe7(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = transportCause(err)
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe8 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = transportCause(err); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe8(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = transportCause(err)
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe9 is accepted: assignment, results (resp *http.Response, err error), after Do: err = c.redactError(err).
func (c *keyClient) formSafe9(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	err = c.redactError(err)
	return
}

// formSafe10 is accepted: error branch, results (resp *http.Response, err error), after Do: err = c.redactError(err).
func (c *keyClient) formSafe10(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = c.redactError(err)
	}
	return
}

// formSafe11 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = c.redactError(err).
func (c *keyClient) formSafe11(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = c.redactError(err)
	}
	return
}

// formSafe12 is accepted: error branch, results (resp *http.Response, err error), after Do: err = c.redactError(err); return.
func (c *keyClient) formSafe12(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = c.redactError(err)
		return
	}
	return
}

// formSafe13 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = c.redactError(err); return.
func (c *keyClient) formSafe13(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = c.redactError(err)
		return
	}
	return
}

// formSafe14 is accepted: error branch, results (resp *http.Response, err error), after Do: err = c.redactError(err); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe14(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = c.redactError(err)
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe15 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = c.redactError(err); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe15(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = c.redactError(err)
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe16 is accepted: error branch, results (resp *http.Response, err error), after Do: err = c.redactError(err); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe16(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = c.redactError(err)
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe17 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = c.redactError(err); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe17(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = c.redactError(err)
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe18 is accepted: assignment, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)).
func (c *keyClient) formSafe18(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	err = fmt.Errorf("x: %w", transportCause(err))
	return
}

// formSafe19 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)).
func (c *keyClient) formSafe19(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
	}
	return
}

// formSafe20 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)).
func (c *keyClient) formSafe20(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
	}
	return
}

// formSafe21 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)); return.
func (c *keyClient) formSafe21(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
		return
	}
	return
}

// formSafe22 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)); return.
func (c *keyClient) formSafe22(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
		return
	}
	return
}

// formSafe23 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe23(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe24 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe24(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe25 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe25(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe26 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", transportCause(err)); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe26(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", transportCause(err))
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe27 is accepted: assignment, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)).
func (c *keyClient) formSafe27(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	err = fmt.Errorf("x: %w", c.redactError(err))
	return
}

// formSafe28 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)).
func (c *keyClient) formSafe28(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
	}
	return
}

// formSafe29 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)).
func (c *keyClient) formSafe29(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
	}
	return
}

// formSafe30 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)); return.
func (c *keyClient) formSafe30(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
		return
	}
	return
}

// formSafe31 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)); return.
func (c *keyClient) formSafe31(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
		return
	}
	return
}

// formSafe32 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe32(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe33 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)); err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe33(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe34 is accepted: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe34(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe35 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w", c.redactError(err)); err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe35(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = fmt.Errorf("x: %w", c.redactError(err))
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe36 is accepted: assignment, results (resp *http.Response, err error), after Do: err = nil.
func (c *keyClient) formSafe36(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	err = nil
	return
}

// formSafe37 is accepted: error branch, results (resp *http.Response, err error), after Do: err = nil.
func (c *keyClient) formSafe37(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = nil
	}
	return
}

// formSafe38 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = nil.
func (c *keyClient) formSafe38(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = nil
	}
	return
}

// formSafe39 is accepted: error branch, results (resp *http.Response, err error), after Do: err = nil; return.
func (c *keyClient) formSafe39(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = nil
		return
	}
	return
}

// formSafe40 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = nil; return.
func (c *keyClient) formSafe40(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = nil
		return
	}
	return
}

// formSafe41 is accepted: error branch, results (resp *http.Response, err error), after Do: err = nil; err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe41(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = nil
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe42 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = nil; err = fmt.Errorf("a: %w", err).
func (c *keyClient) formSafe42(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = nil
		err = fmt.Errorf("a: %w", err)
	}
	return
}

// formSafe43 is accepted: error branch, results (resp *http.Response, err error), after Do: err = nil; err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe43(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = nil
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe44 is accepted: if initializer, results (resp *http.Response, err error), after Do: err = nil; err = fmt.Errorf("a: %w", err); return.
func (c *keyClient) formSafe44(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = nil
		err = fmt.Errorf("a: %w", err)
		return
	}
	return
}

// formSafe45 is accepted: error branch, results (resp *http.Response, err error), after Do: return nil, transportCause(err).
func (c *keyClient) formSafe45(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return nil, transportCause(err)
	}
	return
}

// formSafe46 is accepted: if initializer, results (resp *http.Response, err error), after Do: return nil, transportCause(err).
func (c *keyClient) formSafe46(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		return nil, transportCause(err)
	}
	return
}

// formSafe47 is accepted: error branch, results (resp *http.Response, err error), after Do: log.Print("a"); return nil, transportCause(err).
func (c *keyClient) formSafe47(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		return nil, transportCause(err)
	}
	return
}

// formSafe48 is accepted: if initializer, results (resp *http.Response, err error), after Do: log.Print("a"); return nil, transportCause(err).
func (c *keyClient) formSafe48(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		return nil, transportCause(err)
	}
	return
}

// formSafe49 is accepted: error branch, results (resp *http.Response, err error), after Do: log.Print("a"); log.Print("a"); return nil, transportCause(err).
func (c *keyClient) formSafe49(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		log.Print("a")
		return nil, transportCause(err)
	}
	return
}

// formSafe50 is accepted: if initializer, results (resp *http.Response, err error), after Do: log.Print("a"); log.Print("a"); return nil, transportCause(err).
func (c *keyClient) formSafe50(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		log.Print("a")
		return nil, transportCause(err)
	}
	return
}

// formSafe51 is accepted: error branch, results (resp *http.Response, err error), after Do: log.Print("a"); log.Print("a"); log.Print("a"); return nil, transportCause(err).
func (c *keyClient) formSafe51(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		log.Print("a")
		log.Print("a")
		return nil, transportCause(err)
	}
	return
}

// formSafe52 is accepted: if initializer, results (resp *http.Response, err error), after Do: log.Print("a"); log.Print("a"); log.Print("a"); return nil, transportCause(err).
func (c *keyClient) formSafe52(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		log.Print("a")
		log.Print("a")
		return nil, transportCause(err)
	}
	return
}

// formSafe53 is accepted: error branch, results (err error), after Do: return transportCause(err).
func (c *keyClient) formSafe53(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return transportCause(err)
	}
	return
}

// formSafe54 is accepted: if initializer, results (err error), after Do: return transportCause(err).
func (c *keyClient) formSafe54(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		return transportCause(err)
	}
	return
}

// formSafe55 is accepted: error branch, results (err error), after Do: log.Print("a"); return transportCause(err).
func (c *keyClient) formSafe55(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		return transportCause(err)
	}
	return
}

// formSafe56 is accepted: if initializer, results (err error), after Do: log.Print("a"); return transportCause(err).
func (c *keyClient) formSafe56(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		return transportCause(err)
	}
	return
}

// formSafe57 is accepted: error branch, results (err error), after Do: log.Print("a"); log.Print("a"); return transportCause(err).
func (c *keyClient) formSafe57(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		log.Print("a")
		return transportCause(err)
	}
	return
}

// formSafe58 is accepted: if initializer, results (err error), after Do: log.Print("a"); log.Print("a"); return transportCause(err).
func (c *keyClient) formSafe58(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		log.Print("a")
		return transportCause(err)
	}
	return
}

// formSafe59 is accepted: error branch, results (err error), after Do: log.Print("a"); log.Print("a"); log.Print("a"); return transportCause(err).
func (c *keyClient) formSafe59(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		log.Print("a")
		log.Print("a")
		return transportCause(err)
	}
	return
}

// formSafe60 is accepted: if initializer, results (err error), after Do: log.Print("a"); log.Print("a"); log.Print("a"); return transportCause(err).
func (c *keyClient) formSafe60(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ok: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		log.Print("a")
		log.Print("a")
		return transportCause(err)
	}
	return
}

// formSafe61 is accepted: assignment, results (resp *http.Response, err error), after Do: return nil, transportCause(err).
func (c *keyClient) formSafe61(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if c.base == "" {
		return
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	return nil, transportCause(err)
}

// formSafe62 is accepted: assignment, results (err error), after Do: return transportCause(err).
func (c *keyClient) formSafe62(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if c.base == "" {
		return
	}
	// ok: credential-url-in-do-error
	resp, err = c.http.Do(req)
	return transportCause(err)
}

// formLeak0 is reported: error branch, results (resp *http.Response, err error), after Do: return.
func (c *keyClient) formLeak0(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak1 is reported: if initializer, results (resp *http.Response, err error), after Do: return.
func (c *keyClient) formLeak1(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		return
	}
	return
}

// formLeak2 is reported: error branch, results (resp *http.Response, err error), after Do: log.Print("a"); return.
func (c *keyClient) formLeak2(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		return
	}
	return
}

// formLeak3 is reported: if initializer, results (resp *http.Response, err error), after Do: log.Print("a"); return.
func (c *keyClient) formLeak3(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		return
	}
	return
}

// formLeak4 is reported: error branch, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { return }; return nil, transportCause(err).
func (c *keyClient) formLeak4(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		return nil, transportCause(err)
	}
	return
}

// formLeak5 is reported: if initializer, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { return }; return nil, transportCause(err).
func (c *keyClient) formLeak5(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return
		}
		return nil, transportCause(err)
	}
	return
}

// formLeak6 is reported: error branch, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }; return.
func (c *keyClient) formLeak6(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return
	}
	return
}

// formLeak7 is reported: if initializer, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }; return.
func (c *keyClient) formLeak7(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return
	}
	return
}

// formLeak8 is reported: error branch, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }.
func (c *keyClient) formLeak8(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return
}

// formLeak9 is reported: if initializer, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }.
func (c *keyClient) formLeak9(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return
}

// formLeak10 is reported: error branch, results (resp *http.Response, err error), after Do: for range 2 { err = transportCause(err) }.
func (c *keyClient) formLeak10(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		for range 2 {
			err = transportCause(err)
		}
	}
	return
}

// formLeak11 is reported: if initializer, results (resp *http.Response, err error), after Do: for range 2 { err = transportCause(err) }.
func (c *keyClient) formLeak11(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		for range 2 {
			err = transportCause(err)
		}
	}
	return
}

// formLeak12 is reported: error branch, results (resp *http.Response, err error), after Do: defer func() { err = transportCause(err) }().
func (c *keyClient) formLeak12(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		defer func() { err = transportCause(err) }()
	}
	return
}

// formLeak13 is reported: if initializer, results (resp *http.Response, err error), after Do: defer func() { err = transportCause(err) }().
func (c *keyClient) formLeak13(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		defer func() { err = transportCause(err) }()
	}
	return
}

// formLeak14 is reported: error branch, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { err = nil }.
func (c *keyClient) formLeak14(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			err = nil
		}
	}
	return
}

// formLeak15 is reported: if initializer, results (resp *http.Response, err error), after Do: if ctx.Err() != nil { err = nil }.
func (c *keyClient) formLeak15(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			err = nil
		}
	}
	return
}

// formLeak16 is reported: error branch, results (resp *http.Response, err error), after Do: switch { case resp == nil: err = nil }; return.
func (c *keyClient) formLeak16(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		switch {
		case resp == nil:
			err = nil
		}
		return
	}
	return
}

// formLeak17 is reported: if initializer, results (resp *http.Response, err error), after Do: switch { case resp == nil: err = nil }; return.
func (c *keyClient) formLeak17(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		switch {
		case resp == nil:
			err = nil
		}
		return
	}
	return
}

// formLeak18 is reported: error branch, results (resp *http.Response, err error), after Do: log.Print("a").
func (c *keyClient) formLeak18(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
	}
	return
}

// formLeak19 is reported: if initializer, results (resp *http.Response, err error), after Do: log.Print("a").
func (c *keyClient) formLeak19(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
	}
	return
}

// formLeak20 is reported: error branch, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w %v", transportCause(err), err).
func (c *keyClient) formLeak20(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		err = fmt.Errorf("x: %w %v", transportCause(err), err)
	}
	return
}

// formLeak21 is reported: if initializer, results (resp *http.Response, err error), after Do: err = fmt.Errorf("x: %w %v", transportCause(err), err).
func (c *keyClient) formLeak21(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		// ruleid: credential-url-in-do-error
		err = fmt.Errorf("x: %w %v", transportCause(err), err)
	}
	return
}

// formLeak22 is reported: error branch, results (resp *http.Response, err error), after Do: err = passthrough(err).
func (c *keyClient) formLeak22(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = passthrough(err)
	}
	return
}

// formLeak23 is reported: if initializer, results (resp *http.Response, err error), after Do: err = passthrough(err).
func (c *keyClient) formLeak23(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = passthrough(err)
	}
	return
}

// formLeak24 is reported: error branch, results (resp *http.Response, n int, err error), after Do: return.
func (c *keyClient) formLeak24(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak25 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: return.
func (c *keyClient) formLeak25(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		return
	}
	return
}

// formLeak26 is reported: error branch, results (resp *http.Response, n int, err error), after Do: log.Print("a"); return.
func (c *keyClient) formLeak26(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		return
	}
	return
}

// formLeak27 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: log.Print("a"); return.
func (c *keyClient) formLeak27(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		return
	}
	return
}

// formLeak28 is reported: error branch, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { return }; return nil, transportCause(err).
func (c *keyClient) formLeak28(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		return nil, transportCause(err)
	}
	return
}

// formLeak29 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { return }; return nil, transportCause(err).
func (c *keyClient) formLeak29(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return
		}
		return nil, transportCause(err)
	}
	return
}

// formLeak30 is reported: error branch, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }; return.
func (c *keyClient) formLeak30(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return
	}
	return
}

// formLeak31 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }; return.
func (c *keyClient) formLeak31(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return
	}
	return
}

// formLeak32 is reported: error branch, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }.
func (c *keyClient) formLeak32(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return
}

// formLeak33 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { return nil, ctx.Err() }.
func (c *keyClient) formLeak33(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return
}

// formLeak34 is reported: error branch, results (resp *http.Response, n int, err error), after Do: for range 2 { err = transportCause(err) }.
func (c *keyClient) formLeak34(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		for range 2 {
			err = transportCause(err)
		}
	}
	return
}

// formLeak35 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: for range 2 { err = transportCause(err) }.
func (c *keyClient) formLeak35(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		for range 2 {
			err = transportCause(err)
		}
	}
	return
}

// formLeak36 is reported: error branch, results (resp *http.Response, n int, err error), after Do: defer func() { err = transportCause(err) }().
func (c *keyClient) formLeak36(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		defer func() { err = transportCause(err) }()
	}
	return
}

// formLeak37 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: defer func() { err = transportCause(err) }().
func (c *keyClient) formLeak37(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		defer func() { err = transportCause(err) }()
	}
	return
}

// formLeak38 is reported: error branch, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { err = nil }.
func (c *keyClient) formLeak38(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			err = nil
		}
	}
	return
}

// formLeak39 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: if ctx.Err() != nil { err = nil }.
func (c *keyClient) formLeak39(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			err = nil
		}
	}
	return
}

// formLeak40 is reported: error branch, results (resp *http.Response, n int, err error), after Do: switch { case resp == nil: err = nil }; return.
func (c *keyClient) formLeak40(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		switch {
		case resp == nil:
			err = nil
		}
		return
	}
	return
}

// formLeak41 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: switch { case resp == nil: err = nil }; return.
func (c *keyClient) formLeak41(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		switch {
		case resp == nil:
			err = nil
		}
		return
	}
	return
}

// formLeak42 is reported: error branch, results (resp *http.Response, n int, err error), after Do: log.Print("a").
func (c *keyClient) formLeak42(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
	}
	return
}

// formLeak43 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: log.Print("a").
func (c *keyClient) formLeak43(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
	}
	return
}

// formLeak44 is reported: error branch, results (resp *http.Response, n int, err error), after Do: err = fmt.Errorf("x: %w %v", transportCause(err), err).
func (c *keyClient) formLeak44(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		err = fmt.Errorf("x: %w %v", transportCause(err), err)
	}
	return
}

// formLeak45 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: err = fmt.Errorf("x: %w %v", transportCause(err), err).
func (c *keyClient) formLeak45(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		// ruleid: credential-url-in-do-error
		err = fmt.Errorf("x: %w %v", transportCause(err), err)
	}
	return
}

// formLeak46 is reported: error branch, results (resp *http.Response, n int, err error), after Do: err = passthrough(err).
func (c *keyClient) formLeak46(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = passthrough(err)
	}
	return
}

// formLeak47 is reported: if initializer, results (resp *http.Response, n int, err error), after Do: err = passthrough(err).
func (c *keyClient) formLeak47(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = passthrough(err)
	}
	return
}

// formLeak48 is reported: error branch, results (err error, resp *http.Response), after Do: return.
func (c *keyClient) formLeak48(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak49 is reported: if initializer, results (err error, resp *http.Response), after Do: return.
func (c *keyClient) formLeak49(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		return
	}
	return
}

// formLeak50 is reported: error branch, results (err error, resp *http.Response), after Do: log.Print("a"); return.
func (c *keyClient) formLeak50(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
		return
	}
	return
}

// formLeak51 is reported: if initializer, results (err error, resp *http.Response), after Do: log.Print("a"); return.
func (c *keyClient) formLeak51(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
		return
	}
	return
}

// formLeak52 is reported: error branch, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { return }; return nil, transportCause(err).
func (c *keyClient) formLeak52(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		return nil, transportCause(err)
	}
	return
}

// formLeak53 is reported: if initializer, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { return }; return nil, transportCause(err).
func (c *keyClient) formLeak53(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return
		}
		return nil, transportCause(err)
	}
	return
}

// formLeak54 is reported: error branch, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { return nil, ctx.Err() }; return.
func (c *keyClient) formLeak54(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return
	}
	return
}

// formLeak55 is reported: if initializer, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { return nil, ctx.Err() }; return.
func (c *keyClient) formLeak55(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return
	}
	return
}

// formLeak56 is reported: error branch, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { return nil, ctx.Err() }.
func (c *keyClient) formLeak56(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return
}

// formLeak57 is reported: if initializer, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { return nil, ctx.Err() }.
func (c *keyClient) formLeak57(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	return
}

// formLeak58 is reported: error branch, results (err error, resp *http.Response), after Do: for range 2 { err = transportCause(err) }.
func (c *keyClient) formLeak58(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		for range 2 {
			err = transportCause(err)
		}
	}
	return
}

// formLeak59 is reported: if initializer, results (err error, resp *http.Response), after Do: for range 2 { err = transportCause(err) }.
func (c *keyClient) formLeak59(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		for range 2 {
			err = transportCause(err)
		}
	}
	return
}

// formLeak60 is reported: error branch, results (err error, resp *http.Response), after Do: defer func() { err = transportCause(err) }().
func (c *keyClient) formLeak60(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		defer func() { err = transportCause(err) }()
	}
	return
}

// formLeak61 is reported: if initializer, results (err error, resp *http.Response), after Do: defer func() { err = transportCause(err) }().
func (c *keyClient) formLeak61(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		defer func() { err = transportCause(err) }()
	}
	return
}

// formLeak62 is reported: error branch, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { err = nil }.
func (c *keyClient) formLeak62(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			err = nil
		}
	}
	return
}

// formLeak63 is reported: if initializer, results (err error, resp *http.Response), after Do: if ctx.Err() != nil { err = nil }.
func (c *keyClient) formLeak63(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		if ctx.Err() != nil {
			err = nil
		}
	}
	return
}

// formLeak64 is reported: error branch, results (err error, resp *http.Response), after Do: switch { case resp == nil: err = nil }; return.
func (c *keyClient) formLeak64(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		switch {
		case resp == nil:
			err = nil
		}
		return
	}
	return
}

// formLeak65 is reported: if initializer, results (err error, resp *http.Response), after Do: switch { case resp == nil: err = nil }; return.
func (c *keyClient) formLeak65(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		switch {
		case resp == nil:
			err = nil
		}
		return
	}
	return
}

// formLeak66 is reported: error branch, results (err error, resp *http.Response), after Do: log.Print("a").
func (c *keyClient) formLeak66(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		log.Print("a")
	}
	return
}

// formLeak67 is reported: if initializer, results (err error, resp *http.Response), after Do: log.Print("a").
func (c *keyClient) formLeak67(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		log.Print("a")
	}
	return
}

// formLeak68 is reported: error branch, results (err error, resp *http.Response), after Do: err = fmt.Errorf("x: %w %v", transportCause(err), err).
func (c *keyClient) formLeak68(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		// ruleid: credential-url-in-do-error
		err = fmt.Errorf("x: %w %v", transportCause(err), err)
	}
	return
}

// formLeak69 is reported: if initializer, results (err error, resp *http.Response), after Do: err = fmt.Errorf("x: %w %v", transportCause(err), err).
func (c *keyClient) formLeak69(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		// ruleid: credential-url-in-do-error
		err = fmt.Errorf("x: %w %v", transportCause(err), err)
	}
	return
}

// formLeak70 is reported: error branch, results (err error, resp *http.Response), after Do: err = passthrough(err).
func (c *keyClient) formLeak70(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		err = passthrough(err)
	}
	return
}

// formLeak71 is reported: if initializer, results (err error, resp *http.Response), after Do: err = passthrough(err).
func (c *keyClient) formLeak71(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	if resp, err = c.http.Do(req); err != nil {
		err = passthrough(err)
	}
	return
}

// formLeak72 is reported: error branch, results (resp *http.Response, err error), after Do: return.
func formLeak72(ctx context.Context, c *keyClient) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak73 is reported: error branch, results (resp *http.Response, n int, err error), after Do: return.
func formLeak73(ctx context.Context, c *keyClient) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak74 is reported: error branch, results (err error, resp *http.Response), after Do: return.
func formLeak74(ctx context.Context, c *keyClient) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak75 is reported: error branch, results (resp *http.Response, err error), after Do: return.
func (c *keyClient) formLeak75(ctx context.Context) (resp *http.Response, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak76 is reported: closure, results (resp *http.Response, err error), after Do: only the bare return.
func (c *keyClient) formLeak76(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() (resp *http.Response, err error) {
		// ruleid: credential-url-in-do-error
		resp, err = c.http.Do(req)
		return
	}
	send()
}

// formLeak77 is reported: error branch, results (resp *http.Response, n int, err error), after Do: return.
func (c *keyClient) formLeak77(ctx context.Context) (resp *http.Response, n int, err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak78 is reported: closure, results (resp *http.Response, n int, err error), after Do: only the bare return.
func (c *keyClient) formLeak78(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() (resp *http.Response, n int, err error) {
		// ruleid: credential-url-in-do-error
		resp, err = c.http.Do(req)
		return
	}
	send()
}

// formLeak79 is reported: error branch, results (err error, resp *http.Response), after Do: return.
func (c *keyClient) formLeak79(ctx context.Context) (err error, resp *http.Response) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak80 is reported: closure, results (err error, resp *http.Response), after Do: only the bare return.
func (c *keyClient) formLeak80(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() (err error, resp *http.Response) {
		// ruleid: credential-url-in-do-error
		resp, err = c.http.Do(req)
		return
	}
	send()
}

// formLeak81 is reported: error branch, results (err error), after Do: return.
func (c *keyClient) formLeak81(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}

// formLeak82 is reported: closure, results (err error), after Do: only the bare return.
func (c *keyClient) formLeak82(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() (err error) {
		// ruleid: credential-url-in-do-error
		resp, err = c.http.Do(req)
		return
	}
	send()
}

// formLeak83 is reported: error branch, results (err error), after Do: return.
func formLeak83(ctx context.Context, c *keyClient) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	// ruleid: credential-url-in-do-error
	resp, err = c.http.Do(req)
	if err != nil {
		return
	}
	return
}
