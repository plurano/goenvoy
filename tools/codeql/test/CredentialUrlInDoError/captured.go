package fixture

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
)

// closeRedacted joins a close error to a named result that never held the Do error.
func (c *keyClient) closeRedacted(ctx context.Context) (err error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return c.redactError(err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, cerr)
		}
	}()
	return nil
}

// priorReplaced returns the Do error in place of its parameter.
func (c *keyClient) priorReplaced(ctx context.Context, prior error) error {
	if prior == nil {
		_, prior = c.http.Do(c.request(ctx))
	}
	return prior // $ Alert
}

// requestReplaced replaces the captured request before the closure runs.
func (c *keyClient) requestReplaced(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() error { _, err := c.http.Do(req); return err }
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	return errors.Join(retry(send), retry(func() error { return send() }))
}

// closeRaw logs the Do error in the deferred closure.
func (c *keyClient) closeRaw(ctx context.Context) (err error) {
	defer func() { log.Print(err) }() // $ Alert
	_, err = c.http.Do(c.request(ctx))
	return err // $ Alert
}

// requestHeld runs the closure while the captured request is held.
func (c *keyClient) requestHeld(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() error { _, err := c.http.Do(req); return err } // $ Alert
	err := func() error { again := send; return again() }()       // $ Alert
	return c.redactError(err)
}

// viaParam sends a request that is a captured parameter.
func (c *keyClient) viaParam(req *http.Request, retry func(func() error) error) error {
	return retry(func() error { _, err := c.http.Do(req); return err }) // $ Alert
}

// startsParam hands a request with a credential to viaParam.
func (c *keyClient) startsParam(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return c.viaParam(req, retry)
}

// calledAndPassed passes the closure on before it replaces the request.
func (c *keyClient) calledAndPassed(ctx context.Context, retry func(func() error) error) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	send := func() error { _, err := c.http.Do(req); return err } // $ Alert
	if err := retry(send); err != nil {
		return nil
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	return send() // $ Alert
}

// writtenLater sets the request after it creates the closure.
func (c *keyClient) writtenLater(ctx context.Context) error {
	var req *http.Request
	send := func() error { _, err := c.http.Do(req); return err } // $ Alert
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return send() // $ Alert
}

// bareReturn hands out the Do error through a return statement without results.
func (c *keyClient) bareReturn(ctx context.Context) (err error) {
	_, err = c.http.Do(c.request(ctx))
	return
} // $ Alert

// bareRedacted cleans the named result before the same kind of return.
func (c *keyClient) bareRedacted(ctx context.Context) (err error) {
	_, err = c.http.Do(c.request(ctx))
	err = c.redactError(err)
	return
}

// methodValue sends the request through a variable that holds Do.
func (c *keyClient) methodValue(ctx context.Context) error {
	do := c.http.Do
	_, err := do(c.request(ctx))
	return err // $ Alert
}

// methodValueCaptured calls Do through a variable that the closure captures.
func (c *keyClient) methodValueCaptured(ctx context.Context, retry func(func() error) error) error {
	do := c.http.Do
	return retry(func() error { _, err := do(c.request(ctx)); return err }) // $ Alert
}

// methodValueReplaced replaces the captured Do before the closure runs.
func (c *keyClient) methodValueReplaced(ctx context.Context, other func(*http.Request) (*http.Response, error)) error {
	do := c.http.Do
	send := func() error { _, err := do(c.request(ctx)); return err }
	do = other
	return send()
}

// writtenInside returns the Do error that the closure left in its variable.
func (c *keyClient) writtenInside(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() { _, last = c.http.Do(c.request(ctx)) })
	return last // $ Alert
}

// redactedInside cleans the captured error before the closure ends.
func (c *keyClient) redactedInside(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() {
		_, last = c.http.Do(c.request(ctx))
		if last != nil {
			last = c.redactError(last)
		}
	})
	return last
}

// oneBranchInside cleans the captured error on one path only.
func (c *keyClient) oneBranchInside(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() {
		_, last = c.http.Do(c.request(ctx))
		if ctx.Err() == nil {
			last = c.redactError(last)
		}
	})
	return last // $ Alert
}

// loggedInside calls one closure and hands another on while the captured error is raw.
func (c *keyClient) loggedInside(ctx context.Context, retry func(func())) error {
	var last error
	show := func() { log.Print(last) } // $ Alert
	kept := func() { log.Print(last) } // $ Alert
	retry(func() { _, last = c.http.Do(c.request(ctx)); show(); retry(kept); last = c.redactError(last) })
	return last
}

// request builds a request with the credential.
func (c *keyClient) request(ctx context.Context) *http.Request {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	return req
}

// cleanedOutside cleans the error after the closure, and other calls follow.
func (c *keyClient) cleanedOutside(ctx context.Context, retry func(func())) error {
	var last error
	log.Print(last)
	retry(func() { _, last = c.http.Do(c.request(ctx)) })
	last = c.redactError(last)
	retry(func() { log.Print(last) })
	return last
}

// cleanedBetween cleans the error in the closure that ran the sending one.
func (c *keyClient) cleanedBetween(ctx context.Context, retry func(func())) error {
	var last error
	send := func() { _, last = c.http.Do(c.request(ctx)) }
	retry(func() { send(); last = c.redactError(last) })
	return last
}

// calledTwice runs the same closure before and after another closure cleans the error.
func (c *keyClient) calledTwice(ctx context.Context) {
	_, last := c.http.Do(c.request(ctx))
	clean := func() { last = c.redactError(last) }
	show := func() { log.Print(last) } // $ Alert
	show()
	clean()
	func() { log.Print(last) }()
}

// cleanReplaced cleans the error with a closure that another one has replaced.
func (c *keyClient) cleanReplaced(ctx context.Context, other func()) {
	_, last := c.http.Do(c.request(ctx))
	clean := func() { last = c.redactError(last) }
	clean = other
	func() { clean(); func() { log.Print(last) }() }() // $ Alert
}

// cleanSwapped cleans the error with a closure that is replaced through a pointer.
func (c *keyClient) cleanSwapped(ctx context.Context, swap func(*func())) {
	_, last := c.http.Do(c.request(ctx))
	clean := func() { last = c.redactError(last) }
	swap(&clean)
	func() { clean(); func() { log.Print(last) }() }() // $ Alert
}

// replacedBeforeDefer replaces the request before the deferred closure runs.
func (c *keyClient) replacedBeforeDefer(ctx context.Context) {
	req := c.request(ctx)
	defer func() { _, err := c.http.Do(req); log.Print(err) }()
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
}

// urlReplacedBeforeDefer replaces the URL before the deferred closure sends it.
func (c *keyClient) urlReplacedBeforeDefer(ctx context.Context) {
	u, _ := url.Parse(c.base + "?key=" + c.apiKey)
	defer func() {
		_, err := c.http.Do((&http.Request{Method: http.MethodGet, URL: u}).WithContext(ctx))
		log.Print(err)
	}()
	u, _ = url.Parse(c.base)
}

// bytesReplacedBeforeDefer replaces the error text before the deferred closure logs it.
func (c *keyClient) bytesReplacedBeforeDefer(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	text := []byte(err.Error())
	defer func() { log.Print(text) }()
	text = []byte("failed")
}

// deferOrder cleans the error between two deferred logs; the last one deferred runs first.
func (c *keyClient) deferOrder(ctx context.Context) {
	var err error
	defer func() { log.Print(err) }()
	defer func() { err = c.redactError(err) }()
	defer func() { log.Print(err) }() // $ Alert
	_, err = c.http.Do(c.request(ctx))
}

// startsCleaning cleans the error in a goroutine that has not run yet.
func (c *keyClient) startsCleaning(ctx context.Context) {
	var err error
	defer func() { log.Print(err) }() // $ Alert
	_, err = c.http.Do(c.request(ctx))
	go func() { err = nil }()
}

// hooks holds closures.
type hooks struct{ show, send func() }

var shared func()

func (h *hooks) run()     { func() { h.send() }() }
func (h *hooks) prepare() { _ = func() { h.send() } }

// prepared calls a function that holds a closure but does not run it.
func (c *keyClient) prepared(ctx context.Context, h *hooks) error {
	var last error
	h.send = func() { _, last = c.http.Do(c.request(ctx)) }
	last = nil
	h.prepare()
	return last
}

// viaField runs closures that a struct and a package variable hold.
func (c *keyClient) viaField(ctx context.Context, h *hooks) error {
	var last, first, second error
	h.show = func() { log.Print(last) } // $ Alert
	func() { _, last = c.http.Do(c.request(ctx)); h.show(); last = c.redactError(last) }()
	h.send = func() { _, first = c.http.Do(c.request(ctx)) }
	shared = func() { _, second = c.http.Do(c.request(ctx)) }
	first, second = nil, nil
	h.run()
	shared()
	log.Print(second)               // $ Alert
	return errors.Join(first, last) // $ Alert
}

// runsLater keeps a closure, which it has also called, for a run after the request.
func (c *keyClient) runsLater(ctx context.Context) *hooks {
	var last error
	show := func() { log.Print(last) } // $ Alert
	show()
	kept := &hooks{show: show}
	_, last = c.http.Do(c.request(ctx))
	return kept
}

// sentElsewhere hands on the closure that logs before run, elsewhere, calls the one that sends.
func (c *keyClient) sentElsewhere(ctx context.Context, h *hooks, keep func(func())) {
	var last error
	h.send = func() { _, last = c.http.Do(c.request(ctx)) }
	last = nil
	keep(func() { log.Print(last) }) // $ Alert
}

// notSeen runs closures through a slice and through run, which the check does not follow.
func (c *keyClient) notSeen(ctx context.Context, h *hooks, run func()) error {
	var first, last error
	h.send = func() { _, first = c.http.Do(c.request(ctx)) }
	run()
	log.Print(first) // $ Alert
	[]func(){func() { _, last = c.http.Do(c.request(ctx)) }}[0]()
	return last // $ Alert
}

// returned hands out a closure, which it has also called, that reads the raw error.
func (c *keyClient) returned(ctx context.Context) (show func()) {
	var last error
	show = func() { log.Print(last) } // $ Alert
	show()
	_, last = c.http.Do(c.request(ctx))
	return
}

// handedOnInside hands closures on from other closures and starts a goroutine, all before the request.
func (c *keyClient) handedOnInside(ctx context.Context, keep func(func())) {
	var first, last error
	func() { keep(func() { log.Print(first) }) }() // $ Alert
	go func() { log.Print(first) }()               // $ Alert
	_, first = c.http.Do(c.request(ctx))
	show := func() func() { return func() { log.Print(last) } }() // $ Alert
	func() { _, last = c.http.Do(c.request(ctx)); show(); last = c.redactError(last) }()
}

// resultResetInside logs a result after a closure replaces the struct holding the Do error.
func (c *keyClient) resultResetInside(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	res := struct{ Err error }{Err: err}
	reset := func() { res = struct{ Err error }{} }
	reset()
	log.Print(res) // $ SPURIOUS: Alert
}

// urlValueResetInside sends a URL after a second closure replaces the value holding the query.
func (c *keyClient) urlValueResetInside(ctx context.Context) error {
	var u url.URL
	prepare := func() { u.RawQuery = "key=" + c.apiKey }
	reset := func() { u = url.URL{Scheme: "http", Host: "127.0.0.1:1"} }
	prepare()
	reset()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// urlValueReplacedInClosure sends a URL, held by value, that a closure replaced by one without the key.
func (c *keyClient) urlValueReplacedInClosure(ctx context.Context) error {
	u := url.URL{Scheme: "https", Host: "example.com", RawQuery: "key=" + c.apiKey}
	reset := func() { u = url.URL{Scheme: "https", Host: "example.org"} }
	reset()
	return c.sendTo(ctx, u.String()) // $ SPURIOUS: Alert
}

// urlPartsInClosure sends, from a closure, only the parts of a URL that do not hold the key.
func (c *keyClient) urlPartsInClosure(ctx context.Context) (err error) {
	u := &url.URL{Scheme: "https", Host: "example.org"}
	u.RawQuery = "key=" + c.apiKey
	func() { err = c.sendTo(ctx, u.Scheme+"://"+u.Host) }()
	return err // $ SPURIOUS: Alert
}
