package screenscraper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"syscall"
	"time"

	"github.com/golusoris/goenvoy/metadata"
)

const defaultBaseURL = "https://api.screenscraper.fr/api2"

// Client is a Screenscraper API v2 client.
type Client struct {
	*metadata.BaseClient
	devID        string
	devPassword  string
	softName     string
	userID       string
	userPassword string
}

// APIError is returned when the API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("screenscraper: %s: %s", e.Status, e.Body)
}

// Option configures the Screenscraper [Client]. It unifies the embedded
// metadata.BaseClient options (HTTP client, timeout, user-agent, base URL)
// with screenscraper-specific options (user credentials) under a single
// compile-time-checked type.
type Option func(*Client)

// WithHTTPClient sets a custom *http.Client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { metadata.WithHTTPClient(hc)(c.BaseClient) }
}

// WithTimeout overrides the default HTTP request timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { metadata.WithTimeout(d)(c.BaseClient) }
}

// WithUserAgent sets the User-Agent header for all requests.
func WithUserAgent(ua string) Option {
	return func(c *Client) { metadata.WithUserAgent(ua)(c.BaseClient) }
}

// WithBaseURL overrides the default API base URL.
func WithBaseURL(u string) Option {
	return func(c *Client) { metadata.WithBaseURL(u)(c.BaseClient) }
}

// WithUser sets the end-user credentials for the client. Developer
// credentials remain required and are passed to [New]; user credentials
// unlock per-user rate limits and personal data.
func WithUser(userID, userPassword string) Option {
	return func(c *Client) {
		c.userID = userID
		c.userPassword = userPassword
	}
}

// New creates a Screenscraper [Client] with the given developer credentials.
func New(devID, devPassword, softName string, opts ...Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "screenscraper")
	c := &Client{
		BaseClient:  bc,
		devID:       devID,
		devPassword: devPassword,
		softName:    softName,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

func (c *Client) authParams() url.Values {
	params := url.Values{}
	params.Set("devid", c.devID)
	params.Set("devpassword", c.devPassword)
	params.Set("softname", c.softName)
	params.Set("output", "json")
	if c.userID != "" {
		params.Set("ssid", c.userID)
		params.Set("sspassword", c.userPassword)
	}
	return params
}

// get executes a GET request, decodes JSON into v, and surfaces response body close errors.
func (c *Client) get(ctx context.Context, endpoint string, params url.Values, v any) (err error) {
	auth := c.authParams()
	for k, vs := range params {
		for _, val := range vs {
			auth.Add(k, val)
		}
	}

	u := c.BaseURL() + "/" + endpoint + "?" + auth.Encode()

	req, err := newRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return err
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("screenscraper: request: %w", transportCause(err))
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, newBodyCloseError("screenscraper", cerr))
		}
	}()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("screenscraper: read response: %w", transportCause(err))
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(data)}
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("screenscraper: decode response: %w", transportCause(err))
	}
	return nil
}

// newRequestWithContext creates a ScreenScraper request while redacting malformed URL errors.
func newRequestWithContext(ctx context.Context, method, rawURL string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return nil, errors.New("screenscraper: create request: invalid request URL")
		}
		return nil, fmt.Errorf("screenscraper: create request: %w", err)
	}
	return req, nil
}

// GameInfoOptions holds parameters for looking up a game.
type GameInfoOptions struct {
	CRC      string
	MD5      string
	SHA1     string
	SystemID string
	ROMType  string
	ROMName  string
	ROMSize  string
}

func (o *GameInfoOptions) params() url.Values {
	if o == nil {
		return nil
	}
	params := url.Values{}
	if o.CRC != "" {
		params.Set("crc", o.CRC)
	}
	if o.MD5 != "" {
		params.Set("md5", o.MD5)
	}
	if o.SHA1 != "" {
		params.Set("sha1", o.SHA1)
	}
	if o.SystemID != "" {
		params.Set("systemeid", o.SystemID)
	}
	if o.ROMType != "" {
		params.Set("romtype", o.ROMType)
	}
	if o.ROMName != "" {
		params.Set("romnom", o.ROMName)
	}
	if o.ROMSize != "" {
		params.Set("romtaille", o.ROMSize)
	}
	return params
}

// GetGameInfo looks up game information by ROM hash or name.
func (c *Client) GetGameInfo(ctx context.Context, opts *GameInfoOptions) (*GameInfoResponse, error) {
	var result GameInfoResponse
	if err := c.get(ctx, "jeuInfos.php", opts.params(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchGames searches for games by name, optionally filtered by system.
func (c *Client) SearchGames(ctx context.Context, query, systemID string) (*GameInfoResponse, error) {
	params := url.Values{}
	params.Set("recherche", query)
	if systemID != "" {
		params.Set("systemeid", systemID)
	}
	var result GameInfoResponse
	if err := c.get(ctx, "jeuRecherche.php", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetSystems returns the list of all known systems/platforms.
func (c *Client) GetSystems(ctx context.Context) (*SystemsResponse, error) {
	var result SystemsResponse
	if err := c.get(ctx, "systemesListe.php", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGenres returns the list of all genres.
func (c *Client) GetGenres(ctx context.Context) (*GenresResponse, error) {
	var result GenresResponse
	if err := c.get(ctx, "genresListe.php", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetUserInfo returns information about the authenticated user.
func (c *Client) GetUserInfo(ctx context.Context) (*UserInfoResponse, error) {
	var result UserInfoResponse
	if err := c.get(ctx, "ssuserInfos.php", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetInfraInfo returns API infrastructure information.
func (c *Client) GetInfraInfo(ctx context.Context) (*InfraInfoResponse, error) {
	var result InfraInfoResponse
	if err := c.get(ctx, "ssinfraInfos.php", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// bodyCloseError exposes a sanitized cause and a private sentinel matcher.
type bodyCloseError struct {
	module string
	cause  error
	match  func(error) bool
}

// newBodyCloseError captures the original error outside the printable fields.
func newBodyCloseError(module string, original error) *bodyCloseError {
	return &bodyCloseError{
		module: module,
		cause:  transportCause(original),
		match: func(target error) bool {
			complete, matched, bounded := transportPrefix(original, target)
			return matched || complete && errors.Is(bounded, target)
		},
	}
}

// Error reports the module and the fixed transport class.
func (e *bodyCloseError) Error() string {
	return e.module + ": close response body: " + e.cause.Error()
}

// Unwrap exposes only the rebuilt transport cause.
func (e *bodyCloseError) Unwrap() error { return e.cause }

// Is matches visited sentinels and allows custom matches only after a complete walk.
func (e *bodyCloseError) Is(target error) (match bool) {
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: foreign Unwrap and Is methods can panic.
			match = false
		}
	}()
	return e.match(target)
}

// withheldError replaces a foreign error with a fixed class and independently printable causes.
type withheldError struct {
	class              string
	causes             []error
	timeout, temporary bool
}

// Error returns the failure class.
func (e *withheldError) Error() string { return e.class }

// Timeout reports the network error's answer or the first timeout-only answer.
func (e *withheldError) Timeout() bool { return e.timeout }

// Temporary reports the first network error's temporary answer.
func (e *withheldError) Temporary() bool { return e.temporary }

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
func transportCause(err error) error {
	var failure withheldError
	failure.classify(err)
	return &failure
}

// classify discards all partial results if a foreign method panics.
func (e *withheldError) classify(err error) {
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: foreign methods can dereference typed nils (principles rule 1).
			*e = withheldError{class: "connection failed"}
		}
	}()

	bounded, complete := boundedTransport(err)
	// Why: a network method may itself delegate around an unfinished cycle.
	if complete {
		e.timeout, e.temporary = networkAnswers(bounded)
	}
	e.keepMatches(bounded, context.Canceled, context.DeadlineExceeded, io.EOF, io.ErrUnexpectedEOF, os.ErrDeadlineExceeded)
	connection := e.networkCauses(bounded)
	e.class = transportClass(e.causes, e.timeout, connection)
}

// networkAnswers prefers a full network error over a timeout-only match.
func networkAnswers(err error) (bool, bool) {
	var network net.Error
	if errors.As(err, &network) && network != nil {
		var temporary interface{ Temporary() bool } = network
		return boundedTimeout(network), boundedDelegation(network) && temporary.Temporary()
	}
	var timeout interface{ Timeout() bool }
	return errors.As(err, &timeout) && boundedTimeout(timeout), false
}

// boundedTimeout checks the immediate timeout answer without following an unbounded chain.
func boundedTimeout(t interface{ Timeout() bool }) bool {
	return t != nil && boundedDelegation(t) && t.Timeout()
}

// transportLimit bounds each walk of foreign errors.
const transportLimit = 64

// boundedDelegation checks the Err links followed by standard network methods.
func boundedDelegation(v any) bool {
	// Why: a foreign As can supply a cycle outside the unwrap walk, and stack overflow cannot be recovered.
	for range transportLimit {
		switch e := v.(type) {
		case *net.OpError:
			v = e.Err
		case *os.SyscallError:
			v = e.Err
		case *url.Error:
			v = e.Err
		case *os.PathError:
			v = e.Err
		default:
			return true
		}
	}
	return false
}

// keepMatches retains the trusted targets in a fixed order.
func (e *withheldError) keepMatches(err error, targets ...error) {
	for _, target := range targets {
		if errors.Is(err, target) {
			e.causes = append(e.causes, target)
		}
	}
}

// networkCauses adds fixed errno values and fresh typed errors, reporting a connection failure.
func (e *withheldError) networkCauses(err error) bool {
	before := len(e.causes)
	errnos := []error{syscall.ECONNREFUSED, syscall.ECONNRESET, syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ETIMEDOUT}
	e.keepMatches(err, errnos...)
	var call, rebuilt *os.SyscallError
	if errors.As(err, &call) && call != nil {
		bounded, complete := boundedTransport(call.Err)
		rebuilt = &os.SyscallError{Syscall: "connect", Err: fixedCause(call.Err, bounded, complete, errnos)}
		e.causes = append(e.causes, rebuilt)
	}
	var op *net.OpError
	if errors.As(err, &op) && op != nil {
		inner := dialCause(op.Err, call, rebuilt, errnos)
		e.causes = append(e.causes, &net.OpError{Op: "dial", Net: "tcp", Err: inner})
	}
	var dns *net.DNSError
	if errors.As(err, &dns) && dns != nil {
		e.causes = append(e.causes, &net.DNSError{Err: "lookup failed", IsNotFound: dns.IsNotFound, IsTimeout: dns.IsTimeout, IsTemporary: dns.IsTemporary})
	}
	return len(e.causes) > before
}

// dialCause nests a syscall only when it belongs to this dial.
func dialCause(err error, call, rebuilt *os.SyscallError, errnos []error) error {
	bounded, complete := boundedTransport(err)
	var nested *os.SyscallError
	if !errors.As(bounded, &nested) || nested == nil {
		return fixedCause(err, bounded, complete, errnos)
	}
	if nested == call && rebuilt != nil {
		return rebuilt
	}
	// Why: sibling errnos in the dial do not belong to this syscall.
	bounded, complete = boundedTransport(nested.Err)
	return &os.SyscallError{Syscall: "connect", Err: fixedCause(nested.Err, bounded, complete, errnos)}
}

// fixedCause selects a trusted value or preserves only the immediate cause's timeout answer.
func fixedCause(err, bounded error, complete bool, errnos []error) error {
	for _, errno := range errnos {
		if errors.Is(bounded, errno) {
			return errno
		}
	}
	if errors.Is(bounded, os.ErrDeadlineExceeded) {
		return os.ErrDeadlineExceeded
	}
	timeout, ok := err.(interface{ Timeout() bool })
	return withheldTimeout(complete && ok && boundedTimeout(timeout))
}

// withheldTimeout carries no foreign data beyond the timeout flag.
type withheldTimeout bool

// Error supplies fixed text for the enclosing network error.
func (withheldTimeout) Error() string { return "connection failed" }

// Timeout reports the original cause's timeout flag.
func (e withheldTimeout) Timeout() bool { return bool(e) }

// transportClass chooses a fixed message independently of the order of the input causes.
func transportClass(causes []error, timeout, connection bool) string {
	switch {
	case slices.Contains(causes, context.Canceled):
		return "canceled"
	case slices.Contains(causes, context.DeadlineExceeded), slices.Contains(causes, os.ErrDeadlineExceeded):
		return "deadline"
	case timeout, slices.Contains(causes, error(syscall.ETIMEDOUT)):
		return "timeout"
	case connection:
		return "connection failed"
	default:
		return "protocol error"
	}
}

// shallowCause hides Unwrap so a foreign method cannot change the tree between searches.
type shallowCause struct{ error }

// Is checks wrapper identity and custom matches without revisiting children.
func (c shallowCause) Is(target error) bool {
	if sameError(c.error, target) {
		return true
	}
	m, ok := c.error.(interface{ Is(error) bool })
	return ok && m.Is(target)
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

// As checks direct assignability before consulting a wrapper's custom match.
func (c shallowCause) As(target any) bool {
	var ok bool
	switch p := target.(type) {
	case *net.Error:
		*p, ok = c.error.(net.Error) //nolint:errorlint // Why: match only this wrapper.
	case *interface{ Timeout() bool }:
		*p, ok = c.error.(interface{ Timeout() bool })
	case **net.DNSError:
		*p, ok = c.error.(*net.DNSError) //nolint:errorlint // Why: match only this wrapper.
	case **net.OpError:
		*p, ok = c.error.(*net.OpError) //nolint:errorlint // Why: match only this wrapper.
	case **os.SyscallError:
		*p, ok = c.error.(*os.SyscallError) //nolint:errorlint // Why: match only this wrapper.
	}
	m, custom := c.error.(interface{ As(any) bool })
	return ok || custom && m.As(target)
}

// transportPrefix bounds visits and pending children, stopping before Unwrap on target identity.
func transportPrefix(err, target error) (complete, matched bool, bounded error) {
	nodes := make([]error, 0, transportLimit)
	pending := []error{err}
	for steps := 0; steps < transportLimit && len(pending) > 0; steps++ {
		current := pending[0]
		pending = pending[1:]
		if target != nil && sameError(current, target) {
			return false, true, nil
		}
		nodes = append(nodes, shallowCause{current})
		var children []error
		switch cause := current.(type) { //nolint:errorlint // Why: only unwrap one level per step.
		case interface{ Unwrap() error }:
			if child := cause.Unwrap(); child != nil {
				children = []error{child}
			}
		case interface{ Unwrap() []error }:
			children = cause.Unwrap()
		default:
			continue
		}
		// Why: one extra pending element records truncation without copying a wide join.
		remaining := transportLimit - steps
		prefix := children[:min(len(children), remaining)]
		pending = slices.Concat(prefix, pending[:min(len(pending), remaining-len(prefix))])
	}
	return len(pending) == 0, false, errors.Join(nodes...)
}

// boundedTransport returns the shallow causes in depth-first order for classification.
func boundedTransport(err error) (error, bool) {
	complete, _, bounded := transportPrefix(err, nil)
	return bounded, complete
}
