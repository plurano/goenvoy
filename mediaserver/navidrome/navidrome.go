package navidrome

import (
	"context"
	"crypto/md5" // #nosec G501 -- required by the Subsonic authentication protocol.
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding"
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
	return fmt.Sprintf("navidrome: %s", statusText(e.StatusCode))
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
		return nil, &APIError{StatusCode: resp.StatusCode, Status: statusText(resp.StatusCode), Body: string(body)}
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
		return nil, fmt.Errorf("navidrome: GET %s: %w", method, transportCause(err, true))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("navidrome: read response: %w", transportCause(err, false))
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
	class     string
	causes    []error
	projected []error
	match     func(error) bool
	network   *withheldError
}

// Error returns the failure class.
func (e *publicCause) Error() string { return e.class }

// Timeout reports the network answer, using trusted flags after truncation.
func (e *withheldError) Timeout() bool { return e.timeout }

// Temporary reports the network answer, using trusted flags after truncation.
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

// Unwrap exposes a single cause directly and joins independent causes in recorded order.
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

// As exposes rebuilt custom diagnostics without adding their children to the Is tree.
func (e *publicCause) As(target any) bool {
	if p, ok := target.(*net.Error); ok && e.network != nil {
		*p = e.network
		return true
	}
	for _, node := range e.projected {
		if assignProjection(node, target) {
			return true
		}
	}
	return false
}

// transportCause classifies a request or response failure without formatting it.
func transportCause(err error, request bool) error {
	var failure withheldError
	return failure.classify(err, request, false, nil)
}

// decodeCause exposes only rebuilt JSON errors from the bounded walk.
func decodeCause(err error, dst any) error {
	var failure withheldError
	return failure.classify(err, false, true, dst)
}

// timeoutCause exposes a timeout answer without adding a Temporary method.
type timeoutCause struct {
	publicCause
	timeout bool
}

// Timeout reports the independent timeout answer.
func (e *timeoutCause) Timeout() bool { return e.timeout }

// temporaryCause exposes a retry answer without adding a Timeout method.
type temporaryCause struct {
	publicCause
	temporary bool
}

// Temporary reports the first independent retry answer.
func (e *temporaryCause) Temporary() bool { return e.temporary }

// jsonMatch preserves a first typed nil through As without exposing an unprintable child.
func jsonMatch[T error](node error, complete bool, e *publicCause) T {
	match, ok := node.(T) //nolint:errorlint // Why: errors.As would traverse the original children again.
	if !ok && (!complete || !customAs(node, &match)) {
		var zero T
		return zero
	}
	if nilCause(match) && !slices.ContainsFunc(e.causes, func(cause error) bool {
		return reflect.TypeOf(cause) == reflect.TypeOf(match)
	}) {
		e.projected = append(e.projected, match)
	}
	return match
}

// jsonCauses rebuilds each matching decoder error in visitation order.
func (w *transportWalk) jsonCauses(e *publicCause, dst any) {
	e.projected = slices.DeleteFunc(e.causes, func(cause error) bool {
		_, ok := cause.(syscall.Errno) //nolint:errorlint // Why: only direct allowlisted values qualify.
		return !ok
	})
	e.causes = nil
	types := jsonDestinationTypes(dst)
	for i, node := range w.nodes {
		if i+1 == w.nilTypePosition {
			node = (*json.UnmarshalTypeError)(nil)
		}
		if orig := jsonMatch[*json.SyntaxError](node, w.complete, e); orig != nil {
			syntax := new(json.SyntaxError)
			if types != nil {
				syntax.Offset = orig.Offset
			}
			e.causes = append(e.causes, syntax)
		}
		types.appendCauses(e, node, w.complete)
	}
}

// appendCauses rebuilds type-bearing diagnostics only for checked destination types.
func (types jsonTypes) appendCauses(e *publicCause, node error, complete bool) {
	if orig := jsonMatch[*json.UnmarshalTypeError](node, complete, e); orig != nil && types.keepMismatch(orig) {
		e.causes = append(e.causes, jsonTypeCause(orig))
	}
	if orig := jsonMatch[*json.UnmarshalFieldError](node, complete, e); orig != nil && types.keep(orig.Type) { //nolint:staticcheck // Why: custom decoders can still return this deprecated error.
		e.causes = append(e.causes, &json.UnmarshalFieldError{Type: orig.Type}) //nolint:staticcheck // Why: preserve errors.As compatibility without response fields.
	}
	if orig := jsonMatch[*json.InvalidUnmarshalError](node, complete, e); orig != nil && types.keep(orig.Type) {
		e.causes = append(e.causes, &json.InvalidUnmarshalError{Type: orig.Type})
	}
}

// jsonTypeCause keeps exact kind names and omits literals and field paths.
func jsonTypeCause(orig *json.UnmarshalTypeError) error {
	cause := &json.UnmarshalTypeError{Type: orig.Type, Offset: orig.Offset}
	switch orig.Value {
	case "bool", "number", "string", "array", "object", "null":
		cause.Value = orig.Value
	}
	return cause
}

// jsonDestinationLimit bounds static type visits, including repeated fields.
// Why: Navidrome needs 130 static entries and server data cannot grow the tree.
const jsonDestinationLimit = 256

// jsonTypes contains the static destination types, or nil for an untrusted tree.
type jsonTypes map[reflect.Type]bool

// jsonDestinationTypes visits each distinct type once, including recursive fields.
func jsonDestinationTypes(dst any) jsonTypes {
	root := reflect.TypeOf(dst)
	if root == nil {
		return nil
	}
	types := make(jsonTypes)
	nodes := []reflect.Type{root}
	for i := 0; i < len(nodes); i++ {
		t := nodes[i]
		if types[t] {
			continue
		}
		if customJSONDecoder(t) {
			return nil
		}
		types[t] = true
		nodes = appendJSONChildren(nodes, t)
		if nodes == nil || len(nodes) >= jsonDestinationLimit {
			return nil
		}
	}
	return types
}

// appendJSONChildren bounds field expansion before allocating space for a wide struct.
func appendJSONChildren(nodes []reflect.Type, t reflect.Type) []reflect.Type {
	switch t.Kind() {
	case reflect.Array, reflect.Slice, reflect.Pointer, reflect.Chan:
		return append(nodes, t.Elem())
	case reflect.Map:
		return append(nodes, t.Key(), t.Elem())
	case reflect.Struct:
		if t.NumField() >= jsonDestinationLimit-len(nodes) {
			return nil
		}
		for i := range t.NumField() {
			nodes = append(nodes, t.Field(i).Type)
		}
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.Func, reflect.Interface, reflect.String, reflect.UnsafePointer:
		return nodes
	case reflect.Invalid:
		return nil
	}
	return nodes
}

// customJSONDecoder checks both method sets except for the two trusted standard decoders.
func customJSONDecoder(t reflect.Type) bool {
	// Why: pointer receivers are checked when the walk reaches their element.
	if t.Kind() == reflect.Pointer || t == reflect.TypeFor[time.Time]() || t == reflect.TypeFor[json.RawMessage]() {
		return false
	}
	for _, candidate := range [...]reflect.Type{t, reflect.PointerTo(t)} {
		if candidate.Implements(reflect.TypeFor[json.Unmarshaler]()) ||
			candidate.Implements(reflect.TypeFor[encoding.TextUnmarshaler]()) || jsonFromDecoder(candidate) {
			return true
		}
	}
	return false
}

// jsonFromDecoder checks the v2 method signature without importing a Go 1.27 package on Go 1.26.
func jsonFromDecoder(t reflect.Type) bool {
	m, ok := t.MethodByName("UnmarshalJSONFrom")
	if !ok {
		return false
	}
	// Why: json.Number exposes the decoder parameter exactly when the v2 API is enabled.
	ref, ok := reflect.TypeFor[*json.Number]().MethodByName("UnmarshalJSONFrom")
	if !ok {
		return true
	}
	receiver := 1
	if t.Kind() == reflect.Interface {
		receiver = 0
	}
	return m.Type.NumIn() == receiver+1 && m.Type.In(receiver) == ref.Type.In(1) &&
		m.Type.NumOut() == 1 && m.Type.Out(0) == reflect.TypeFor[error]()
}

// keepMismatch also permits the decoder's float64 overflow for an empty interface.
func (types jsonTypes) keepMismatch(orig *json.UnmarshalTypeError) bool {
	if orig.Type == reflect.TypeFor[float64]() && strings.HasPrefix(orig.Value, "number ") {
		for t := range types {
			if t.Kind() == reflect.Interface && t.NumMethod() == 0 {
				return true
			}
		}
	}
	return types.keep(orig.Type)
}

// keep rejects foreign implementations before lookup and checks only the printed type.
func (types jsonTypes) keep(t reflect.Type) bool {
	// Why: a foreign reflect.Type can be unhashable or embed a nil implementation.
	if reflect.TypeOf(t) != reflect.TypeOf(reflect.TypeFor[int]()) || !types[t] {
		return false
	}
	nodes := []reflect.Type{t}
	for i := 0; i < len(nodes); i++ {
		node := nodes[i]
		if node.Name() != "" {
			continue
		}
		nodes = appendTypeChildren(nodes, node)
		if nodes == nil || len(nodes) > transportLimit {
			return false
		}
	}
	return true
}

// appendTypeChildren rejects unnamed structs and arrays and bounds wide function signatures before copying.
func appendTypeChildren(nodes []reflect.Type, t reflect.Type) []reflect.Type {
	switch t.Kind() {
	case reflect.Invalid, reflect.Struct, reflect.Array:
		return nil
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128,
		reflect.Interface, reflect.String, reflect.UnsafePointer:
		return nodes
	case reflect.Pointer, reflect.Slice, reflect.Chan:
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

// classify rebuilds safe causes and preserves independent flag lookups. After a panic, the matcher
// retains visited identities and errno aliases. If the walk completed, it can still
// call foreign Is methods, even after a panic in Timeout.
func (e *withheldError) classify(err error, request, decoding bool, dst any) (result error) {
	var walk transportWalk
	e.match = walk.matches
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: foreign methods can dereference typed nils (principles rule 1).
			*e = withheldError{publicCause: publicCause{class: "connection failed", match: e.match}}
			result = e
			if !request {
				result = &e.publicCause
			}
		}
	}()

	walk.visit(err)
	flags := walk.networkAnswers(request)
	if request && len(walk.identities) > 0 && !flags.network.found {
		flags.network = flagAnswer{found: true, timeout: flags.timer.timeout, temporary: flags.retry.temporary}
		flags.direct = flags.network
		flags.timer.found, flags.retry.found = true, true
	}
	// Why: sequential Unwrap callers expect cancellation before EOF when both are present.
	if walk.matches(context.Canceled) {
		e.causes = append(e.causes, context.Canceled)
	}
	if walk.matches(io.EOF) {
		e.causes = append(e.causes, io.EOF)
	}
	connection := e.networkCauses(&walk) || walk.onlyDroppedLeaves()
	e.class = walk.transportClass(e.causes, flags, connection)
	if decoding {
		walk.jsonCauses(&e.publicCause, dst)
	} else {
		walk.trustCauses(&e.publicCause)
	}
	return e.withFlags(flags)
}

// transportLimit bounds each error walk and each printed JSON type.
const transportLimit = 64

// transportWalk records visited nodes in depth-first order and trusted flags on truncation.
type transportWalk struct {
	nodes                        []error
	depths                       []int
	identities                   []error
	complete, timeout, temporary bool
	droppedRoot, hasLeafFlags    bool
	nilTypePosition              int
}

// flagAnswer distinguishes a missing interface from a negative answer.
type flagAnswer struct {
	found, timeout, temporary bool
}

// flagMatches records each lookup independently in traversal order.
type flagMatches struct {
	network, direct, timer, retry flagAnswer
}

// networkAnswers snapshots the first answer for each interface without replaying Unwrap.
func (w *transportWalk) networkAnswers(request bool) flagMatches {
	if !w.complete {
		trusted := flagAnswer{found: request || w.hasLeafFlags, timeout: w.timeout, temporary: w.temporary}
		return flagMatches{network: trusted, direct: trusted, timer: trusted, retry: trusted}
	}
	var flags flagMatches
	flags.network, flags.direct = w.networkFlags()
	var timer interface{ Timeout() bool }
	if matchFlag(w, &timer) && timer != nil {
		flags.timer = flagAnswer{found: true, timeout: timer.Timeout()}
	}
	var retry interface{ Temporary() bool }
	if matchFlag(w, &retry) && retry != nil {
		flags.retry = flagAnswer{found: true, temporary: retry.Temporary()}
	}
	return flags
}

// networkFlags separates an exact custom As match from the first structural network match.
func (w *transportWalk) networkFlags() (first, direct flagAnswer) {
	snapshot := func(network net.Error) flagAnswer {
		var retry interface{ Temporary() bool } = network
		return flagAnswer{found: true, timeout: network.Timeout(), temporary: retry.Temporary()}
	}
	for _, node := range w.nodes {
		var network net.Error
		if assignMatch(node, &network) {
			direct = snapshot(network)
			if !first.found {
				first = direct
			}
			break
		}
		if !first.found && customAs(node, &network) && network != nil {
			first = snapshot(network)
		}
	}
	return first, direct
}

// withFlags exposes only the methods found, leaving missing answers to later joined errors.
func (e *withheldError) withFlags(flags flagMatches) error {
	cause := e.publicCause
	if flags.direct.found {
		e.timeout, e.temporary = flags.direct.timeout, flags.direct.temporary
		if flags.network == flags.direct && flags.timer.timeout == e.timeout && flags.retry.temporary == e.temporary {
			return e
		}
		cause = publicCause{class: e.class, causes: []error{e}}
	}
	if flags.network != flags.direct {
		// Why: a custom As can supply net.Error without supplying the same answer to caller-defined interfaces.
		cause.network = &withheldError{publicCause: e.publicCause, timeout: flags.network.timeout, temporary: flags.network.temporary}
	}
	if flags.retry.found {
		retry := &temporaryCause{publicCause: cause, temporary: flags.retry.temporary}
		if !flags.timer.found {
			return retry
		}
		cause = publicCause{class: e.class, causes: []error{retry}}
	}
	if flags.timer.found {
		return &timeoutCause{publicCause: cause, timeout: flags.timer.timeout}
	}
	return &cause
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
			w.keepFlags(true, true)
		}
	}
}

// keepFlags accumulates independent answers from visited standard library leaves.
func (w *transportWalk) keepFlags(timeout, temporary bool) {
	w.hasLeafFlags = true
	w.timeout = w.timeout || timeout
	w.temporary = w.temporary || temporary
}

// trustCauses keeps trust matches in visit order without adding synthetic Is matches.
func (w *transportWalk) trustCauses(e *publicCause) {
	for i, node := range w.nodes {
		if _, ok := node.(*tls.CertificateVerificationError); ok { //nolint:errorlint // Why: only observed children may survive truncation.
			var child error
			if i+1 < len(w.nodes) && w.depths[i+1] > w.depths[i] {
				child = w.nodes[i+1]
			}
			e.projected = append(e.projected, verificationCause(child))
		} else if cause := certificateCause(node); cause != nil {
			e.projected = append(e.projected, cause)
		}
		if w.complete {
			e.projectTrust(node)
		}
	}
}

// projectTrust sanitizes custom As results independently of their original children.
func (e *publicCause) projectTrust(node error) {
	if _, ok := node.(interface{ As(any) bool }); !ok {
		return
	}
	var verification *tls.CertificateVerificationError
	if customAs(node, &verification) && verification != nil {
		e.projected = append(e.projected, verificationCause(verification.Err))
	}
	var unknown x509.UnknownAuthorityError
	if customAs(node, &unknown) {
		e.projected = append(e.projected, x509.UnknownAuthorityError{})
	}
	var host x509.HostnameError
	if customAs(node, &host) {
		e.projected = append(e.projected, certificateCause(host))
	}
	var invalid x509.CertificateInvalidError
	if customAs(node, &invalid) {
		e.projected = append(e.projected, certificateCause(invalid))
	}
}

// verificationCause omits the chain and replaces unrelated children with fixed text.
func verificationCause(child error) error {
	cause := certificateCause(child)
	if cause == nil {
		cause = errors.New("certificate verification failed")
	}
	return &tls.CertificateVerificationError{Err: cause}
}

// certificateCause rebuilds printable value errors without server names or certificates.
func certificateCause(node error) error {
	switch original := node.(type) { //nolint:errorlint // Why: inspect only the current node of the bounded walk.
	case x509.UnknownAuthorityError:
		return x509.UnknownAuthorityError{}
	case x509.HostnameError:
		return x509.HostnameError{Certificate: &x509.Certificate{}}
	case x509.CertificateInvalidError:
		cause := x509.CertificateInvalidError{Cert: &x509.Certificate{}, Reason: x509.InvalidReason(-1)}
		if original.Reason >= x509.NotAuthorizedToSign && original.Reason <= x509.NoValidChains {
			cause.Reason = original.Reason
		}
		return cause
	}
	return nil
}

// networkCauses adds platform errnos and fresh typed errors, reporting a connection failure.
func (e *withheldError) networkCauses(walk *transportWalk) bool {
	before := len(e.causes)
	errnos := []error{syscall.ECONNREFUSED, syscall.ECONNRESET, syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.ETIMEDOUT}
	e.causes = append(e.causes, walk.errnoCauses(errnos)...)
	if call, branch, projected := networkMatch[*os.SyscallError](walk); call != nil {
		e.addDiagnostic(branch.rebuildSyscall(call, errnos), projected)
	}
	if op, branch, projected := networkMatch[*net.OpError](walk); op != nil {
		e.addDiagnostic(&net.OpError{Op: "dial", Net: "tcp", Err: branch.dialCause(op, errnos)}, projected)
	}
	if dns, branch, projected := networkMatch[*net.DNSError](walk); dns != nil {
		rebuilt := &net.DNSError{Err: "lookup failed", IsNotFound: dns.IsNotFound, IsTimeout: dns.IsTimeout, IsTemporary: dns.IsTemporary}
		if branch.matches(context.DeadlineExceeded) {
			rebuilt.UnwrapErr = context.DeadlineExceeded
		}
		e.addDiagnostic(rebuilt, projected)
	}
	return len(e.causes) > before || len(e.projected) > 0
}

// addDiagnostic keeps projections separate from causes observed during traversal.
func (e *withheldError) addDiagnostic(cause error, projected bool) {
	if projected {
		e.projected = append(e.projected, cause)
		return
	}
	e.causes = append(e.causes, cause)
}

// networkMatch returns the observed descendants or independently bounds a custom projection's child.
func networkMatch[T interface {
	error
	Unwrap() error
}](w *transportWalk) (T, transportWalk, bool) {
	for i, node := range w.nodes {
		if direct, ok := node.(T); ok { //nolint:errorlint // Why: inspect only this visited node.
			return direct, w.below(i), false
		}
		var supplied T
		if w.complete && customAs(node, &supplied) && !reflect.ValueOf(supplied).IsNil() {
			branch := boundedTransport(supplied.Unwrap())
			if branch.complete && len(branch.identities) > 0 && !safeFlags(supplied) {
				continue
			}
			return supplied, branch, true
		}
	}
	var zero T
	return zero, transportWalk{}, false
}

// below isolates one depth-first branch without replaying foreign Unwrap methods.
func (w *transportWalk) below(i int) transportWalk {
	end := i + 1
	for end < len(w.nodes) && w.depths[end] > w.depths[i] {
		end++
	}
	return w.span(i+1, end)
}

// span restricts matching to a contiguous part of the observed prefix.
func (w *transportWalk) span(start, end int) transportWalk {
	return transportWalk{nodes: w.nodes[start:end], depths: w.depths[start:end], complete: w.complete}
}

// dialCause keeps sibling matches outside each syscall and preserves both immediate answers.
func (w *transportWalk) dialCause(op *net.OpError, errnos []error) error {
	var causes []error
	start := 0
	for i := 0; i < len(w.nodes); i++ {
		call, ok := w.nodes[i].(*os.SyscallError) //nolint:errorlint // Why: rebuild only observed syscall branches.
		if !ok {
			continue
		}
		siblings := w.span(start, i)
		causes = append(causes, siblings.safeCauses(errnos)...)
		branch := w.below(i)
		causes = append(causes, branch.rebuildSyscall(call, errnos))
		i += len(branch.nodes)
		start = i + 1
	}
	tail := w.span(start, len(w.nodes))
	causes = append(causes, tail.safeCauses(errnos)...)
	fixed := &withheldError{publicCause: publicCause{class: "connection failed", causes: causes}}
	if call, branch, projected := networkMatch[*os.SyscallError](w); projected {
		fixed.addDiagnostic(branch.rebuildSyscall(call, errnos), true)
	}
	if w.complete {
		var retry interface{ Temporary() bool } = op
		fixed.timeout, fixed.temporary = op.Timeout(), retry.Temporary()
	} else {
		fixed.timeout, fixed.temporary = w.immediateFlags()
	}
	return fixed
}

// matchedCause keeps an Is-only match from adding the sentinel's network methods.
func (w *transportWalk) matchedCause(sentinel error) error {
	if slices.Contains(w.nodes, sentinel) {
		return sentinel
	}
	return &publicCause{class: "connection failed", match: func(target error) bool {
		return sameError(sentinel, target)
	}}
}

// errnoCauses emits distinct visited errnos before any matches supplied only through Is.
func (w *transportWalk) errnoCauses(errnos []error) []error {
	var causes []error
	for _, node := range w.nodes {
		if publicErrno(node) && !slices.Contains(causes, node) {
			causes = append(causes, node)
		}
	}
	for _, errno := range errnos {
		if !slices.Contains(causes, errno) && w.matches(errno) {
			causes = append(causes, w.matchedCause(errno))
		}
	}
	return causes
}

// publicErrno rejects numeric fallbacks and values wider than a Windows message ID.
func publicErrno(node error) bool {
	errno, ok := node.(syscall.Errno) //nolint:errorlint // Why: only a directly visited errno may become public.
	if !ok || uint64(errno) > 1<<32-1 {
		return false
	}
	text := errno.Error()
	return text != "" && !strings.HasPrefix(text, "errno ") && !strings.HasPrefix(text, "winapi error #")
}

// safeCauses keeps only platform errnos and deadline matches in this branch.
func (w *transportWalk) safeCauses(errnos []error) []error {
	causes := w.errnoCauses(errnos)
	if w.matches(os.ErrDeadlineExceeded) {
		causes = append(causes, w.matchedCause(os.ErrDeadlineExceeded))
	}
	return causes
}

// rebuildSyscall separates a syscall's immediate timeout answer from its safe matches.
func (w *transportWalk) rebuildSyscall(call *os.SyscallError, errnos []error) *os.SyscallError {
	timeout, _ := w.immediateFlags()
	if w.complete {
		timeout = call.Timeout()
	}
	cause := &timeoutCause{publicCause: publicCause{class: "connection failed", causes: w.safeCauses(errnos)}, timeout: timeout}
	return &os.SyscallError{Syscall: "connect", Err: cause}
}

// immediateFlags follows only observed standard delegation links after truncation.
func (w *transportWalk) immediateFlags() (bool, bool) {
	for i, node := range w.nodes {
		switch node.(type) { //nolint:errorlint // Why: never delegate to foreign methods after truncation.
		case *os.SyscallError, *net.OpError:
			if i+1 == len(w.nodes) || w.depths[i+1] <= w.depths[i] {
				return false, false
			}
		default:
			var leaf transportWalk
			leaf.keepLeafFlags(node)
			return leaf.timeout, leaf.temporary
		}
	}
	return false, false
}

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
func (w *transportWalk) transportClass(causes []error, flags flagMatches, connection bool) string {
	switch {
	case slices.Contains(causes, context.Canceled):
		return "canceled"
	case w.matches(context.DeadlineExceeded), w.matches(os.ErrDeadlineExceeded):
		return "deadline"
	case flags.network.timeout, flags.timer.timeout, slices.ContainsFunc(causes, func(cause error) bool {
		return errors.Is(cause, syscall.ETIMEDOUT)
	}), w.complete && slices.ContainsFunc(w.nodes, reportsTimeout):
		return "timeout"
	case connection:
		return "connection failed"
	default:
		return "protocol error"
	}
}

// matches checks every identity and errno alias before consulting foreign methods.
func (w *transportWalk) matches(target error) bool {
	for _, node := range w.identities {
		if sameError(node, target) {
			return true
		}
	}
	return w.matchesNodes(target)
}

// matchesNodes considers only nodes with safe receivers for custom matches.
func (w *transportWalk) matchesNodes(target error) bool {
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

// matchFlag checks each visited node on a complete walk before considering its custom matches.
func matchFlag[T any](w *transportWalk, target *T) bool {
	for _, node := range w.nodes {
		if assignMatch(node, target) || w.complete && customAs(node, target) {
			return true
		}
	}
	return false
}

// assignMatch preserves the caller's target on a miss.
func assignMatch[T any](node error, target *T) bool {
	match, ok := node.(T)
	if ok {
		*target = match
	}
	return ok
}

// assignProjection matches only sanitized projections of the requested type.
func assignProjection(node error, target any) bool {
	switch p := target.(type) {
	case *syscall.Errno:
		return assignMatch(node, p)
	case **json.SyntaxError:
		return assignMatch(node, p)
	case **json.UnmarshalTypeError:
		return assignMatch(node, p)
	case **json.UnmarshalFieldError: //nolint:staticcheck // Why: legacy custom decoders can return this type.
		return assignMatch(node, p)
	case **json.InvalidUnmarshalError:
		return assignMatch(node, p)
	case **net.DNSError:
		return assignMatch(node, p)
	case **net.OpError:
		return assignMatch(node, p)
	case **os.SyscallError:
		return assignMatch(node, p)
	}
	return assignTrust(node, target)
}

// assignTrust matches only the four rebuilt trust diagnostics.
func assignTrust(node error, target any) bool {
	switch p := target.(type) {
	case **tls.CertificateVerificationError:
		return assignMatch(node, p)
	case *x509.UnknownAuthorityError:
		return assignMatch(node, p)
	case *x509.HostnameError:
		return assignMatch(node, p)
	case *x509.CertificateInvalidError:
		return assignMatch(node, p)
	}
	return false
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
	}
}

// incompleteAnswers replaces a supplied cycle or overlong chain with its trusted flags.
func incompleteAnswers(value any) *withheldError {
	walk := boundedTransport(value)
	if walk.complete && !walk.droppedRoot {
		// Why: a projected flag interface without Error is absent from nodes.
		_, recorded := value.(error)
		if recorded || !nilCause(value) && len(walk.identities) == 0 || safeFlags(value) {
			return nil
		}
	}
	return &withheldError{publicCause: publicCause{class: "connection failed"}, timeout: walk.timeout, temporary: walk.temporary}
}

// pendingCause tracks depth without retaining a foreign child slice.
type pendingCause struct {
	value any
	depth int
}

// visit records each identity before Unwrap and bounds both visits and pending children.
func (w *transportWalk) visit(current any) {
	pending := []pendingCause{{value: current}}
	for steps := range transportLimit {
		item := pending[0]
		pending = pending[1:]
		pending = w.visitNode(item, pending, transportLimit-steps)
		if len(pending) == 0 {
			w.complete = true
			w.checkNilFlags()
			break
		}
	}
	if !w.complete || len(w.identities) > 0 {
		for _, node := range w.nodes {
			w.keepLeafFlags(node)
		}
	}
}

// onlyDroppedLeaves recognizes failed branches even through transparent wrappers.
func (w *transportWalk) onlyDroppedLeaves() bool {
	if len(w.identities) == 0 {
		return false
	}
	for i, node := range w.nodes {
		if node != nil && (i+1 == len(w.nodes) || w.depths[i+1] <= w.depths[i]) {
			return false
		}
	}
	return true
}

// skipNil retains a panicking receiver for identity matches only.
func (w *transportWalk) skipNil(i int) {
	if i < 0 {
		w.droppedRoot = true
		return
	}
	if w.nilTypePosition == 0 && sameError(w.nodes[i], (*json.UnmarshalTypeError)(nil)) {
		w.nilTypePosition = i + 1
	}
	w.droppedRoot = w.droppedRoot || w.depths[i] == 0
	w.identities = append(w.identities, w.nodes[i])
	w.nodes[i] = nil
}

// checkNilFlags checks nil receivers and ancestors of dropped nodes only after a complete walk.
func (w *transportWalk) checkNilFlags() {
	for i := len(w.nodes) - 1; i >= 0; i-- {
		node := w.nodes[i]
		if node == nil {
			continue
		}
		if !nilCause(node) && (len(w.identities) == 0 || !slices.Contains(w.below(i).nodes, nil)) {
			continue
		}
		if !safeFlags(node) {
			w.skipNil(i)
		}
	}
}

// safeFlags reports whether both flag methods can run without a nil dereference.
func safeFlags(value any) (ok bool) {
	defer func() {
		if recover() != nil { //nolint:forbidigo // Why: a flag method may delegate to a nil receiver.
			ok = false
		}
	}()
	if timer, found := value.(interface{ Timeout() bool }); found {
		timer.Timeout()
	}
	if retry, found := value.(interface{ Temporary() bool }); found {
		retry.Temporary()
	}
	return true
}

// nilCause recognizes typed nil receivers before any method can be called.
func nilCause(value any) bool {
	v := reflect.ValueOf(value)
	k := v.Kind()
	return (k == reflect.Pointer || k == reflect.Map || k == reflect.Slice || k == reflect.Chan || k == reflect.Func || k == reflect.UnsafePointer) && v.IsNil()
}

// visitNode records the receiver and keeps one extra pending node to detect truncation.
func (w *transportWalk) visitNode(item pendingCause, pending []pendingCause, remaining int) []pendingCause {
	if node, ok := item.value.(error); ok {
		w.nodes = append(w.nodes, node)
		w.depths = append(w.depths, item.depth)
	}
	children := w.transportChildren(item.value)
	if len(children) == 0 {
		return pending
	}
	next := make([]pendingCause, 0, min(remaining, len(children)+len(pending)))
	for _, child := range children[:min(remaining, len(children))] {
		next = append(next, pendingCause{value: child, depth: item.depth + 1})
	}
	return append(next, pending[:min(len(pending), remaining-len(next))]...)
}

// transportChildren unwraps a single node without consulting its other methods.
func (w *transportWalk) transportChildren(current any) []error {
	if nilCause(current) {
		defer func() {
			if recover() != nil { //nolint:forbidigo // Why: nil Unwrap can panic before returning children.
				w.skipNil(len(w.nodes) - 1)
			}
		}()
	}
	switch cause := current.(type) {
	case interface{ Unwrap() error }:
		// Why: JSON v2's Unwrap dereferences a nil type error. Preserve its first position for As only.
		if typed, ok := current.(*json.UnmarshalTypeError); ok && typed == nil {
			w.skipNil(len(w.nodes) - 1)
			return nil
		}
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

// statusText returns the canonical HTTP status line without the server reason phrase.
func statusText(code int) string {
	if text := http.StatusText(code); text != "" {
		return fmt.Sprintf("%d %s", code, text)
	}
	return fmt.Sprintf("%d", code)
}
