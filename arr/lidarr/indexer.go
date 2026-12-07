package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetIndexers returns all indexer configurations.
func (c *Client) GetIndexers(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/indexer")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get indexers: %w", err)
	}
	return providers, nil
}

// GetIndexer returns a single indexer by ID.
func (c *Client) GetIndexer(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/indexer/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get indexer: %w", err)
	}
	return provider, nil
}

// CreateIndexer creates a new indexer.
func (c *Client) CreateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/indexer", idx)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create indexer: %w", err)
	}
	return provider, nil
}

// UpdateIndexer updates an existing indexer.
func (c *Client) UpdateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/indexer/%d", idx.ID), idx)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update indexer: %w", err)
	}
	return provider, nil
}

// DeleteIndexer removes an indexer.
func (c *Client) DeleteIndexer(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/indexer/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete indexer: %w", err)
	}
	return nil
}

// GetIndexerSchema returns available indexer implementations.
func (c *Client) GetIndexerSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/indexer/schema")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get indexer schema: %w", err)
	}
	return providers, nil
}

// TestIndexer sends a test for an indexer configuration.
func (c *Client) TestIndexer(ctx context.Context, idx *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/indexer/test", idx, nil); err != nil {
		return fmt.Errorf("lidarr: test indexer: %w", err)
	}
	return nil
}

// TestAllIndexers tests all configured indexers.
func (c *Client) TestAllIndexers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/indexer/testall", nil, nil); err != nil {
		return fmt.Errorf("lidarr: test all indexers: %w", err)
	}
	return nil
}

// UpdateIndexersBulk performs a bulk update of indexers.
func (c *Client) UpdateIndexersBulk(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v1/indexer/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update indexers bulk: %w", err)
	}
	return providers, nil
}

// DeleteIndexersBulk bulk-deletes indexers by IDs.
func (c *Client) DeleteIndexersBulk(ctx context.Context, ids []int) error {
	body := struct {
		IDs []int `json:"ids"`
	}{IDs: ids}
	if err := c.base.Delete(ctx, "/api/v1/indexer/bulk", body, nil); err != nil {
		return fmt.Errorf("lidarr: delete indexers bulk: %w", err)
	}
	return nil
}

// ---------- Import Lists ----------.

// GetIndexerFlags returns the list of indexer flags.
func (c *Client) GetIndexerFlags(ctx context.Context) ([]arr.IndexerFlagResource, error) {
	flags, err := arr.GetList[arr.IndexerFlagResource](ctx, c.base, "/api/v1/indexerflag")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get indexer flags: %w", err)
	}
	return flags, nil
}

// ---------- Metadata Profile Schema ----------.
