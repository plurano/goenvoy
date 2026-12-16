package lastfm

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

const defaultBaseURL = "https://ws.audioscrobbler.com/2.0/"

// Client is a Last.fm API client.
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
	return fmt.Sprintf("lastfm: %s: %s", e.Status, e.Body)
}

// Error represents an error returned by the Last.fm API.
type Error struct {
	Code    int    `json:"error"`
	Message string `json:"message"`
}

// Error implements the error interface.
func (e *Error) Error() string {
	return fmt.Sprintf("lastfm: error %d: %s", e.Code, e.Message)
}

// New creates a new Last.fm client.
func New(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "lastfm", opts...)
	return &Client{BaseClient: bc, apiKey: apiKey}
}

// decodeResponse verifies HTTP status, checks for Last.fm API errors, and unmarshals.
func decodeResponse(resp *http.Response, body []byte, v any) error {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}

	// Check for Last.fm API error in JSON body.
	var lfmErr Error
	if json.Unmarshal(body, &lfmErr) == nil && lfmErr.Code != 0 {
		return &lfmErr
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("lastfm: decode response: %w", transportCause(err))
	}
	return nil
}

// get sends an authenticated request and decodes the response.
func (c *Client) get(ctx context.Context, method string, extra url.Values, v any) error {
	params := url.Values{}
	params.Set("method", method)
	params.Set("api_key", c.apiKey)
	params.Set("format", "json")
	for k, vs := range extra {
		for _, val := range vs {
			params.Add(k, val)
		}
	}

	u := c.BaseURL() + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("lastfm: build request: invalid request URL")
		}
		return fmt.Errorf("lastfm: build request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("lastfm: GET %s: %w", method, transportCause(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("lastfm: read response: %w", transportCause(err))
	}

	return decodeResponse(resp, body, v)
}

// GetArtistInfo returns metadata for an artist.
func (c *Client) GetArtistInfo(ctx context.Context, artist string) (*Artist, error) {
	p := url.Values{}
	p.Set("artist", artist)
	p.Set("autocorrect", "1")

	var resp struct {
		Artist *Artist `json:"artist"`
	}
	if err := c.get(ctx, "artist.getinfo", p, &resp); err != nil {
		return nil, err
	}
	return resp.Artist, nil
}

// GetAlbumInfo returns metadata for an album.
func (c *Client) GetAlbumInfo(ctx context.Context, artist, album string) (*Album, error) {
	p := url.Values{}
	p.Set("artist", artist)
	p.Set("album", album)
	p.Set("autocorrect", "1")

	var resp struct {
		Album *Album `json:"album"`
	}
	if err := c.get(ctx, "album.getinfo", p, &resp); err != nil {
		return nil, err
	}
	return resp.Album, nil
}

// GetTrackInfo returns metadata for a track.
func (c *Client) GetTrackInfo(ctx context.Context, artist, track string) (*Track, error) {
	p := url.Values{}
	p.Set("artist", artist)
	p.Set("track", track)
	p.Set("autocorrect", "1")

	var resp struct {
		Track *Track `json:"track"`
	}
	if err := c.get(ctx, "track.getinfo", p, &resp); err != nil {
		return nil, err
	}
	return resp.Track, nil
}

// GetSimilarArtists returns artists similar to the given artist.
func (c *Client) GetSimilarArtists(ctx context.Context, artist string, limit int) ([]Artist, error) {
	p := url.Values{}
	p.Set("artist", artist)
	p.Set("autocorrect", "1")
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		SimilarArtists struct {
			Artist []Artist `json:"artist"`
		} `json:"similarartists"`
	}
	if err := c.get(ctx, "artist.getsimilar", p, &resp); err != nil {
		return nil, err
	}
	return resp.SimilarArtists.Artist, nil
}

// GetTopAlbums returns an artist's top albums.
func (c *Client) GetTopAlbums(ctx context.Context, artist string, limit int) ([]Album, error) {
	p := url.Values{}
	p.Set("artist", artist)
	p.Set("autocorrect", "1")
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		TopAlbums TopAlbums `json:"topalbums"`
	}
	if err := c.get(ctx, "artist.gettopalbums", p, &resp); err != nil {
		return nil, err
	}
	return resp.TopAlbums.Album, nil
}

// GetTopTracks returns an artist's top tracks.
func (c *Client) GetTopTracks(ctx context.Context, artist string, limit int) ([]Track, error) {
	p := url.Values{}
	p.Set("artist", artist)
	p.Set("autocorrect", "1")
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		TopTracks TopTracks `json:"toptracks"`
	}
	if err := c.get(ctx, "artist.gettoptracks", p, &resp); err != nil {
		return nil, err
	}
	return resp.TopTracks.Track, nil
}

// GetChartTopArtists returns the top artists chart.
func (c *Client) GetChartTopArtists(ctx context.Context, limit int) ([]Artist, error) {
	p := url.Values{}
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		Artists ChartArtists `json:"artists"`
	}
	if err := c.get(ctx, "chart.gettopartists", p, &resp); err != nil {
		return nil, err
	}
	return resp.Artists.Artist, nil
}

// GetChartTopTracks returns the top tracks chart.
func (c *Client) GetChartTopTracks(ctx context.Context, limit int) ([]Track, error) {
	p := url.Values{}
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		Tracks ChartTracks `json:"tracks"`
	}
	if err := c.get(ctx, "chart.gettoptracks", p, &resp); err != nil {
		return nil, err
	}
	return resp.Tracks.Track, nil
}

// GetTopTags returns the top global tags.
func (c *Client) GetTopTags(ctx context.Context) ([]Tag, error) {
	var resp struct {
		TopTags TopTags `json:"toptags"`
	}
	if err := c.get(ctx, "chart.gettoptags", nil, &resp); err != nil {
		return nil, err
	}
	return resp.TopTags.Tag, nil
}

// SearchArtist searches for artists by name.
func (c *Client) SearchArtist(ctx context.Context, artist string, limit int) ([]Artist, error) {
	p := url.Values{}
	p.Set("artist", artist)
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		Results struct {
			ArtistMatches struct {
				Artist []Artist `json:"artist"`
			} `json:"artistmatches"`
		} `json:"results"`
	}
	if err := c.get(ctx, "artist.search", p, &resp); err != nil {
		return nil, err
	}
	return resp.Results.ArtistMatches.Artist, nil
}

// SearchAlbum searches for albums by name.
func (c *Client) SearchAlbum(ctx context.Context, album string, limit int) ([]Album, error) {
	p := url.Values{}
	p.Set("album", album)
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		Results struct {
			AlbumMatches struct {
				Album []Album `json:"album"`
			} `json:"albummatches"`
		} `json:"results"`
	}
	if err := c.get(ctx, "album.search", p, &resp); err != nil {
		return nil, err
	}
	return resp.Results.AlbumMatches.Album, nil
}

// SearchTrack searches for tracks by name.
func (c *Client) SearchTrack(ctx context.Context, track string, limit int) ([]Track, error) {
	p := url.Values{}
	p.Set("track", track)
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}

	var resp struct {
		Results struct {
			TrackMatches struct {
				Track []Track `json:"track"`
			} `json:"trackmatches"`
		} `json:"results"`
	}
	if err := c.get(ctx, "track.search", p, &resp); err != nil {
		return nil, err
	}
	return resp.Results.TrackMatches.Track, nil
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
