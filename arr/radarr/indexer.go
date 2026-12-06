package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetIndexers returns all indexer configurations.
func (c *Client) GetIndexers(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/indexer")
	if err != nil {
		return nil, fmt.Errorf("radarr: get indexers: %w", err)
	}
	return providers, nil
}

// GetIndexer returns a single indexer by ID.
func (c *Client) GetIndexer(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/indexer/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get indexer: %w", err)
	}
	return provider, nil
}

// CreateIndexer creates a new indexer.
func (c *Client) CreateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/indexer", idx)
	if err != nil {
		return nil, fmt.Errorf("radarr: create indexer: %w", err)
	}
	return provider, nil
}

// UpdateIndexer updates an existing indexer.
func (c *Client) UpdateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/indexer/%d", idx.ID), idx)
	if err != nil {
		return nil, fmt.Errorf("radarr: update indexer: %w", err)
	}
	return provider, nil
}

// DeleteIndexer removes an indexer.
func (c *Client) DeleteIndexer(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/indexer/%d", id), nil, nil); err != nil {
		return fmt.Errorf("radarr: delete indexer: %w", err)
	}
	return nil
}

// GetIndexerSchema returns available indexer implementations.
func (c *Client) GetIndexerSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/indexer/schema")
	if err != nil {
		return nil, fmt.Errorf("radarr: get indexer schema: %w", err)
	}
	return providers, nil
}

// TestIndexer sends a test for an indexer configuration.
func (c *Client) TestIndexer(ctx context.Context, idx *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/indexer/test", idx, nil); err != nil {
		return fmt.Errorf("radarr: test indexer: %w", err)
	}
	return nil
}

// GetIndexerFlags returns the list of indexer flags.
func (c *Client) GetIndexerFlags(ctx context.Context) ([]arr.IndexerFlagResource, error) {
	flags, err := arr.GetList[arr.IndexerFlagResource](ctx, c.base, "/api/v3/indexerflag")
	if err != nil {
		return nil, fmt.Errorf("radarr: get indexer flags: %w", err)
	}
	return flags, nil
}

// ---------- Import Lists ----------.

// UpdateIndexersBulk performs a bulk update of indexers.
func (c *Client) UpdateIndexersBulk(ctx context.Context, body *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v3/indexer/bulk", body)
	if err != nil {
		return nil, fmt.Errorf("radarr: update indexers bulk: %w", err)
	}
	return providers, nil
}

// DeleteIndexersBulk bulk-deletes indexers by IDs.
func (c *Client) DeleteIndexersBulk(ctx context.Context, ids []int) error {
	body := &arr.ProviderBulkResource{IDs: ids}
	if err := c.base.Delete(ctx, "/api/v3/indexer/bulk", body, nil); err != nil {
		return fmt.Errorf("radarr: delete indexers bulk: %w", err)
	}
	return nil
}

// TestAllIndexers tests all configured indexers.
func (c *Client) TestAllIndexers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/indexer/testall", nil, nil); err != nil {
		return fmt.Errorf("radarr: test all indexers: %w", err)
	}
	return nil
}

// ---------- Import List Bulk ----------.
