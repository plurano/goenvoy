package fixture

import (
	"context"
	"log"
)

// panics leaves the raw error behind when the closure panics, and recovers outside it.
func (c *keyClient) panics(ctx context.Context) error {
	var last error
	func() {
		defer func() { log.Print(recover()) }()
		func() { _, last = c.http.Do(c.request(ctx)); panic("no answer") }()
	}()
	return last // $ Alert
}

// panicsOut panics out of the function on the only path that keeps the raw error.
func (c *keyClient) panicsOut(ctx context.Context) error {
	var last error
	func() {
		_, last = c.http.Do(c.request(ctx))
		if ctx.Err() != nil {
			panic("canceled")
		}
		last = c.redactError(last)
	}()
	return last
}

// recovered hands a closure that panics to code that can recover.
func (c *keyClient) recovered(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() { _, last = c.http.Do(c.request(ctx)); panic("no answer") })
	return last // $ Alert
}

// recoveredField runs one closure of a field through another that recovers.
func (c *keyClient) recoveredField(ctx context.Context) error {
	type step struct{ run func(any) }
	var last error
	send := step{func(any) { _, last = c.http.Do(c.request(ctx)); panic("no answer") }}
	guard := step{func(run any) { defer func() { log.Print(recover()) }(); run.(func(any))(nil) }}
	last = nil
	guard.run(send.run)
	return last // $ Alert
}

// panicsFirst can panic before its closure cleans the error.
func (c *keyClient) panicsFirst(ctx context.Context) {
	var last error
	defer func() { log.Print(last) }() // $ Alert
	_, last = c.http.Do(c.request(ctx))
	func() {
		if ctx.Err() != nil {
			panic("canceled")
		}
		last = c.redactError(last)
	}()
}

// shownTwice runs one closure with the raw error and again with the clean one.
func (c *keyClient) shownTwice(ctx context.Context) {
	_, last := c.http.Do(c.request(ctx))
	show := func() { log.Print(last) } // $ Alert
	show()
	func() { last = c.redactError(last) }()
	show()
	func() { log.Print(last) }()
}

// testedRead tests the error that a closure wrote before it hands it out.
func (c *keyClient) testedRead(ctx context.Context) error {
	var last error
	func() { _, last = c.http.Do(c.request(ctx)) }()
	if last != nil {
		return last // $ Alert
	}
	return nil
}
