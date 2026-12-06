package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDownloadClients returns all download client configurations.
func (c *Client) GetDownloadClients(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get download clients: %w", err)
	}
	return providers, nil
}

// GetDownloadClient returns a single download client by ID.
func (c *Client) GetDownloadClient(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/downloadclient/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get download client: %w", err)
	}
	return provider, nil
}

// CreateDownloadClient creates a new download client.
func (c *Client) CreateDownloadClient(ctx context.Context, dc *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient", dc)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create download client: %w", err)
	}
	return provider, nil
}

// UpdateDownloadClient updates an existing download client.
func (c *Client) UpdateDownloadClient(ctx context.Context, dc *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/downloadclient/%d", dc.ID), dc)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update download client: %w", err)
	}
	return provider, nil
}

// DeleteDownloadClient removes a download client.
func (c *Client) DeleteDownloadClient(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/downloadclient/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete download client: %w", err)
	}
	return nil
}

// GetDownloadClientSchema returns available download client implementations.
func (c *Client) GetDownloadClientSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get download client schema: %w", err)
	}
	return providers, nil
}

// TestDownloadClient sends a test for a download client configuration.
func (c *Client) TestDownloadClient(ctx context.Context, dc *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/downloadclient/test", dc, nil); err != nil {
		return fmt.Errorf("sonarr: test download client: %w", err)
	}
	return nil
}

// UpdateDownloadClientsBulk performs a bulk update of download clients.
func (c *Client) UpdateDownloadClientsBulk(ctx context.Context, body *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient/bulk", body)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update download clients bulk: %w", err)
	}
	return providers, nil
}

// DeleteDownloadClientsBulk bulk-deletes download clients by IDs.
func (c *Client) DeleteDownloadClientsBulk(ctx context.Context, ids []int) error {
	body := &arr.ProviderBulkResource{IDs: ids}
	if err := c.base.Delete(ctx, "/api/v3/downloadclient/bulk", body, nil); err != nil {
		return fmt.Errorf("sonarr: delete download clients bulk: %w", err)
	}
	return nil
}

// TestAllDownloadClients tests all configured download clients.
func (c *Client) TestAllDownloadClients(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/downloadclient/testall", nil, nil); err != nil {
		return fmt.Errorf("sonarr: test all download clients: %w", err)
	}
	return nil
}

// ---------- Indexer Bulk ----------.
