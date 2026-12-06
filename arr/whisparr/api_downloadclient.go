package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDownloadClients returns all configured download clients.
func (c *api) GetDownloadClients(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get download clients: %w", err)
	}
	return providers, nil
}

// GetDownloadClient returns a single download client by ID.
func (c *api) GetDownloadClient(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/downloadclient/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get download client: %w", err)
	}
	return provider, nil
}

// CreateDownloadClient creates a new download client.
func (c *api) CreateDownloadClient(ctx context.Context, dc *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient", dc)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create download client: %w", err)
	}
	return provider, nil
}

// UpdateDownloadClient updates an existing download client.
func (c *api) UpdateDownloadClient(ctx context.Context, dc *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/downloadclient/%d", dc.ID), dc)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update download client: %w", err)
	}
	return provider, nil
}

// DeleteDownloadClient deletes a download client by ID.
func (c *api) DeleteDownloadClient(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/downloadclient/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete download client: %w", err)
	}
	return nil
}

// GetDownloadClientSchema returns the schema for all download client types.
func (c *api) GetDownloadClientSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get download client schema: %w", err)
	}
	return providers, nil
}

// TestDownloadClient tests a download client configuration.
func (c *api) TestDownloadClient(ctx context.Context, dc *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/downloadclient/test", dc, nil); err != nil {
		return fmt.Errorf("whisparr: test download client: %w", err)
	}
	return nil
}

// TestAllDownloadClients tests all configured download clients.
func (c *api) TestAllDownloadClients(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/downloadclient/testall", nil, nil); err != nil {
		return fmt.Errorf("whisparr: test all download clients: %w", err)
	}
	return nil
}

// BulkUpdateDownloadClients updates multiple download clients.
func (c *api) BulkUpdateDownloadClients(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v3/downloadclient/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("whisparr: bulk update download clients: %w", err)
	}
	return providers, nil
}

// BulkDeleteDownloadClients deletes multiple download clients.
func (c *api) BulkDeleteDownloadClients(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/downloadclient/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete download clients: %w", err)
	}
	return nil
}
