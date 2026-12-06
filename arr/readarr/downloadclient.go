package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDownloadClients returns all configured download clients.
func (c *Client) GetDownloadClients(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("readarr: get download clients: %w", err)
	}
	return providers, nil
}

// GetDownloadClient returns a single download client by its ID.
func (c *Client) GetDownloadClient(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/downloadclient/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get download client: %w", err)
	}
	return provider, nil
}

// CreateDownloadClient creates a new download client.
func (c *Client) CreateDownloadClient(ctx context.Context, dc *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/downloadclient", dc)
	if err != nil {
		return nil, fmt.Errorf("readarr: create download client: %w", err)
	}
	return provider, nil
}

// UpdateDownloadClient updates an existing download client.
func (c *Client) UpdateDownloadClient(ctx context.Context, dc *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/downloadclient/%d", dc.ID), dc)
	if err != nil {
		return nil, fmt.Errorf("readarr: update download client: %w", err)
	}
	return provider, nil
}

// DeleteDownloadClient deletes a download client by ID.
func (c *Client) DeleteDownloadClient(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/downloadclient/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete download client: %w", err)
	}
	return nil
}

// GetDownloadClientSchema returns the schema for all download client types.
func (c *Client) GetDownloadClientSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/downloadclient/schema")
	if err != nil {
		return nil, fmt.Errorf("readarr: get download client schema: %w", err)
	}
	return providers, nil
}

// TestDownloadClient tests a download client configuration.
func (c *Client) TestDownloadClient(ctx context.Context, dc *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/downloadclient/test", dc, nil); err != nil {
		return fmt.Errorf("readarr: test download client: %w", err)
	}
	return nil
}

// TestAllDownloadClients tests all configured download clients.
func (c *Client) TestAllDownloadClients(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/downloadclient/testall", nil, nil); err != nil {
		return fmt.Errorf("readarr: test all download clients: %w", err)
	}
	return nil
}

// BulkUpdateDownloadClients updates multiple download clients at once.
func (c *Client) BulkUpdateDownloadClients(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v1/downloadclient/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("readarr: bulk update download clients: %w", err)
	}
	return providers, nil
}

// BulkDeleteDownloadClients deletes multiple download clients at once.
func (c *Client) BulkDeleteDownloadClients(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v1/downloadclient/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("readarr: bulk delete download clients: %w", err)
	}
	return nil
}
