package kavita

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout   = 30 * time.Second
	defaultUserAgent = "goenvoy/0.0.1"
	maxRedirects     = 10
)

// Client is a Kavita API client.
type Client struct {
	baseURL   string
	apiKey    string
	userAgent string
	http      *http.Client
}

// Option configures the Client.
type Option func(*Client)

// WithHTTPClient sets a custom HTTP client.
// Its CheckRedirect decides only on redirects to the scheme and host of the base URL, and a changed target is checked too;
// all others fail, and redirects stop after 10.
func WithHTTPClient(c *http.Client) Option {
	return func(cl *Client) { cl.http = c }
}

// WithUserAgent sets the User-Agent header for all requests.
func WithUserAgent(ua string) Option {
	return func(cl *Client) { cl.userAgent = ua }
}

// New creates a new Kavita client.
//
// The baseURL should include the protocol and host (e.g. "http://localhost:5000").
// Every request sends the API key in the X-Api-Key header, which Kavita accepts since version 0.8.9.
// A redirect to another scheme or host fails, so the key does not leave the server.
// It returns an error if baseURL is not a valid HTTP/HTTPS URL.
func New(baseURL, apiKey string, opts ...Option) (*Client, error) {
	baseURL = strings.TrimRight(baseURL, "/")

	u, err := url.Parse(baseURL)
	if err != nil {
		// Why: message omits the URL because url.Parse errors repeat the input, which may hold a password or key.
		return nil, errors.New("kavita: invalid base URL")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("kavita: invalid base URL: must be http(s) with a host")
	}

	c := &Client{
		baseURL:   baseURL,
		apiKey:    apiKey,
		userAgent: defaultUserAgent,
		http:      &http.Client{Timeout: defaultTimeout, Transport: sharedTransport},
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// Authenticate checks the API key with a request for the user that owns it.
//
// Calling it is optional: every request carries the key, and the client holds no session.
// An answer that names no user, such as the login page of a proxy, is an error.
func (c *Client) Authenticate(ctx context.Context) error {
	var account struct {
		ID int `json:"id"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/Account", nil, &account); err != nil {
		return err
	}
	if account.ID <= 0 {
		return errors.New("kavita: authenticate: the answer names no user")
	}
	return nil
}

// parseResponse checks for error status codes and unmarshals the body.
func parseResponse(resp *http.Response, rb []byte, v any) error {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(rb)}
	}

	if v == nil {
		return nil
	}
	if resp.StatusCode == http.StatusNoContent {
		// Why: Kavita can answer 204 without a body, instead of 404, for an ID it does not have.
		return &APIError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(rb)}
	}
	if err := json.Unmarshal(rb, v); err != nil {
		return fmt.Errorf("kavita: decode response: %w", err)
	}
	return nil
}

// do sends a request and decodes the answer into v, unless v is nil.
func (c *Client) do(ctx context.Context, method, path string, body, v any) error {
	resp, err := c.send(ctx, method, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	rb, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("kavita: read response: %w", err)
	}

	return parseResponse(resp, rb, v)
}

// keepOrigin returns a copy of hc that refuses redirects to another scheme or host.
// Redirects within the origin follow the policy of hc, up to maxRedirects.
func keepOrigin(hc *http.Client) *http.Client {
	kept := *hc
	kept.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		// Why: net/http copies X-Api-Key to every redirect target, unlike Authorization.
		base := origin(via[0].URL)
		if origin(req.URL) != base {
			return errors.New("redirect to another scheme or host refused")
		}
		if len(via) >= maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}
		if hc.CheckRedirect == nil {
			return nil
		}
		if err := hc.CheckRedirect(req, via); err != nil {
			return err //nolint:wrapcheck // net/http compares http.ErrUseLastResponse with ==
		}
		// Why: hc.CheckRedirect can change req.URL.
		if origin(req.URL) != base {
			return errors.New("redirect to another scheme or host refused")
		}
		return nil
	}
	return &kept
}

// origin returns the scheme, host and port of u in one form, with the default port written out.
func origin(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	} else if n, err := strconv.Atoi(port); err == nil {
		port = strconv.Itoa(n)
	}
	// Why: strings.ToLower turns letters such as U+0130 into ASCII, strings.Map turns invalid UTF-8 into U+FFFD, and IPv6 zones after '%' keep case.
	host := []byte(u.Hostname())
	for i, b := range host {
		if b == '%' {
			break
		}
		if 'A' <= b && b <= 'Z' {
			host[i] = b + 'a' - 'A'
		}
	}
	return u.Scheme + "://" + string(host) + ":" + port
}

// send sends a request with the API key in its header. The caller closes the body.
func (c *Client) send(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var reqBody io.Reader = http.NoBody
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("kavita: marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			// Why: url.Error repeats the request URL, which may hold a password or key.
			return nil, errors.New("kavita: build request: invalid request URL")
		}
		return nil, fmt.Errorf("kavita: build request: %w", err)
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("User-Agent", c.userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := keepOrigin(c.http).Do(req)
	if err != nil {
		return nil, fmt.Errorf("kavita: %s %s: %w", method, path, err)
	}
	return resp, nil
}

// GetLibraries returns all libraries that the user of the API key can access.
func (c *Client) GetLibraries(ctx context.Context) ([]Library, error) {
	var rows []libraryRow
	if err := c.do(ctx, http.MethodGet, "/api/Library/libraries", nil, &rows); err != nil {
		return nil, err
	}
	libs := make([]Library, 0, len(rows))
	for _, row := range rows {
		libs = append(libs, row.library())
	}
	return libs, nil
}

// GetLibrary returns a single library by ID.
// Kavita 0.8.9 answers only admins and gives other users status 403.
// Kavita 0.9 leaves FolderPath and LastScanned empty for users who are not admins.
// For an unknown ID it returns an [APIError] with the status of the server:
// 204 for admins; for other users 403 on 0.8.9 and 404 on 0.9.
func (c *Client) GetLibrary(ctx context.Context, id int) (*Library, error) {
	var row libraryRow
	if err := c.do(ctx, http.MethodGet, "/api/Library?libraryId="+strconv.Itoa(id), nil, &row); err != nil {
		return nil, err
	}
	lib := row.library()
	return &lib, nil
}

// ScanLibrary triggers a scan for the given library. The user of the API key must be an admin.
func (c *Client) ScanLibrary(ctx context.Context, id int) error {
	return c.do(ctx, http.MethodPost, "/api/Library/scan?libraryId="+strconv.Itoa(id), nil, nil)
}

// GetSeries returns the series of the library with the given ID.
// Kavita leaves out series that the user of the API key may not see or has collapsed into a related series.
// The server takes the library as a filter statement (openapi.json, SeriesFilterV2Dto).
func (c *Client) GetSeries(ctx context.Context, libraryID int) ([]Series, error) {
	var series []Series
	if err := c.do(ctx, http.MethodPost, "/api/Series/v2", newLibraryFilter(libraryID), &series); err != nil {
		return nil, err
	}
	return series, nil
}

// GetOneSeries returns a single series by ID.
// For an unknown ID it returns an [APIError] with the status of the server: 204 on Kavita 0.8.9 and 404 on 0.9.
func (c *Client) GetOneSeries(ctx context.Context, id int) (*Series, error) {
	var s Series
	if err := c.do(ctx, http.MethodGet, "/api/Series/"+strconv.Itoa(id), nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// GetVolumes returns all volumes for a series.
// For an unknown ID it returns an empty list, or an [APIError] with status 404 for users of Kavita 0.9
// who are not admins.
func (c *Client) GetVolumes(ctx context.Context, seriesID int) ([]Volume, error) {
	var vols []Volume
	if err := c.do(ctx, http.MethodGet, "/api/Series/volumes?seriesId="+strconv.Itoa(seriesID), nil, &vols); err != nil {
		return nil, err
	}
	return vols, nil
}

// GetChapter returns a single chapter by ID.
// For an unknown ID it returns an [APIError] with the status of the server: 204, or 404 for users of Kavita 0.9
// who are not admins.
func (c *Client) GetChapter(ctx context.Context, id int) (*Chapter, error) {
	var ch Chapter
	if err := c.do(ctx, http.MethodGet, "/api/Chapter?chapterId="+strconv.Itoa(id), nil, &ch); err != nil {
		return nil, err
	}
	return &ch, nil
}

// GetCollections returns all collections.
func (c *Client) GetCollections(ctx context.Context) ([]Collection, error) {
	var cols []Collection
	if err := c.do(ctx, http.MethodGet, "/api/Collection", nil, &cols); err != nil {
		return nil, err
	}
	return cols, nil
}

// GetReadingLists returns the reading lists of the user and the promoted ones, without their items.
func (c *Client) GetReadingLists(ctx context.Context) ([]ReadingList, error) {
	var rls []ReadingList
	if err := c.do(ctx, http.MethodPost, "/api/ReadingList/lists", nil, &rls); err != nil {
		return nil, err
	}
	return rls, nil
}

// GetUsers returns all users. The user of the API key must be an admin.
func (c *Client) GetUsers(ctx context.Context) ([]User, error) {
	var users []User
	if err := c.do(ctx, http.MethodGet, "/api/Users", nil, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// GetServerInfo returns the version and the install ID of the server. The user of the API key must be an admin.
func (c *Client) GetServerInfo(ctx context.Context) (*ServerInfo, error) {
	var row serverInfoRow
	if err := c.do(ctx, http.MethodGet, "/api/Server/server-info-slim", nil, &row); err != nil {
		return nil, err
	}
	return &ServerInfo{Version: row.KavitaVersion, InstallID: row.InstallID}, nil
}

// Search performs a search query and returns matching results.
func (c *Client) Search(ctx context.Context, query string) (*SearchResult, error) {
	var row searchRow
	if err := c.do(ctx, http.MethodGet, "/api/Search/search?queryString="+url.QueryEscape(query), nil, &row); err != nil {
		return nil, err
	}
	return row.result(), nil
}
