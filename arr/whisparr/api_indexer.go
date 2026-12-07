package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetIndexers returns all configured indexers.
func (c *api) GetIndexers(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/indexer")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get indexers: %w", err)
	}
	return providers, nil
}

// GetIndexer returns a single indexer by ID.
func (c *api) GetIndexer(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/indexer/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get indexer: %w", err)
	}
	return provider, nil
}

// CreateIndexer creates a new indexer.
func (c *api) CreateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/indexer", idx)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create indexer: %w", err)
	}
	return provider, nil
}

// UpdateIndexer updates an existing indexer.
func (c *api) UpdateIndexer(ctx context.Context, idx *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/indexer/%d", idx.ID), idx)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update indexer: %w", err)
	}
	return provider, nil
}

// DeleteIndexer deletes an indexer by ID.
func (c *api) DeleteIndexer(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/indexer/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete indexer: %w", err)
	}
	return nil
}

// GetIndexerSchema returns the schema for all indexer types.
func (c *api) GetIndexerSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/indexer/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get indexer schema: %w", err)
	}
	return providers, nil
}

// TestIndexer tests an indexer configuration.
func (c *api) TestIndexer(ctx context.Context, idx *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/indexer/test", idx, nil); err != nil {
		return fmt.Errorf("whisparr: test indexer: %w", err)
	}
	return nil
}

// TestAllIndexers tests all configured indexers.
func (c *api) TestAllIndexers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/indexer/testall", nil, nil); err != nil {
		return fmt.Errorf("whisparr: test all indexers: %w", err)
	}
	return nil
}

// BulkUpdateIndexers updates multiple indexers.
func (c *api) BulkUpdateIndexers(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v3/indexer/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("whisparr: bulk update indexers: %w", err)
	}
	return providers, nil
}

// BulkDeleteIndexers deletes multiple indexers.
func (c *api) BulkDeleteIndexers(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/indexer/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete indexers: %w", err)
	}
	return nil
}
