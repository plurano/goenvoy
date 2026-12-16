package rawg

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
	"reflect"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/golusoris/goenvoy/metadata"
)

const defaultBaseURL = "https://api.rawg.io/api"

// Client is a RAWG Video Games Database API client.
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
	return fmt.Sprintf("rawg: %s: %s", e.Status, e.Body)
}

// New creates a RAWG [Client] with the given API key.
func New(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "rawg", opts...)
	return &Client{BaseClient: bc, apiKey: apiKey}
}

// get executes a GET request, decodes JSON into v, and surfaces response body close errors.
func (c *Client) get(ctx context.Context, endpoint string, params url.Values, v any) (err error) {
	if params == nil {
		params = url.Values{}
	}
	params.Set("key", c.apiKey)

	u := c.BaseURL() + "/" + endpoint + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("rawg: create request: invalid request URL")
		}
		return fmt.Errorf("rawg: create request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("rawg: request: %w", transportCause(err))
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, newBodyCloseError("rawg", cerr))
		}
	}()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("rawg: read response: %w", transportCause(err))
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(data)}
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("rawg: decode response: %w", decodeCause(err))
	}
	return nil
}

// SearchGames searches for games by query string.
func (c *Client) SearchGames(ctx context.Context, query string, page, pageSize int) (*PagedResult[GameListItem], error) {
	params := url.Values{}
	params.Set("search", query)
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[GameListItem]
	if err := c.get(ctx, "games", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGame returns a single game by ID.
func (c *Client) GetGame(ctx context.Context, id int) (*Game, error) {
	var game Game
	if err := c.get(ctx, "games/"+strconv.Itoa(id), nil, &game); err != nil {
		return nil, err
	}
	return &game, nil
}

// GetGameBySlug returns a single game by slug.
func (c *Client) GetGameBySlug(ctx context.Context, slug string) (*Game, error) {
	var game Game
	if err := c.get(ctx, "games/"+url.PathEscape(slug), nil, &game); err != nil {
		return nil, err
	}
	return &game, nil
}

// GetGameScreenshots returns screenshots for a game.
func (c *Client) GetGameScreenshots(ctx context.Context, gameID, page, pageSize int) (*PagedResult[Screenshot], error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[Screenshot]
	if err := c.get(ctx, "games/"+strconv.Itoa(gameID)+"/screenshots", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGameTrailers returns trailers for a game.
func (c *Client) GetGameTrailers(ctx context.Context, gameID int) (*PagedResult[Trailer], error) {
	var result PagedResult[Trailer]
	if err := c.get(ctx, "games/"+strconv.Itoa(gameID)+"/movies", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGameAdditions returns DLC and editions for a game.
func (c *Client) GetGameAdditions(ctx context.Context, gameID, page, pageSize int) (*PagedResult[GameListItem], error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[GameListItem]
	if err := c.get(ctx, "games/"+strconv.Itoa(gameID)+"/additions", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGameSeries returns games in the same series.
func (c *Client) GetGameSeries(ctx context.Context, gameID, page, pageSize int) (*PagedResult[GameListItem], error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[GameListItem]
	if err := c.get(ctx, "games/"+strconv.Itoa(gameID)+"/game-series", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPlatforms returns a paginated list of platforms.
func (c *Client) GetPlatforms(ctx context.Context, page, pageSize int) (*PagedResult[Platform], error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[Platform]
	if err := c.get(ctx, "platforms", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPlatform returns a single platform by ID.
func (c *Client) GetPlatform(ctx context.Context, id int) (*Platform, error) {
	var p Platform
	if err := c.get(ctx, "platforms/"+strconv.Itoa(id), nil, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// GetGenres returns all genres.
func (c *Client) GetGenres(ctx context.Context) (*PagedResult[Genre], error) {
	var result PagedResult[Genre]
	if err := c.get(ctx, "genres", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPublishers returns a paginated list of publishers.
func (c *Client) GetPublishers(ctx context.Context, page, pageSize int) (*PagedResult[Publisher], error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[Publisher]
	if err := c.get(ctx, "publishers", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetDevelopers returns a paginated list of developers.
func (c *Client) GetDevelopers(ctx context.Context, page, pageSize int) (*PagedResult[Developer], error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[Developer]
	if err := c.get(ctx, "developers", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetTags returns a paginated list of tags.
func (c *Client) GetTags(ctx context.Context, page, pageSize int) (*PagedResult[Tag], error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("page_size", strconv.Itoa(pageSize))
	var result PagedResult[Tag]
	if err := c.get(ctx, "tags", params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetStores returns all stores.
func (c *Client) GetStores(ctx context.Context) (*PagedResult[Store], error) {
	var result PagedResult[Store]
	if err := c.get(ctx, "stores", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// bodyCloseError adds the module and operation to the sanitized cause.
type bodyCloseError struct {
	module string
	cause  error
}

// newBodyCloseError shares the transport classifier and its private matcher.
func newBodyCloseError(module string, original error) *bodyCloseError {
	return &bodyCloseError{module: module, cause: transportCause(original)}
}

// Error reports the module and the fixed transport class.
func (e *bodyCloseError) Error() string {
	return e.module + ": close response body: " + e.cause.Error()
}

// Unwrap exposes only the rebuilt transport cause.
func (e *bodyCloseError) Unwrap() error { return e.cause }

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
