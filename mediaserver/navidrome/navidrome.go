package navidrome

import (
	"context"
	"crypto/md5" // #nosec G501 -- required by the Subsonic authentication protocol.
	"crypto/rand"
	"encoding/hex"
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
	"time"
)

const (
	apiVersion       = "1.16.1"
	clientName       = "goenvoy"
	saltLength       = 12
	defaultTimeout   = 30 * time.Second
	defaultUserAgent = "goenvoy/0.0.1"
)

// Client is a Navidrome/Subsonic API client.
type Client struct {
	baseURL   string
	username  string
	password  string
	userAgent string
	http      *http.Client
}

// Option configures the Client.
type Option func(*Client)

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(c *http.Client) Option {
	return func(cl *Client) { cl.http = c }
}

// WithUserAgent sets the User-Agent header for all requests.
func WithUserAgent(ua string) Option {
	return func(cl *Client) { cl.userAgent = ua }
}

// APIError is returned when the API responds with a non-2xx HTTP status.
type APIError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("navidrome: %s: %s", e.Status, e.Body)
}

// New creates a new Navidrome client.
//
// The baseURL should include the protocol and host (e.g. "http://localhost:4533").
// Authentication uses Subsonic token-based auth (md5(password + salt)), which the
// Subsonic protocol mandates. MD5 is broken: anyone who reads a request URL can
// replay its token and attack the password offline, so use an https baseURL and a
// password not shared with other services.
// It returns an error if baseURL is not a valid HTTP/HTTPS URL.
func New(baseURL, username, password string, opts ...Option) (*Client, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	u, err := url.Parse(baseURL)
	if err != nil {
		// Why: message omits the URL because url.Parse errors repeat the input, which may hold a password or key.
		return nil, errors.New("navidrome: invalid base URL")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("navidrome: invalid base URL: must be http(s) with a host")
	}

	c := &Client{
		baseURL:   baseURL,
		username:  username,
		password:  password,
		userAgent: defaultUserAgent,
		http:      &http.Client{Timeout: defaultTimeout, Transport: sharedTransport},
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// authParams returns the common authentication query parameters.
func (c *Client) authParams() (url.Values, error) {
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("navidrome: generate salt: %w", err)
	}
	s := hex.EncodeToString(salt)
	// nosemgrep: go.lang.security.audit.crypto.use_of_weak_crypto.use-of-md5 -- Subsonic mandates MD5(password+salt).
	h := md5.Sum([]byte(c.password + s)) // #nosec G401 -- required by the Subsonic authentication protocol.
	t := hex.EncodeToString(h[:])

	params := url.Values{}
	params.Set("u", c.username)
	params.Set("t", t)
	params.Set("s", s)
	params.Set("v", apiVersion)
	params.Set("c", clientName)
	params.Set("f", "json")
	return params, nil
}

// decodeSubsonicResponse verifies HTTP status and unpacks a Subsonic response envelope.
func decodeSubsonicResponse(resp *http.Response, body []byte) (*responseBody, error) {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}

	var sr subsonicResponse
	if err := json.Unmarshal(body, &sr); err != nil {
		return nil, fmt.Errorf("navidrome: decode response: %w", err)
	}

	if sr.Response.Status != "ok" {
		if sr.Response.Error != nil {
			return nil, sr.Response.Error
		}
		return nil, fmt.Errorf("navidrome: unexpected status %q", sr.Response.Status)
	}

	return &sr.Response, nil
}

// get builds and sends an authenticated GET request for an API method.
func (c *Client) get(ctx context.Context, method string, extra url.Values) (*responseBody, error) {
	params, err := c.authParams()
	if err != nil {
		return nil, err
	}
	for k, vs := range extra {
		for _, v := range vs {
			params.Add(k, v)
		}
	}

	u := c.baseURL + "/rest/" + method + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return nil, errors.New("navidrome: build request: invalid request URL")
		}
		return nil, fmt.Errorf("navidrome: build request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("navidrome: GET %s: %w", method, transportCause(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("navidrome: read response: %w", err)
	}

	return decodeSubsonicResponse(resp, body)
}

// Ping tests connectivity with the server.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.get(ctx, "ping", nil)
	return err
}

// GetArtists returns all artists.
func (c *Client) GetArtists(ctx context.Context) (*ArtistsID3, error) {
	r, err := c.get(ctx, "getArtists", nil)
	if err != nil {
		return nil, err
	}
	return r.Artists, nil
}

// GetArtist returns a single artist by ID including their albums.
func (c *Client) GetArtist(ctx context.Context, id string) (*ArtistID3, error) {
	p := url.Values{}
	p.Set("id", id)
	r, err := c.get(ctx, "getArtist", p)
	if err != nil {
		return nil, err
	}
	return r.Artist, nil
}

// GetAlbum returns a single album by ID including its songs.
func (c *Client) GetAlbum(ctx context.Context, id string) (*AlbumID3, error) {
	p := url.Values{}
	p.Set("id", id)
	r, err := c.get(ctx, "getAlbum", p)
	if err != nil {
		return nil, err
	}
	return r.Album, nil
}

// GetAlbumList2 returns a list of albums by type (e.g. "newest", "random", "recent",
// "frequent", "starred", "alphabeticalByName", "alphabeticalByArtist", "byYear", "byGenre").
func (c *Client) GetAlbumList2(ctx context.Context, listType string, size, offset int) ([]AlbumID3, error) {
	p := url.Values{}
	p.Set("type", listType)
	p.Set("size", strconv.Itoa(size))
	p.Set("offset", strconv.Itoa(offset))
	r, err := c.get(ctx, "getAlbumList2", p)
	if err != nil {
		return nil, err
	}
	if r.AlbumList2 == nil {
		return nil, nil
	}
	return r.AlbumList2.Album, nil
}

// GetSong returns a single song by ID.
func (c *Client) GetSong(ctx context.Context, id string) (*Song, error) {
	p := url.Values{}
	p.Set("id", id)
	r, err := c.get(ctx, "getSong", p)
	if err != nil {
		return nil, err
	}
	return r.Song, nil
}

// GetRandomSongs returns random songs.
func (c *Client) GetRandomSongs(ctx context.Context, size int) ([]Song, error) {
	p := url.Values{}
	p.Set("size", strconv.Itoa(size))
	r, err := c.get(ctx, "getRandomSongs", p)
	if err != nil {
		return nil, err
	}
	if r.RandomSongs == nil {
		return nil, nil
	}
	return r.RandomSongs.Song, nil
}

// GetTopSongs returns top songs for a given artist name.
func (c *Client) GetTopSongs(ctx context.Context, artist string, count int) ([]Song, error) {
	p := url.Values{}
	p.Set("artist", artist)
	p.Set("count", strconv.Itoa(count))
	r, err := c.get(ctx, "getTopSongs", p)
	if err != nil {
		return nil, err
	}
	if r.TopSongs == nil {
		return nil, nil
	}
	return r.TopSongs.Song, nil
}

// Search3 searches for artists, albums, and songs matching a query.
func (c *Client) Search3(ctx context.Context, query string, artistCount, albumCount, songCount int) (*SearchResult3, error) {
	p := url.Values{}
	p.Set("query", query)
	p.Set("artistCount", strconv.Itoa(artistCount))
	p.Set("albumCount", strconv.Itoa(albumCount))
	p.Set("songCount", strconv.Itoa(songCount))
	r, err := c.get(ctx, "search3", p)
	if err != nil {
		return nil, err
	}
	return r.SearchResult, nil
}

// GetPlaylists returns all playlists.
func (c *Client) GetPlaylists(ctx context.Context) ([]Playlist, error) {
	r, err := c.get(ctx, "getPlaylists", nil)
	if err != nil {
		return nil, err
	}
	if r.Playlists == nil {
		return nil, nil
	}
	return r.Playlists.Playlist, nil
}

// GetPlaylist returns a single playlist by ID including its entries.
func (c *Client) GetPlaylist(ctx context.Context, id string) (*Playlist, error) {
	p := url.Values{}
	p.Set("id", id)
	r, err := c.get(ctx, "getPlaylist", p)
	if err != nil {
		return nil, err
	}
	return r.Playlist, nil
}

// GetNowPlaying returns what is currently being played.
func (c *Client) GetNowPlaying(ctx context.Context) ([]NowPlayingEntry, error) {
	r, err := c.get(ctx, "getNowPlaying", nil)
	if err != nil {
		return nil, err
	}
	if r.NowPlaying == nil {
		return nil, nil
	}
	return r.NowPlaying.Entry, nil
}

// GetGenres returns all genres.
func (c *Client) GetGenres(ctx context.Context) ([]Genre, error) {
	r, err := c.get(ctx, "getGenres", nil)
	if err != nil {
		return nil, err
	}
	if r.Genres == nil {
		return nil, nil
	}
	return r.Genres.Genre, nil
}

// GetScanStatus returns the current media library scan status.
func (c *Client) GetScanStatus(ctx context.Context) (*ScanStatus, error) {
	r, err := c.get(ctx, "getScanStatus", nil)
	if err != nil {
		return nil, err
	}
	return r.ScanStatus, nil
}

// StartScan initiates a media library scan.
func (c *Client) StartScan(ctx context.Context) (*ScanStatus, error) {
	r, err := c.get(ctx, "startScan", nil)
	if err != nil {
		return nil, err
	}
	return r.ScanStatus, nil
}

// Scrobble registers the playback of a song.
func (c *Client) Scrobble(ctx context.Context, id string, submission bool) error {
	p := url.Values{}
	p.Set("id", id)
	if submission {
		p.Set("submission", "true")
	} else {
		p.Set("submission", "false")
	}
	_, err := c.get(ctx, "scrobble", p)
	return err
}

// Star stars a song, album, or artist.
func (c *Client) Star(ctx context.Context, id, albumID, artistID string) error {
	p := url.Values{}
	if id != "" {
		p.Set("id", id)
	}
	if albumID != "" {
		p.Set("albumId", albumID)
	}
	if artistID != "" {
		p.Set("artistId", artistID)
	}
	_, err := c.get(ctx, "star", p)
	return err
}

// Unstar removes a star from a song, album, or artist.
func (c *Client) Unstar(ctx context.Context, id, albumID, artistID string) error {
	p := url.Values{}
	if id != "" {
		p.Set("id", id)
	}
	if albumID != "" {
		p.Set("albumId", albumID)
	}
	if artistID != "" {
		p.Set("artistId", artistID)
	}
	_, err := c.get(ctx, "unstar", p)
	return err
}

// GetStarred2 returns all starred artists, albums, and songs.
func (c *Client) GetStarred2(ctx context.Context) (*Starred2, error) {
	r, err := c.get(ctx, "getStarred2", nil)
	if err != nil {
		return nil, err
	}
	return r.Starred2, nil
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
