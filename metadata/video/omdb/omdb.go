package omdb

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

const defaultBaseURL = "https://www.omdbapi.com"

// Client is an OMDb API client.
type Client struct {
	*metadata.BaseClient
	apiKey string
}

// New creates an OMDb [Client] using the given API key.
func New(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultBaseURL, "omdb", opts...)
	return &Client{BaseClient: bc, apiKey: apiKey}
}

// errorResponse is used to detect API errors in the JSON response.
type errorResponse struct {
	Response string `json:"Response"`
	Error    string `json:"Error"`
}

// APIError is returned when the OMDb API responds with Response=False or a non-2xx status.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return "omdb: " + e.Message
	}
	return "omdb: HTTP " + strconv.Itoa(e.StatusCode)
}

func (c *Client) get(ctx context.Context, params url.Values, dst any) error {
	params.Set("apikey", c.apiKey)
	params.Set("r", "json")

	u := c.BaseURL() + "/?" + params.Encode()

	body, status, err := c.DoRawURL(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		return fmt.Errorf("omdb: get: %w", transportCause(err))
	}

	if status < 200 || status >= 300 {
		return &APIError{StatusCode: status, Message: string(body)}
	}

	var errResp errorResponse
	if err := json.Unmarshal(body, &errResp); err == nil && errResp.Response == "False" {
		return &APIError{StatusCode: status, Message: errResp.Error}
	}

	if dst != nil {
		if err := json.Unmarshal(body, dst); err != nil {
			return fmt.Errorf("omdb: decode response: %w", err)
		}
	}

	return nil
}

// GetByIMDbID retrieves a title by its IMDb ID (e.g. "tt0111161").
// Pass PlotShort or PlotFull to control the plot length; pass "" for the default (short).
func (c *Client) GetByIMDbID(ctx context.Context, imdbID string, plot PlotLength) (*Title, error) {
	params := url.Values{"i": {imdbID}}
	if plot != "" {
		params.Set("plot", string(plot))
	}
	var out Title
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetByTitle retrieves the most popular match for the given title.
// Year and mediaType are optional filters; pass 0 and "" to omit.
func (c *Client) GetByTitle(ctx context.Context, title string, year int, mediaType MediaType, plot PlotLength) (*Title, error) {
	params := url.Values{"t": {title}}
	if year > 0 {
		params.Set("y", strconv.Itoa(year))
	}
	if mediaType != "" {
		params.Set("type", string(mediaType))
	}
	if plot != "" {
		params.Set("plot", string(plot))
	}
	var out Title
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Search searches for titles matching the given query string.
// Year, mediaType, and page are optional filters; pass 0, "", and 0 to omit.
func (c *Client) Search(ctx context.Context, query string, year int, mediaType MediaType, page int) (*SearchResponse, error) {
	params := url.Values{"s": {query}}
	if year > 0 {
		params.Set("y", strconv.Itoa(year))
	}
	if mediaType != "" {
		params.Set("type", string(mediaType))
	}
	if page > 0 {
		params.Set("page", strconv.Itoa(page))
	}
	var out SearchResponse
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSeason retrieves all episodes for a given season of a series.
// The series is identified by its IMDb ID.
func (c *Client) GetSeason(ctx context.Context, imdbID string, season int) (*SeasonResponse, error) {
	params := url.Values{
		"i":      {imdbID},
		"Season": {strconv.Itoa(season)},
	}
	var out SeasonResponse
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetEpisode retrieves a specific episode of a series.
// The series is identified by its IMDb ID.
func (c *Client) GetEpisode(ctx context.Context, imdbID string, season, episode int) (*Title, error) {
	params := url.Values{
		"i":       {imdbID},
		"Season":  {strconv.Itoa(season)},
		"Episode": {strconv.Itoa(episode)},
	}
	var out Title
	if err := c.get(ctx, params, &out); err != nil {
		return nil, err
	}
	return &out, nil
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
