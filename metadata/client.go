package metadata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const (
	// DefaultTimeout is the default HTTP request timeout used by all providers.
	DefaultTimeout = 30 * time.Second
	// DefaultUserAgent is the default User-Agent header for all providers.
	DefaultUserAgent = "goenvoy/0.0.1"
	// DefaultMaxResponseBytes is the default response body limit of 32 MiB.
	DefaultMaxResponseBytes int64 = 32 << 20
)

// ErrResponseTooLarge indicates that a response body exceeds the configured limit.
var ErrResponseTooLarge = errors.New("response too large")

// AuthFunc is called before each HTTP request to apply provider-specific
// authentication (e.g. setting headers or query parameters).
type AuthFunc func(req *http.Request)

// Option configures a [BaseClient].
type Option func(*BaseClient)

// WithHTTPClient sets a custom [http.Client].
func WithHTTPClient(c *http.Client) Option {
	return func(b *BaseClient) { b.httpClient = c }
}

// WithTimeout overrides the default HTTP request timeout.
func WithTimeout(d time.Duration) Option {
	return func(b *BaseClient) { b.httpClient.Timeout = d }
}

// WithUserAgent sets the User-Agent header for all requests.
func WithUserAgent(ua string) Option {
	return func(b *BaseClient) { b.userAgent = ua }
}

// WithBaseURL overrides the provider's default API base URL.
func WithBaseURL(u string) Option {
	return func(b *BaseClient) { b.baseURL = u }
}

// WithMaxResponseBytes sets the response body limit; nonpositive values keep the default.
func WithMaxResponseBytes(n int64) Option {
	return func(b *BaseClient) {
		if n > 0 {
			b.maxResponseBytes = n
		}
	}
}

// BaseClient is a shared low-level HTTP client for metadata providers.
// Providers embed BaseClient and use its methods to avoid duplicating
// HTTP plumbing. The [AuthFunc] hook is called on every request to
// apply provider-specific authentication.
type BaseClient struct {
	httpClient       *http.Client
	baseURL          string
	userAgent        string
	pkgName          string
	authFunc         AuthFunc
	maxResponseBytes int64
}

// NewBaseClient creates a [BaseClient] with the given default base URL and
// package name (used for error prefixes). Apply shared [Option] values to
// configure HTTP client, timeout, user agent, or base URL.
func NewBaseClient(defaultBaseURL, pkgName string, opts ...Option) *BaseClient {
	c := &BaseClient{
		httpClient:       &http.Client{Timeout: DefaultTimeout, Transport: sharedTransport},
		baseURL:          defaultBaseURL,
		userAgent:        DefaultUserAgent,
		pkgName:          pkgName,
		maxResponseBytes: DefaultMaxResponseBytes,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// SetAuth configures the authentication callback applied to every request.
func (c *BaseClient) SetAuth(fn AuthFunc) { c.authFunc = fn }

// BaseURL returns the configured base URL.
func (c *BaseClient) BaseURL() string { return c.baseURL }

// HTTPClient returns the underlying [http.Client].
func (c *BaseClient) HTTPClient() *http.Client { return c.httpClient }

// UserAgent returns the configured User-Agent string.
func (c *BaseClient) UserAgent() string { return c.userAgent }

// DoRaw executes an HTTP request to baseURL+path and returns the raw response
// body and status code. Auth, User-Agent, and Accept headers are applied
// automatically. Use this for providers that need custom error handling while
// still benefiting from shared HTTP plumbing.
func (c *BaseClient) DoRaw(ctx context.Context, method, path string, body io.Reader) (data []byte, statusCode int, err error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return nil, 0, fmt.Errorf("%s: create request: invalid request URL", c.pkgName)
		}
		return nil, 0, fmt.Errorf("%s: create request: %w", c.pkgName, err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.authFunc != nil {
		c.authFunc(req)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %s: %w", c.pkgName, method, transportCause(err))
	}
	defer resp.Body.Close()

	respBody, err := c.readResponse(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

// DoRawURL is like [DoRaw] but accepts a fully-constructed URL instead of
// a path relative to baseURL. Use for providers with query-param auth or
// custom URL schemes.
func (c *BaseClient) DoRawURL(ctx context.Context, method, rawURL string, body io.Reader) (data []byte, statusCode int, err error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return nil, 0, fmt.Errorf("%s: create request: invalid request URL", c.pkgName)
		}
		return nil, 0, fmt.Errorf("%s: create request: %w", c.pkgName, err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.authFunc != nil {
		c.authFunc(req)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %s: %w", c.pkgName, method, transportCause(err))
	}
	defer resp.Body.Close()

	respBody, err := c.readResponse(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

// Get performs a GET request to baseURL+path, checks for a non-2xx status,
// and decodes the JSON response into dst.
func (c *BaseClient) Get(ctx context.Context, path string, dst any) error {
	return c.DoJSON(ctx, http.MethodGet, path, nil, dst)
}

// newRequest prepares an authorized HTTP request with an optional JSON payload.
func (c *BaseClient) newRequest(ctx context.Context, method, targetURL string, payload any) (*http.Request, error) {
	var bodyReader io.Reader = http.NoBody
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("%s: marshal body: %w", c.pkgName, err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return nil, fmt.Errorf("%s: create request: invalid request URL", c.pkgName)
		}
		return nil, fmt.Errorf("%s: create request: %w", c.pkgName, err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.authFunc != nil {
		c.authFunc(req)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json;charset=utf-8")
	}
	return req, nil
}

// decodeResponse verifies HTTP status and unmarshals JSON response data.
func (c *BaseClient) decodeResponse(statusCode int, body []byte, dst any) error {
	if statusCode < 200 || statusCode >= 300 {
		return &APIError{
			StatusCode: statusCode,
			RawBody:    string(body),
			pkgName:    c.pkgName,
		}
	}

	if dst != nil && len(body) > 0 {
		if err := json.Unmarshal(body, dst); err != nil {
			return fmt.Errorf("%s: decode response: %w", c.pkgName, decodeCause(err))
		}
	}
	return nil
}

// DoJSON performs an HTTP request with an optional JSON payload. On success
// (2xx), it decodes the response into dst. On failure, it returns an [*APIError].
func (c *BaseClient) DoJSON(ctx context.Context, method, path string, payload, dst any) error {
	req, err := c.newRequest(ctx, method, c.baseURL+path, payload)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %s: %w", c.pkgName, method, transportCause(err))
	}
	defer resp.Body.Close()

	body, err := c.readResponse(resp.Body)
	if err != nil {
		return err
	}

	return c.decodeResponse(resp.StatusCode, body, dst)
}

// readResponse bounds the response and classifies read failures for all request paths.
func (c *BaseClient) readResponse(body io.Reader) ([]byte, error) {
	readLimit := c.maxResponseBytes
	if readLimit < math.MaxInt64 {
		readLimit++
	}
	data, err := io.ReadAll(io.LimitReader(body, readLimit))
	if int64(len(data)) > c.maxResponseBytes {
		return nil, fmt.Errorf("%s: read response: %w (limit %d bytes)", c.pkgName, ErrResponseTooLarge, c.maxResponseBytes)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: read response: %w", c.pkgName, transportCause(err))
	}
	return data, nil
}

// APIError is returned when a metadata provider API responds with a non-2xx
// HTTP status code.
type APIError struct {
	// StatusCode is the HTTP response status code.
	StatusCode int `json:"-"`
	// RawBody holds the raw response body.
	RawBody string `json:"-"`
	// pkgName is the provider package name for error formatting.
	pkgName string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.RawBody != "" {
		body := e.RawBody
		if len(body) > 512 {
			end := 512
			for end > 0 && !utf8.RuneStart(body[end]) {
				end--
			}
			body = body[:end] + "... (truncated)"
		}
		return e.pkgName + ": HTTP " + strconv.Itoa(e.StatusCode) + ": " + body
	}
	return e.pkgName + ": HTTP " + strconv.Itoa(e.StatusCode)
}

// withheldError replaces a foreign error with a fixed class and independently printable causes.
type withheldError struct {
	class              string
	causes             []error
	match              func(error) bool
	timeout, temporary bool
}

// Error returns the failure class.
func (e *withheldError) Error() string { return e.class }

// Timeout reports the selected network or timeout-only answer, using trusted flags after truncation.
func (e *withheldError) Timeout() bool { return e.timeout }

// Temporary reports the first network answer or the trusted temporary flag after truncation.
func (e *withheldError) Temporary() bool { return e.temporary }

// Is consults the private snapshot without exposing its nodes to formatting, As or Unwrap.
func (e *withheldError) Is(target error) (match bool) {
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: a foreign Is method can panic on the caller's target.
			match = false
		}
	}()
	return e.match != nil && e.match(target)
}

// Unwrap exposes a single cause directly and joins independent causes in fixed order.
func (e *withheldError) Unwrap() error {
	switch len(e.causes) {
	case 0:
		return nil
	case 1:
		return e.causes[0]
	default:
		return errors.Join(e.causes...)
	}
}

// transportCause classifies a request or response failure without formatting it.
func transportCause(err error) *withheldError {
	var failure withheldError
	failure.classify(err)
	return &failure
}

// decodeCause strips syntax messages and value literals from direct JSON errors.
func decodeCause(err error) error {
	failure := transportCause(err)
	switch orig := err.(type) { //nolint:errorlint // Why: custom As methods and wrapped errors cannot supply decoder fields.
	case *json.SyntaxError:
		if orig != nil {
			failure.causes = append(failure.causes, &json.SyntaxError{Offset: orig.Offset})
		}
	case *json.UnmarshalTypeError:
		if orig == nil || orig.Type == nil {
			return failure
		}
		kind, _, _ := strings.Cut(orig.Value, " ")
		switch kind {
		case "bool", "number", "string", "array", "object", "null":
			failure.causes = append(failure.causes, &json.UnmarshalTypeError{
				Value: kind, Type: orig.Type, Offset: orig.Offset, Struct: orig.Struct,
			})
		}
	}
	return failure
}

// classify discards partial flags and public causes on panic but retains visited identities.
func (e *withheldError) classify(err error) {
	var walk transportWalk
	e.match = walk.matches
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: foreign methods can panic (principles rule 1).
			*e = withheldError{class: "connection failed", match: e.match}
		}
	}()

	walk.visit(err)
	e.timeout, e.temporary = walk.networkAnswers()
	// Why: sequential Unwrap callers expect cancellation before EOF when both are present.
	if walk.matches(context.Canceled) {
		e.causes = append(e.causes, context.Canceled)
	}
	if walk.matches(io.EOF) {
		e.causes = append(e.causes, io.EOF)
	}
	connection := e.networkCauses(&walk)
	e.class = walk.transportClass(e.causes, e.timeout, connection)
}

// transportLimit bounds each walk of foreign errors.
const transportLimit = 64

// transportWalk records visited nodes in depth-first order and trusted flags on truncation.
type transportWalk struct {
	nodes                        []error
	depths                       []int
	complete, timeout, temporary bool
}

// networkAnswers prefers a full network error over a timeout-only match on a complete walk.
func (w *transportWalk) networkAnswers() (bool, bool) {
	if !w.complete {
		return w.timeout, w.temporary
	}
	var network net.Error
	if w.as(&network) && network != nil {
		if nilDelegate(network) {
			return false, false
		}
		var temporary interface{ Temporary() bool } = network
		return network.Timeout(), temporary.Temporary()
	}
	var timeout interface{ Timeout() bool }
	return w.as(&timeout) && timeout != nil && !nilDelegate(timeout) && timeout.Timeout(), false
}

// keepLeafFlags collects only standard flags after an incomplete walk.
func (w *transportWalk) keepLeafFlags(err error) {
	switch node := err.(type) { //nolint:errorlint // Why: inspect only this visited node without invoking foreign methods.
	case syscall.Errno:
		w.keepFlags(node.Timeout(), node.Temporary())
	case *net.DNSError:
		if node != nil {
			w.keepFlags(node.IsTimeout, node.IsTemporary || node.IsTimeout)
		}
	default:
		if sameError(err, os.ErrDeadlineExceeded) || sameError(err, context.DeadlineExceeded) {
			w.timeout, w.temporary = true, true
		}
	}
}

// keepFlags accumulates independent answers from visited standard library leaves.
func (w *transportWalk) keepFlags(timeout, temporary bool) {
	w.timeout = w.timeout || timeout
	w.temporary = w.temporary || temporary
}

var transportErrnos = [...]error{syscall.ECONNREFUSED, syscall.ECONNRESET, syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ETIMEDOUT}

// networkCauses adds fixed errno values and fresh typed errors, reporting a connection failure.
func (e *withheldError) networkCauses(walk *transportWalk) bool {
	before := len(e.causes)
	for _, errno := range transportErrnos {
		if walk.matches(errno) {
			e.causes = append(e.causes, errno)
		}
	}
	var call, rebuilt *os.SyscallError
	if walk.as(&call) && call != nil {
		rebuilt = call
		if walk.complete {
			rebuilt = &os.SyscallError{Syscall: "connect", Err: fixedCause(call.Err, boundedTransport(call.Err), walk)}
		}
		e.causes = append(e.causes, rebuilt)
	}
	var op *net.OpError
	if walk.as(&op) && op != nil {
		if walk.complete {
			op = &net.OpError{Op: "dial", Net: "tcp", Err: dialCause(op.Err, call, rebuilt, walk)}
		}
		e.causes = append(e.causes, op)
	}
	var dns *net.DNSError
	if walk.as(&dns) && dns != nil {
		e.causes = append(e.causes, &net.DNSError{Err: "lookup failed", IsNotFound: dns.IsNotFound, IsTimeout: dns.IsTimeout, IsTemporary: dns.IsTemporary})
	}
	return len(e.causes) > before
}

// dialCause nests a syscall only when it belongs to this dial.
func dialCause(err error, call, rebuilt *os.SyscallError, original *transportWalk) error {
	walk := boundedTransport(err)
	var nested *os.SyscallError
	if !walk.as(&nested) || nested == nil {
		return fixedCause(err, walk, original)
	}
	var timeout bool
	if walk.complete {
		timeout = immediateTimeout(err)
	} else {
		// Why: the cut syscall contains only its own observed branch.
		timeout = nested.Timeout()
	}
	if nested != call || rebuilt == nil {
		// Why: sibling errnos in the dial do not belong to this syscall.
		rebuilt = &os.SyscallError{Syscall: "connect", Err: fixedCause(nested.Err, boundedTransport(nested.Err), original)}
	}
	return preserveTimeout(rebuilt, timeout)
}

// fixedCause keeps a trusted value and the original cause's timeout answer.
func fixedCause(err error, walk transportWalk, original *transportWalk) error {
	timeout := walk.causeTimeout(err)
	for _, errno := range transportErrnos {
		if walk.matches(errno) {
			return supportedCause(errno, timeout, original)
		}
	}
	if walk.matches(os.ErrDeadlineExceeded) {
		return supportedCause(os.ErrDeadlineExceeded, timeout, original)
	}
	return withheldTimeout(timeout)
}

// causeTimeout reads the immediate cause only if its bounded walk completed.
func (w *transportWalk) causeTimeout(err error) bool {
	if !w.complete {
		return w.timeout
	}
	return immediateTimeout(err)
}

// immediateTimeout checks the same timeout method used by dial and syscall errors.
func immediateTimeout(err error) bool {
	timeout, ok := err.(interface{ Timeout() bool })
	return ok && !nilDelegate(timeout) && timeout.Timeout()
}

// preserveTimeout wraps a safe cause when its timeout differs from the original.
func preserveTimeout(cause error, timeout bool) error {
	if immediateTimeout(cause) == timeout {
		return cause
	}
	return withheldCause{withheldTimeout: withheldTimeout(timeout), cause: cause}
}

// withheldCause carries a timeout override and exposes only a safe cause.
type withheldCause struct {
	withheldTimeout
	cause error
}

// Unwrap exposes the safe cause for errors.Is and errors.As.
func (e withheldCause) Unwrap() error { return e.cause }

// supportedCause keeps the timeout without adding a match outside the original walk.
func supportedCause(candidate error, timeout bool, original *transportWalk) error {
	if original.matches(candidate) {
		return preserveTimeout(candidate, timeout)
	}
	return withheldTimeout(timeout)
}

// withheldTimeout carries no foreign data beyond the timeout flag.
type withheldTimeout bool

// Error supplies fixed text for the enclosing network error.
func (withheldTimeout) Error() string { return "connection failed" }

// Timeout reports the original cause's timeout flag.
func (e withheldTimeout) Timeout() bool { return bool(e) }

// dnsTimeout reports a visited DNS timeout independently of the first network answer.
func dnsTimeout(node error) bool {
	dns, ok := node.(*net.DNSError) //nolint:errorlint // Why: inspect only this visited node without another traversal.
	return ok && dns != nil && dns.IsTimeout
}

// transportClass gives any visited DNS timeout priority over connection failures.
func (w *transportWalk) transportClass(causes []error, timeout, connection bool) string {
	switch {
	case slices.Contains(causes, context.Canceled):
		return "canceled"
	case w.matches(context.DeadlineExceeded), w.matches(os.ErrDeadlineExceeded):
		return "deadline"
	case timeout, slices.Contains(causes, error(syscall.ETIMEDOUT)), slices.ContainsFunc(w.nodes, dnsTimeout):
		return "timeout"
	case connection:
		return "connection failed"
	default:
		return "protocol error"
	}
}

// matches checks every identity and errno alias before consulting foreign methods.
func (w *transportWalk) matches(target error) bool {
	for _, node := range w.nodes {
		if sameError(node, target) {
			return true
		}
		if errno, ok := node.(syscall.Errno); ok && errno.Is(target) { //nolint:errorlint // Why: only a visited errno can safely match after truncation.
			return true
		}
	}
	if !w.complete {
		return false
	}
	for _, node := range w.nodes {
		if m, ok := node.(interface{ Is(error) bool }); ok && !nilTransportNode(node) && m.Is(target) {
			return true
		}
	}
	return false
}

// sameError compares one node and treats uncomparable values as unequal.
func sameError(node, target error) (equal bool) {
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: foreign errors can contain slices or other uncomparable fields.
			equal = false
		}
	}()
	return node == target //nolint:errorlint // Why: errors.Is would traverse the original children again.
}

// as checks each node directly before allowing custom matches on a complete walk.
func (w *transportWalk) as(target any) bool {
	for i, node := range w.nodes {
		if nilTransportNode(node) {
			continue
		}
		if w.assignNode(i, target) || w.complete && customAs(node, target) {
			return true
		}
	}
	return false
}

// assignNode cuts links from dial and syscall errors that would restart an incomplete walk.
func (w *transportWalk) assignNode(i int, target any) bool {
	node := w.nodes[i]
	var ok bool
	switch p := target.(type) {
	case *net.Error:
		*p, ok = node.(net.Error) //nolint:errorlint // Why: match only this wrapper.
	case *interface{ Timeout() bool }:
		*p, ok = node.(interface{ Timeout() bool })
	case **net.DNSError:
		*p, ok = node.(*net.DNSError) //nolint:errorlint // Why: match only this wrapper.
	case **net.OpError:
		*p, ok = node.(*net.OpError) //nolint:errorlint // Why: match only this wrapper.
		if ok && !w.complete {
			branch := w.descendants(i)
			*p = &net.OpError{Op: "dial", Net: "tcp", Err: branch.cutDial(w)}
		}
	case **os.SyscallError:
		*p, ok = node.(*os.SyscallError) //nolint:errorlint // Why: match only this wrapper.
		if ok && !w.complete {
			*p = w.cutSyscall(i, w)
		}
	}
	return ok
}

// descendants selects only nodes observed below this occurrence of a wrapper.
func (w *transportWalk) descendants(i int) transportWalk {
	end := i + 1
	for end < len(w.depths) && w.depths[end] > w.depths[i] {
		end++
	}
	branch := transportWalk{nodes: w.nodes[i+1 : end], depths: w.depths[i+1 : end]}
	for _, node := range branch.nodes {
		branch.keepLeafFlags(node)
	}
	return branch
}

// cutSyscall rebuilds a syscall from its observed subtree without reopening the walk.
func (w *transportWalk) cutSyscall(i int, original *transportWalk) *os.SyscallError {
	return &os.SyscallError{Syscall: "connect", Err: fixedCause(nil, w.descendants(i), original)}
}

// cutDial preserves the first observed nested syscall in the dial's cause.
func (w *transportWalk) cutDial(original *transportWalk) error {
	for i, node := range w.nodes {
		if call, ok := node.(*os.SyscallError); ok && call != nil { //nolint:errorlint // Why: inspect only this visited node.
			return w.cutSyscall(i, original)
		}
	}
	return fixedCause(nil, *w, original)
}

// customAs checks the independent chain a foreign As may supply outside the original walk.
func customAs(node error, target any) bool {
	m, custom := node.(interface{ As(any) bool })
	if !custom || !m.As(target) {
		return false
	}
	checkSupplied(target)
	return true
}

// checkSupplied cuts delegation through a match whose own traversal did not finish.
func checkSupplied(target any) {
	switch p := target.(type) {
	case *net.Error:
		if flags := incompleteAnswers(*p); flags != nil {
			*p = flags
		}
	case *interface{ Timeout() bool }:
		if flags := incompleteAnswers(*p); flags != nil {
			*p = flags
		}
	case **net.OpError:
		if op := *p; op != nil {
			// Why: the extracted dial's cause has a budget independent of the request.
			if branch := boundedTransport(op.Err); !branch.complete {
				*p = &net.OpError{Op: "dial", Net: "tcp", Err: branch.cutDial(&branch)}
			}
		}
	case **os.SyscallError:
		if walk := boundedTransport(*p); !walk.complete {
			walk.assignNode(0, p)
		}
	}
}

// incompleteAnswers replaces a supplied cycle or overlong chain with its trusted flags.
func incompleteAnswers(value interface{ Timeout() bool }) *withheldError {
	walk := boundedTransport(value)
	if walk.complete && !nilDelegate(value) {
		return nil
	}
	return &withheldError{class: "connection failed", timeout: walk.timeout, temporary: walk.temporary}
}

// visit records each identity before Unwrap and bounds both visits and pending children.
func (w *transportWalk) visit(current any) {
	w.nodes = make([]error, 0, transportLimit)
	w.depths = make([]int, 0, transportLimit)
	type pendingNode struct {
		err   error
		depth int
	}
	var pending []pendingNode
	depth := 0
	for steps := range transportLimit {
		// Why: a supplied timeout-only value can promote Unwrap without implementing error.
		if node, ok := current.(error); ok {
			w.nodes = append(w.nodes, node)
			w.depths = append(w.depths, depth)
		}
		if children := transportChildren(current); len(children) > 0 {
			// Why: one extra pending element records truncation without copying a wide join.
			remaining := transportLimit - steps
			count := min(len(children), remaining)
			pending = pending[max(0, len(pending)-(remaining-count)):]
			for i := count - 1; i >= 0; i-- {
				pending = append(pending, pendingNode{children[i], depth + 1})
			}
		}
		if len(pending) == 0 {
			w.complete = true
			return
		}
		next := pending[len(pending)-1]
		current, depth = next.err, next.depth
		pending = pending[:len(pending)-1]
	}
	for _, node := range w.nodes {
		w.keepLeafFlags(node)
	}
}

// transportChildren unwraps a single node without consulting its other methods.
func transportChildren(current any) []error {
	if nilTransportNode(current) {
		return nil
	}
	switch cause := current.(type) {
	case interface{ Unwrap() error }:
		if child := cause.Unwrap(); child != nil {
			return []error{child}
		}
	case interface{ Unwrap() []error }:
		return cause.Unwrap()
	}
	return nil
}

// nilTransportNode tests nilness without invoking promoted methods.
func nilTransportNode(value any) bool {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// nilDelegate detects typed nils reached by standard Timeout and Temporary methods.
func nilDelegate(value any) bool {
	for range transportLimit {
		if nilTransportNode(value) {
			return value != nil
		}
		switch node := value.(type) { //nolint:errorlint // Why: follow only standard delegation, without calling methods.
		case *url.Error:
			value = node.Err
		case *net.OpError:
			value = node.Err
		case *os.SyscallError:
			value = node.Err
		default:
			return false
		}
	}
	return false
}

// boundedTransport visits a separate cause supplied by a network error or custom As.
func boundedTransport(value any) transportWalk {
	var walk transportWalk
	walk.visit(value)
	return walk
}
