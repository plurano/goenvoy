package lastfm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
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
		return fmt.Errorf("lastfm: decode response: %w", err)
	}
	return nil
}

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
		return fmt.Errorf("lastfm: read response: %w", err)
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
func transportCause(err error) (cause error) {
	// Why: a custom transport can return a typed nil error whose methods panic when read, even inside errors.As; such a cause is withheld.
	defer func() {
		if recover() != nil {
			cause = withheldError{}
		}
	}()
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return err
	}
	return classified(rebuiltCause(urlErr.Err), urlErr.Timeout(), urlErr.Err)
}

// rebuiltCause returns err rebuilt from parts that cannot repeat the request URL.
func rebuiltCause(err error) error {
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		op := knownWord(opErr.Op, "dial", "read", "write", "close", "proxyconnect", "local error", "remote error")
		network := knownWord(opErr.Net, "tcp", "tcp4", "tcp6", "udp", "udp4", "udp6", "ip", "ip4", "ip6", "unix")
		return &net.OpError{Op: op, Net: network, Source: ipAddr(opErr.Source), Addr: ipAddr(opErr.Addr), Err: netCause(opErr.Err)}
	}
	return netCause(err)
}

// classified returns cause, or a transportError around it when the original cause gave another timeout answer or matched a context or EOF sentinel that cause does not.
func classified(cause error, timeout bool, original error) error {
	missing := make([]error, 0, 4)
	for _, known := range [...]error{context.DeadlineExceeded, context.Canceled, io.ErrUnexpectedEOF, io.EOF} {
		if errors.Is(original, known) && !errors.Is(cause, known) {
			missing = append(missing, known)
		}
	}
	if timeout == timeoutOf(cause) && len(missing) == 0 {
		return cause
	}
	return &transportError{cause: cause, timeout: timeout, sentinels: missing}
}

// transportError is a rebuilt cause that keeps the timeout answer and the context and EOF matches of the original cause.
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

// netCause returns a DNS or syscall error rebuilt from known parts, or what errnoCause returns for err.
func netCause(err error) error {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		text := knownWord(dnsErr.Err, "no such host", "server misbehaving", "i/o timeout", "lame referral", "no answer from DNS server", "cannot unmarshal DNS message", "invalid DNS response", "no suitable address found")
		// Why: IsTimeout follows err, not the DNS error alone, so a wrapper above it keeps its own timeout result.
		return &net.DNSError{Err: text, Name: "(host withheld)", Server: ipPort(dnsErr.Server), IsTimeout: timeoutOf(err), IsTemporary: dnsErr.IsTemporary, IsNotFound: dnsErr.IsNotFound, UnwrapErr: sentinelCause(dnsErr.UnwrapErr)}
	}
	var sysErr *os.SyscallError
	if errors.As(err, &sysErr) {
		name := knownWord(sysErr.Syscall, "connect", "connectex", "read", "write", "wsarecv", "wsasend", "recvfrom", "sendto", "socket", "setsockopt", "getsockopt")
		return &os.SyscallError{Syscall: name, Err: errnoCause(sysErr.Err)}
	}
	return errnoCause(err)
}

// errnoCause returns the errno below 1<<16 or the context and EOF sentinels that err matches, or a withheldError that keeps its timeout signal.
func errnoCause(err error) error {
	var errno syscall.Errno
	// Why: Linux and Windows errno values stay below 1<<16; a larger value can carry key bytes into the text and errors.As.
	if errors.As(err, &errno) && errno < 1<<16 {
		return errno
	}
	if known := sentinelCause(err); known != nil {
		return known
	}
	return withheldError{timeout: timeoutOf(err)}
}

// sentinelCause returns the context and EOF sentinels that err matches, joined when there are several, or nil.
func sentinelCause(err error) error {
	found := make([]error, 0, 4)
	for _, known := range [...]error{context.DeadlineExceeded, context.Canceled, io.ErrUnexpectedEOF, io.EOF} {
		if errors.Is(err, known) {
			found = append(found, known)
		}
	}
	if len(found) == 1 {
		return found[0]
	}
	return errors.Join(found...)
}

// timeoutOf reports whether err or a cause it wraps says it is a timeout; like url.Error, it needs only a Timeout method.
func timeoutOf(err error) bool {
	var timeout interface{ Timeout() bool }
	return errors.As(err, &timeout) && timeout.Timeout()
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

// ipPort returns hostport rebuilt from its IP address and numeric port without a zone, else an empty string.
// Why: net.SplitHostPort accepts any port text, so returning the input as is could carry the key.
func ipPort(hostport string) string {
	addrPort, err := netip.ParseAddrPort(hostport)
	if err != nil {
		return ""
	}
	return netip.AddrPortFrom(addrPort.Addr().WithZone(""), addrPort.Port()).String()
}

// ipAddr returns a copy of a TCP or UDP address with only a valid IP in a new slice and a port in the TCP and UDP range, else nil.
// Why: a custom transport can put key bytes into the IP slice, the port or an IPv6 zone, and errors.As hands the address to callers.
func ipAddr(addr net.Addr) net.Addr {
	switch a := addr.(type) {
	case *net.TCPAddr:
		if a != nil {
			return &net.TCPAddr{IP: ipCopy(a.IP), Port: portOf(a.Port)}
		}
	case *net.UDPAddr:
		if a != nil {
			return &net.UDPAddr{IP: ipCopy(a.IP), Port: portOf(a.Port)}
		}
	}
	return nil
}

// ipCopy returns ip in a new slice when it holds 4 or 16 bytes, else nil.
func ipCopy(ip net.IP) net.IP {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return nil
	}
	return net.IP(addr.AsSlice())
}

// portOf returns port when it fits the TCP and UDP range, else 0.
func portOf(port int) int {
	if port < 0 || port > 65535 {
		return 0
	}
	return port
}
