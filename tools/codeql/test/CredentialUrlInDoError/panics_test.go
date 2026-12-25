package fixture

import (
	"context"
	"log"
)

// panics leaves the raw error behind when the closure panics, and recovers outside it.
func (c *keyClient) panics(ctx context.Context, retry func(func())) error {
	var last error
	func() {
		defer func() { log.Print(recover()) }()
		retry(func() {
			defer log.Print("done")
			_, last = c.http.Do(c.request(ctx))
			panic("no answer")
		})
	}()
	return last // $ Alert
}

// panicsOut panics out of the function on the only path that keeps the raw error.
func (c *keyClient) panicsOut(ctx context.Context, retry func(func())) error {
	var last error
	retry(func() {
		_, last = c.http.Do(c.request(ctx))
		if ctx.Err() != nil {
			panic("canceled")
		}
		last = c.redactError(last)
	})
	return last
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
