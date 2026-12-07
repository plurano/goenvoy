package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetIndexers returns all configured indexers.
func (c *Client) GetIndexers(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/indexer")
	if err != nil {
		return nil, fmt.Errorf("readarr: get indexers: %w", err)
	}
	return providers, nil
}

// GetIndexer returns a single indexer by its ID.
func (c *Client) GetIndexer(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/indexer/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get indexer: %w", err)
	}
	return provider, nil
}

// CreateIndexer creates a new indexer.
func (c *Client) CreateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/indexer", idx)
	if err != nil {
		return nil, fmt.Errorf("readarr: create indexer: %w", err)
	}
	return provider, nil
}

// UpdateIndexer updates an existing indexer.
func (c *Client) UpdateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/indexer/%d", idx.ID), idx)
	if err != nil {
		return nil, fmt.Errorf("readarr: update indexer: %w", err)
	}
	return provider, nil
}

// DeleteIndexer deletes an indexer by ID.
func (c *Client) DeleteIndexer(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/indexer/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete indexer: %w", err)
	}
	return nil
}

// GetIndexerSchema returns the schema for all indexer types.
func (c *Client) GetIndexerSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/indexer/schema")
	if err != nil {
		return nil, fmt.Errorf("readarr: get indexer schema: %w", err)
	}
	return providers, nil
}

// TestIndexer tests an indexer configuration.
func (c *Client) TestIndexer(ctx context.Context, idx *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/indexer/test", idx, nil); err != nil {
		return fmt.Errorf("readarr: test indexer: %w", err)
	}
	return nil
}

// TestAllIndexers tests all configured indexers.
func (c *Client) TestAllIndexers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/indexer/testall", nil, nil); err != nil {
		return fmt.Errorf("readarr: test all indexers: %w", err)
	}
	return nil
}

// BulkUpdateIndexers updates multiple indexers at once.
func (c *Client) BulkUpdateIndexers(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v1/indexer/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("readarr: bulk update indexers: %w", err)
	}
	return providers, nil
}

// BulkDeleteIndexers deletes multiple indexers at once.
func (c *Client) BulkDeleteIndexers(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v1/indexer/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("readarr: bulk delete indexers: %w", err)
	}
	return nil
}

// GetIndexerFlags returns the list of indexer flags.
func (c *Client) GetIndexerFlags(ctx context.Context) ([]arr.IndexerFlagResource, error) {
	flags, err := arr.GetList[arr.IndexerFlagResource](ctx, c.base, "/api/v1/indexerflag")
	if err != nil {
		return nil, fmt.Errorf("readarr: get indexer flags: %w", err)
	}
	return flags, nil
}

// ---------- File System ----------.
