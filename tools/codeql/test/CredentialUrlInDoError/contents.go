package fixture

import (
	"context"
	"log"
	"net/url"
)

// summary has a method that one struct of this package implements with a value receiver.
type summary interface{ Summary() string }

// flatSummary holds the cause of a failure and is never used through a pointer.
type flatSummary struct{ origin error }

// Summary returns a constant text.
func (flatSummary) Summary() string { return "failed" }

// report has a method that only a slice type of this package implements.
type report interface{ Report() string }

// attempt holds the failure of one request.
type attempt struct{ failure error }

// attempts is a declared type without fields of its own.
type attempts []attempt

// Report returns a constant text.
func (attempts) Report() string { return "failed" }

// timeoutError has methods that no type of this package implements.
type timeoutError interface {
	error
	Timeout() bool
}

// logSummary logs a value of a type parameter whose constraint has a method.
func logSummary[T summary](v T) { log.Print(v) } // $ Alert

// logValue logs a value of a type parameter that accepts any type.
func logValue[T any](v T) { log.Print(v) } // $ Alert

// anyPointerLogged logs a pointer to an unnamed struct as a value of any type.
func (c *keyClient) anyPointerLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var v any = &struct{ failure error }{failure: err}
	log.Print(v) // $ Alert
}

// valueImplementerLogged logs a struct value through an interface with a method.
func (c *keyClient) valueImplementerLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var s summary = flatSummary{origin: err}
	log.Print(s) // $ Alert
}

// declaredTypeLogged logs a slice type of this package through an interface with a method.
func (c *keyClient) declaredTypeLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var r report = attempts{{failure: err}}
	log.Print(r) // $ Alert
}

// libraryTypeLogged logs a library struct, whose field this package writes, through an interface.
func (c *keyClient) libraryTypeLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var t timeoutError = &url.Error{Op: "Get", URL: "https://example.org", Err: err}
	log.Print(t) // $ Alert
}

// typeParameterLogged logs structs through type parameters.
func (c *keyClient) typeParameterLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	logSummary(flatSummary{origin: err})
	logValue(attempt{failure: err})
}

// textInSecretLogged logs the text of the Do error in a string field with a credential name.
func (c *keyClient) textInSecretLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	log.Print(struct{ secret string }{secret: err.Error()}) // $ Alert
}
