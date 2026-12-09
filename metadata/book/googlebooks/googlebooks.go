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
		return fmt.Errorf("googlebooks: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("googlebooks: decode response: %w", err)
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
		return fmt.Errorf("googlebooks: read response: %w", err)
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
// Why: url.Error repeats the request URL, whose query holds the API key; a redirect or a custom transport can put it into other causes too, such as a malformed Location, the host of a failed lookup or any text field of a network error.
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
