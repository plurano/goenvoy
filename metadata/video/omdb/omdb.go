package omdb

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
	"strconv"
	"syscall"

	"github.com/golusoris/goenvoy/metadata"
)

const defaultBaseURL = "https://www.omdbapi.com"

// Client is an OMDb API client.
type Client struct {
	*metadata.BaseClient
	apiKey string
}

// New creates an OMDb [Client] using the given API key.
func New(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "omdb", opts...)
	return &Client{BaseClient: bc, apiKey: apiKey}
}

// errorResponse is used to detect API errors in the JSON response.
type errorResponse struct {
	Response string `json:"Response"`
	Error    string `json:"Error"`
}

// APIError is returned when the OMDb API responds with Response=False or a non-2xx status.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return "omdb: " + e.Message
	}
	return "omdb: HTTP " + strconv.Itoa(e.StatusCode)
}

// get sends an authenticated request and decodes the response.
func (c *Client) get(ctx context.Context, params url.Values, dst any) error {
	params.Set("apikey", c.apiKey)
	params.Set("r", "json")

	u := c.BaseURL() + "/?" + params.Encode()

	body, status, err := c.DoRawURL(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		// Why: metadata v1.4.5 wraps the limit sentinel directly, but a transport can bury it in a key-bearing error.
		if !sameError(errors.Unwrap(err), metadata.ErrResponseTooLarge) {
			err = transportCause(err)
		}
		return fmt.Errorf("omdb: get: %w", err)
	}

	if status < 200 || status >= 300 {
		return &APIError{StatusCode: status, Message: string(body)}
	}

	var errResp errorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Response == "False" {
		return &APIError{StatusCode: status, Message: errResp.Error}
	}

	if dst != nil {
		if err := json.Unmarshal(body, dst); err != nil {
			return fmt.Errorf("omdb: decode response: %w", decodeCause(err))
		}
	}

	return nil
}

// GetByIMDbID retrieves a title by its IMDb ID (e.g. "tt0111161").
// Pass PlotShort or PlotFull to control the plot length; pass "" for the default (short).
func (c *Client) GetByIMDbID(ctx context.Context, imdbID string, plot PlotLength) (*Title, error) {
	params := url.Values{"i": {imdbID}}
	if plot != "" {
		params.Set("plot", string(plot))
	}
	var out Title
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetByTitle retrieves the most popular match for the given title.
// Year and mediaType are optional filters; pass 0 and "" to omit.
func (c *Client) GetByTitle(ctx context.Context, title string, year int, mediaType MediaType, plot PlotLength) (*Title, error) {
	params := url.Values{"t": {title}}
	if year > 0 {
		params.Set("y", strconv.Itoa(year))
	}
	if mediaType != "" {
		params.Set("type", string(mediaType))
	}
	if plot != "" {
		params.Set("plot", string(plot))
	}
	var out Title
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Search searches for titles matching the given query string.
// Year, mediaType, and page are optional filters; pass 0, "", and 0 to omit.
func (c *Client) Search(ctx context.Context, query string, year int, mediaType MediaType, page int) (*SearchResponse, error) {
	params := url.Values{"s": {query}}
	if year > 0 {
		params.Set("y", strconv.Itoa(year))
	}
	if mediaType != "" {
		params.Set("type", string(mediaType))
	}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	var out SearchResponse
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSeason retrieves all episodes for a given season of a series.
// The series is identified by its IMDb ID.
func (c *Client) GetSeason(ctx context.Context, imdbID string, season int) (*SeasonResponse, error) {
	params := url.Values{
		"i":      {imdbID},
		"Season": {strconv.Itoa(season)},
	}
	var out SeasonResponse
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetEpisode retrieves a specific episode of a series.
// The series is identified by its IMDb ID.
func (c *Client) GetEpisode(ctx context.Context, imdbID string, season, episode int) (*Title, error) {
	params := url.Values{
		"i":       {imdbID},
		"Season":  {strconv.Itoa(season)},
		"Episode": {strconv.Itoa(episode)},
	}
	var out Title
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
	failure.classify(err, false)
	return &failure
}

// decodeCause exposes only rebuilt JSON errors from the bounded walk.
func decodeCause(err error) error {
	var failure withheldError
	failure.classify(err, true)
	return &failure
}

// jsonCause rebuilds one decoder error without consulting foreign As methods.
func jsonCause(node error) error {
	switch orig := node.(type) { //nolint:errorlint // Why: only concrete visited nodes can supply decoder fields.
	case *json.SyntaxError:
		if orig != nil {
			return &json.SyntaxError{Offset: orig.Offset}
		}
	case *json.UnmarshalTypeError:
		return jsonTypeCause(orig)
	case *json.UnmarshalFieldError: //nolint:staticcheck // Why: custom decoders can still return this deprecated error.
		if orig != nil && orig.Type != nil {
			return &json.UnmarshalFieldError{Type: orig.Type} //nolint:staticcheck // Why: preserve errors.As compatibility without response fields.
		}
	case *json.InvalidUnmarshalError:
		if orig != nil {
			return &json.InvalidUnmarshalError{Type: orig.Type}
		}
	}
	return nil
}

// jsonTypeCause keeps exact kind names and omits literals and field paths.
func jsonTypeCause(orig *json.UnmarshalTypeError) error {
	if orig == nil || orig.Type == nil {
		return nil
	}
	cause := &json.UnmarshalTypeError{Type: orig.Type, Offset: orig.Offset}
	switch orig.Value {
	case "bool", "number", "string", "array", "object", "null":
		cause.Value = orig.Value
	}
	return cause
}

// classify discards partial flags and public causes on panic but retains visited identities.
func (e *withheldError) classify(err error, decoding bool) {
	var walk transportWalk
	e.match = walk.matches
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: foreign methods can dereference typed nils (principles rule 1).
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
	if decoding {
		e.causes = nil
		for _, node := range walk.nodes {
			if cause := jsonCause(node); cause != nil {
				e.causes = append(e.causes, cause)
			}
		}
	}
}

// transportLimit bounds each walk of foreign errors.
const transportLimit = 64

// transportWalk records visited nodes in depth-first order and trusted flags on truncation.
type transportWalk struct {
	nodes                        []error
	complete, timeout, temporary bool
}

// networkAnswers prefers a full network error over a timeout-only match on a complete walk.
func (w *transportWalk) networkAnswers() (bool, bool) {
	if !w.complete {
		return w.timeout, w.temporary
	}
	var network net.Error
	if w.as(&network) && network != nil {
		var temporary interface{ Temporary() bool } = network
		return network.Timeout(), temporary.Temporary()
	}
	var timeout interface{ Timeout() bool }
	return w.as(&timeout) && timeout != nil && timeout.Timeout(), false
}

// keepLeafFlags collects only standard flags after an incomplete walk.
func (w *transportWalk) keepLeafFlags(err error) {
	switch node := err.(type) { //nolint:errorlint // Why: inspect only this visited node without invoking foreign methods.
	case syscall.Errno:
		w.keepFlags(node.Timeout(), node.Temporary())
	case *net.DNSError:
		w.keepFlags(node.IsTimeout, node.IsTemporary || node.IsTimeout)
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

// networkCauses adds fixed errno values and fresh typed errors, reporting a connection failure.
func (e *withheldError) networkCauses(walk *transportWalk) bool {
	before := len(e.causes)
	errnos := []error{syscall.ECONNREFUSED, syscall.ECONNRESET, syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ETIMEDOUT}
	for _, errno := range errnos {
		if walk.matches(errno) {
			e.causes = append(e.causes, errno)
		}
	}
	var call, rebuilt *os.SyscallError
	if walk.as(&call) && call != nil {
		rebuilt = &os.SyscallError{Syscall: "connect", Err: fixedCause(call.Err, boundedTransport(call.Err), errnos)}
		e.causes = append(e.causes, rebuilt)
	}
	var op *net.OpError
	if walk.as(&op) && op != nil {
		inner := dialCause(op.Err, call, rebuilt, errnos)
		e.causes = append(e.causes, &net.OpError{Op: "dial", Net: "tcp", Err: inner})
	}
	var dns *net.DNSError
	if walk.as(&dns) && dns != nil {
		e.causes = append(e.causes, &net.DNSError{Err: "lookup failed", IsNotFound: dns.IsNotFound, IsTimeout: dns.IsTimeout, IsTemporary: dns.IsTemporary})
	}
	return len(e.causes) > before
}

// dialCause nests a syscall only when it belongs to this dial.
func dialCause(err error, call, rebuilt *os.SyscallError, errnos []error) error {
	walk := boundedTransport(err)
	var nested *os.SyscallError
	if !walk.as(&nested) || nested == nil {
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
		if walk.matches(errno) {
			return errno
		}
	}
	if walk.matches(os.ErrDeadlineExceeded) {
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

// reportsTimeout checks one cause on a complete walk independently of the first network answer.
func reportsTimeout(node error) bool {
	if timeout, ok := node.(interface{ Timeout() bool }); ok && timeout.Timeout() {
		return true
	}
	var network net.Error
	if customAs(node, &network) && network != nil && network.Timeout() {
		return true
	}
	var timeout interface{ Timeout() bool }
	return customAs(node, &timeout) && timeout != nil && timeout.Timeout()
}

// transportClass prioritizes deadlines and timeouts over connection failures regardless of join order.
func (w *transportWalk) transportClass(causes []error, timeout, connection bool) string {
	switch {
	case slices.Contains(causes, context.Canceled):
		return "canceled"
	case w.matches(context.DeadlineExceeded), w.matches(os.ErrDeadlineExceeded):
		return "deadline"
	case timeout, slices.Contains(causes, error(syscall.ETIMEDOUT)), w.complete && slices.ContainsFunc(w.nodes, reportsTimeout):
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
		if m, ok := node.(interface{ Is(error) bool }); ok && m.Is(target) {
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
	for _, node := range w.nodes {
		if assignNode(node, target, w.complete) || w.complete && customAs(node, target) {
			return true
		}
	}
	return false
}

// assignNode cuts links from dial and syscall errors that would restart an incomplete walk.
func assignNode(node error, target any, complete bool) bool {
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
		if ok && !complete {
			*p = &net.OpError{}
		}
	case **os.SyscallError:
		*p, ok = node.(*os.SyscallError) //nolint:errorlint // Why: match only this wrapper.
		if ok && !complete {
			*p = &os.SyscallError{}
		}
	}
	return ok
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

// visit records each identity before Unwrap and bounds both visits and pending children.
func (w *transportWalk) visit(current any) {
	w.nodes = make([]error, 0, transportLimit)
	var pending []error
	for steps := range transportLimit {
		// Why: a supplied timeout-only value can promote Unwrap without implementing error.
		if node, ok := current.(error); ok {
			w.nodes = append(w.nodes, node)
		}
		if children := transportChildren(current); len(children) > 0 {
			// Why: one extra pending element records truncation without copying a wide join.
			remaining := transportLimit - steps
			prefix := children[:min(len(children), remaining)]
			pending = slices.Concat(prefix, pending[:min(len(pending), remaining-len(prefix))])
		}
		if len(pending) == 0 {
			w.complete = true
			return
		}
		current, pending = pending[0], pending[1:]
	}
	for _, node := range w.nodes {
		w.keepLeafFlags(node)
	}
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

// boundedTransport visits a separate cause supplied by a network error or custom As.
func boundedTransport(value any) transportWalk {
	var walk transportWalk
	walk.visit(value)
	return walk
}
