package deezer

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

const defaultBaseURL = "https://api.deezer.com"

// Client is a Deezer API client.
type Client struct {
	*metadata.BaseClient
	accessToken string
}

// APIError is returned when the Deezer API responds with an error.
type APIError struct {
	StatusCode int
	Status     string
	Body       string
	Type       string
	Message    string
	Code       int
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("deezer: %s: %s (code %d)", e.Type, e.Message, e.Code)
	}
	return fmt.Sprintf("deezer: %s: %s", e.Status, e.Body)
}

// New creates a Deezer [Client].
func New(opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "deezer", opts...)
	return &Client{BaseClient: bc}
}

// NewWithToken creates a Deezer [Client] with an access token for user-specific data.
func NewWithToken(accessToken string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "deezer", opts...)
	return &Client{BaseClient: bc, accessToken: accessToken}
}

// decodeResponse verifies HTTP status, checks for Deezer inline errors, and unmarshals.
func decodeResponse(resp *http.Response, body []byte, v any) error {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}

	// Deezer returns 200 with error field for API-level errors.
	var errResp errorResp
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Error != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Status:     resp.Status,
			Type:       errResp.Error.Type,
			Message:    errResp.Error.Message,
			Code:       errResp.Error.Code,
		}
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("deezer: decode response: %w", decodeCause(err))
	}
	return nil
}

// get executes a GET request, decodes JSON into v, and surfaces response body close errors.
func (c *Client) get(ctx context.Context, path string, v any) (err error) {
	u := c.BaseURL() + path

	// Append access token if set.
	if c.accessToken != "" {
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		u += sep + "access_token=" + url.QueryEscape(c.accessToken)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("deezer: create request: invalid request URL")
		}
		return fmt.Errorf("deezer: create request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("deezer: request: %w", transportCause(err))
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, newBodyCloseError("deezer", cerr))
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("deezer: read response: %w", transportCause(err))
	}

	return decodeResponse(resp, body, v)
}

// Search searches for tracks.
func (c *Client) Search(ctx context.Context, query string, limit, index int) (*SearchResult, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("index", strconv.Itoa(index))

	var result SearchResult
	if err := c.get(ctx, "/search?"+params.Encode(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchAlbums searches for albums.
func (c *Client) SearchAlbums(ctx context.Context, query string, limit, index int) (*AlbumSearchResult, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("index", strconv.Itoa(index))

	var result AlbumSearchResult
	if err := c.get(ctx, "/search/album?"+params.Encode(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchArtists searches for artists.
func (c *Client) SearchArtists(ctx context.Context, query string, limit, index int) (*ArtistSearchResult, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("limit", strconv.Itoa(limit))
	params.Set("index", strconv.Itoa(index))

	var result ArtistSearchResult
	if err := c.get(ctx, "/search/artist?"+params.Encode(), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetArtist returns an artist by ID.
func (c *Client) GetArtist(ctx context.Context, id int) (*Artist, error) {
	var artist Artist
	if err := c.get(ctx, "/artist/"+strconv.Itoa(id), &artist); err != nil {
		return nil, err
	}
	return &artist, nil
}

// GetArtistTopTracks returns top tracks for an artist.
func (c *Client) GetArtistTopTracks(ctx context.Context, artistID, limit int) ([]Track, error) {
	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))

	var resp artistTopResp
	if err := c.get(ctx, "/artist/"+strconv.Itoa(artistID)+"/top?"+params.Encode(), &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetArtistAlbums returns albums for an artist.
func (c *Client) GetArtistAlbums(ctx context.Context, artistID int) ([]AlbumSimple, error) {
	var resp artistAlbumsResp
	if err := c.get(ctx, "/artist/"+strconv.Itoa(artistID)+"/albums", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetRelatedArtists returns artists related to the given artist.
func (c *Client) GetRelatedArtists(ctx context.Context, artistID int) ([]Artist, error) {
	var resp relatedArtistsResp
	if err := c.get(ctx, "/artist/"+strconv.Itoa(artistID)+"/related", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetAlbum returns an album by ID.
func (c *Client) GetAlbum(ctx context.Context, id int) (*Album, error) {
	var album Album
	if err := c.get(ctx, "/album/"+strconv.Itoa(id), &album); err != nil {
		return nil, err
	}
	return &album, nil
}

// GetAlbumTracks returns tracks on an album.
func (c *Client) GetAlbumTracks(ctx context.Context, albumID int) ([]Track, error) {
	var resp albumTracksResp
	if err := c.get(ctx, "/album/"+strconv.Itoa(albumID)+"/tracks", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetTrack returns a track by ID.
func (c *Client) GetTrack(ctx context.Context, id int) (*Track, error) {
	var track Track
	if err := c.get(ctx, "/track/"+strconv.Itoa(id), &track); err != nil {
		return nil, err
	}
	return &track, nil
}

// GetGenres returns all genres.
func (c *Client) GetGenres(ctx context.Context) ([]Genre, error) {
	var resp genresResp
	if err := c.get(ctx, "/genre", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetChart returns chart data (top tracks, albums, artists, playlists).
func (c *Client) GetChart(ctx context.Context) (*Chart, error) {
	var chart Chart
	if err := c.get(ctx, "/chart", &chart); err != nil {
		return nil, err
	}
	return &chart, nil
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
