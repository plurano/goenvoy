package googlebooks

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

const defaultBaseURL = "https://www.googleapis.com/books/v1"

// Client is a Google Books API client.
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
	return fmt.Sprintf("googlebooks: %s: %s", e.Status, e.Body)
}

// New creates a Google Books [Client] with the given API key.
func New(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "googlebooks", opts...)
	return &Client{BaseClient: bc, apiKey: apiKey}
}

// get sends a GET request for path with the API key added to params and decodes the JSON response into v.
func (c *Client) get(ctx context.Context, path string, params url.Values, v any) error {
	if params == nil {
		params = url.Values{}
	}
	params.Set("key", c.apiKey)

	u := c.BaseURL() + path + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("googlebooks: create request: invalid request URL")
		}
		return fmt.Errorf("googlebooks: create request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("googlebooks: request: %w", transportCause(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("googlebooks: read response: %w", transportCause(err))
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("googlebooks: decode response: %w", transportCause(err))
	}
	return nil
}

// post sends a body-less POST request for path with the API key added to params.
func (c *Client) post(ctx context.Context, path string, params url.Values) error {
	if params == nil {
		params = url.Values{}
	}
	params.Set("key", c.apiKey)

	u := c.BaseURL() + path + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("googlebooks: create request: invalid request URL")
		}
		return fmt.Errorf("googlebooks: create request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("googlebooks: request: %w", transportCause(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("googlebooks: read response: %w", transportCause(err))
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}
	return nil
}

// Search searches for volumes by query string.
func (c *Client) Search(ctx context.Context, query string) (*VolumesResponse, error) {
	params := url.Values{}
	params.Set("q", query)
	var resp VolumesResponse
	if err := c.get(ctx, "/volumes", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// encodeSearchParams sets query parameters from non-empty SearchParams fields.
func encodeSearchParams(p *SearchParams) url.Values {
	params := url.Values{}
	if p == nil {
		return params
	}
	if p.Query != "" {
		params.Set("q", p.Query)
	}
	if p.StartIndex > 0 {
		params.Set("startIndex", strconv.Itoa(p.StartIndex))
	}
	if p.MaxResults > 0 {
		params.Set("maxResults", strconv.Itoa(p.MaxResults))
	}
	if p.PrintType != "" {
		params.Set("printType", p.PrintType)
	}
	if p.OrderBy != "" {
		params.Set("orderBy", p.OrderBy)
	}
	if p.Filter != "" {
		params.Set("filter", p.Filter)
	}
	if p.LangRestrict != "" {
		params.Set("langRestrict", p.LangRestrict)
	}
	if p.Projection != "" {
		params.Set("projection", p.Projection)
	}
	return params
}

// SearchWithParams searches for volumes with detailed parameters.
func (c *Client) SearchWithParams(ctx context.Context, p *SearchParams) (*VolumesResponse, error) {
	params := encodeSearchParams(p)
	var resp VolumesResponse
	if err := c.get(ctx, "/volumes", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetVolume returns a single volume by ID.
func (c *Client) GetVolume(ctx context.Context, id string) (*Volume, error) {
	var resp Volume
	if err := c.get(ctx, "/volumes/"+url.PathEscape(id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserBookshelves returns public bookshelves for a user.
func (c *Client) GetUserBookshelves(ctx context.Context, userID string) (*BookshelvesResponse, error) {
	var resp BookshelvesResponse
	if err := c.get(ctx, "/users/"+url.PathEscape(userID)+"/bookshelves", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserBookshelf returns a single public bookshelf for a user.
func (c *Client) GetUserBookshelf(ctx context.Context, userID string, shelfID int) (*Bookshelf, error) {
	var resp Bookshelf
	if err := c.get(ctx, "/users/"+url.PathEscape(userID)+"/bookshelves/"+strconv.Itoa(shelfID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserBookshelfVolumes returns volumes on a public bookshelf.
func (c *Client) GetUserBookshelfVolumes(ctx context.Context, userID string, shelfID, startIndex, maxResults int) (*VolumesResponse, error) {
	params := url.Values{}
	if startIndex > 0 {
		params.Set("startIndex", strconv.Itoa(startIndex))
	}
	if maxResults > 0 {
		params.Set("maxResults", strconv.Itoa(maxResults))
	}
	var resp VolumesResponse
	if err := c.get(ctx, "/users/"+url.PathEscape(userID)+"/bookshelves/"+strconv.Itoa(shelfID)+"/volumes", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetVolumeAssociatedList returns volumes associated with the given volume.
// association can be "end-of-sample" or "end-of-volume".
func (c *Client) GetVolumeAssociatedList(ctx context.Context, volumeID, association string) (*VolumesResponse, error) {
	params := url.Values{}
	if association != "" {
		params.Set("association", association)
	}
	var resp VolumesResponse
	if err := c.get(ctx, "/volumes/"+url.PathEscape(volumeID)+"/associated", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMyLibraryBookshelves returns bookshelves for the authenticated user.
// Requires OAuth2 access token set via WithHTTPClient.
func (c *Client) GetMyLibraryBookshelves(ctx context.Context) (*BookshelvesResponse, error) {
	var resp BookshelvesResponse
	if err := c.get(ctx, "/mylibrary/bookshelves", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMyLibraryBookshelf returns a single bookshelf for the authenticated user.
func (c *Client) GetMyLibraryBookshelf(ctx context.Context, shelfID int) (*Bookshelf, error) {
	var resp Bookshelf
	if err := c.get(ctx, "/mylibrary/bookshelves/"+strconv.Itoa(shelfID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMyLibraryBookshelfVolumes returns volumes on an authenticated user's bookshelf.
func (c *Client) GetMyLibraryBookshelfVolumes(ctx context.Context, shelfID, startIndex, maxResults int) (*VolumesResponse, error) {
	params := url.Values{}
	if startIndex > 0 {
		params.Set("startIndex", strconv.Itoa(startIndex))
	}
	if maxResults > 0 {
		params.Set("maxResults", strconv.Itoa(maxResults))
	}
	var resp VolumesResponse
	if err := c.get(ctx, "/mylibrary/bookshelves/"+strconv.Itoa(shelfID)+"/volumes", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AddVolumeToBookshelf adds a volume to an authenticated user's bookshelf.
func (c *Client) AddVolumeToBookshelf(ctx context.Context, shelfID int, volumeID string) error {
	params := url.Values{}
	params.Set("volumeId", volumeID)
	return c.post(ctx, "/mylibrary/bookshelves/"+strconv.Itoa(shelfID)+"/addVolume", params)
}

// RemoveVolumeFromBookshelf removes a volume from an authenticated user's bookshelf.
func (c *Client) RemoveVolumeFromBookshelf(ctx context.Context, shelfID int, volumeID string) error {
	params := url.Values{}
	params.Set("volumeId", volumeID)
	return c.post(ctx, "/mylibrary/bookshelves/"+strconv.Itoa(shelfID)+"/removeVolume", params)
}

// ClearBookshelf removes all volumes from an authenticated user's bookshelf.
func (c *Client) ClearBookshelf(ctx context.Context, shelfID int) error {
	return c.post(ctx, "/mylibrary/bookshelves/"+strconv.Itoa(shelfID)+"/clearVolumes", nil)
}

// GetMyLibraryAnnotations returns annotations (highlights, notes) for the authenticated user.
func (c *Client) GetMyLibraryAnnotations(ctx context.Context, volumeID string, startIndex, maxResults int) (*AnnotationsResponse, error) {
	params := url.Values{}
	if volumeID != "" {
		params.Set("volumeId", volumeID)
	}
	if startIndex > 0 {
		params.Set("startIndex", strconv.Itoa(startIndex))
	}
	if maxResults > 0 {
		params.Set("maxResults", strconv.Itoa(maxResults))
	}
	var resp AnnotationsResponse
	if err := c.get(ctx, "/mylibrary/annotations", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMyLibraryReadingPositions returns reading positions for the authenticated user.
func (c *Client) GetMyLibraryReadingPositions(ctx context.Context, volumeID string) (*ReadingPosition, error) {
	var resp ReadingPosition
	if err := c.get(ctx, "/mylibrary/readingpositions/"+url.PathEscape(volumeID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSeries returns information about a series by series ID.
func (c *Client) GetSeries(ctx context.Context, seriesID string) (*SeriesResponse, error) {
	params := url.Values{}
	params.Set("series_id", seriesID)
	var resp SeriesResponse
	if err := c.get(ctx, "/series/get", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSeriesMembers returns volumes belonging to a series.
func (c *Client) GetSeriesMembers(ctx context.Context, seriesID string) (*VolumesResponse, error) {
	params := url.Values{}
	params.Set("series_id", seriesID)
	var resp VolumesResponse
	if err := c.get(ctx, "/series/membership/get", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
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
