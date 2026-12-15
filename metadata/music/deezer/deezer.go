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
		return fmt.Errorf("deezer: decode response: %w", err)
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
			err = errors.Join(err, fmt.Errorf("deezer: close response body: %w", cerr))
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("deezer: read response: %w", err)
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

// transportCause returns the cause of a failed request, rebuilt from parts that cannot repeat the request URL, with the timeout and temporary answers and the context and EOF matches of the original cause.
// Why: url.Error repeats the request URL, whose query may hold an API key; a redirect or a custom transport can put it into other causes too, such as a malformed Location, the host of a failed lookup or any text field of a network error.
func transportCause(err error) error {
	tree := causeTree(err)
	for i, node := range tree {
		if _, ok := node.err.(*url.Error); ok { //nolint:errorlint // Why: causeTree lists each cause; errors.As would read past a typed nil.
			original := below(tree, i)
			timeout := timeoutAnswer(tree, i)
			temporary := temporaryAnswer(node, timeout)
			return netAnswered(classified(rebuiltCause(original), timeout, original), timeout, temporary)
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

// heldValue is a value typedNil reads, and whether it sits in an embedded field or below one.
type heldValue struct {
	value    reflect.Value
	embedded bool
}

// typedNil reports whether err holds a nil pointer, interface, map, slice, channel or function, itself or embedded in its struct at any depth, whether an error embedded there has a typed nil cause, or whether it embeds more values than it reads.
// Why: a struct promotes the methods of an embedded error, and they panic when that error or a cause they ask is a typed nil.
func typedNil(err error) bool {
	stack := []heldValue{{value: reflect.ValueOf(err)}}
	for visits := 0; len(stack) > 0 && visits < maxCauses; visits++ {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if nilable(top.value.Kind()) && top.value.IsNil() {
			return true
		}
		stack = append(stack, heldBelow(top)...)
	}
	return len(stack) > 0
}

// heldBelow returns the target of a pointer or interface h, or the embedded fields of a struct h and, when h is itself embedded, the causes it holds in error fields.
func heldBelow(h heldValue) []heldValue {
	k := h.value.Kind()
	if k == reflect.Pointer || k == reflect.Interface {
		return []heldValue{{value: h.value.Elem(), embedded: h.embedded}}
	}
	if k != reflect.Struct {
		return nil
	}
	var below []heldValue
	for i := range h.value.NumField() {
		field := h.value.Type().Field(i)
		// Why: an error without a cause is complete, so a nil error field is no typed nil.
		cause := h.embedded && hasCause(h.value.Field(i))
		if field.Anonymous && promotes(field.Type) || cause {
			below = append(below, heldValue{value: h.value.Field(i), embedded: true})
		}
	}
	return below
}

// hasCause reports whether a field holds a non-nil error interface, including one that holds a typed nil.
func hasCause(field reflect.Value) bool {
	return field.Kind() == reflect.Interface && field.Type().Implements(reflect.TypeFor[error]()) && !field.IsNil()
}

// promotes reports whether a field of type t, when embedded, gives its struct a method the sanitizer or errors.Is and errors.As call.
// Why: a nil embedded field without such a method is never read, so the error around it stays readable.
func promotes(t reflect.Type) bool {
	if t.Kind() != reflect.Interface && t.Kind() != reflect.Pointer {
		t = reflect.PointerTo(t)
	}
	// Why: each interface carries one method with its full signature, so a method of that name with another signature does not count.
	called := [...]reflect.Type{
		reflect.TypeFor[interface{ Error() string }](),
		reflect.TypeFor[interface{ Unwrap() error }](),
		reflect.TypeFor[interface{ Unwrap() []error }](),
		reflect.TypeFor[interface{ Timeout() bool }](),
		reflect.TypeFor[interface{ Temporary() bool }](),
		reflect.TypeFor[interface{ Is(error) bool }](),
		reflect.TypeFor[interface{ As(any) bool }](),
	}
	for _, method := range called {
		if t.Implements(method) {
			return true
		}
	}
	return false
}

// nilable reports whether a value of kind k can be nil.
func nilable(k reflect.Kind) bool {
	return k == reflect.Pointer || k == reflect.Interface || k == reflect.Map || k == reflect.Slice || k == reflect.Chan || k == reflect.Func || k == reflect.UnsafePointer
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

// rebuiltCause returns the causes in tree rebuilt from parts that cannot repeat the request URL, in their original nesting and order, or what withheldOr returns when none is kept.
// Why: a custom transport can join any causes at any level; rebuilding each cause over its own rebuilt causes keeps every kept cause in its branch, where selecting some would drop the others.
func rebuiltCause(tree []causeNode) error {
	built := make([]error, len(tree))
	for i := len(tree) - 1; i >= 0; i-- {
		built[i] = rebuiltNode(tree, i, keptBelow(tree, i, built))
	}
	return withheldOr(joined(keptBelow(tree, -1, built)), tree)
}

// classified returns cause, or a transportError around it when the original causes gave another timeout answer, through a Timeout method or through net.Error, or matched a keptSentinels entry that cause does not.
func classified(cause error, timeout bool, original []causeNode) error {
	missing := missingSentinels(cause, original)
	if timeout == timeoutOf(cause) && timeout == netTimeoutOf(cause) && len(missing) == 0 {
		return cause
	}
	return &transportError{cause: cause, timeout: timeout, temporary: timeout, sentinels: missing}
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
	return &transportError{cause: kept, timeout: timeout, temporary: timeout}
}

// missingSentinels returns the keptSentinels entries that original matches and cause, which may be nil, does not.
func missingSentinels(cause error, original []causeNode) []error {
	missing := make([]error, 0, 5)
	for _, known := range keptSentinels() {
		if treeMatches(original, known) && !errors.Is(cause, known) {
			missing = append(missing, known)
		}
	}
	return missing
}

// netAnswered returns cause, or a transportError around it when the first net.Error in it does not answer the temporary question as the url.Error it replaces does.
func netAnswered(cause error, timeout, temporary bool) error {
	var netErr net.Error
	if errors.As(cause, &netErr) && temporaryOf(netErr) == temporary {
		return cause
	}
	return &transportError{cause: cause, timeout: timeout, temporary: temporary}
}

// temporaryAnswer returns what the Temporary method of node.err returns when node is clean, false when node is clean without the method, else timeout.
func temporaryAnswer(node causeNode, timeout bool) bool {
	if !node.clean {
		// Why: a method of a cause that holds a typed nil can panic, so an unclean cause is never asked.
		return timeout
	}
	asker, ok := node.err.(interface{ Temporary() bool })
	return ok && asker.Temporary()
}

// temporaryOf returns the Temporary answer of asker, a net.Error whose own interface marks the method deprecated.
func temporaryOf(asker interface{ Temporary() bool }) bool { return asker.Temporary() }

// transportError is a rebuilt cause that keeps the timeout and temporary answers and the sentinel matches of the original cause.
type transportError struct {
	cause     error
	timeout   bool
	temporary bool
	sentinels []error
}

// Error returns the text of the rebuilt cause.
func (e *transportError) Error() string { return e.cause.Error() }

// Timeout reports whether the original cause was a timeout.
func (e *transportError) Timeout() bool { return e.timeout }

// Temporary reports whether the original cause was temporary.
func (e *transportError) Temporary() bool { return e.temporary }

// Unwrap returns the rebuilt cause alone, or a join of it and the sentinels the original cause matched that it does not.
// Why: a lone cause behind an Unwrap() []error looks like a join, and errors.Unwrap stops before it.
func (e *transportError) Unwrap() error {
	if len(e.sentinels) == 0 {
		return e.cause
	}
	return errors.Join(append([]error{e.cause}, e.sentinels...)...)
}

// keptBelow returns the rebuilt causes in built that are not nil, of the causes directly below tree[i], or of the top causes of tree when i is -1, in original order.
func keptBelow(tree []causeNode, i int, built []error) []error {
	if len(tree) == 0 {
		return nil
	}
	start, end, depth := 0, len(tree), tree[0].depth
	if i >= 0 {
		start, end, depth = i+1, i+1+len(below(tree, i)), tree[i].depth+1
	}
	kept := make([]error, 0, 2)
	for j := start; j < end; j++ {
		if tree[j].depth == depth && built[j] != nil {
			kept = append(kept, built[j])
		}
	}
	return kept
}

// joined returns the errors in errs that are not nil: nil when none is left, the error itself when one is left, else their join.
func joined(errs []error) error {
	kept := make([]error, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			kept = append(kept, err)
		}
	}
	if len(kept) == 1 {
		return kept[0]
	}
	return errors.Join(kept...)
}

// rebuiltNode returns tree[i] rebuilt over kept, its own rebuilt causes: a dial, syscall or DNS error with known parts, a kept errno, nil for any other errno, or what rebuiltOther returns for any other cause.
func rebuiltNode(tree []causeNode, i int, kept []error) error {
	inner := joined(kept)
	switch e := tree[i].err.(type) { //nolint:errorlint // Why: causeTree lists each cause; errors.As would read past a typed nil.
	case *net.OpError:
		return rebuiltDial(tree, i, e, inner)
	case *os.SyscallError:
		return rebuiltSyscall(tree, i, e, inner)
	case *net.DNSError:
		return rebuiltDNS(e, inner, below(tree, i))
	case syscall.Errno:
		if keptErrno(e) {
			return e
		}
		return nil
	}
	return rebuiltOther(tree[i].err, kept)
}

// rebuiltOther returns err when it is a kept sentinel, a join of kept when err holds several causes and kept is not empty, else kept joined, or nil.
// Why: a join stays a join even with one kept cause, so a caller that looks for it still finds it; a single-cause wrapper adds none.
func rebuiltOther(err error, kept []error) error {
	for _, known := range keptSentinels() {
		if err == known { //nolint:errorlint // Why: causeTree lists each cause; errors.Is would read past a typed nil.
			return known
		}
	}
	if _, multi := err.(interface{ Unwrap() []error }); multi && len(kept) > 0 {
		return errors.Join(kept...)
	}
	return joined(kept)
}

// rebuiltDial returns opErr, the dial error at i in tree, with known words, port-only addresses and, as its cause, inner, classified against its own original causes, answering Temporary as opErr does.
func rebuiltDial(tree []causeNode, i int, opErr *net.OpError, inner error) error {
	op := knownWord(opErr.Op, "dial", "read", "write", "close", "proxyconnect", "local error", "remote error")
	network := knownWord(opErr.Net, "tcp", "tcp4", "tcp6", "udp", "udp4", "udp6", "ip", "ip4", "ip6", "unix")
	sub := below(tree, i)
	timeout := timeoutAnswer(tree, i)
	// Why: errors.As hands callers this dial error, so its cause keeps the original's timeout and temporary answers.
	rebuilt := &net.OpError{Op: op, Net: network, Source: portAddr(opErr.Source), Addr: portAddr(opErr.Addr), Err: levelCause(withheldOr(inner, sub), timeout, sub)}
	if want := temporaryAnswer(tree[i], timeout); rebuilt.Temporary() != want {
		rebuilt.Err = &transportError{cause: rebuilt.Err, timeout: timeout, temporary: want}
	}
	return rebuilt
}

// rebuiltSyscall returns sysErr, the syscall error at i in tree, with a known name and, as its cause, inner, classified against its own original causes.
func rebuiltSyscall(tree []causeNode, i int, sysErr *os.SyscallError, inner error) error {
	name := knownWord(sysErr.Syscall, "connect", "connectex", "read", "write", "wsarecv", "wsasend", "recvfrom", "sendto", "socket", "setsockopt", "getsockopt")
	sub := below(tree, i)
	// Why: errors.As hands callers this syscall error, so its cause keeps the original's timeout answer.
	return &os.SyscallError{Syscall: name, Err: levelCause(withheldOr(inner, sub), timeoutAnswer(tree, i), sub)}
}

// rebuiltDNS returns dnsErr without its host and server, with a known text, its own flags and, as its cause, inner joined with the kept sentinels that sub, its original causes, matches and inner does not.
func rebuiltDNS(dnsErr *net.DNSError, inner error, sub []causeNode) error {
	text := knownWord(dnsErr.Err, "no such host", "server misbehaving", "i/o timeout", "lame referral", "no answer from DNS server", "cannot unmarshal DNS message", "invalid DNS response", "no suitable address found")
	unwrap := joined(append([]error{inner}, missingSentinels(inner, sub)...))
	// Why: levelCause and classified keep a wrapper's own timeout answer on the error they return, so the DNS error keeps its own flag.
	return &net.DNSError{Err: text, Name: "(host withheld)", IsTimeout: dnsErr.IsTimeout, IsTemporary: dnsErr.IsTemporary, IsNotFound: dnsErr.IsNotFound, UnwrapErr: unwrap}
}

// keptErrno reports whether errno is below 1<<16, as Linux and Windows socket errors are, or is syscall.ECONNREFUSED, which Windows Go sets at 1<<29 and above.
// Why: a larger value can carry key bytes into the text and errors.As, so it is left out.
func keptErrno(errno syscall.Errno) bool {
	return errno < 1<<16 || errno == syscall.ECONNREFUSED
}

// withheldOr returns inner, or when it is nil the sentinels that tree matches, or a withheldError that keeps the timeout signal of tree.
func withheldOr(inner error, tree []causeNode) error {
	if inner != nil {
		return inner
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
