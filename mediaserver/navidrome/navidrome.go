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
	"slices"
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
		return nil, fmt.Errorf("navidrome: decode response: %w", decodeCause(err, &sr))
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
		return nil, fmt.Errorf("navidrome: read response: %w", transportCause(err))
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
