package prowlarr

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/golusoris/goenvoy/arr/v2"
)

// Client is a Prowlarr API client.
type Client struct {
	base *arr.BaseClient
}

// New creates a Prowlarr [Client] for the instance at baseURL.
func New(baseURL, apiKey string, opts ...arr.Option) (*Client, error) {
	c, err := arr.NewServiceClient(baseURL, apiKey, func(b *arr.BaseClient) *Client { return &Client{base: b} }, opts...)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: new client: %w", err)
	}
	return c, nil
}

// GetIndexers returns all configured indexers.
func (c *Client) GetIndexers(ctx context.Context) ([]Indexer, error) {
	indexers, err := arr.GetList[Indexer](ctx, c.base, "/api/v1/indexer")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexers: %w", err)
	}
	return indexers, nil
}

// GetIndexer returns a single indexer by its database ID.
func (c *Client) GetIndexer(ctx context.Context, id int) (*Indexer, error) {
	path := fmt.Sprintf("/api/v1/indexer/%d", id)
	indexer, err := arr.GetOne[Indexer](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer: %w", err)
	}
	return indexer, nil
}

// AddIndexer adds a new indexer to Prowlarr.
func (c *Client) AddIndexer(ctx context.Context, indexer *Indexer) (*Indexer, error) {
	created, err := arr.PostOne[Indexer](ctx, c.base, "/api/v1/indexer", indexer)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: add indexer: %w", err)
	}
	return created, nil
}

// UpdateIndexer updates an existing indexer.
func (c *Client) UpdateIndexer(ctx context.Context, indexer *Indexer) (*Indexer, error) {
	path := fmt.Sprintf("/api/v1/indexer/%d", indexer.ID)
	updated, err := arr.PutOne[Indexer](ctx, c.base, path, indexer)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update indexer: %w", err)
	}
	return updated, nil
}

// DeleteIndexer removes an indexer by its database ID.
func (c *Client) DeleteIndexer(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v1/indexer/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete indexer: %w", err)
	}
	return nil
}

// GetIndexerCategories returns the global list of Newznab/Torznab categories.
func (c *Client) GetIndexerCategories(ctx context.Context) ([]IndexerCategory, error) {
	categories, err := arr.GetList[IndexerCategory](ctx, c.base, "/api/v1/indexer/categories")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer categories: %w", err)
	}
	return categories, nil
}

// GetApplications returns all connected PVR applications.
func (c *Client) GetApplications(ctx context.Context) ([]Application, error) {
	applications, err := arr.GetList[Application](ctx, c.base, "/api/v1/applications")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get applications: %w", err)
	}
	return applications, nil
}

// GetApplication returns a single application by its database ID.
func (c *Client) GetApplication(ctx context.Context, id int) (*Application, error) {
	path := fmt.Sprintf("/api/v1/applications/%d", id)
	application, err := arr.GetOne[Application](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get application: %w", err)
	}
	return application, nil
}

// AddApplication adds a new application to Prowlarr.
func (c *Client) AddApplication(ctx context.Context, app *Application) (*Application, error) {
	application, err := arr.PostOne[Application](ctx, c.base, "/api/v1/applications", app)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: add application: %w", err)
	}
	return application, nil
}

// UpdateApplication updates an existing application.
func (c *Client) UpdateApplication(ctx context.Context, app *Application) (*Application, error) {
	path := fmt.Sprintf("/api/v1/applications/%d", app.ID)
	application, err := arr.PutOne[Application](ctx, c.base, path, app)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update application: %w", err)
	}
	return application, nil
}

// DeleteApplication removes a connected application by its ID.
func (c *Client) DeleteApplication(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v1/applications/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete application: %w", err)
	}
	return nil
}

// GetAppProfiles returns all app profiles.
func (c *Client) GetAppProfiles(ctx context.Context) ([]AppProfile, error) {
	profiles, err := arr.GetList[AppProfile](ctx, c.base, "/api/v1/appprofile")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get app profiles: %w", err)
	}
	return profiles, nil
}

// GetAppProfile returns a single app profile by its ID.
func (c *Client) GetAppProfile(ctx context.Context, id int) (*AppProfile, error) {
	path := fmt.Sprintf("/api/v1/appprofile/%d", id)
	profile, err := arr.GetOne[AppProfile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get app profile: %w", err)
	}
	return profile, nil
}

// AddAppProfile creates a new app profile.
func (c *Client) AddAppProfile(ctx context.Context, profile *AppProfile) (*AppProfile, error) {
	created, err := arr.PostOne[AppProfile](ctx, c.base, "/api/v1/appprofile", profile)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: add app profile: %w", err)
	}
	return created, nil
}

// UpdateAppProfile updates an existing app profile.
func (c *Client) UpdateAppProfile(ctx context.Context, profile *AppProfile) (*AppProfile, error) {
	path := fmt.Sprintf("/api/v1/appprofile/%d", profile.ID)
	updated, err := arr.PutOne[AppProfile](ctx, c.base, path, profile)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update app profile: %w", err)
	}
	return updated, nil
}

// DeleteAppProfile removes an app profile by its ID.
func (c *Client) DeleteAppProfile(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v1/appprofile/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete app profile: %w", err)
	}
	return nil
}

// SearchOptions configures a search request.
type SearchOptions struct {
	Query      string
	Type       string // "search", "tvsearch", "movie", "music", "book"
	IndexerIDs []int
	Categories []int
	Limit      int
	Offset     int
}

// Search performs a search across configured indexers.
func (c *Client) Search(ctx context.Context, opts *SearchOptions) ([]Release, error) {
	releases, err := arr.GetList[Release](ctx, c.base, searchPath(opts))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: search: %w", err)
	}
	return releases, nil
}

// searchPath encodes opts into the /api/v1/search request path.
func searchPath(opts *SearchOptions) string {
	params := url.Values{}
	if opts.Query != "" {
		params.Set("query", opts.Query)
	}
	if opts.Type != "" {
		params.Set("type", opts.Type)
	}
	for _, id := range opts.IndexerIDs {
		params.Add("indexerIds", strconv.Itoa(id))
	}
	for _, cat := range opts.Categories {
		params.Add("categories", strconv.Itoa(cat))
	}
	if opts.Limit > 0 {
		params.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Offset > 0 {
		params.Set("offset", strconv.Itoa(opts.Offset))
	}
	if encoded := params.Encode(); encoded != "" {
		return "/api/v1/search?" + encoded
	}
	return "/api/v1/search"
}

// GrabRelease sends a release to the download client.
func (c *Client) GrabRelease(ctx context.Context, release *Release) (*Release, error) {
	out, err := arr.PostOne[Release](ctx, c.base, "/api/v1/search", release)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: grab release: %w", err)
	}
	return out, nil
}

// GetDownloadClients returns all configured download clients.
func (c *Client) GetDownloadClients(ctx context.Context) ([]DownloadClientResource, error) {
	clients, err := arr.GetList[DownloadClientResource](ctx, c.base, "/api/v1/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get download clients: %w", err)
	}
	return clients, nil
}

// SendCommand triggers a named command.
func (c *Client) SendCommand(ctx context.Context, cmd arr.CommandRequest) (*arr.CommandResponse, error) {
	resp, err := arr.PostOne[arr.CommandResponse](ctx, c.base, "/api/v1/command", cmd)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: send command: %w", err)
	}
	return resp, nil
}

// GetCommands returns all currently queued or running commands.
func (c *Client) GetCommands(ctx context.Context) ([]arr.CommandResponse, error) {
	items, err := arr.GetList[arr.CommandResponse](ctx, c.base, "/api/v1/command")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get commands: %w", err)
	}
	return items, nil
}

// GetCommand returns the status of a single command by its ID.
func (c *Client) GetCommand(ctx context.Context, id int) (*arr.CommandResponse, error) {
	path := fmt.Sprintf("/api/v1/command/%d", id)
	resp, err := arr.GetOne[arr.CommandResponse](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get command: %w", err)
	}
	return resp, nil
}

// GetHealth returns current health check results.
func (c *Client) GetHealth(ctx context.Context) ([]arr.HealthCheck, error) {
	checks, err := arr.GetList[arr.HealthCheck](ctx, c.base, "/api/v1/health")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get health: %w", err)
	}
	return checks, nil
}

// GetSystemStatus returns Prowlarr system information.
func (c *Client) GetSystemStatus(ctx context.Context) (*arr.StatusResponse, error) {
	resp, err := arr.GetOne[arr.StatusResponse](ctx, c.base, "/api/v1/system/status")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get system status: %w", err)
	}
	return resp, nil
}

// GetTags returns all tags.
func (c *Client) GetTags(ctx context.Context) ([]arr.Tag, error) {
	tags, err := arr.GetList[arr.Tag](ctx, c.base, "/api/v1/tag")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get tags: %w", err)
	}
	return tags, nil
}

// CreateTag creates a new tag and returns it with its assigned ID.
func (c *Client) CreateTag(ctx context.Context, label string) (*arr.Tag, error) {
	tag, err := arr.PostOne[arr.Tag](ctx, c.base, "/api/v1/tag", arr.Tag{Label: label})
	if err != nil {
		return nil, fmt.Errorf("prowlarr: create tag: %w", err)
	}
	return tag, nil
}

// GetHistory returns the indexer history with pagination.
func (c *Client) GetHistory(ctx context.Context, page, pageSize int) (*arr.PagingResource[HistoryRecord], error) {
	path := fmt.Sprintf("/api/v1/history?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[HistoryRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get history: %w", err)
	}
	return out, nil
}

// GetHistorySince returns history events since a specific date (RFC 3339 timestamp).
func (c *Client) GetHistorySince(ctx context.Context, date string) ([]HistoryRecord, error) {
	path := "/api/v1/history/since?date=" + url.QueryEscape(date)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get history since: %w", err)
	}
	return records, nil
}

// GetHistoryByIndexer returns history events for a specific indexer.
func (c *Client) GetHistoryByIndexer(ctx context.Context, indexerID, limit int) ([]HistoryRecord, error) {
	path := fmt.Sprintf("/api/v1/history/indexer?indexerId=%d&limit=%d", indexerID, limit)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get history by indexer: %w", err)
	}
	return records, nil
}

// GetIndexerStats returns aggregated indexer statistics for the given date range.
func (c *Client) GetIndexerStats(ctx context.Context, startDate, endDate string) (*IndexerStats, error) {
	params := []string{}
	if startDate != "" {
		params = append(params, "startDate="+url.QueryEscape(startDate))
	}
	if endDate != "" {
		params = append(params, "endDate="+url.QueryEscape(endDate))
	}
	path := "/api/v1/indexerstats"
	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}
	stats, err := arr.GetOne[IndexerStats](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer stats: %w", err)
	}
	return stats, nil
}

// GetIndexerStatuses returns the status of all indexers (including disabled ones).
func (c *Client) GetIndexerStatuses(ctx context.Context) ([]IndexerStatus, error) {
	status, err := arr.GetList[IndexerStatus](ctx, c.base, "/api/v1/indexerstatus")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer statuses: %w", err)
	}
	return status, nil
}

// ---------- Indexer Extended ----------.

// GetIndexerSchema returns the schema for all indexer types.
func (c *Client) GetIndexerSchema(ctx context.Context) ([]Indexer, error) {
	indexers, err := arr.GetList[Indexer](ctx, c.base, "/api/v1/indexer/schema")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer schema: %w", err)
	}
	return indexers, nil
}

// TestIndexer tests an indexer configuration.
func (c *Client) TestIndexer(ctx context.Context, idx *Indexer) error {
	if err := c.base.Post(ctx, "/api/v1/indexer/test", idx, nil); err != nil {
		return fmt.Errorf("prowlarr: test indexer: %w", err)
	}
	return nil
}

// TestAllIndexers tests all configured indexers.
func (c *Client) TestAllIndexers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/indexer/testall", nil, nil); err != nil {
		return fmt.Errorf("prowlarr: test all indexers: %w", err)
	}
	return nil
}

// BulkUpdateIndexers updates multiple indexers at once.
func (c *Client) BulkUpdateIndexers(ctx context.Context, bulk *IndexerBulkResource) ([]Indexer, error) {
	indexers, err := arr.PutList[Indexer](ctx, c.base, "/api/v1/indexer/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: bulk update indexers: %w", err)
	}
	return indexers, nil
}

// BulkDeleteIndexers deletes multiple indexers at once.
func (c *Client) BulkDeleteIndexers(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v1/indexer/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("prowlarr: bulk delete indexers: %w", err)
	}
	return nil
}

// IndexerAction triggers a named action on an indexer provider.
func (c *Client) IndexerAction(ctx context.Context, name string, body *Indexer) error {
	path := "/api/v1/indexer/action/" + url.PathEscape(name)
	if err := c.base.Post(ctx, path, body, nil); err != nil {
		return fmt.Errorf("prowlarr: indexer action: %w", err)
	}
	return nil
}

// ---------- Indexer Proxies ----------.

// GetIndexerProxies returns all configured indexer proxies.
func (c *Client) GetIndexerProxies(ctx context.Context) ([]IndexerProxyResource, error) {
	proxies, err := arr.GetList[IndexerProxyResource](ctx, c.base, "/api/v1/indexerproxy")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer proxies: %w", err)
	}
	return proxies, nil
}

// GetIndexerProxy returns a single indexer proxy by its ID.
func (c *Client) GetIndexerProxy(ctx context.Context, id int) (*IndexerProxyResource, error) {
	proxy, err := arr.GetOne[IndexerProxyResource](ctx, c.base, fmt.Sprintf("/api/v1/indexerproxy/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer proxy: %w", err)
	}
	return proxy, nil
}

// CreateIndexerProxy creates a new indexer proxy.
func (c *Client) CreateIndexerProxy(ctx context.Context, proxy *IndexerProxyResource) (*IndexerProxyResource, error) {
	created, err := arr.PostOne[IndexerProxyResource](ctx, c.base, "/api/v1/indexerproxy", proxy)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: create indexer proxy: %w", err)
	}
	return created, nil
}

// UpdateIndexerProxy updates an existing indexer proxy.
func (c *Client) UpdateIndexerProxy(ctx context.Context, proxy *IndexerProxyResource) (*IndexerProxyResource, error) {
	updated, err := arr.PutOne[IndexerProxyResource](ctx, c.base, fmt.Sprintf("/api/v1/indexerproxy/%d", proxy.ID), proxy)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update indexer proxy: %w", err)
	}
	return updated, nil
}

// DeleteIndexerProxy deletes an indexer proxy by ID.
func (c *Client) DeleteIndexerProxy(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/indexerproxy/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete indexer proxy: %w", err)
	}
	return nil
}

// GetIndexerProxySchema returns the schema for all indexer proxy types.
func (c *Client) GetIndexerProxySchema(ctx context.Context) ([]IndexerProxyResource, error) {
	proxies, err := arr.GetList[IndexerProxyResource](ctx, c.base, "/api/v1/indexerproxy/schema")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get indexer proxy schema: %w", err)
	}
	return proxies, nil
}

// TestIndexerProxy tests an indexer proxy configuration.
func (c *Client) TestIndexerProxy(ctx context.Context, proxy *IndexerProxyResource) error {
	if err := c.base.Post(ctx, "/api/v1/indexerproxy/test", proxy, nil); err != nil {
		return fmt.Errorf("prowlarr: test indexer proxy: %w", err)
	}
	return nil
}

// TestAllIndexerProxies tests all configured indexer proxies.
func (c *Client) TestAllIndexerProxies(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/indexerproxy/testall", nil, nil); err != nil {
		return fmt.Errorf("prowlarr: test all indexer proxies: %w", err)
	}
	return nil
}

// IndexerProxyAction triggers a named action on an indexer proxy provider.
func (c *Client) IndexerProxyAction(ctx context.Context, name string, body *IndexerProxyResource) error {
	path := "/api/v1/indexerproxy/action/" + url.PathEscape(name)
	if err := c.base.Post(ctx, path, body, nil); err != nil {
		return fmt.Errorf("prowlarr: indexer proxy action: %w", err)
	}
	return nil
}

// ---------- Applications Extended ----------.

// GetApplicationSchema returns the schema for all application types.
func (c *Client) GetApplicationSchema(ctx context.Context) ([]Application, error) {
	applications, err := arr.GetList[Application](ctx, c.base, "/api/v1/applications/schema")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get application schema: %w", err)
	}
	return applications, nil
}

// TestApplication tests an application configuration.
func (c *Client) TestApplication(ctx context.Context, app *Application) error {
	if err := c.base.Post(ctx, "/api/v1/applications/test", app, nil); err != nil {
		return fmt.Errorf("prowlarr: test application: %w", err)
	}
	return nil
}

// TestAllApplications tests all configured applications.
func (c *Client) TestAllApplications(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/applications/testall", nil, nil); err != nil {
		return fmt.Errorf("prowlarr: test all applications: %w", err)
	}
	return nil
}

// BulkUpdateApplications updates multiple applications at once.
func (c *Client) BulkUpdateApplications(ctx context.Context, bulk *ApplicationBulkResource) ([]Application, error) {
	applications, err := arr.PutList[Application](ctx, c.base, "/api/v1/applications/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: bulk update applications: %w", err)
	}
	return applications, nil
}

// BulkDeleteApplications deletes multiple applications at once.
func (c *Client) BulkDeleteApplications(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v1/applications/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("prowlarr: bulk delete applications: %w", err)
	}
	return nil
}

// ApplicationAction triggers a named action on an application provider.
func (c *Client) ApplicationAction(ctx context.Context, name string, body *Application) error {
	path := "/api/v1/applications/action/" + url.PathEscape(name)
	if err := c.base.Post(ctx, path, body, nil); err != nil {
		return fmt.Errorf("prowlarr: application action: %w", err)
	}
	return nil
}

// ---------- App Profile Extended ----------.

// GetAppProfileSchema returns the app profile schema.
func (c *Client) GetAppProfileSchema(ctx context.Context) (*AppProfile, error) {
	profile, err := arr.GetOne[AppProfile](ctx, c.base, "/api/v1/appprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get app profile schema: %w", err)
	}
	return profile, nil
}

// ---------- Download Clients Extended ----------.

// GetDownloadClient returns a single download client by its ID.
func (c *Client) GetDownloadClient(ctx context.Context, id int) (*DownloadClientResource, error) {
	client, err := arr.GetOne[DownloadClientResource](ctx, c.base, fmt.Sprintf("/api/v1/downloadclient/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get download client: %w", err)
	}
	return client, nil
}

// CreateDownloadClient creates a new download client.
func (c *Client) CreateDownloadClient(ctx context.Context, dc *DownloadClientResource) (*DownloadClientResource, error) {
	client, err := arr.PostOne[DownloadClientResource](ctx, c.base, "/api/v1/downloadclient", dc)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: create download client: %w", err)
	}
	return client, nil
}

// UpdateDownloadClient updates an existing download client.
func (c *Client) UpdateDownloadClient(ctx context.Context, dc *DownloadClientResource) (*DownloadClientResource, error) {
	client, err := arr.PutOne[DownloadClientResource](ctx, c.base, fmt.Sprintf("/api/v1/downloadclient/%d", dc.ID), dc)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update download client: %w", err)
	}
	return client, nil
}

// DeleteDownloadClient deletes a download client by ID.
func (c *Client) DeleteDownloadClient(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/downloadclient/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete download client: %w", err)
	}
	return nil
}

// GetDownloadClientSchema returns the schema for all download client types.
func (c *Client) GetDownloadClientSchema(ctx context.Context) ([]DownloadClientResource, error) {
	clients, err := arr.GetList[DownloadClientResource](ctx, c.base, "/api/v1/downloadclient/schema")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get download client schema: %w", err)
	}
	return clients, nil
}

// TestDownloadClient tests a download client configuration.
func (c *Client) TestDownloadClient(ctx context.Context, dc *DownloadClientResource) error {
	if err := c.base.Post(ctx, "/api/v1/downloadclient/test", dc, nil); err != nil {
		return fmt.Errorf("prowlarr: test download client: %w", err)
	}
	return nil
}

// TestAllDownloadClients tests all configured download clients.
func (c *Client) TestAllDownloadClients(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/downloadclient/testall", nil, nil); err != nil {
		return fmt.Errorf("prowlarr: test all download clients: %w", err)
	}
	return nil
}

// BulkUpdateDownloadClients updates multiple download clients at once.
func (c *Client) BulkUpdateDownloadClients(ctx context.Context, bulk *arr.ProviderBulkResource) ([]DownloadClientResource, error) {
	clients, err := arr.PutList[DownloadClientResource](ctx, c.base, "/api/v1/downloadclient/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: bulk update download clients: %w", err)
	}
	return clients, nil
}

// BulkDeleteDownloadClients deletes multiple download clients at once.
func (c *Client) BulkDeleteDownloadClients(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v1/downloadclient/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("prowlarr: bulk delete download clients: %w", err)
	}
	return nil
}

// DownloadClientAction triggers a named action on a download client provider.
func (c *Client) DownloadClientAction(ctx context.Context, name string, body *DownloadClientResource) error {
	path := "/api/v1/downloadclient/action/" + url.PathEscape(name)
	if err := c.base.Post(ctx, path, body, nil); err != nil {
		return fmt.Errorf("prowlarr: download client action: %w", err)
	}
	return nil
}

// ---------- Notifications ----------.

// GetNotifications returns all configured notifications.
func (c *Client) GetNotifications(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/notification")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get notifications: %w", err)
	}
	return providers, nil
}

// GetNotification returns a single notification by its ID.
func (c *Client) GetNotification(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/notification/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get notification: %w", err)
	}
	return provider, nil
}

// CreateNotification creates a new notification.
func (c *Client) CreateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/notification", n)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: create notification: %w", err)
	}
	return provider, nil
}

// UpdateNotification updates an existing notification.
func (c *Client) UpdateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/notification/%d", n.ID), n)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update notification: %w", err)
	}
	return provider, nil
}

// DeleteNotification deletes a notification by ID.
func (c *Client) DeleteNotification(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/notification/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete notification: %w", err)
	}
	return nil
}

// GetNotificationSchema returns the schema for all notification types.
func (c *Client) GetNotificationSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/notification/schema")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get notification schema: %w", err)
	}
	return providers, nil
}

// TestNotification tests a notification configuration.
func (c *Client) TestNotification(ctx context.Context, n *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/notification/test", n, nil); err != nil {
		return fmt.Errorf("prowlarr: test notification: %w", err)
	}
	return nil
}

// TestAllNotifications tests all configured notifications.
func (c *Client) TestAllNotifications(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/notification/testall", nil, nil); err != nil {
		return fmt.Errorf("prowlarr: test all notifications: %w", err)
	}
	return nil
}

// NotificationAction triggers a named action on a notification provider.
func (c *Client) NotificationAction(ctx context.Context, name string, body *arr.ProviderResource) error {
	path := "/api/v1/notification/action/" + url.PathEscape(name)
	if err := c.base.Post(ctx, path, body, nil); err != nil {
		return fmt.Errorf("prowlarr: notification action: %w", err)
	}
	return nil
}

// ---------- Config Endpoints ----------.

// GetDownloadClientConfig returns the download client configuration.
func (c *Client) GetDownloadClientConfig(ctx context.Context) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.GetOne[arr.DownloadClientConfigResource](ctx, c.base, "/api/v1/config/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get download client config: %w", err)
	}
	return cfg, nil
}

// GetDownloadClientConfigByID returns the download client config by its ID.
func (c *Client) GetDownloadClientConfigByID(ctx context.Context, id int) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.GetOne[arr.DownloadClientConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/downloadclient/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get download client config by id: %w", err)
	}
	return cfg, nil
}

// UpdateDownloadClientConfig updates the download client configuration.
func (c *Client) UpdateDownloadClientConfig(ctx context.Context, config *arr.DownloadClientConfigResource) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.PutOne[arr.DownloadClientConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/downloadclient/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update download client config: %w", err)
	}
	return cfg, nil
}

// GetHostConfig returns the host configuration.
func (c *Client) GetHostConfig(ctx context.Context) (*arr.HostConfigResource, error) {
	cfg, err := arr.GetOne[arr.HostConfigResource](ctx, c.base, "/api/v1/config/host")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get host config: %w", err)
	}
	return cfg, nil
}

// GetHostConfigByID returns the host config by its ID.
func (c *Client) GetHostConfigByID(ctx context.Context, id int) (*arr.HostConfigResource, error) {
	cfg, err := arr.GetOne[arr.HostConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/host/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get host config by id: %w", err)
	}
	return cfg, nil
}

// UpdateHostConfig updates the host configuration.
func (c *Client) UpdateHostConfig(ctx context.Context, config *arr.HostConfigResource) (*arr.HostConfigResource, error) {
	cfg, err := arr.PutOne[arr.HostConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/host/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update host config: %w", err)
	}
	return cfg, nil
}

// GetUIConfig returns the UI configuration.
func (c *Client) GetUIConfig(ctx context.Context) (*arr.UIConfigResource, error) {
	cfg, err := arr.GetOne[arr.UIConfigResource](ctx, c.base, "/api/v1/config/ui")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get ui config: %w", err)
	}
	return cfg, nil
}

// GetUIConfigByID returns the UI config by its ID.
func (c *Client) GetUIConfigByID(ctx context.Context, id int) (*arr.UIConfigResource, error) {
	cfg, err := arr.GetOne[arr.UIConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/ui/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get ui config by id: %w", err)
	}
	return cfg, nil
}

// UpdateUIConfig updates the UI configuration.
func (c *Client) UpdateUIConfig(ctx context.Context, config *arr.UIConfigResource) (*arr.UIConfigResource, error) {
	cfg, err := arr.PutOne[arr.UIConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/ui/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update ui config: %w", err)
	}
	return cfg, nil
}

// ---------- Development Config ----------.

// GetDevelopmentConfig returns the development configuration.
func (c *Client) GetDevelopmentConfig(ctx context.Context) (*DevelopmentConfigResource, error) {
	cfg, err := arr.GetOne[DevelopmentConfigResource](ctx, c.base, "/api/v1/config/development")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get development config: %w", err)
	}
	return cfg, nil
}

// GetDevelopmentConfigByID returns the development config by its ID.
func (c *Client) GetDevelopmentConfigByID(ctx context.Context, id int) (*DevelopmentConfigResource, error) {
	cfg, err := arr.GetOne[DevelopmentConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/development/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get development config by id: %w", err)
	}
	return cfg, nil
}

// UpdateDevelopmentConfig updates the development configuration.
func (c *Client) UpdateDevelopmentConfig(ctx context.Context, config *DevelopmentConfigResource) (*DevelopmentConfigResource, error) {
	cfg, err := arr.PutOne[DevelopmentConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/development/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update development config: %w", err)
	}
	return cfg, nil
}

// ---------- Custom Filters ----------.

// GetCustomFilters returns all custom filters.
func (c *Client) GetCustomFilters(ctx context.Context) ([]arr.CustomFilterResource, error) {
	filters, err := arr.GetList[arr.CustomFilterResource](ctx, c.base, "/api/v1/customfilter")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get custom filters: %w", err)
	}
	return filters, nil
}

// GetCustomFilter returns a single custom filter by its ID.
func (c *Client) GetCustomFilter(ctx context.Context, id int) (*arr.CustomFilterResource, error) {
	filter, err := arr.GetOne[arr.CustomFilterResource](ctx, c.base, fmt.Sprintf("/api/v1/customfilter/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get custom filter: %w", err)
	}
	return filter, nil
}

// CreateCustomFilter creates a new custom filter.
func (c *Client) CreateCustomFilter(ctx context.Context, filter *arr.CustomFilterResource) (*arr.CustomFilterResource, error) {
	created, err := arr.PostOne[arr.CustomFilterResource](ctx, c.base, "/api/v1/customfilter", filter)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: create custom filter: %w", err)
	}
	return created, nil
}

// UpdateCustomFilter updates an existing custom filter.
func (c *Client) UpdateCustomFilter(ctx context.Context, filter *arr.CustomFilterResource) (*arr.CustomFilterResource, error) {
	updated, err := arr.PutOne[arr.CustomFilterResource](ctx, c.base, fmt.Sprintf("/api/v1/customfilter/%d", filter.ID), filter)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update custom filter: %w", err)
	}
	return updated, nil
}

// DeleteCustomFilter deletes a custom filter by ID.
func (c *Client) DeleteCustomFilter(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/customfilter/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete custom filter: %w", err)
	}
	return nil
}

// ---------- Tags Extended ----------.

// GetTag returns a single tag by its ID.
func (c *Client) GetTag(ctx context.Context, id int) (*arr.Tag, error) {
	tag, err := arr.GetOne[arr.Tag](ctx, c.base, fmt.Sprintf("/api/v1/tag/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get tag: %w", err)
	}
	return tag, nil
}

// UpdateTag updates an existing tag.
func (c *Client) UpdateTag(ctx context.Context, tag *arr.Tag) (*arr.Tag, error) {
	updated, err := arr.PutOne[arr.Tag](ctx, c.base, fmt.Sprintf("/api/v1/tag/%d", tag.ID), tag)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: update tag: %w", err)
	}
	return updated, nil
}

// DeleteTag deletes a tag by ID.
func (c *Client) DeleteTag(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/tag/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete tag: %w", err)
	}
	return nil
}

// GetTagDetails returns all tags with details about their usage.
func (c *Client) GetTagDetails(ctx context.Context) ([]arr.TagDetail, error) {
	details, err := arr.GetList[arr.TagDetail](ctx, c.base, "/api/v1/tag/detail")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get tag details: %w", err)
	}
	return details, nil
}

// GetTagDetail returns a single tag detail by its ID.
func (c *Client) GetTagDetail(ctx context.Context, id int) (*arr.TagDetail, error) {
	detail, err := arr.GetOne[arr.TagDetail](ctx, c.base, fmt.Sprintf("/api/v1/tag/detail/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get tag detail: %w", err)
	}
	return detail, nil
}

// ---------- Backups ----------.

// GetBackups returns a list of all available backups.
func (c *Client) GetBackups(ctx context.Context) ([]arr.Backup, error) {
	backups, err := arr.GetList[arr.Backup](ctx, c.base, "/api/v1/system/backup")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get backups: %w", err)
	}
	return backups, nil
}

// DeleteBackup deletes a backup by ID.
func (c *Client) DeleteBackup(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/system/backup/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete backup: %w", err)
	}
	return nil
}

// RestoreBackup triggers a restore from a backup by ID.
func (c *Client) RestoreBackup(ctx context.Context, id int) error {
	if err := c.base.Post(ctx, fmt.Sprintf("/api/v1/system/backup/restore/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: restore backup: %w", err)
	}
	return nil
}

// ---------- Logs ----------.

// GetLogs returns log entries with pagination.
func (c *Client) GetLogs(ctx context.Context, page, pageSize int) (*arr.PagingResource[arr.LogRecord], error) {
	path := fmt.Sprintf("/api/v1/log?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[arr.LogRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get logs: %w", err)
	}
	return out, nil
}

// GetLogFiles returns a list of log files.
func (c *Client) GetLogFiles(ctx context.Context) ([]arr.LogFileResource, error) {
	files, err := arr.GetList[arr.LogFileResource](ctx, c.base, "/api/v1/log/file")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get log files: %w", err)
	}
	return files, nil
}

// GetLogFileContent returns the content of a specific log file by filename.
func (c *Client) GetLogFileContent(ctx context.Context, filename string) (string, error) {
	text, err := c.base.GetText(ctx, "/api/v1/log/file/"+url.PathEscape(filename))
	if err != nil {
		return text, fmt.Errorf("prowlarr: get log file content: %w", err)
	}
	return text, nil
}

// GetUpdateLogFiles returns a list of update log files.
func (c *Client) GetUpdateLogFiles(ctx context.Context) ([]arr.LogFileResource, error) {
	files, err := arr.GetList[arr.LogFileResource](ctx, c.base, "/api/v1/log/file/update")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get update log files: %w", err)
	}
	return files, nil
}

// GetUpdateLogFileContent returns the content of a specific update log file.
func (c *Client) GetUpdateLogFileContent(ctx context.Context, filename string) (string, error) {
	text, err := c.base.GetText(ctx, "/api/v1/log/file/update/"+url.PathEscape(filename))
	if err != nil {
		return text, fmt.Errorf("prowlarr: get update log file content: %w", err)
	}
	return text, nil
}

// ---------- System ----------.

// GetTasks returns all scheduled tasks.
func (c *Client) GetTasks(ctx context.Context) ([]arr.TaskResource, error) {
	tasks, err := arr.GetList[arr.TaskResource](ctx, c.base, "/api/v1/system/task")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get tasks: %w", err)
	}
	return tasks, nil
}

// GetTask returns a single task by its ID.
func (c *Client) GetTask(ctx context.Context, id int) (*arr.TaskResource, error) {
	task, err := arr.GetOne[arr.TaskResource](ctx, c.base, fmt.Sprintf("/api/v1/system/task/%d", id))
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get task: %w", err)
	}
	return task, nil
}

// GetUpdates returns available application updates.
func (c *Client) GetUpdates(ctx context.Context) ([]arr.UpdateResource, error) {
	updates, err := arr.GetList[arr.UpdateResource](ctx, c.base, "/api/v1/update")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get updates: %w", err)
	}
	return updates, nil
}

// GetSystemRoutes returns all API routes.
func (c *Client) GetSystemRoutes(ctx context.Context) ([]arr.SystemRouteResource, error) {
	routes, err := arr.GetList[arr.SystemRouteResource](ctx, c.base, "/api/v1/system/routes")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get system routes: %w", err)
	}
	return routes, nil
}

// GetSystemRoutesDuplicate returns duplicate API routes.
func (c *Client) GetSystemRoutesDuplicate(ctx context.Context) ([]arr.SystemRouteResource, error) {
	routes, err := arr.GetList[arr.SystemRouteResource](ctx, c.base, "/api/v1/system/routes/duplicate")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get system routes duplicate: %w", err)
	}
	return routes, nil
}

// Shutdown sends a shutdown command to Prowlarr.
func (c *Client) Shutdown(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/system/shutdown", nil, nil); err != nil {
		return fmt.Errorf("prowlarr: shutdown: %w", err)
	}
	return nil
}

// Restart sends a restart command to Prowlarr.
func (c *Client) Restart(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/system/restart", nil, nil); err != nil {
		return fmt.Errorf("prowlarr: restart: %w", err)
	}
	return nil
}

// DeleteCommand deletes a command by ID.
func (c *Client) DeleteCommand(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/command/%d", id), nil, nil); err != nil {
		return fmt.Errorf("prowlarr: delete command: %w", err)
	}
	return nil
}

// ---------- Localization ----------.

// GetLocalization returns the localization strings.
func (c *Client) GetLocalization(ctx context.Context) (map[string]string, error) {
	var out map[string]string
	if err := c.base.Get(ctx, "/api/v1/localization", &out); err != nil {
		return nil, fmt.Errorf("prowlarr: get localization: %w", err)
	}
	return out, nil
}

// GetLocalizationOptions returns available localization language options.
func (c *Client) GetLocalizationOptions(ctx context.Context) ([]LocalizationOption, error) {
	options, err := arr.GetList[LocalizationOption](ctx, c.base, "/api/v1/localization/options")
	if err != nil {
		return nil, fmt.Errorf("prowlarr: get localization options: %w", err)
	}
	return options, nil
}

// ---------- Ping ----------.

// Ping checks connectivity to the Prowlarr instance.
func (c *Client) Ping(ctx context.Context) error {
	if err := c.base.Get(ctx, "/ping", nil); err != nil {
		return fmt.Errorf("prowlarr: ping: %w", err)
	}
	return nil
}

// ---------- File System ----------.

// BrowseFileSystem returns directory/file listings for the given path.
func (c *Client) BrowseFileSystem(ctx context.Context, path string) (map[string]any, error) {
	var out map[string]any
	reqPath := "/api/v1/filesystem?path=" + url.QueryEscape(path)
	if err := c.base.Get(ctx, reqPath, &out); err != nil {
		return nil, fmt.Errorf("prowlarr: browse file system: %w", err)
	}
	return out, nil
}

// GetFileSystemType returns the filesystem type for the given path.
func (c *Client) GetFileSystemType(ctx context.Context, path string) (string, error) {
	val, err := arr.GetValue[string](ctx, c.base, "/api/v1/filesystem/type?path="+url.QueryEscape(path))
	if err != nil {
		return val, fmt.Errorf("prowlarr: get file system type: %w", err)
	}
	return val, nil
}

// ---------- Search Extended ----------.

// GrabReleasesBulk sends multiple releases to the download client.
func (c *Client) GrabReleasesBulk(ctx context.Context, releases []Release) (*Release, error) {
	release, err := arr.PostOne[Release](ctx, c.base, "/api/v1/search/bulk", releases)
	if err != nil {
		return nil, fmt.Errorf("prowlarr: grab releases bulk: %w", err)
	}
	return release, nil
}

// ---------- Newznab ----------.

// GetIndexerNewznab returns the Newznab/Torznab XML feed for an indexer.
func (c *Client) GetIndexerNewznab(ctx context.Context, id int) (string, error) {
	var out string
	path := fmt.Sprintf("/api/v1/indexer/%d/newznab", id)
	if err := c.base.Get(ctx, path, &out); err != nil {
		return "", fmt.Errorf("prowlarr: get indexer newznab: %w", err)
	}
	return out, nil
}

// DownloadIndexerRelease downloads a release from an indexer by ID.
func (c *Client) DownloadIndexerRelease(ctx context.Context, id int) (string, error) {
	var out string
	path := fmt.Sprintf("/api/v1/indexer/%d/download", id)
	if err := c.base.Get(ctx, path, &out); err != nil {
		return "", fmt.Errorf("prowlarr: download indexer release: %w", err)
	}
	return out, nil
}

// ---------- HEAD Ping ----------.

// HeadPing performs a lightweight HEAD request to /ping.
func (c *Client) HeadPing(ctx context.Context) error {
	if err := c.base.Head(ctx, "/ping"); err != nil {
		return fmt.Errorf("prowlarr: head ping: %w", err)
	}
	return nil
}

// ---------- Backup Upload ----------.

// UploadBackup uploads a backup file via multipart form POST.
func (c *Client) UploadBackup(ctx context.Context, fileName string, data io.Reader) error {
	if err := c.base.Upload(ctx, "/api/v1/system/backup/upload", "file", fileName, data); err != nil {
		return fmt.Errorf("prowlarr: upload backup: %w", err)
	}
	return nil
}
