package audiodb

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
	"slices"
	"syscall"

	"github.com/golusoris/goenvoy/metadata"
)

const defaultBaseURL = "https://www.theaudiodb.com/api/v1/json"

// Client is a TheAudioDB API client.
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
	return fmt.Sprintf("audiodb: %s: %s", e.Status, e.Body)
}

// New creates a TheAudioDB [Client] with the given API key.
func New(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "audiodb", opts...)
	return &Client{BaseClient: bc, apiKey: apiKey}
}

// Response wrappers matching the API JSON structure.
type artistsResp struct {
	Artists []Artist `json:"artists"`
}

type albumsResp struct {
	Album []Album `json:"album"`
}

type tracksResp struct {
	Track []Track `json:"track"`
}

type mvidsResp struct {
	Mvids []MusicVideo `json:"mvids"`
}

type discographyResp struct {
	Album []Discography `json:"album"`
}

type trendingResp struct {
	Trending []Trending `json:"trending"`
}

// get sends an authenticated request and decodes the response.
func (c *Client) get(ctx context.Context, endpoint string, v any) error {
	u := c.BaseURL() + "/" + c.apiKey + "/" + endpoint

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("audiodb: create request: invalid request URL")
		}
		return fmt.Errorf("audiodb: create request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("audiodb: request: %w", transportCause(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("audiodb: read response: %w", transportCause(err))
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("audiodb: decode response: %w", transportCause(err))
	}
	return nil
}

// SearchArtist searches for artists by name.
func (c *Client) SearchArtist(ctx context.Context, name string) ([]Artist, error) {
	var resp artistsResp
	if err := c.get(ctx, "search.php?s="+url.QueryEscape(name), &resp); err != nil {
		return nil, err
	}
	return resp.Artists, nil
}

// SearchAlbum searches for albums by artist name.
func (c *Client) SearchAlbum(ctx context.Context, artist string) ([]Album, error) {
	var resp albumsResp
	if err := c.get(ctx, "searchalbum.php?s="+url.QueryEscape(artist), &resp); err != nil {
		return nil, err
	}
	return resp.Album, nil
}

// SearchTrack searches for a track by artist and track name.
func (c *Client) SearchTrack(ctx context.Context, artist, track string) ([]Track, error) {
	var resp tracksResp
	if err := c.get(ctx, "searchtrack.php?s="+url.QueryEscape(artist)+"&t="+url.QueryEscape(track), &resp); err != nil {
		return nil, err
	}
	return resp.Track, nil
}

// GetArtist returns an artist by ID.
func (c *Client) GetArtist(ctx context.Context, id string) (*Artist, error) {
	var resp artistsResp
	if err := c.get(ctx, "artist.php?i="+url.QueryEscape(id), &resp); err != nil {
		return nil, err
	}
	if len(resp.Artists) == 0 {
		return nil, nil //nolint:nilnil // documented "not found" — caller checks nil
	}
	return &resp.Artists[0], nil
}

// GetAlbum returns an album by ID.
func (c *Client) GetAlbum(ctx context.Context, id string) (*Album, error) {
	var resp albumsResp
	if err := c.get(ctx, "album.php?m="+url.QueryEscape(id), &resp); err != nil {
		return nil, err
	}
	if len(resp.Album) == 0 {
		return nil, nil //nolint:nilnil // documented "not found" — caller checks nil
	}
	return &resp.Album[0], nil
}

// GetAlbumsByArtist returns all albums by an artist ID.
func (c *Client) GetAlbumsByArtist(ctx context.Context, artistID string) ([]Album, error) {
	var resp albumsResp
	if err := c.get(ctx, "album.php?i="+url.QueryEscape(artistID), &resp); err != nil {
		return nil, err
	}
	return resp.Album, nil
}

// GetTracksByAlbum returns all tracks on an album.
func (c *Client) GetTracksByAlbum(ctx context.Context, albumID string) ([]Track, error) {
	var resp tracksResp
	if err := c.get(ctx, "track.php?m="+url.QueryEscape(albumID), &resp); err != nil {
		return nil, err
	}
	return resp.Track, nil
}

// GetMusicVideos returns music videos for an artist.
func (c *Client) GetMusicVideos(ctx context.Context, artistID string) ([]MusicVideo, error) {
	var resp mvidsResp
	if err := c.get(ctx, "mvid.php?i="+url.QueryEscape(artistID), &resp); err != nil {
		return nil, err
	}
	return resp.Mvids, nil
}

// GetDiscography returns the discography for an artist.
func (c *Client) GetDiscography(ctx context.Context, artist string) ([]Discography, error) {
	var resp discographyResp
	if err := c.get(ctx, "discography.php?s="+url.QueryEscape(artist), &resp); err != nil {
		return nil, err
	}
	return resp.Album, nil
}

// GetTopTracks returns the top 10 tracks for an artist.
func (c *Client) GetTopTracks(ctx context.Context, artist string) ([]Track, error) {
	var resp tracksResp
	if err := c.get(ctx, "track-top10.php?s="+url.QueryEscape(artist), &resp); err != nil {
		return nil, err
	}
	return resp.Track, nil
}

// GetTrending returns trending music for a country and format.
func (c *Client) GetTrending(ctx context.Context, country, format string) ([]Trending, error) {
	var resp trendingResp
	if err := c.get(ctx, "trending.php?country="+url.QueryEscape(country)+"&type=itunes&format="+url.QueryEscape(format), &resp); err != nil {
		return nil, err
	}
	return resp.Trending, nil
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
