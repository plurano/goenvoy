package googlebooks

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
