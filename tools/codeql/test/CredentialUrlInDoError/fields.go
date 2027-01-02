package fixture

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"text/template"
)

// retryError wraps an error in a pointer receiver type.
type retryError struct{ cause error }

// Error returns the message of the wrapped cause.
func (e *retryError) Error() string { return e.cause.Error() }

// callResult pairs an error with a status text.
type callResult struct {
	Err    error
	status string
}

// fieldClient extends keyClient with function fields.
type fieldClient struct {
	keyClient
	logf        func(string, ...any)
	scrub       func(error) error
	isRetryable func(error) bool
}

// pointerFieldWritten stores the Do error in a pointer field after construction.
func (c *keyClient) pointerFieldWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	if err != nil {
		e := &retryError{}
		e.cause = err
		return e // $ Alert
	}
	return nil
}

// resultFieldWritten stores the Do error in a result struct field after declaration.
func (c *keyClient) resultFieldWritten(ctx context.Context) callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var res callResult
	res.Err = err
	return res // $ Alert
}

// nestedFieldReturned returns a struct literal holding a pointer literal with the Do error.
func (c *keyClient) nestedFieldReturned(ctx context.Context) callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return callResult{Err: &retryError{cause: err}} // $ Alert
}

// errorFieldLogged logs the error field of a result struct.
func (c *keyClient) errorFieldLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "x"}
	log.Print(o.Err) // $ Alert
}

// rawQueryRead builds the request URL from the written RawQuery field.
func (c *keyClient) rawQueryRead(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?"+u.RawQuery, http.NoBody)
	_, err = c.http.Do(req)
	return err // $ Alert
}

// stringAfterWrite builds the request URL from String after writing RawQuery.
func (c *keyClient) stringAfterWrite(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err = c.http.Do(req)
	return err // $ Alert
}

// fieldHookLogged passes the Do error to a function field without results.
func (c *fieldClient) fieldHookLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	if _, err := c.http.Do(req); err != nil {
		c.logf("x: %v", err) // $ Alert
	}
}

// statusFieldLogged logs a sibling field beside the stored Do error.
func (c *keyClient) statusFieldLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "x"}
	log.Print(o.status)
}

// schemeAndHostRead builds a request from Scheme and Host after writing RawQuery.
func (c *keyClient) schemeAndHostRead(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawQuery = "key=" + c.apiKey
	h := u.Scheme + "://" + u.Host
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, h, http.NoBody)
	_, err = c.http.Do(req)
	return err
}

// scrubHookReturned returns the result of a function field that transforms the Do error.
func (c *fieldClient) scrubHookReturned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	if err != nil {
		return c.scrub(err)
	}
	return nil
}

// retryHookChecked passes the Do error to a predicate function field.
func (c *fieldClient) retryHookChecked(ctx context.Context) bool {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	if err != nil && c.isRetryable(err) {
		return true
	}
	return false
}

// sliceOfResults returns a slice literal holding a result struct with the Do error.
func (c *keyClient) sliceOfResults(ctx context.Context) []callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	rs := []callResult{{Err: err}}
	return rs // $ Alert
}

// appendedResultLogged logs a slice after appending a result struct with the Do error.
func (c *keyClient) appendedResultLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var rs []callResult
	rs = append(rs, callResult{Err: err})
	log.Print(rs) // $ Alert
}

// arrayOfResults returns an array holding a result struct with the Do error.
func (c *keyClient) arrayOfResults(ctx context.Context) [2]callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var rs [2]callResult
	rs[0] = callResult{Err: err}
	return rs // $ Alert
}

// mapOfResults returns a map literal holding a result struct with the Do error.
func (c *keyClient) mapOfResults(ctx context.Context) map[string]callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return map[string]callResult{"a": {Err: err}} // $ Alert
}

// mapOfResultsLogged logs a map after storing a result struct with the Do error.
func (c *keyClient) mapOfResultsLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	m := map[string]callResult{}
	m["a"] = callResult{Err: err}
	log.Print(m) // $ Alert
}

// statusInSliceLogged logs a sibling field from a slice element beside the stored Do error.
func (c *keyClient) statusInSliceLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	rs := []callResult{{Err: err, status: "x"}}
	log.Print(rs[0].status)
}

// schemeWritten writes the key to the Scheme of the request URL.
func (c *keyClient) schemeWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.Scheme = c.apiKey
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawFragmentWritten writes the key to the RawFragment of the request URL; the error omits it without a matching Fragment.
func (c *keyClient) rawFragmentWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.Fragment = ""
	req.URL.RawFragment = c.apiKey
	_, err := c.http.Do(req)
	return err // $ SPURIOUS: Alert
}

// rawPathWritten writes the key to the RawPath of the request URL; the error omits it without a matching Path.
func (c *keyClient) rawPathWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.Path = ""
	req.URL.RawPath = c.apiKey
	_, err := c.http.Do(req)
	return err // $ SPURIOUS: Alert
}

// channelOfResults returns a channel that holds a struct with the stored Do error.
func (c *keyClient) channelOfResults(ctx context.Context) chan callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	ch := make(chan callResult, 1)
	ch <- callResult{Err: err}
	return ch // $ Alert
}

// channelLogged logs a channel holding a result with the Do error.
func (c *keyClient) channelLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	ch := make(chan callResult, 1)
	ch <- callResult{Err: err}
	log.Print(ch)
}

// logStatus logs only the status field of a call result.
func logStatus(o callResult) {
	log.Print(o.status)
}

// statusLoggedByHelper passes a result with the Do error to logStatus.
func (c *keyClient) statusLoggedByHelper(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	logStatus(callResult{Err: err, status: "x"})
}

// sliceFormatted formats a slice holding a result with the Do error.
func (c *keyClient) sliceFormatted(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return fmt.Errorf("x: %v", []callResult{{Err: err}}) // $ Alert
}

// closureFieldLogged logs the error field of a captured result struct.
func (c *keyClient) closureFieldLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err}
	func() { log.Print(o.Err) }() // $ Alert
}

// closureStructLogged logs a captured result struct in a deferred closure.
func (c *keyClient) closureStructLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err}
	defer func() { log.Print(o) }() // $ Alert
}

// closureSliceReturned returns a captured result slice through a called closure.
func (c *keyClient) closureSliceReturned(ctx context.Context) []callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	rs := []callResult{{Err: err}}
	f := func() []callResult { return rs } // $ Alert
	return f()                             // $ Alert
}

// closureMapLogged logs a captured result map in a called closure.
func (c *keyClient) closureMapLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	m := map[string]callResult{"a": {Err: err}}
	func() { log.Print(m) }() // $ Alert
}

// closureArrayLogged logs a captured result array in a called closure.
func (c *keyClient) closureArrayLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	rs := [1]callResult{{Err: err}}
	func() { log.Print(rs) }() // $ Alert
}

// closureChannelLogged logs the error of a result received from a captured channel.
func (c *keyClient) closureChannelLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	ch := make(chan callResult, 1)
	ch <- callResult{Err: err}
	func() { log.Print((<-ch).Err) }() // $ Alert
}

// closureStatusLogged logs a sibling field of a captured result struct beside the Do error.
func (c *keyClient) closureStatusLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "x"}
	func() { log.Print(o.status) }()
}

// pointerNilChecked returns the error field after checking a result pointer for nil.
func (c *keyClient) pointerNilChecked(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := &callResult{Err: err}
	if o != nil {
		return o.Err // $ Alert
	}
	return nil
}

// pointerEarlyReturn returns a wrapped error pointer after an early return on nil.
func (c *keyClient) pointerEarlyReturn(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := &retryError{cause: err}
	if o == nil {
		return nil
	}
	return o // $ Alert
}

// sliceNilChecked returns a result slice after checking it for nil.
func (c *keyClient) sliceNilChecked(ctx context.Context) []callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	rs := []callResult{{Err: err}}
	if rs != nil {
		return rs // $ Alert
	}
	return nil
}

// statusNilChecked returns a sibling field after checking a result pointer for nil.
func (c *keyClient) statusNilChecked(ctx context.Context) string {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := &callResult{Err: err, status: "x"}
	if o != nil {
		return o.status
	}
	return ""
}

// interfaceNilChecked returns a non-nil error interface holding a wrapped Do error.
func (c *keyClient) interfaceNilChecked(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var wrapped error = &retryError{cause: err}
	if wrapped != nil {
		return wrapped // $ Alert
	}
	return nil
}

// interfaceCaptured logs a captured error interface holding a wrapped Do error.
func (c *keyClient) interfaceCaptured(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var wrapped error = &retryError{cause: err}
	func() { log.Print(wrapped) }() // $ Alert
}

// passwordInQuery sends a password read back from url.UserPassword in the query.
func (c *keyClient) passwordInQuery(ctx context.Context) error {
	p, _ := url.UserPassword("u", c.apiKey).Password()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?k="+p, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// userinfoInPath sends a formatted url.UserPassword value in the URL path.
func (c *keyClient) userinfoInPath(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/"+url.UserPassword("u", c.apiKey).String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// passwordFromRequest copies the password from the request URL Userinfo into RawQuery.
func (c *keyClient) passwordFromRequest(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.User = url.UserPassword("u", c.apiKey)
	p, _ := req.URL.User.Password()
	req.URL.RawQuery = "k=" + p
	_, err := c.http.Do(req)
	return err // $ Alert
}

// passwordInUserinfo stores url.UserPassword on the request URL, where the Do error hides it.
func (c *keyClient) passwordInUserinfo(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.User = url.UserPassword("u", c.apiKey)
	_, err := c.http.Do(req)
	return err
}

// passwordFormatted formats a Userinfo value into the query with fmt.Sprintf.
func (c *keyClient) passwordFormatted(ctx context.Context) error {
	i := url.UserPassword("u", c.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s?a=%s", c.base, i), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// passwordStringer calls String through fmt.Stringer to put the password in the query.
func (c *keyClient) passwordStringer(ctx context.Context) error {
	var s fmt.Stringer = url.UserPassword("u", c.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?a="+s.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// userNameInString sends the key as the user name of a formatted URL.
func (c *keyClient) userNameInString(ctx context.Context) error {
	u, _ := url.Parse(c.base)
	u.User = url.UserPassword(c.apiKey, "x")
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// passwordInString sends the key as the password of a formatted URL, which the Do error hides.
func (c *keyClient) passwordInString(ctx context.Context) error {
	u := url.URL{Scheme: "https", Host: c.base, User: url.UserPassword("u", c.apiKey)}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// urlEarlyReturn compares the URL with nil after the key is in its query.
func (c *keyClient) urlEarlyReturn(ctx context.Context) error {
	u, _ := url.Parse(c.base)
	u.RawQuery = "key=" + c.apiKey
	if u == nil {
		return nil
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// urlNilChecked sends the URL with the key in its path only when it is not nil.
func (c *keyClient) urlNilChecked(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: c.base}
	u.Path = "/bot" + c.apiKey
	if u != nil {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
		_, err := c.http.Do(req)
		return err // $ Alert
	}

	return nil
}

// urlText returns an empty text for a nil URL.
func urlText(u *url.URL) string {
	if u == nil {
		return ""
	}

	return u.String()
}

// urlNilCheckedInHelper formats the URL in a helper that compares it with nil.
func (c *keyClient) urlNilCheckedInHelper(ctx context.Context) error {
	u, _ := url.Parse(c.base)
	u.RawQuery = "key=" + c.apiKey
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, urlText(u), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// hostNilChecked sends only the scheme and the host of a URL that is compared with nil.
func (c *keyClient) hostNilChecked(ctx context.Context) error {
	u, _ := url.Parse(c.base)
	u.RawQuery = "key=" + c.apiKey
	if u == nil {
		return nil
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.Scheme+"://"+u.Host, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// rawPathMatches writes the key to the Path and its encoded form to the RawPath, so the error prints it.
func (c *keyClient) rawPathMatches(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.Path = "/" + c.apiKey
	req.URL.RawPath = "/" + url.PathEscape(c.apiKey)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawFragmentMatches writes the key to the Fragment and its encoded form to the RawFragment.
func (c *keyClient) rawFragmentMatches(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.Fragment = c.apiKey
	req.URL.RawFragment = url.PathEscape(c.apiKey)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// authClient sends its password in a header.
type authClient struct {
	base     string
	password string
	http     *http.Client
}

// newAuthClient returns a client that holds the password.
func newAuthClient(base, password string, opts ...func(*authClient)) (*authClient, error) {
	c := &authClient{base: base, password: password, http: http.DefaultClient}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// send puts the password in a header and returns the raw error.
func (c *authClient) send(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/status", http.NoBody)
	if err != nil {
		return nil
	}
	req.SetBasicAuth("user", c.password)
	_, err = c.http.Do(req)
	return err
}

// passwordInHeader hands the key to a client that keeps it out of the URL.
func (c *keyClient) passwordInHeader(ctx context.Context) error {
	auth, err := newAuthClient(c.base, c.apiKey)
	if err != nil {
		return nil
	}
	return auth.send(ctx)
}

// labelled holds a URL as an interface value.
type labelled struct{ link fmt.Stringer }

// textOf returns the text of an interface value.
func textOf(s fmt.Stringer) string { return s.String() }

// textOfAny returns the text of a value of a type parameter.
func textOfAny[T fmt.Stringer](v T) string { return v.String() }

// sendTo sends a request to the target and returns the raw error.
func (c *keyClient) sendTo(ctx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return nil
	}
	_, err = c.http.Do(req)
	return err // $ Alert
}

// keyedURL returns a URL that holds the key.
func (c *keyClient) keyedURL() *url.URL {
	u := &url.URL{Scheme: "https", Host: "example.com"}
	u.RawQuery = "key=" + c.apiKey
	return u
}

// stringerVariable reads the URL through an interface variable.
func (c *keyClient) stringerVariable(ctx context.Context) error {
	var s fmt.Stringer = c.keyedURL()
	return c.sendTo(ctx, s.String()) // $ Alert
}

// stringerConversion reads the URL through a converted value.
func (c *keyClient) stringerConversion(ctx context.Context) error {
	u := &url.URL{Host: "example.com"}
	u.RawQuery = "key=" + c.apiKey
	return c.sendTo(ctx, fmt.Stringer(u).String()) // $ Alert
}

// stringerField reads the URL through an interface field.
func (c *keyClient) stringerField(ctx context.Context) error {
	l := labelled{link: c.keyedURL()}
	return c.sendTo(ctx, l.link.String()) // $ Alert
}

// stringerParameter reads the URL through an interface parameter.
func (c *keyClient) stringerParameter(ctx context.Context) error {
	return c.sendTo(ctx, textOf(c.keyedURL())) // $ Alert
}

// stringerTypeParameter reads the URL through a type parameter.
func (c *keyClient) stringerTypeParameter(ctx context.Context) error {
	return c.sendTo(ctx, textOfAny(c.keyedURL())) // $ Alert
}

// stringerPlain sends a URL with the key as its password through an interface; the Do error hides the password.
func (c *keyClient) stringerPlain(ctx context.Context) error {
	var s fmt.Stringer = &url.URL{Scheme: "https", Host: "example.com", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, textOf(s))
}

// rawPathLiteral builds the URL with the key in the RawPath only, which the error omits.
func (c *keyClient) rawPathLiteral() error {
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1", RawPath: c.apiKey}
	_, err := c.http.Do(&http.Request{URL: u})
	return err // $ SPURIOUS: Alert
}

// rawFragmentAssigned writes the key to the RawFragment of a URL before the request takes it.
func (c *keyClient) rawFragmentAssigned() error {
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1"}
	u.RawFragment = c.apiKey
	_, err := c.http.Do(&http.Request{URL: u})
	return err // $ SPURIOUS: Alert
}

// rawFieldsText sends the text of a URL that holds the key in its raw fields only.
func (c *keyClient) rawFieldsText(ctx context.Context) error {
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1"}
	u.RawPath = c.apiKey
	u.RawFragment = c.apiKey
	return c.sendTo(ctx, u.String()) // $ SPURIOUS: Alert
}

// pathLiteral builds the URL with the key in the Path, which the error prints.
func (c *keyClient) pathLiteral() error {
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1", Path: c.apiKey}
	_, err := c.http.Do(&http.Request{URL: u})
	return err // $ Alert
}

// hiddenErrorLogged logs a struct whose unexported field holds the error; the log prints its address.
func (c *keyClient) hiddenErrorLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var res struct{ cause error }
	res.cause = err
	log.Print(res) // $ SPURIOUS: Alert
}

// embeddedError embeds an error.
type embeddedError struct{ error }

// nestedEmbeddedError embeds a struct that embeds an error.
type nestedEmbeddedError struct{ embeddedError }

// maskedError holds an error in a named field and returns a constant message.
type maskedError struct{ cause error }

// Error returns a fixed message without the wrapped cause.
func (maskedError) Error() string { return "request failed" }

// marshaledStruct logs the JSON of a result struct holding the Do error.
func (c *keyClient) marshaledStruct(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	b, _ := json.Marshal(callResult{Err: err})
	log.Print(string(b)) // $ Alert
}

// marshaledPointer logs the JSON of a pointer to a result struct holding the Do error.
func (c *keyClient) marshaledPointer(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	b, _ := json.Marshal(&callResult{Err: err})
	log.Print(string(b)) // $ Alert
}

// marshaledSlice logs the JSON of a slice of result structs holding the Do error.
func (c *keyClient) marshaledSlice(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	b, _ := json.Marshal([]callResult{{Err: err}})
	log.Print(string(b)) // $ Alert
}

// marshaledMap logs the JSON of a map of result structs holding the Do error.
func (c *keyClient) marshaledMap(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	b, _ := json.Marshal(map[string]callResult{"a": {Err: err}})
	log.Print(string(b)) // $ Alert
}

// marshaledAssignedFields assigns a result struct field by field before marshaling it.
func (c *keyClient) marshaledAssignedFields(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var res callResult
	res.Err = err
	res.status = "x"
	b, _ := json.Marshal(res)
	log.Print(string(b)) // $ Alert
}

// promotedErrorValue logs the promoted Error message of an embedded error value.
func (c *keyClient) promotedErrorValue(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	w := embeddedError{err}
	log.Print(w.Error()) // $ Alert
}

// promotedErrorPointer logs the promoted Error message of a pointer to an embedded error.
func (c *keyClient) promotedErrorPointer(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	log.Print((&embeddedError{err}).Error()) // $ Alert
}

// promotedErrorNested logs the promoted Error message through two levels of embedding.
func (c *keyClient) promotedErrorNested(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	w := nestedEmbeddedError{embeddedError{err}}
	log.Print(w.Error()) // $ Alert
}

// promotedErrorReturned returns a new error built from the promoted Error message.
func (c *keyClient) promotedErrorReturned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	w := embeddedError{err}
	return errors.New(w.Error()) // $ Alert
}

// marshaledPlainError marshals a result struct whose error field was not set from Do.
func (c *keyClient) marshaledPlainError(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	resp, err := c.http.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	b, _ := json.Marshal(callResult{Err: errors.New("plain"), status: resp.Status})
	log.Print(string(b))
}

// marshaledStatusField marshals a sibling field of a struct that also holds the Do error.
func (c *keyClient) marshaledStatusField(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "x"}
	b, _ := json.Marshal(o.status)
	log.Print(string(b))
}

// maskedErrorCalled calls an Error method that returns a constant while a named field holds the Do error.
func (c *keyClient) maskedErrorCalled(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	w := maskedError{cause: err}
	log.Print(w.Error())
}

// urlCapturedAfterWrite sends a request from a captured URL after writing RawQuery.
func (c *keyClient) urlCapturedAfterWrite(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.com"}
	u.RawQuery = "key=" + c.apiKey
	send := func() error {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
		_, err := c.http.Do(req)
		return err // $ Alert
	}
	return send() // $ Alert
}

// urlWrittenInClosure writes RawQuery in one closure before another closure sends the request.
func (c *keyClient) urlWrittenInClosure(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.com"}
	prepare := func() { u.RawQuery = "key=" + c.apiKey }
	prepare()
	send := func() error {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
		_, err := c.http.Do(req)
		return err // $ Alert
	}
	return send() // $ Alert
}

// noisyError embeds an error and keeps a second one beside it.
type noisyError struct {
	error
	cause error
}

// quietError embeds an error and hides its message.
type quietError struct{ error }

// Error returns a fixed message instead of the embedded one.
func (quietError) Error() string { return "request failed" }

// promotedErrorBesideCause logs the promoted Error message while the Do error is in the field beside it.
func (c *keyClient) promotedErrorBesideCause(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	w := noisyError{error: errors.New("plain"), cause: err}
	log.Print(w.Error())
}

// quietErrorCalled calls an Error method that hides the embedded Do error.
func (c *keyClient) quietErrorCalled(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	w := quietError{err}
	log.Print(w.Error())
}

// templateExecuted logs a template filled with a result struct holding the Do error.
func (c *keyClient) templateExecuted(ctx context.Context, tmpl *template.Template) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var text strings.Builder
	done := tmpl.Execute(&text, callResult{Err: err}) == nil
	log.Print(text.String(), done) // $ Alert
}

// urlWrittenInClosureSentOutside writes RawQuery in a closure, and the method itself sends the request.
func (c *keyClient) urlWrittenInClosureSentOutside(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.com"}
	prepare := func() { u.RawQuery = "key=" + c.apiKey }
	prepare()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// urlValueCapturedAfterWrite sends a request from a captured URL that is no pointer.
func (c *keyClient) urlValueCapturedAfterWrite(ctx context.Context) error {
	u := url.URL{Scheme: "https", Host: "example.com"}
	u.RawQuery = "key=" + c.apiKey
	send := func() error {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
		_, err := c.http.Do(req)
		return err // $ Alert
	}
	return send() // $ Alert
}

// urlValueWrittenInClosure writes RawQuery of a URL that is no pointer in a closure.
func (c *keyClient) urlValueWrittenInClosure(ctx context.Context) error {
	u := url.URL{Scheme: "https", Host: "example.com"}
	prepare := func() { u.RawQuery = "key=" + c.apiKey }
	prepare()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// urlReplacedAfterClosureWrite writes RawQuery in a closure and then sends a new URL without it.
func (c *keyClient) urlReplacedAfterClosureWrite(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.com"}
	prepare := func() { u.RawQuery = "key=" + c.apiKey }
	prepare()
	u = &url.URL{Scheme: "https", Host: "example.org"}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// printedToWriter prints a struct that holds the Do error into a writer.
func (c *keyClient) printedToWriter(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var text strings.Builder
	fmt.Fprintln(&text, callResult{Err: err})
	log.Print(text.String()) // $ Alert
}

// jsonChainedEncoded logs a struct containing the Do error through a chained encoder call.
func (c *keyClient) jsonChainedEncoded(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var b bytes.Buffer
	if err := json.NewEncoder(&b).Encode(callResult{Err: err}); err != nil {
		return
	}
	log.Print(b.String()) // $ Alert
}

// jsonVariableEncoded logs a struct containing the Do error through an encoder variable.
func (c *keyClient) jsonVariableEncoded(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	if err := enc.Encode(callResult{Err: err}); err != nil {
		return
	}
	log.Print(b.String()) // $ Alert
}

// jsonErrorSliceEncoded logs a slice containing the Do error through an encoder.
func (c *keyClient) jsonErrorSliceEncoded(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var b bytes.Buffer
	if err := json.NewEncoder(&b).Encode([]error{err}); err != nil {
		return
	}
	log.Print(b.String()) // $ Alert
}

// jsonErrorMapEncoded logs a map containing the Do error through an encoder.
func (c *keyClient) jsonErrorMapEncoded(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var b bytes.Buffer
	if err := json.NewEncoder(&b).Encode(map[string]error{"a": err}); err != nil {
		return
	}
	log.Print(b.String()) // $ Alert
}

// xmlStructEncoded logs a struct containing the Do error through an XML encoder.
func (c *keyClient) xmlStructEncoded(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var b bytes.Buffer
	if err := xml.NewEncoder(&b).Encode(callResult{Err: err}); err != nil {
		return
	}
	log.Print(b.String()) // $ Alert
}

// encodedStatusOnly logs the sibling status field instead of the stored Do error.
func (c *keyClient) encodedStatusOnly(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "ok"}
	var b bytes.Buffer
	if err := json.NewEncoder(&b).Encode(o.status); err != nil {
		return
	}
	log.Print(b.String())
}

// encodedPlainError logs a struct whose error came from a plain message.
func (c *keyClient) encodedPlainError(ctx context.Context) {
	var b bytes.Buffer
	if err := json.NewEncoder(&b).Encode(callResult{Err: errors.New("plain")}); err != nil {
		return
	}
	log.Print(b.String())
}

// rawPathGoFormatted sends a URL containing a Go-formatted RawPath credential.
func (c *keyClient) rawPathGoFormatted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", RawPath: c.apiKey}
	q := fmt.Sprintf("%#v", *u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.org?q="+url.QueryEscape(q), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawFragmentGoFormatted sends a URL containing a Go-formatted RawFragment credential.
func (c *keyClient) rawFragmentGoFormatted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", RawFragment: c.apiKey}
	q := fmt.Sprintf("%#v", *u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.org?q="+url.QueryEscape(q), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawPathPlainFormatted sends a URL formatted through its String method.
func (c *keyClient) rawPathPlainFormatted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", RawPath: c.apiKey}
	q := fmt.Sprintf("%v", u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.org?q="+url.QueryEscape(q), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ SPURIOUS: Alert
}

// secretErrorReturned returns the Do error in a credential-named error field.
func (c *keyClient) secretErrorReturned(ctx context.Context) struct{ Secret error } {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return struct{ Secret error }{Secret: err} // $ Alert
}

// secretErrorLogged logs the Do error in a credential-named error field.
func (c *keyClient) secretErrorLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	log.Print(struct{ Secret error }{Secret: err}) // $ Alert
}

// passwordStringReturned returns a credential field beside an unset error field.
func (c *keyClient) passwordStringReturned() struct {
	Password string
	Err      error
} {
	return struct {
		Password string
		Err      error
	}{Password: c.apiKey}
}

// marshaledHiddenError logs JSON of a struct whose unexported field holds the Do error.
func (c *keyClient) marshaledHiddenError(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	b, _ := json.Marshal(struct{ cause error }{cause: err})
	log.Print(string(b)) // $ SPURIOUS: Alert
}

// statusAfterMarshal logs a sibling field after marshaling the whole result.
func (c *keyClient) statusAfterMarshal(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "x"}
	b, _ := json.Marshal(o)
	_ = b
	log.Print(o.status)
}

// statusAfterFormat logs a sibling field after formatting the whole result.
func (c *keyClient) statusAfterFormat(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "x"}
	log.Print(fmt.Sprintf("%v", o) == "")
	log.Print(o.status)
}

// statusAfterLog logs a sibling field after logging the whole result.
func (c *keyClient) statusAfterLog(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := callResult{Err: err, status: "x"}
	log.Print(o) // $ Alert
	log.Print(o.status)
}

// schemeAndHostAfterString builds a request from sibling fields after rendering the whole URL.
func (c *keyClient) schemeAndHostAfterString(ctx context.Context) error {
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1"}
	u.RawQuery = "key=" + c.apiKey
	log.Print(u.String() == "")
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.Scheme+"://"+u.Host, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// hostOnly returns the scheme and host without the query.
func hostOnly(u *url.URL) string { return u.Scheme + "://" + u.Host }

// hostOnlyAfterString builds a request through a sibling-field helper after rendering the whole URL.
func (c *keyClient) hostOnlyAfterString(ctx context.Context) error {
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1"}
	u.RawQuery = "key=" + c.apiKey
	log.Print(u.String() == "")
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, hostOnly(u), http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// secretInterfaceLogged logs the Do error in a credential-named interface field.
func (c *keyClient) secretInterfaceLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	log.Print(struct{ Secret any }{Secret: err}) // $ Alert
}

// secretsSliceLogged logs the Do error in a slice field.
func (c *keyClient) secretsSliceLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	log.Print(struct{ Secrets []error }{Secrets: []error{err}}) // $ Alert
}

// maskedErrorLogged logs a wrapper whose Error method hides the cause.
func (c *keyClient) maskedErrorLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	log.Print(maskedError{cause: err}) // $ SPURIOUS: Alert
}

// maskedErrorReturned returns a wrapper whose Error method hides the cause.
func (c *keyClient) maskedErrorReturned(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	return maskedError{cause: err} // $ SPURIOUS: Alert
}

// maskedErrorFieldWritten returns a wrapper after assigning its hidden cause.
func (c *keyClient) maskedErrorFieldWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	e := &maskedError{}
	e.cause = err
	return e // $ SPURIOUS: Alert
}

// rawPathValueFormatted sends a URL value formatted with its raw path field.
func (c *keyClient) rawPathValueFormatted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org"}
	u.RawPath = c.apiKey
	q := fmt.Sprintf("%v", *u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?q="+url.QueryEscape(q), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawFragmentValuePrinted sends a URL value printed with its raw fragment field.
func (c *keyClient) rawFragmentValuePrinted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org"}
	u.RawFragment = c.apiKey
	q := fmt.Sprint(*u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?q="+url.QueryEscape(q), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawPathValueFieldsFormatted sends a URL variable formatted with its field names.
func (c *keyClient) rawPathValueFieldsFormatted(ctx context.Context) error {
	u := url.URL{Scheme: "https", Host: "example.org", RawPath: c.apiKey}
	q := fmt.Sprintf("%+v", u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?q="+url.QueryEscape(q), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawPathValueDynamicFormatted sends a URL value rendered with a variable format string.
func (c *keyClient) rawPathValueDynamicFormatted(ctx context.Context, format string) error {
	u := &url.URL{Scheme: "https", Host: "example.org", RawPath: c.apiKey}
	q := fmt.Sprintf(format, *u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?q="+url.QueryEscape(q), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawPathOnlyWritten writes the key to a request raw path whose decoded path is unknown.
func (c *keyClient) rawPathOnlyWritten(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.RawPath = c.apiKey
	_, err := c.http.Do(req)
	return err // $ SPURIOUS: Alert
}

// rawFragmentConstantDecoded writes the key to a raw fragment with a constant decoded fragment.
func (c *keyClient) rawFragmentConstantDecoded(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.Fragment = "x"
	req.URL.RawFragment = c.apiKey
	_, err := c.http.Do(req)
	return err // $ SPURIOUS: Alert
}

// rawPathParsedString sends a parsed URL after writing only its raw path.
func (c *keyClient) rawPathParsedString(ctx context.Context) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	u.RawPath = c.apiKey
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	_, err = c.http.Do(req)
	return err // $ SPURIOUS: Alert
}

// rawPathValueWritten sends the text of a URL value that is written to a builder.
func (c *keyClient) rawPathValueWritten(ctx context.Context) error {
	u := url.URL{Scheme: "https", Host: "example.org", RawPath: c.apiKey}
	var b strings.Builder
	fmt.Fprint(&b, u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?q="+url.QueryEscape(b.String()), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rawPathValueFormatWritten sends the text of a URL value that is formatted into a builder.
func (c *keyClient) rawPathValueFormatWritten(ctx context.Context) error {
	u := url.URL{Scheme: "https", Host: "example.org", RawPath: c.apiKey}
	var b strings.Builder
	fmt.Fprintf(&b, "%v", u)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?q="+url.QueryEscape(b.String()), http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// outerResult holds results by value; the code changes only their parts.
type outerResult struct {
	Nested callResult
	Causes [1]error
	Deep   struct{ Inner innerResult }
	Set    settableResult
	Ref    addressedResult
	Clean  cleanResult
}

// innerResult holds the error two levels down.
type innerResult struct{ Cause error }

// settableResult takes its error through a method.
type settableResult struct{ Cause error }

// set stores the error.
func (r *settableResult) set(err error) { r.Cause = err }

// addressedResult takes its error through a pointer.
type addressedResult struct{ Cause error }

// cleanResult never holds a Do error.
type cleanResult struct{ Note error }

// promotedResult embeds a result by value.
type promotedResult struct{ callResult }

// nestedFieldAssigned returns a struct after it stored the error in a nested struct.
func (c *keyClient) nestedFieldAssigned(ctx context.Context) outerResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o outerResult
	o.Nested.Err = err
	return o // $ Alert
}

// nestedFieldLogged logs a struct after it stored the error two levels down.
func (c *keyClient) nestedFieldLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o outerResult
	o.Deep.Inner.Cause = err
	log.Print(o) // $ Alert
}

// arrayElementReturned returns a struct after it stored the error in an array element.
func (c *keyClient) arrayElementReturned(ctx context.Context) outerResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o outerResult
	o.Causes[0] = err
	return o // $ Alert
}

// promotedFieldReturned returns a struct after it stored the error in a promoted field.
func (c *keyClient) promotedFieldReturned(ctx context.Context) promotedResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o promotedResult
	o.Err = err
	return o // $ Alert
}

// nestedFieldSet returns a struct after a method of a nested struct stored the error.
func (c *keyClient) nestedFieldSet(ctx context.Context) outerResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o outerResult
	o.Set.set(err)
	return o // $ MISSING: Alert
}

// nestedFieldByPointer returns a struct after a pointer to a nested struct stored the error.
func (c *keyClient) nestedFieldByPointer(ctx context.Context) outerResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o outerResult
	p := &o.Ref
	p.Cause = err
	return o // $ MISSING: Alert
}

// nestedPlainError returns a struct with a constant error in a nested struct.
func (c *keyClient) nestedPlainError(ctx context.Context) outerResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o outerResult
	if err != nil {
		o.Clean.Note = errors.New("request failed")
	}
	return o
}

// nestedSiblingLogged logs another field of a struct whose nested struct holds the error.
func (c *keyClient) nestedSiblingLogged(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o outerResult
	o.Nested.Err = err
	log.Print(o.Clean, o.Nested.status)
}

// decodedResult is filled by a decoder; the code changes only its parts.
type decodedResult struct {
	Items  []decodedItem
	ByID   map[string]error
	Next   *decodedNext
	Plain  []decodedPlain
	Status string
}

// decodedItem holds the error in a slice element.
type decodedItem struct{ Failure error }

// decodedNext holds the error behind a pointer.
type decodedNext struct{ Reason error }

// decodedPlain never holds a Do error.
type decodedPlain struct{ Remark error }

// decodedSliceReturned returns a struct after it stored the error in a decoded slice.
func (c *keyClient) decodedSliceReturned(ctx context.Context, data []byte) decodedResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var d decodedResult
	if json.Unmarshal(data, &d) != nil {
		return decodedResult{}
	}
	d.Items[0].Failure = err
	return d // $ Alert
}

// decodedMapReturned returns a struct after it stored the error in a decoded map.
func (c *keyClient) decodedMapReturned(ctx context.Context, data []byte) decodedResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var d decodedResult
	if json.Unmarshal(data, &d) != nil {
		return decodedResult{}
	}
	d.ByID["a"] = err
	return d // $ Alert
}

// decodedPointerReturned returns a struct after it stored the error behind a decoded pointer.
func (c *keyClient) decodedPointerReturned(ctx context.Context, data []byte) decodedResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var d decodedResult
	if json.Unmarshal(data, &d) != nil {
		return decodedResult{}
	}
	d.Next.Reason = err
	return d // $ Alert
}

// decodedPlainError returns a struct with a constant error in a decoded slice.
func (c *keyClient) decodedPlainError(ctx context.Context, data []byte) decodedResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var d decodedResult
	if json.Unmarshal(data, &d) != nil {
		return decodedResult{}
	}
	if err != nil {
		d.Plain[0].Remark = errors.New("request failed")
	}
	return d
}

// decodedSiblingLogged logs another field of a struct whose decoded slice holds the error.
func (c *keyClient) decodedSiblingLogged(ctx context.Context, data []byte) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var d decodedResult
	if json.Unmarshal(data, &d) != nil {
		return
	}
	d.Items[0].Failure = err
	log.Print(d.Status)
}

// errorPrinted prints the Do error to the standard output.
func (c *keyClient) errorPrinted(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	fmt.Println(err) // $ Alert
}

// errorPrintedByVariable prints the Do error through a variable that holds fmt.Println.
func (c *keyClient) errorPrintedByVariable(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	emit := fmt.Println
	emit(err) // $ Alert
}

// rawPathClearedAfterDo empties the Path after the Do call; the error repeats the Path, not the RawPath that differs.
func (c *keyClient) rawPathClearedAfterDo() error {
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1", Path: "/a"}
	u.RawPath = c.apiKey
	_, err := c.http.Do(&http.Request{URL: u})
	u.Path = ""
	return err // $ SPURIOUS: Alert
}

// rawPathSometimesCleared empties the Path on one branch; String ignores a RawPath that differs from the Path.
func (c *keyClient) rawPathSometimesCleared(ctx context.Context, clear bool) error {
	u, err := url.Parse(c.base)
	if err != nil {
		return nil
	}
	if clear {
		u.Path = ""
	}
	u.RawPath = c.apiKey
	return c.sendTo(ctx, u.String()) // $ SPURIOUS: Alert
}

// rawPathMarshaled sends the JSON of a URL, which holds the RawPath without a Path too.
func (c *keyClient) rawPathMarshaled(ctx context.Context) error {
	b, _ := json.Marshal(&url.URL{RawPath: c.apiKey})
	return c.sendTo(ctx, c.base+"?q="+url.QueryEscape(string(b))) // $ Alert
}

// rawPathWidthFormatted formats a URL pointer with its raw fields and a width.
func (c *keyClient) rawPathWidthFormatted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", RawPath: c.apiKey}
	return c.sendTo(ctx, c.base+"?q="+url.QueryEscape(fmt.Sprintf("%#20v", u))) // $ Alert
}

// passwordURLEscaped sends the text of a URL with a password in the query of another one.
func (c *keyClient) passwordURLEscaped(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	q := url.QueryEscape(u.String())
	return c.sendTo(ctx, q) // $ Alert
}

// passwordURLJoined joins the text of a URL with a password to the text of another one.
func (c *keyClient) passwordURLJoined(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, "https://example.com/?next="+u.String()) // $ Alert
}

// passwordURLSet sets the text of a URL with a password as a query value.
func (c *keyClient) passwordURLSet(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	q := url.Values{}
	q.Set("next", u.String())
	return c.sendTo(ctx, "https://example.com/?"+q.Encode()) // $ Alert
}

// passwordURLFormatted formats a URL with a password into the query of another one.
func (c *keyClient) passwordURLFormatted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprintf("%s?next=%s", c.base, u.String())) // $ Alert
}

// passwordURLFormattedAfterText formats a URL with a password after a fixed text.
func (c *keyClient) passwordURLFormattedAfterText(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprintf("https://example.com/?next=%s", u.String())) // $ Alert
}

// passwordURLFirst keeps the URL with the password at the start, where the Do error hides it.
func (c *keyClient) passwordURLFirst(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprintf("%s/status", u.String()+"/v1"))
}

// passwordURLRequestURI sends the path and query of a URL with a password.
func (c *keyClient) passwordURLRequestURI(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, c.base+u.RequestURI())
}

// passwordURLAppended appends the text of a URL with a password to another one.
func (c *keyClient) passwordURLAppended(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	s := "https://example.com/?next="
	s += u.String()
	return c.sendTo(ctx, s) // $ Alert
}

// passwordURLInParentheses joins the text in parentheses.
func (c *keyClient) passwordURLInParentheses(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, "https://example.com/?next="+(u.String())) // $ Alert
}

// passwordURLJoinedList joins a list of texts.
func (c *keyClient) passwordURLJoinedList(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, strings.Join([]string{"https://example.com/?next=", u.String()}, "")) // $ Alert
}

// passwordURLPrinted formats the text as a later operand of fmt.Sprint.
func (c *keyClient) passwordURLPrinted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprint("https://example.com/?next=", u.String())) // $ Alert
}

// passwordURLPointerPrinted formats the URL itself as a later operand.
func (c *keyClient) passwordURLPointerPrinted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprint("https://example.com/?next=", u)) // $ Alert
}

// passwordURLPointerFormatted formats the URL itself as the only operand, after other text.
func (c *keyClient) passwordURLPointerFormatted(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprintf("https://example.com/?next=%s", u)) // $ Alert
}

// passwordURLPointerFirst formats the URL itself as the first operand, so the error hides the password.
func (c *keyClient) passwordURLPointerFirst(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	s := fmt.Sprint(u, "?page=1")
	return c.sendTo(ctx, fmt.Sprintf("%s&size=%d", s, 2))
}

// passwordURLValuesLiteral encodes a url.Values literal that holds the text.
func (c *keyClient) passwordURLValuesLiteral(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	q := url.Values{"next": {u.String()}}
	return c.sendTo(ctx, "https://example.com/?"+q.Encode()) // $ Alert
}

// passwordURLPathJoined joins the text as a path element.
func (c *keyClient) passwordURLPathJoined(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	s, _ := url.JoinPath("https://example.com", u.String())
	return c.sendTo(ctx, s) // $ Alert
}

// passwordURLRawQuery writes the text to the RawQuery of another URL.
func (c *keyClient) passwordURLRawQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	o := &url.URL{Scheme: "https", Host: "example.com"}
	o.RawQuery = u.String()
	return c.sendTo(ctx, o.String()) // $ Alert
}

// passwordURLRawQueryVariable writes the text to the RawQuery through a variable.
func (c *keyClient) passwordURLRawQueryVariable(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	s := u.String()
	o := &url.URL{Scheme: "https", Host: "example.com", RawQuery: s}
	return c.sendTo(ctx, o.String()) // $ Alert
}

// keyURLLiteralText sends the text of a URL literal with the key in its query.
func (c *keyClient) keyURLLiteralText(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.com", RawQuery: c.apiKey}
	return c.sendTo(ctx, u.String()) // $ Alert
}

// passwordURLRequestQuery writes the text to the RawQuery of a request.
func (c *keyClient) passwordURLRequestQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base, http.NoBody)
	req.URL.RawQuery = u.String()
	_, err := c.http.Do(req)
	return err // $ Alert
}

// passwordURLIndexed formats the operands in another order.
func (c *keyClient) passwordURLIndexed(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprintf("%[2]s?next=%[1]s", u.String(), c.base)) // $ Alert
}

// passwordURLCutStart sends the text without its scheme in a path.
func (c *keyClient) passwordURLCutStart(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, u.String()[len("https://"):]) // $ Alert
}

// passwordURLPathAdded adds a path to the URL and sends its text in a query.
func (c *keyClient) passwordURLPathAdded(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, "https://example.com/?next="+u.JoinPath("v1").String()) // $ Alert
}

// passwordURLParsedAgain parses the text again and sends it in a query.
func (c *keyClient) passwordURLParsedAgain(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	p, err := url.Parse(u.String())
	if err != nil {
		return nil
	}
	return c.sendTo(ctx, "https://example.com/?next="+p.String()) // $ Alert
}

// passwordURLBinary sends the binary form of the URL in a query.
func (c *keyClient) passwordURLBinary(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	b, _ := u.MarshalBinary()
	return c.sendTo(ctx, "https://example.com/?next="+string(b)) // $ Alert
}

// passwordURLCopied copies the URL through its pointer and sends the text of the copy in a query.
func (c *keyClient) passwordURLCopied(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	v := *u
	return c.sendTo(ctx, "https://example.com/?next="+v.String()) // $ Alert
}

// passwordURLPointerKept reads the text through a pointer and sends it unchanged.
func (c *keyClient) passwordURLPointerKept(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	s := u.String()
	p := &s
	return c.sendTo(ctx, *p)
}

// passwordURLStartKept keeps the URL with the password at the start through each listed step.
func (c *keyClient) passwordURLStartKept(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	b, _ := u.JoinPath("v1").MarshalBinary()
	s, _ := url.JoinPath(strings.TrimSuffix(string(b), "/"), "items")
	p, err := url.Parse(fmt.Sprint(s, "/"))
	if err != nil {
		return nil
	}
	s = p.String()
	s += "?page=1"
	return c.sendTo(ctx, fmt.Sprintf(s[:len(s)-1]+"%d", 2))
}

// passwordURLBuilt writes the URL with the password to a builder first.
func (c *keyClient) passwordURLBuilt(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	var b strings.Builder
	b.WriteString(u.String())
	b.WriteString("/v1")
	return c.sendTo(ctx, b.String()) // $ SPURIOUS: Alert
}

// passwordURLListFirst joins a list that begins with the URL with the password.
func (c *keyClient) passwordURLListFirst(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, strings.Join([]string{u.String(), "v1"}, "/")) // $ SPURIOUS: Alert
}

// printHook prints to the standard output through a package variable.
var printHook = fmt.Println

// errorPrintedByPackageVariable prints the Do error through a package variable.
func (c *keyClient) errorPrintedByPackageVariable(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	printHook(err) // $ Alert
}

// errorPrintedByCapturedVariable prints the Do error through a captured variable.
func (c *keyClient) errorPrintedByCapturedVariable(ctx context.Context) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	emit := fmt.Println
	func() { emit(err) }() // $ Alert
}

// pointerNilReturned returns a pointer to a struct with the error only when it is nil.
func (c *keyClient) pointerNilReturned(ctx context.Context) *callResult {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	o := &callResult{Err: err}
	if o == nil {
		return o // $ SPURIOUS: Alert
	}
	return nil
}

// closureLoggedBeforeWrite logs a struct in a closure that runs before the error is stored.
func (c *keyClient) closureLoggedBeforeWrite(ctx context.Context) string {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?key="+c.apiKey, http.NoBody)
	_, err := c.http.Do(req)
	var o callResult
	func() { log.Print(o) }() // $ SPURIOUS: Alert
	o.Err = err
	return o.status
}

// hostnameRead sends the Hostname of a URL that holds the key in its query.
func (c *keyClient) hostnameRead(ctx context.Context) error {
	u := c.keyedURL()
	return c.sendTo(ctx, "https://"+u.Hostname()) // $ SPURIOUS: Alert
}

// escapedPathRead sends the EscapedPath of a URL that holds the key in its query.
func (c *keyClient) escapedPathRead(ctx context.Context) error {
	u := c.keyedURL()
	return c.sendTo(ctx, c.base+u.EscapedPath()) // $ SPURIOUS: Alert
}

// passwordURLRepeated formats the text as the first operand and repeats it in the query.
func (c *keyClient) passwordURLRepeated(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, fmt.Sprintf("%s?next=%[1]s", u.String())) // $ Alert
}

// passwordURLWritten formats the URL itself into a builder, after other text.
func (c *keyClient) passwordURLWritten(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	var b strings.Builder
	fmt.Fprintf(&b, "https://example.com/?next=%s", u)
	return c.sendTo(ctx, b.String()) // $ Alert
}

// passwordURLInBytes formats the URL itself into bytes, after other text.
func (c *keyClient) passwordURLInBytes(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, string(fmt.Appendf(nil, "https://example.com/?next=%s", u))) // $ Alert
}

// passwordURLFromHelper writes the text that a helper returns to RawQuery.
func (c *keyClient) passwordURLFromHelper(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	outer := &url.URL{Scheme: "https", Host: "example.com"}
	outer.RawQuery = urlText(u)
	return c.sendTo(ctx, outer.String()) // $ Alert
}

// passwordURLFromElement writes the text in a slice element to RawQuery.
func (c *keyClient) passwordURLFromElement(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	texts := []string{u.String()}
	outer := &url.URL{Scheme: "https", Host: "example.com"}
	outer.RawQuery = texts[0]
	return c.sendTo(ctx, outer.String()) // $ Alert
}

// userPart returns the user part of a URL.
func userPart(name string) *url.Userinfo { return url.User(name) }

// userNameFromHelper sends the key as the user name in a user part that a helper made.
func (c *keyClient) userNameFromHelper(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org"}
	u.User = userPart(c.apiKey)
	return c.sendTo(ctx, u.String()) // $ Alert
}

// printedThroughCopy prints the error with a local copy of a package variable.
func (c *keyClient) printedThroughCopy(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	show := printHook
	show(err) // $ Alert
}

// printedThroughCapturedCopy prints the error with a copy of a captured variable.
func (c *keyClient) printedThroughCapturedCopy(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	show := fmt.Println
	func() {
		again := show
		again(err) // $ Alert
	}()
}

// passwordURLMarshaled sends the JSON form of a URL, which leaves the user part empty.
func (c *keyClient) passwordURLMarshaled(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	b, _ := json.Marshal(u)
	return c.sendTo(ctx, "https://example.com/?next="+url.QueryEscape(string(b)))
}

// passwordURLResolved resolves a URL with a password against another one, which keeps its user part.
func (c *keyClient) passwordURLResolved(ctx context.Context) error {
	base := &url.URL{Scheme: "https", Host: "example.com"}
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, base.ResolveReference(u).String())
}

// printedThroughWrittenCopy prints the error with a captured variable that is set from a copy.
func (c *keyClient) printedThroughWrittenCopy(ctx context.Context) {
	_, err := c.http.Do(c.request(ctx))
	show := fmt.Println
	again := show
	func() { again(err) }() // $ Alert
}

// userNameFixed sends a fixed user name from the same helper.
func (c *keyClient) userNameFixed(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: userPart("me")}
	return c.sendTo(ctx, u.String())
}

// userNameOtherParts sends only parts of a URL that leave its user name out.
func (c *keyClient) userNameOtherParts(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.User(c.apiKey)}
	return c.sendTo(ctx, u.Scheme+"://"+u.Host)
}

// passwordPart returns the user part of a URL with a password.
func passwordPart(password string) *url.Userinfo { return url.UserPassword("user", password) }

// passwordFromHelper sends the key as the password in a user part that a helper made.
func (c *keyClient) passwordFromHelper(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: passwordPart(c.apiKey)}
	return c.sendTo(ctx, u.String())
}

// passwordFromHelperInQuery puts the text of a URL with such a password into the query.
func (c *keyClient) passwordFromHelperInQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: passwordPart(c.apiKey)}
	return c.sendTo(ctx, "https://example.com/?next="+u.String()) // $ Alert
}

// userinfo returns the user part with the key as the password.
func (c *keyClient) userinfo() *url.Userinfo { return url.UserPassword("user", c.apiKey) }

// passwordFromMethodInQuery puts a URL whose password a method reads from the client into the query.
func (c *keyClient) passwordFromMethodInQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: c.userinfo()}
	return c.sendTo(ctx, "https://example.com/?next="+u.String()) // $ Alert
}

// userNameBesidePassword sends only the user name that stands beside the key.
func (c *keyClient) userNameBesidePassword(ctx context.Context) error {
	return c.sendTo(ctx, "https://example.com/?user="+url.UserPassword("user", c.apiKey).Username())
}

// passwordURLResolvedInQuery puts such a resolved URL into the query.
func (c *keyClient) passwordURLResolvedInQuery(ctx context.Context) error {
	base := &url.URL{Scheme: "https", Host: "example.com"}
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	return c.sendTo(ctx, "https://example.com/?next="+base.ResolveReference(u).String()) // $ Alert
}

// passwordURLParsedByBase parses the text of a URL with a password with the method of another one.
func (c *keyClient) passwordURLParsedByBase(ctx context.Context) error {
	base := &url.URL{Scheme: "https", Host: "example.com"}
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	v, _ := base.Parse(u.String())
	return c.sendTo(ctx, v.String())
}

// passwordURLParsedByBaseInQuery puts such a parsed URL into the query.
func (c *keyClient) passwordURLParsedByBaseInQuery(ctx context.Context) error {
	base := &url.URL{Scheme: "https", Host: "example.com"}
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	v, _ := base.Parse(u.String())
	return c.sendTo(ctx, "https://example.com/?next="+v.String()) // $ Alert
}

// embeddedURL gets the method String from the URL in it.
type embeddedURL struct{ *url.URL }

// embeddedURLStringer sends a URL with the key through a struct in an interface.
func (c *keyClient) embeddedURLStringer(ctx context.Context) error {
	var s fmt.Stringer = embeddedURL{&url.URL{Scheme: "https", Host: "example.org", RawQuery: "key=" + c.apiKey}}
	return c.sendTo(ctx, s.String()) // $ MISSING: Alert
}

// fullReferenceInQuery resolves a full URL, which takes nothing from the base with the password.
func (c *keyClient) fullReferenceInQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	v := u.ResolveReference(&url.URL{Scheme: "https", Host: "example.net"})
	return c.sendTo(ctx, "https://example.com/?next="+v.String())
}

// fullTextInQuery does the same with the text of a full URL.
func (c *keyClient) fullTextInQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	v, _ := u.Parse("https://example.net/items")
	return c.sendTo(ctx, "https://example.com/?next="+v.String())
}

// pathReferenceInQuery resolves a path, which keeps the password of the base.
func (c *keyClient) pathReferenceInQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	v := u.ResolveReference(&url.URL{Path: "/items"})
	return c.sendTo(ctx, "https://example.com/?next="+v.String()) // $ Alert
}

// pathTextInQuery does the same with the text of a path.
func (c *keyClient) pathTextInQuery(ctx context.Context) error {
	u := &url.URL{Scheme: "https", Host: "example.org", User: url.UserPassword("user", c.apiKey)}
	v, _ := u.Parse("/items")
	return c.sendTo(ctx, "https://example.com/?next="+v.String()) // $ Alert
}
