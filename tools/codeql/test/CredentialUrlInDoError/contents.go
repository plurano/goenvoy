package fixture

import (
	"context"
	"log"
	"net/url"
)

// summary has a method that one struct of this package implements with a value receiver.
type summary interface{ Summary() string }

// flatSummary holds the cause of a failure and is never used through a pointer.
type flatSummary struct{ Origin error }

// Summary returns a constant text.
func (flatSummary) Summary() string { return "failed" }

// report has a method that only a slice type of this package implements.
type report interface{ Report() string }

// attempt holds the failure of one request.
type attempt struct{ Failure error }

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
	var v any = &struct{ Failure error }{Failure: err}
	log.Print(v) // $ Alert
}

// valueImplementerLogged logs a struct value through an interface with a method.
func (c *keyClient) valueImplementerLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var s summary = flatSummary{Origin: err}
	log.Print(s) // $ Alert
}

// declaredTypeLogged logs a slice type of this package through an interface with a method.
func (c *keyClient) declaredTypeLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var r report = attempts{{Failure: err}}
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
	logSummary(flatSummary{Origin: err})
	logValue(attempt{Failure: err})
}

// textInSecretLogged logs the text of the Do error in a string field with a credential name.
func (c *keyClient) textInSecretLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	log.Print(struct{ secret string }{secret: err.Error()}) // $ Alert
}

// summaryBase gives the structs that embed it the method of summary.
type summaryBase struct{}

// Summary returns a fixed text.
func (summaryBase) Summary() string { return "ok" }

// unnamedStructLogged logs an unnamed struct that holds the Do error through an interface.
func (c *keyClient) unnamedStructLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var s summary = struct {
		summaryBase
		UniqueFailure error
	}{UniqueFailure: err}
	log.Print(s) // $ Alert
}

// unnamedPointerReturned returns a pointer to an unnamed struct that embeds the Do error.
func (c *keyClient) unnamedPointerReturned(ctx context.Context) error {
	_, err := c.http.Do(c.request(ctx))
	var wrapped error = &struct{ error }{error: err}
	return wrapped // $ Alert
}

// unnamedVariableLogged logs a variable of an unnamed struct type that got the Do error later.
func (c *keyClient) unnamedVariableLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var s struct {
		summaryBase
		UniqueVariableFailure error
	}
	s.UniqueVariableFailure = err
	var held summary = s
	log.Print(held) // $ Alert
}

// unnamedNewLogged logs a pointer to an unnamed struct made with new.
func (c *keyClient) unnamedNewLogged(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	s := new(struct {
		summaryBase
		UniqueNewFailure error
	})
	s.UniqueNewFailure = err
	var held summary = s
	log.Print(held) // $ Alert
}

// labelBase gives the structs that embed it no method of summary.
type labelBase struct{}

// labelledResult is a declared struct with an embedded field, and it does not implement summary.
type labelledResult struct {
	labelBase
	UniqueLabelledFailure error
}

// otherTypeAsserted logs only a summary, which labelledResult is not.
func (c *keyClient) otherTypeAsserted(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	var v any = labelledResult{UniqueLabelledFailure: err}
	if s, ok := v.(summary); ok {
		log.Print(s)
	}
}
