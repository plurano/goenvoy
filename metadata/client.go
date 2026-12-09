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
		return nil, 0, fmt.Errorf("%s: %s %s: %w", c.pkgName, method, requestPath(path), transportCause(err))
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
			return fmt.Errorf("%s: decode response: %w", c.pkgName, err)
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
		return fmt.Errorf("%s: %s %s: %w", c.pkgName, method, requestPath(path), transportCause(err))
	}
	defer resp.Body.Close()

	body, err := c.readResponse(resp.Body)
	if err != nil {
		return err
	}

	return c.decodeResponse(resp.StatusCode, body, dst)
}

// Why: bound response allocation and preserve one error contract for all request paths.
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
		return nil, fmt.Errorf("%s: read response: %w", c.pkgName, err)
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

// withheldError replaces a request failure cause whose text may repeat the request URL; it keeps only whether that cause was a timeout.
type withheldError struct{ timeout bool }

// Error reports that the cause was withheld.
func (withheldError) Error() string {
	return "transport failed; cause withheld because it may repeat the request URL"
}

// Timeout reports whether the withheld cause was a timeout.
func (e withheldError) Timeout() bool { return e.timeout }

// Temporary reports the same as Timeout, as net/http timeout errors do.
func (e withheldError) Temporary() bool { return e.timeout }

// transportCause returns the cause of a failed request, rebuilt from parts that cannot repeat the request URL, with the timeout answer and the context and EOF matches of the original cause.
// Why: url.Error repeats the request URL, whose query may hold an API key; a redirect or a custom transport can put it into other causes too, such as a malformed Location, the host of a failed lookup or any text field of a network error.
func transportCause(err error) error {
	tree := causeTree(err)
	for i, node := range tree {
		if _, ok := node.err.(*url.Error); ok { //nolint:errorlint // Why: causeTree lists each cause; errors.As would read past a typed nil.
			original := below(tree, i)
			return classified(rebuiltCause(original), timeoutAnswer(tree, i), original)
		}
	}
	return err
}

// maxCauses bounds the causes read from one transport error.
const maxCauses = 64

// causeNode is one cause of a transport error, its depth below that error and whether no typed nil cause sits below it.
type causeNode struct {
	err   error
	depth int
	clean bool
}

// causeTree returns err and its causes in the order errors.As reads them, at most maxCauses causes in at most 2*maxCauses visits, without typed nil causes; a cause with a typed nil or an unread cause below it is not clean.
// Why: a custom transport can return a typed nil error whose methods panic when read, even inside errors.As and errors.Is, and recover is allowed only in round trippers and JSON decoders.
func causeTree(err error) []causeNode {
	type pending struct {
		err    error
		parent int
		depth  int
	}
	tree := make([]causeNode, 0, 8)
	parents := make([]int, 0, 8)
	stack := []pending{{err: err, parent: -1}}
	for visits := 0; len(stack) > 0 && len(tree) < maxCauses && visits < 2*maxCauses; visits++ {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if top.err == nil {
			continue
		}
		if typedNil(top.err) {
			markUnclean(tree, parents, top.parent)
			continue
		}
		parents = append(parents, top.parent)
		tree = append(tree, causeNode{err: top.err, depth: top.depth, clean: true})
		causes := directCauses(top.err)
		for k := min(len(causes), maxCauses) - 1; k >= 0; k-- {
			stack = append(stack, pending{err: causes[k], parent: len(tree) - 1, depth: top.depth + 1})
		}
	}
	for _, left := range stack {
		if left.err != nil {
			// Why: a cause left unread can be a typed nil, so the causes above it are not known to be clean; finished branches keep theirs.
			markUnclean(tree, parents, left.parent)
		}
	}
	return tree
}

// typedNil reports whether err holds a nil pointer, map, slice, channel or function.
func typedNil(err error) bool {
	v := reflect.ValueOf(err)
	k := v.Kind()
	return (k == reflect.Pointer || k == reflect.Map || k == reflect.Slice || k == reflect.Chan || k == reflect.Func || k == reflect.UnsafePointer) && v.IsNil()
}

// markUnclean marks tree[i] and every cause above it as not clean; it stops at a cause already marked, whose causes above are marked too.
func markUnclean(tree []causeNode, parents []int, i int) {
	for steps := 0; i >= 0 && tree[i].clean && steps < maxCauses; steps++ {
		tree[i].clean = false
		i = parents[i]
	}
}

// directCauses returns the causes err unwraps to, as errors.As reads them.
func directCauses(err error) []error {
	switch e := err.(type) { //nolint:errorlint // Why: reads one cause; causeTree walks the rest.
	case interface{ Unwrap() error }:
		return []error{e.Unwrap()}
	case interface{ Unwrap() []error }:
		return e.Unwrap()
	default:
		return nil
	}
}

// below returns the causes under tree[i].
func below(tree []causeNode, i int) []causeNode {
	for end := i + 1; end < len(tree); end++ {
		if tree[end].depth <= tree[i].depth {
			return tree[i+1 : end]
		}
	}
	return tree[i+1:]
}

// timeoutAnswer returns what the Timeout method of tree[i] returns: url, dial and syscall errors pass the question to their cause, a DNS error answers from its field and any other cause is asked only when clean.
func timeoutAnswer(tree []causeNode, i int) bool {
	for range maxCauses {
		switch e := tree[i].err.(type) { //nolint:errorlint // Why: reads one cause; causeTree walks the rest.
		case *url.Error, *net.OpError, *os.SyscallError:
			if i+1 == len(tree) || tree[i+1].depth != tree[i].depth+1 {
				return false
			}
			i++
		case *net.DNSError:
			return e.IsTimeout
		case interface{ Timeout() bool }:
			return tree[i].clean && e.Timeout()
		default:
			return false
		}
	}
	return false
}

// treeTimeout returns the timeout answer of the first cause in tree with a Timeout method, as errors.As finds it, or false.
func treeTimeout(tree []causeNode) bool {
	for i, node := range tree {
		if _, ok := node.err.(interface{ Timeout() bool }); ok {
			return timeoutAnswer(tree, i)
		}
	}
	return false
}

// treeMatches reports whether a cause in tree is target or, when clean, says through its Is method that it is.
func treeMatches(tree []causeNode, target error) bool {
	for _, node := range tree {
		if node.err == target { //nolint:errorlint // Why: causeTree lists each cause; errors.Is would read past a typed nil.
			return true
		}
		if is, ok := node.err.(interface{ Is(error) bool }); ok && node.clean && is.Is(target) {
			return true
		}
	}
	return false
}

// rebuiltCause returns the causes in tree rebuilt from parts that cannot repeat the request URL.
func rebuiltCause(tree []causeNode) error {
	for i, node := range tree {
		if opErr, ok := node.err.(*net.OpError); ok { //nolint:errorlint // Why: causeTree lists each cause; errors.As would read past a typed nil.
			op := knownWord(opErr.Op, "dial", "read", "write", "close", "proxyconnect", "local error", "remote error")
			network := knownWord(opErr.Net, "tcp", "tcp4", "tcp6", "udp", "udp4", "udp6", "ip", "ip4", "ip6", "unix")
			sub := below(tree, i)
			// Why: errors.As hands callers this dial error, so its cause keeps the original's timeout answer.
			return &net.OpError{Op: op, Net: network, Source: portAddr(opErr.Source), Addr: portAddr(opErr.Addr), Err: levelCause(netCause(sub), timeoutAnswer(tree, i), sub)}
		}
	}
	return netCause(tree)
}

// classified returns cause, or a transportError around it when the original causes gave another timeout answer, through a Timeout method or through net.Error, or matched a keptSentinels entry that cause does not.
func classified(cause error, timeout bool, original []causeNode) error {
	missing := make([]error, 0, 5)
	for _, known := range keptSentinels() {
		if treeMatches(original, known) && !errors.Is(cause, known) {
			missing = append(missing, known)
		}
	}
	if timeout == timeoutOf(cause) && timeout == netTimeoutOf(cause) && len(missing) == 0 {
		return cause
	}
	return &transportError{cause: cause, timeout: timeout, sentinels: missing}
}

// levelCause returns cause, classified, for the Err field of a rebuilt dial or syscall error whose original answered timeout, wrapped once more when the rebuilt error, which reads only its immediate cause, would answer otherwise.
func levelCause(cause error, timeout bool, original []causeNode) error {
	kept := classified(cause, timeout, original)
	immediate := false
	if t, ok := kept.(interface{ Timeout() bool }); ok {
		immediate = t.Timeout()
	}
	if immediate == timeout {
		return kept
	}
	return &transportError{cause: kept, timeout: timeout}
}

// transportError is a rebuilt cause that keeps the timeout answer and the sentinel matches of the original cause.
type transportError struct {
	cause     error
	timeout   bool
	sentinels []error
}

// Error returns the text of the rebuilt cause.
func (e *transportError) Error() string { return e.cause.Error() }

// Timeout reports whether the original cause was a timeout.
func (e *transportError) Timeout() bool { return e.timeout }

// Temporary reports the same as Timeout, as net/http timeout errors do.
func (e *transportError) Temporary() bool { return e.timeout }

// Unwrap returns the rebuilt cause and the sentinels the original cause matched that the rebuilt cause does not.
func (e *transportError) Unwrap() []error { return append([]error{e.cause}, e.sentinels...) }

// netCause returns the DNS or syscall error that comes first in tree, rebuilt from known parts and joined in original order with a DNS error, syscall error or errno from a separate branch, or else what errnoCause returns for tree.
func netCause(tree []causeNode) error {
	d, dnsErr := dnsAt(tree)
	s, sysErr := syscallAt(tree)
	if sysErr != nil && (dnsErr == nil || s < d) {
		// Why: a syscall error read before the DNS error is its ancestor or an earlier branch; rebuiltSyscall keeps a DNS error below it.
		return beside(tree, s, rebuiltSyscall(tree, s, sysErr), dnsCause)
	}
	if dnsErr != nil {
		return beside(tree, d, rebuiltDNS(dnsErr, below(tree, d)), sysCause)
	}
	return errnoCause(tree)
}

// beside returns rebuilt, the rebuilt form of the cause at i in tree, joined in original order with what other finds in the causes outside its branch, or rebuilt alone.
// Why: a custom transport can join a DNS error with a syscall error or errno; both stay matchable, in their original order.
func beside(tree []causeNode, i int, rebuilt error, other func([]causeNode) (int, error)) error {
	sub := below(tree, i)
	rest := make([]causeNode, 0, len(tree)-len(sub)-1)
	rest = append(append(rest, tree[:i]...), tree[i+1+len(sub):]...)
	at, found := other(rest)
	switch {
	case found == nil:
		return rebuilt
	case at < i:
		return errors.Join(found, rebuilt)
	default:
		return errors.Join(rebuilt, found)
	}
}

// dnsAt returns the index and value of the first DNS error in tree, or -1 and nil.
func dnsAt(tree []causeNode) (int, *net.DNSError) {
	for i, node := range tree {
		if dnsErr, ok := node.err.(*net.DNSError); ok { //nolint:errorlint // Why: causeTree lists each cause; errors.As would read past a typed nil.
			return i, dnsErr
		}
	}
	return -1, nil
}

// syscallAt returns the index and value of the first syscall error in tree, or -1 and nil.
func syscallAt(tree []causeNode) (int, *os.SyscallError) {
	for i, node := range tree {
		if sysErr, ok := node.err.(*os.SyscallError); ok { //nolint:errorlint // Why: causeTree lists each cause; errors.As would read past a typed nil.
			return i, sysErr
		}
	}
	return -1, nil
}

// dnsCause returns the index and rebuilt form of the first DNS error in tree, or -1 and nil.
func dnsCause(tree []causeNode) (int, error) {
	if d, dnsErr := dnsAt(tree); dnsErr != nil {
		return d, rebuiltDNS(dnsErr, below(tree, d))
	}
	return -1, nil
}

// sysCause returns the index and rebuilt form of the first syscall error in tree, or else what errnoFound returns.
func sysCause(tree []causeNode) (int, error) {
	if s, sysErr := syscallAt(tree); sysErr != nil {
		return s, rebuiltSyscall(tree, s, sysErr)
	}
	return errnoFound(tree)
}

// errnoFound returns the index and value of the errno errnoAt finds in tree, or -1 and nil.
func errnoFound(tree []causeNode) (int, error) {
	if e := errnoAt(tree); e >= 0 {
		return e, tree[e].err
	}
	return -1, nil
}

// rebuiltSyscall returns sysErr, the syscall error at i in tree, with a known name and, as its cause, a DNS error below it joined in original order with an errno beside it, or else what errnoCause returns, classified against its own original causes.
func rebuiltSyscall(tree []causeNode, i int, sysErr *os.SyscallError) error {
	name := knownWord(sysErr.Syscall, "connect", "connectex", "read", "write", "wsarecv", "wsasend", "recvfrom", "sendto", "socket", "setsockopt", "getsockopt")
	sub := below(tree, i)
	inner := errnoCause(sub)
	if d, dnsErr := dnsAt(sub); dnsErr != nil {
		inner = beside(sub, d, rebuiltDNS(dnsErr, below(sub, d)), errnoFound)
	}
	// Why: errors.As hands callers this syscall error, so its cause keeps the original's timeout answer.
	return &os.SyscallError{Syscall: name, Err: levelCause(inner, timeoutAnswer(tree, i), sub)}
}

// rebuiltDNS returns dnsErr without its host and server, with a known text, its own flags and, as its cause, the errno and the sentinels in sub, its causes.
func rebuiltDNS(dnsErr *net.DNSError, sub []causeNode) error {
	text := knownWord(dnsErr.Err, "no such host", "server misbehaving", "i/o timeout", "lame referral", "no answer from DNS server", "cannot unmarshal DNS message", "invalid DNS response", "no suitable address found")
	unwrap := sentinelCause(sub)
	if e := errnoAt(sub); e >= 0 {
		unwrap = errors.Join(sub[e].err, unwrap)
	}
	// Why: levelCause and classified keep a wrapper's own timeout answer on the error they return, so the DNS error keeps its own flag.
	return &net.DNSError{Err: text, Name: "(host withheld)", IsTimeout: dnsErr.IsTimeout, IsTemporary: dnsErr.IsTemporary, IsNotFound: dnsErr.IsNotFound, UnwrapErr: unwrap}
}

// errnoAt returns the index of the first errno in tree below 1<<16, else -1.
func errnoAt(tree []causeNode) int {
	for i, node := range tree {
		// Why: Linux and Windows errno values stay below 1<<16; a larger value can carry key bytes into the text and errors.As, so it is skipped.
		if errno, ok := node.err.(syscall.Errno); ok && errno < 1<<16 { //nolint:errorlint // Why: causeTree lists each cause; errors.As would read past a typed nil.
			return i
		}
	}
	return -1
}

// errnoCause returns the errno errnoAt finds in tree, or the sentinels that tree matches, or a withheldError that keeps its timeout signal.
func errnoCause(tree []causeNode) error {
	if i := errnoAt(tree); i >= 0 {
		return tree[i].err
	}
	if known := sentinelCause(tree); known != nil {
		return known
	}
	return withheldError{timeout: treeTimeout(tree)}
}

// keptSentinels returns the sentinels a rebuilt cause keeps matching: the context and OS deadlines, cancel and the EOF errors.
func keptSentinels() [5]error {
	return [...]error{context.DeadlineExceeded, os.ErrDeadlineExceeded, context.Canceled, io.ErrUnexpectedEOF, io.EOF}
}

// sentinelCause returns the keptSentinels entries that tree matches, joined when there are several, or nil.
func sentinelCause(tree []causeNode) error {
	found := make([]error, 0, 5)
	for _, known := range keptSentinels() {
		if treeMatches(tree, known) {
			found = append(found, known)
		}
	}
	if len(found) == 1 {
		return found[0]
	}
	return errors.Join(found...)
}

// timeoutOf reports whether a rebuilt cause, or a cause it wraps, says it is a timeout; like url.Error, it needs only a Timeout method.
func timeoutOf(err error) bool {
	var timeout interface{ Timeout() bool }
	return errors.As(err, &timeout) && timeout.Timeout()
}

// netTimeoutOf reports whether the first net.Error in a rebuilt cause says it is a timeout.
func netTimeoutOf(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

// knownWord returns s when it is empty or one of words, the values the standard library writes into that field, else a placeholder.
func knownWord(s string, words ...string) string {
	if s == "" {
		return s
	}
	for _, w := range words {
		if s == w {
			return s
		}
	}
	return "(withheld)"
}

// portAddr returns a TCP or UDP address with only the port of addr in the TCP and UDP range, else nil.
// Why: a custom transport can put key bytes into any IP, even a well-formed one, or into a zone, and errors.As hands the address to callers.
func portAddr(addr net.Addr) net.Addr {
	switch a := addr.(type) {
	case *net.TCPAddr:
		if a != nil {
			return &net.TCPAddr{Port: portOf(a.Port)}
		}
	case *net.UDPAddr:
		if a != nil {
			return &net.UDPAddr{Port: portOf(a.Port)}
		}
	}
	return nil
}

// portOf returns port when it fits the TCP and UDP range, else 0.
func portOf(port int) int {
	if port < 0 || port > 65535 {
		return 0
	}
	return port
}

// requestPath returns path without its query, which may hold an API key.
func requestPath(path string) string {
	before, _, _ := strings.Cut(path, "?")
	return before
}
