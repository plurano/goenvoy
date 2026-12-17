package googlebooks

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
		return fmt.Errorf("googlebooks: decode response: %w", decodeCause(err, v))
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
	publicCause
	timeout, temporary bool
}

// publicCause retains safe matches without masking a joined network error.
type publicCause struct {
	class  string
	causes []error
	match  func(error) bool
}

// Error returns the failure class.
func (e *publicCause) Error() string { return e.class }

// Timeout reports the selected network or timeout-only answer, using trusted flags after truncation.
func (e *withheldError) Timeout() bool { return e.timeout }

// Temporary reports the network or temporary-only answer, using trusted flags after truncation.
func (e *withheldError) Temporary() bool { return e.temporary }

// Is consults the private snapshot without exposing its nodes to formatting, As or Unwrap.
func (e *publicCause) Is(target error) (match bool) {
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: a foreign Is method can panic on the caller's target.
			match = false
		}
	}()
	return e.match != nil && e.match(target)
}

// Unwrap exposes a single cause directly and joins independent causes in fixed order.
func (e *publicCause) Unwrap() error {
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
	failure.classify(err, false, nil)
	return &failure
}

// decodeCause exposes only rebuilt JSON errors from the bounded walk.
func decodeCause(err error, dst any) error {
	var failure withheldError
	if failure.classify(err, true, dst) {
		return &failure
	}
	return &failure.publicCause
}

// jsonMatch checks one visited node and allows custom matches only after a complete walk.
func jsonMatch[T error](node error, complete bool) T {
	direct, ok := node.(T) //nolint:errorlint // Why: errors.As would traverse the original children again.
	if ok || !complete {
		return direct
	}
	var supplied T
	if customAs(node, &supplied) {
		return supplied
	}
	return direct
}

// jsonCauses rebuilds each matching decoder error in visitation order.
func (w *transportWalk) jsonCauses(dst any) []error {
	var causes []error
	for _, node := range w.nodes {
		if orig := jsonMatch[*json.SyntaxError](node, w.complete); orig != nil {
			causes = append(causes, &json.SyntaxError{Offset: orig.Offset})
		}
		if orig := jsonMatch[*json.UnmarshalTypeError](node, w.complete); orig != nil {
			causes = append(causes, jsonTypeCause(orig, dst))
		}
		if orig := jsonMatch[*json.UnmarshalFieldError](node, w.complete); orig != nil { //nolint:staticcheck // Why: custom decoders can still return this deprecated error.
			causes = append(causes, &json.UnmarshalFieldError{Type: jsonErrorType(orig.Type, dst)}) //nolint:staticcheck // Why: preserve errors.As compatibility without response fields.
		}
		if orig := jsonMatch[*json.InvalidUnmarshalError](node, w.complete); orig != nil {
			causes = append(causes, &json.InvalidUnmarshalError{Type: jsonErrorType(orig.Type, dst)})
		}
	}
	return causes
}

// jsonTypeCause keeps exact kind names and omits literals and field paths.
func jsonTypeCause(orig *json.UnmarshalTypeError, dst any) error {
	if orig == nil {
		return nil
	}
	cause := &json.UnmarshalTypeError{Type: jsonErrorType(orig.Type, dst), Offset: orig.Offset}
	switch orig.Value {
	case "bool", "number", "string", "array", "object", "null":
		cause.Value = orig.Value
	}
	return cause
}

// jsonErrorType preserves runtime types whose printed form cannot include anonymous struct tags.
func jsonErrorType(t reflect.Type, dst any) reflect.Type {
	// Why: even Name can panic on a foreign implementation embedding a nil reflect.Type.
	if reflect.TypeOf(t) != reflect.TypeOf(reflect.TypeOf(0)) || reflect.ValueOf(t).IsNil() {
		return reflect.TypeOf(dst)
	}
	nodes := []reflect.Type{t}
	for i := 0; i < len(nodes); i++ {
		node := nodes[i]
		if node.Name() != "" {
			continue
		}
		nodes = appendTypeChildren(nodes, node)
		if nodes == nil || len(nodes) > transportLimit {
			return reflect.TypeOf(dst)
		}
	}
	return t
}

// appendTypeChildren rejects unnamed structs and bounds wide function signatures before copying.
func appendTypeChildren(nodes []reflect.Type, t reflect.Type) []reflect.Type {
	switch t.Kind() {
	case reflect.Invalid, reflect.Struct:
		return nil
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.Interface, reflect.String, reflect.UnsafePointer:
		return nodes
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Chan:
		return append(nodes, t.Elem())
	case reflect.Map:
		return append(nodes, t.Key(), t.Elem())
	case reflect.Func:
		if t.NumIn()+t.NumOut() > transportLimit-len(nodes) {
			return nil
		}
		for i := range t.NumIn() {
			nodes = append(nodes, t.In(i))
		}
		for i := range t.NumOut() {
			nodes = append(nodes, t.Out(i))
		}
		return nodes
	}
	return nil
}

// classify reports whether the walk found network flags. After a panic, the matcher
// retains visited identities and errno aliases. If the walk completed, it can still
// call foreign Is methods, even after a panic in Timeout.
func (e *withheldError) classify(err error, decoding bool, dst any) (hasFlags bool) {
	var walk transportWalk
	e.match = walk.matches
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: foreign methods can dereference typed nils (principles rule 1).
			*e = withheldError{publicCause: publicCause{class: "connection failed", match: e.match}}
			hasFlags = false
		}
	}()

	walk.visit(err)
	e.timeout, e.temporary, hasFlags = walk.networkAnswers()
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
		e.causes = walk.jsonCauses(dst)
	}
	return hasFlags
}

// transportLimit bounds each error walk and each JSON type tree.
const transportLimit = 64

// transportWalk records visited nodes in depth-first order and trusted flags on truncation.
type transportWalk struct {
	nodes                        []error
	complete, timeout, temporary bool
}

// networkAnswers prefers the first network error and otherwise checks each flag independently.
func (w *transportWalk) networkAnswers() (timeout, temporary, found bool) {
	if !w.complete {
		return w.timeout, w.temporary, true
	}
	var network net.Error
	if w.as(&network) && network != nil {
		var retry interface{ Temporary() bool } = network
		return network.Timeout(), retry.Temporary(), true
	}
	var timer interface{ Timeout() bool }
	var retry interface{ Temporary() bool }
	if w.as(&timer) && timer != nil {
		timeout, found = timer.Timeout(), true
	}
	if w.as(&retry) && retry != nil {
		temporary, found = retry.Temporary(), true
	}
	return timeout, temporary, found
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

// assignNode checks flag interfaces and concrete network causes on a single node.
func assignNode(node error, target any, complete bool) bool {
	var ok bool
	switch p := target.(type) {
	case *net.Error:
		*p, ok = node.(net.Error) //nolint:errorlint // Why: match only this wrapper.
	case *interface{ Timeout() bool }:
		*p, ok = node.(interface{ Timeout() bool })
	case *interface{ Temporary() bool }:
		*p, ok = node.(interface{ Temporary() bool })
	default:
		return assignNetworkCause(node, target, complete)
	}
	return ok
}

// assignNetworkCause cuts links that would restart an incomplete walk.
func assignNetworkCause(node error, target any, complete bool) bool {
	var ok bool
	switch p := target.(type) {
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
	case *interface{ Temporary() bool }:
		if flags := incompleteAnswers(*p); flags != nil {
			*p = flags
		}
	default:
		checkSuppliedCause(target)
	}
}

// checkSuppliedCause keeps only bounded timeout answers on cyclic or overlong network causes.
func checkSuppliedCause(target any) {
	switch p := target.(type) {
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
func incompleteAnswers(value any) *withheldError {
	walk := boundedTransport(value)
	if walk.complete {
		return nil
	}
	return &withheldError{publicCause: publicCause{class: "connection failed"}, timeout: walk.timeout, temporary: walk.temporary}
}

// visit records each identity before Unwrap and bounds both visits and pending children.
func (w *transportWalk) visit(current any) {
	w.nodes = make([]error, 0, transportLimit)
	var pending []error
	for steps := range transportLimit {
		// Why: a supplied flag method can accompany Unwrap without implementing error.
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
