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
		return nil, fmt.Errorf("navidrome: decode response: %w", transportCause(err))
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
	class              string
	causes             []error
	timeout, temporary bool
}

// Error returns the failure class.
func (e *withheldError) Error() string { return e.class }

// Timeout reports the network error's answer or the first timeout-only answer.
func (e *withheldError) Timeout() bool { return e.timeout }

// Temporary reports the first network error's temporary answer.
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

	bounded, complete := boundedTransport(err)
	// Why: a network method may itself delegate around an unfinished cycle.
	if complete {
		e.timeout, e.temporary = networkAnswers(bounded)
	}
	e.keepMatches(bounded, context.Canceled, context.DeadlineExceeded, io.EOF, io.ErrUnexpectedEOF, os.ErrDeadlineExceeded)
	connection := e.networkCauses(bounded)
	e.class = transportClass(e.causes, e.timeout, connection)
}

// networkAnswers prefers a full network error over a timeout-only match.
func networkAnswers(err error) (bool, bool) {
	var network net.Error
	if errors.As(err, &network) && network != nil {
		var temporary interface{ Temporary() bool } = network
		return boundedTimeout(network), boundedDelegation(network) && temporary.Temporary()
	}
	var timeout interface{ Timeout() bool }
	return errors.As(err, &timeout) && boundedTimeout(timeout), false
}

// boundedTimeout checks the immediate timeout answer without following an unbounded chain.
func boundedTimeout(t interface{ Timeout() bool }) bool {
	return t != nil && boundedDelegation(t) && t.Timeout()
}

// transportLimit bounds each walk of foreign errors.
const transportLimit = 64

// boundedDelegation checks the Err links followed by standard network methods.
func boundedDelegation(v any) bool {
	// Why: a foreign As can supply a cycle outside the unwrap walk, and stack overflow cannot be recovered.
	for range transportLimit {
		switch e := v.(type) {
		case *net.OpError:
			v = e.Err
		case *os.SyscallError:
			v = e.Err
		case *url.Error:
			v = e.Err
		case *os.PathError:
			v = e.Err
		default:
			return true
		}
	}
	return false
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
		bounded, complete := boundedTransport(call.Err)
		rebuilt = &os.SyscallError{Syscall: "connect", Err: fixedCause(call.Err, bounded, complete, errnos)}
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
	bounded, complete := boundedTransport(err)
	var nested *os.SyscallError
	if !errors.As(bounded, &nested) || nested == nil {
		return fixedCause(err, bounded, complete, errnos)
	}
	if nested == call && rebuilt != nil {
		return rebuilt
	}
	// Why: sibling errnos in the dial do not belong to this syscall.
	bounded, complete = boundedTransport(nested.Err)
	return &os.SyscallError{Syscall: "connect", Err: fixedCause(nested.Err, bounded, complete, errnos)}
}

// fixedCause selects a trusted value or preserves only the immediate cause's timeout answer.
func fixedCause(err, bounded error, complete bool, errnos []error) error {
	for _, errno := range errnos {
		if errors.Is(bounded, errno) {
			return errno
		}
	}
	if errors.Is(bounded, os.ErrDeadlineExceeded) {
		return os.ErrDeadlineExceeded
	}
	timeout, ok := err.(interface{ Timeout() bool })
	return withheldTimeout(complete && ok && boundedTimeout(timeout))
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
type shallowCause struct{ error }

// Is checks wrapper identity and custom matches without revisiting children.
func (c shallowCause) Is(target error) bool {
	if sameError(c.error, target) {
		return true
	}
	m, ok := c.error.(interface{ Is(error) bool })
	return ok && m.Is(target)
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
	m, custom := c.error.(interface{ As(any) bool })
	return ok || custom && m.As(target)
}

// transportPrefix bounds visits and pending children, stopping before Unwrap on target identity.
func transportPrefix(err, target error) (complete, matched bool, bounded error) {
	nodes := make([]error, 0, transportLimit)
	pending := []error{err}
	for steps := 0; steps < transportLimit && len(pending) > 0; steps++ {
		current := pending[0]
		pending = pending[1:]
		if target != nil && sameError(current, target) {
			return false, true, nil
		}
		nodes = append(nodes, shallowCause{current})
		var children []error
		switch cause := current.(type) { //nolint:errorlint // Why: only unwrap one level per step.
		case interface{ Unwrap() error }:
			if child := cause.Unwrap(); child != nil {
				children = []error{child}
			}
		case interface{ Unwrap() []error }:
			children = cause.Unwrap()
		default:
			continue
		}
		// Why: one extra pending element records truncation without copying a wide join.
		remaining := transportLimit - steps
		prefix := children[:min(len(children), remaining)]
		pending = slices.Concat(prefix, pending[:min(len(pending), remaining-len(prefix))])
	}
	return len(pending) == 0, false, errors.Join(nodes...)
}

// boundedTransport returns the shallow causes in depth-first order for classification.
func boundedTransport(err error) (error, bool) {
	complete, _, bounded := transportPrefix(err, nil)
	return bounded, complete
}
