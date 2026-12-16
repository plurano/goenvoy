package mobygames

import (
	"compress/gzip"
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
	"strconv"
	"syscall"

	"github.com/golusoris/goenvoy/metadata"
)

const defaultBaseURL = "https://api.mobygames.com/v1"

// Client is a MobyGames API client.
type Client struct {
	*metadata.BaseClient
	apiKey string
}

// APIError is returned when the API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("mobygames: %s: %s", e.Status, e.Body)
}

// New creates a MobyGames [Client] with the given API key.
func New(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "mobygames", opts...)
	return &Client{BaseClient: bc, apiKey: apiKey}
}

// get executes a GET request, decodes JSON into v, and surfaces response body close errors.
func (c *Client) get(ctx context.Context, endpoint string, params url.Values, v any) (err error) {
	if params == nil {
		params = url.Values{}
	}
	params.Set("api_key", c.apiKey)

	u := c.BaseURL() + "/" + endpoint + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("mobygames: create request: invalid request URL")
		}
		return fmt.Errorf("mobygames: create request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("mobygames: request: %w", transportCause(err))
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, newBodyCloseError("mobygames", cerr))
		}
	}()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("mobygames: read response: %w", transportCause(err))
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(data)}
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("mobygames: decode response: %w", transportCause(err))
	}
	return nil
}

// GetGenres returns the list of all genres.
func (c *Client) GetGenres(ctx context.Context) ([]Genre, error) {
	var result []Genre
	if err := c.get(ctx, "genres", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetPlatforms returns the list of all platforms.
func (c *Client) GetPlatforms(ctx context.Context) ([]Platform, error) {
	var result []Platform
	if err := c.get(ctx, "platforms", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetGroups returns a paginated list of game groups.
func (c *Client) GetGroups(ctx context.Context, limit, offset int) ([]Group, error) {
	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	var result []Group
	if err := c.get(ctx, "groups", params, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SearchGames searches for games by title.
func (c *Client) SearchGames(ctx context.Context, title string, offset, limit int) ([]Game, error) {
	params := url.Values{}
	params.Set("title", title)
	params.Set("offset", strconv.Itoa(offset))
	params.Set("limit", strconv.Itoa(limit))
	params.Set("format", "normal")
	var result struct {
		Games []Game `json:"games"`
	}
	if err := c.get(ctx, "games", params, &result); err != nil {
		return nil, err
	}
	return result.Games, nil
}

// GetGame returns a single game by ID.
func (c *Client) GetGame(ctx context.Context, gameID int) (*Game, error) {
	params := url.Values{}
	params.Set("format", "normal")
	var game Game
	if err := c.get(ctx, "games/"+strconv.Itoa(gameID), params, &game); err != nil {
		return nil, err
	}
	return &game, nil
}

// GetRecentGames returns recently updated games.
func (c *Client) GetRecentGames(ctx context.Context, age, limit, offset int) ([]Game, error) {
	params := url.Values{}
	params.Set("age", strconv.Itoa(age))
	params.Set("limit", strconv.Itoa(limit))
	params.Set("offset", strconv.Itoa(offset))
	params.Set("format", "normal")
	var result struct {
		Games []Game `json:"games"`
	}
	if err := c.get(ctx, "games/recent", params, &result); err != nil {
		return nil, err
	}
	return result.Games, nil
}

// GetRandomGames returns random games.
func (c *Client) GetRandomGames(ctx context.Context, limit int) ([]Game, error) {
	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))
	params.Set("format", "normal")
	var result struct {
		Games []Game `json:"games"`
	}
	if err := c.get(ctx, "games/random", params, &result); err != nil {
		return nil, err
	}
	return result.Games, nil
}

// GetGamePlatforms returns platforms for a specific game.
func (c *Client) GetGamePlatforms(ctx context.Context, gameID int) ([]PlatformDetail, error) {
	var result struct {
		Platforms []PlatformDetail `json:"platforms"`
	}
	if err := c.get(ctx, "games/"+strconv.Itoa(gameID)+"/platforms", nil, &result); err != nil {
		return nil, err
	}
	return result.Platforms, nil
}

// GetGameScreenshots returns screenshots for a game on a specific platform.
func (c *Client) GetGameScreenshots(ctx context.Context, gameID, platformID int) ([]Screenshot, error) {
	endpoint := "games/" + strconv.Itoa(gameID) + "/platforms/" + strconv.Itoa(platformID) + "/screenshots"
	var result struct {
		Screenshots []Screenshot `json:"screenshots"`
	}
	if err := c.get(ctx, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return result.Screenshots, nil
}

// GetGameCovers returns cover art for a game on a specific platform.
func (c *Client) GetGameCovers(ctx context.Context, gameID, platformID int) ([]CoverGroup, error) {
	endpoint := "games/" + strconv.Itoa(gameID) + "/platforms/" + strconv.Itoa(platformID) + "/covers"
	var result struct {
		CoverGroups []CoverGroup `json:"cover_groups"`
	}
	if err := c.get(ctx, endpoint, nil, &result); err != nil {
		return nil, err
	}
	return result.CoverGroups, nil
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
			walk, matched := transportPrefix(original, target)
			return matched || walk.complete && errors.Is(walk.bounded, target)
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

// Timeout reports the selected network or timeout-only answer, using trusted flags after truncation.
func (e *withheldError) Timeout() bool { return e.timeout }

// Temporary reports the first network answer or the trusted temporary flag after truncation.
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

	walk := boundedTransport(err)
	e.timeout, e.temporary = walk.networkAnswers()
	e.keepMatches(walk.bounded, context.Canceled, context.DeadlineExceeded, io.EOF, io.ErrUnexpectedEOF, os.ErrDeadlineExceeded)
	e.keepMatches(walk.bounded, net.ErrClosed, http.ErrBodyReadAfterClose, io.ErrClosedPipe, http.ErrSchemeMismatch)
	e.keepMatches(walk.bounded, os.ErrClosed, gzip.ErrHeader, gzip.ErrChecksum)
	connection := e.networkCauses(walk.bounded)
	e.class = transportClass(e.causes, e.timeout, connection)
}

// transportLimit bounds each walk of foreign errors.
const transportLimit = 64

// transportWalk holds shallow matches and trusted flags for an unfinished traversal.
type transportWalk struct {
	bounded                      error
	complete, timeout, temporary bool
}

// networkAnswers prefers a full network error over a timeout-only match on a complete walk.
func (w *transportWalk) networkAnswers() (bool, bool) {
	if !w.complete {
		return w.timeout, w.temporary
	}
	var network net.Error
	if errors.As(w.bounded, &network) && network != nil {
		var temporary interface{ Temporary() bool } = network
		return network.Timeout(), temporary.Temporary()
	}
	var timeout interface{ Timeout() bool }
	return errors.As(w.bounded, &timeout) && timeout != nil && timeout.Timeout(), false
}

// prefixNode collects only standard flags and cuts links that would restart an unfinished walk.
func (w *transportWalk) prefixNode(err error) error {
	switch node := err.(type) { //nolint:errorlint // Why: inspect only this visited node without invoking foreign methods.
	case *net.OpError:
		return &net.OpError{}
	case *os.SyscallError:
		return &os.SyscallError{}
	case syscall.Errno:
		w.keepFlags(node.Timeout(), node.Temporary())
	case *net.DNSError:
		w.keepFlags(node.IsTimeout, node.IsTemporary || node.IsTimeout)
	default:
		if sameError(err, os.ErrDeadlineExceeded) || sameError(err, context.DeadlineExceeded) {
			w.timeout, w.temporary = true, true
		}
	}
	return err
}

// keepFlags accumulates independent answers from visited standard library leaves.
func (w *transportWalk) keepFlags(timeout, temporary bool) {
	w.timeout = w.timeout || timeout
	w.temporary = w.temporary || temporary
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
		rebuilt = &os.SyscallError{Syscall: "connect", Err: fixedCause(call.Err, boundedTransport(call.Err), errnos)}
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
	walk := boundedTransport(err)
	var nested *os.SyscallError
	if !errors.As(walk.bounded, &nested) || nested == nil {
		return fixedCause(err, walk, errnos)
	}
	if nested == call && rebuilt != nil {
		return rebuilt
	}
	// Why: sibling errnos in the dial do not belong to this syscall.
	return &os.SyscallError{Syscall: "connect", Err: fixedCause(nested.Err, boundedTransport(nested.Err), errnos)}
}

// fixedCause selects a trusted value or preserves only the immediate cause's timeout answer.
func fixedCause(err error, walk transportWalk, errnos []error) error {
	for _, errno := range errnos {
		if errors.Is(walk.bounded, errno) {
			return errno
		}
	}
	if errors.Is(walk.bounded, os.ErrDeadlineExceeded) {
		return os.ErrDeadlineExceeded
	}
	if !walk.complete {
		return withheldTimeout(walk.timeout)
	}
	timeout, ok := err.(interface{ Timeout() bool })
	return withheldTimeout(ok && timeout.Timeout())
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
type shallowCause struct {
	error
	complete bool
}

// Is checks wrapper identity and custom matches without revisiting children.
func (c shallowCause) Is(target error) bool {
	if sameError(c.error, target) {
		return true
	}
	m, ok := c.error.(interface{ Is(error) bool })
	return c.complete && ok && m.Is(target)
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
	return ok || c.complete && c.customAs(target)
}

// customAs checks the independent chain a foreign As may supply outside the original walk.
func (c shallowCause) customAs(target any) bool {
	m, custom := c.error.(interface{ As(any) bool })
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
		if flags := incompleteAnswers(*p); flags != nil {
			*p = &net.OpError{Err: withheldTimeout(flags.timeout)}
		}
	case **os.SyscallError:
		if flags := incompleteAnswers(*p); flags != nil {
			*p = &os.SyscallError{Err: withheldTimeout(flags.timeout)}
		}
	}
}

// incompleteAnswers replaces a supplied cycle or overlong chain with its trusted flags.
func incompleteAnswers(value interface{ Timeout() bool }) *withheldError {
	walk := boundedTransport(value)
	if walk.complete {
		return nil
	}
	return &withheldError{class: "connection failed", timeout: walk.timeout, temporary: walk.temporary}
}

// transportPrefix bounds visits and pending children, stopping before Unwrap on target identity.
func transportPrefix(current any, target error) (transportWalk, bool) {
	nodes := make([]error, 0, transportLimit)
	var pending []error
	for steps := range transportLimit {
		// Why: a supplied timeout-only value can promote Unwrap without implementing error.
		if node, ok := current.(error); ok {
			if target != nil && sameError(node, target) {
				return transportWalk{}, true
			}
			nodes = append(nodes, node)
		}
		if children := transportChildren(current); len(children) > 0 {
			// Why: one extra pending element records truncation without copying a wide join.
			remaining := transportLimit - steps
			prefix := children[:min(len(children), remaining)]
			pending = slices.Concat(prefix, pending[:min(len(pending), remaining-len(prefix))])
		}
		if len(pending) == 0 {
			return finishWalk(nodes, true), false
		}
		current, pending = pending[0], pending[1:]
	}
	return finishWalk(nodes, false), false
}

// transportChildren unwraps a single node without consulting its other methods.
func transportChildren(current any) []error {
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

// finishWalk enables foreign matches only when every pending branch was visited.
func finishWalk(nodes []error, complete bool) transportWalk {
	walk := transportWalk{complete: complete}
	for i, node := range nodes {
		if !complete {
			node = walk.prefixNode(node)
		}
		nodes[i] = shallowCause{error: node, complete: complete}
	}
	walk.bounded = errors.Join(nodes...)
	return walk
}

// boundedTransport returns the shallow causes in depth-first order for classification.
func boundedTransport(value any) transportWalk {
	walk, _ := transportPrefix(value, nil)
	return walk
}
