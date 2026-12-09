package steam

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
	"strings"
	"sync"
	"syscall"

	"github.com/golusoris/goenvoy/metadata"
)

const (
	defaultStoreURL  = "https://store.steampowered.com/api"
	defaultWebAPIURL = "https://api.steampowered.com"
)

// Client is a Steam API client.
type Client struct {
	*metadata.BaseClient
	mu        sync.RWMutex // Why: guards storeURL/webAPIURL mutated via Set* while other goroutines read them.
	storeURL  string
	webAPIURL string
	apiKey    string
}

// APIError is returned when the API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("steam: %s: %s", e.Status, e.Body)
}

// New creates a Steam API [Client].
func New(opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultStoreURL, "steam", opts...)
	return &Client{BaseClient: bc, storeURL: defaultStoreURL, webAPIURL: defaultWebAPIURL}
}

// NewWithAPIKey creates a Steam API [Client] with an API key for authenticated endpoints.
func NewWithAPIKey(apiKey string, opts ...metadata.Option) *Client {
	bc := metadata.NewBaseClient(defaultStoreURL, "steam", opts...)
	return &Client{BaseClient: bc, storeURL: defaultStoreURL, webAPIURL: defaultWebAPIURL, apiKey: apiKey}
}

// SetStoreURL overrides the Steam Store API base URL (useful for testing).
func (c *Client) SetStoreURL(u string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.storeURL = strings.TrimRight(u, "/")
}

// SetWebAPIURL overrides the Steam Web API base URL (useful for testing).
func (c *Client) SetWebAPIURL(u string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.webAPIURL = strings.TrimRight(u, "/")
}

func (c *Client) getStoreURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.storeURL
}

func (c *Client) getWebAPIURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.webAPIURL
}

// get executes a GET request, decodes JSON into v, and surfaces response body close errors.
func (c *Client) get(ctx context.Context, u string, v any) (err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return errors.New("steam: create request: invalid request URL")
		}
		return fmt.Errorf("steam: create request: %w", err)
	}

	resp, err := c.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("steam: request: %w", transportCause(err))
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("steam: close response body: %w", cerr))
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("steam: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("steam: decode response: %w", err)
	}
	return nil
}

func (c *Client) webAPIKeyParam() string {
	if c.apiKey != "" {
		return "&key=" + url.QueryEscape(c.apiKey)
	}
	return ""
}

// GetAppDetails returns detailed information about a single Steam app.
func (c *Client) GetAppDetails(ctx context.Context, appID int) (*AppDetails, error) {
	u := c.getStoreURL() + "/appdetails?appids=" + strconv.Itoa(appID)

	var wrapper map[string]appDetailsWrapper
	if err := c.get(ctx, u, &wrapper); err != nil {
		return nil, err
	}

	entry, ok := wrapper[strconv.Itoa(appID)]
	if !ok || !entry.Success {
		return nil, fmt.Errorf("steam: app %d not found or request unsuccessful", appID)
	}

	return &entry.Data, nil
}

// GetMultipleAppDetails returns details for multiple Steam apps at once.
func (c *Client) GetMultipleAppDetails(ctx context.Context, appIDs []int) (map[int]*AppDetails, error) {
	ids := make([]string, len(appIDs))
	for i, id := range appIDs {
		ids[i] = strconv.Itoa(id)
	}

	u := c.getStoreURL() + "/appdetails?appids=" + strings.Join(ids, ",")

	var wrapper map[string]appDetailsWrapper
	if err := c.get(ctx, u, &wrapper); err != nil {
		return nil, err
	}

	result := make(map[int]*AppDetails, len(appIDs))
	for _, id := range appIDs {
		entry, ok := wrapper[strconv.Itoa(id)]
		if ok && entry.Success {
			details := entry.Data
			result[id] = &details
		}
	}

	return result, nil
}

// GetFeatured returns currently featured games on the Steam store.
func (c *Client) GetFeatured(ctx context.Context) (*FeaturedResponse, error) {
	u := c.getStoreURL() + "/featured"
	var resp FeaturedResponse
	if err := c.get(ctx, u, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetFeaturedCategories returns featured store categories.
func (c *Client) GetFeaturedCategories(ctx context.Context) (*FeaturedCategories, error) {
	u := c.getStoreURL() + "/featuredcategories"
	var resp FeaturedCategories
	if err := c.get(ctx, u, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAppList returns the complete list of all Steam applications.
func (c *Client) GetAppList(ctx context.Context) ([]AppListEntry, error) {
	u := c.getWebAPIURL() + "/ISteamApps/GetAppList/v2/"
	if c.apiKey != "" {
		u += "?key=" + url.QueryEscape(c.apiKey)
	}

	var resp appListResponse
	if err := c.get(ctx, u, &resp); err != nil {
		return nil, err
	}

	return resp.AppList.Apps, nil
}

// GetCurrentPlayers returns the number of current players for a Steam app.
func (c *Client) GetCurrentPlayers(ctx context.Context, appID int) (int, error) {
	u := c.getWebAPIURL() + "/ISteamUserStats/GetNumberOfCurrentPlayers/v1/?appid=" + strconv.Itoa(appID) + c.webAPIKeyParam()

	var resp currentPlayersResponse
	if err := c.get(ctx, u, &resp); err != nil {
		return 0, err
	}

	return resp.Response.PlayerCount, nil
}

// GetAppNews returns news articles for a Steam app.
func (c *Client) GetAppNews(ctx context.Context, appID, count, maxLength int) ([]NewsItem, error) {
	u := c.getWebAPIURL() + "/ISteamNews/GetNewsForApp/v2/?appid=" + strconv.Itoa(appID) +
		"&count=" + strconv.Itoa(count) +
		"&maxlength=" + strconv.Itoa(maxLength) +
		c.webAPIKeyParam()

	var resp appNewsResponse
	if err := c.get(ctx, u, &resp); err != nil {
		return nil, err
	}

	return resp.AppNews.NewsItems, nil
}

// GetGlobalAchievements returns global achievement unlock percentages for a Steam app.
func (c *Client) GetGlobalAchievements(ctx context.Context, appID int) ([]Achievement, error) {
	u := c.getWebAPIURL() + "/ISteamUserStats/GetGlobalAchievementPercentagesForApp/v2/?gameid=" + strconv.Itoa(appID) + c.webAPIKeyParam()

	var resp achievementsResponse
	if err := c.get(ctx, u, &resp); err != nil {
		return nil, err
	}

	return resp.AchievementPercentages.Achievements, nil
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
