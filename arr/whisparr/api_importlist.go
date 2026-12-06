package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetImportLists returns all configured import lists.
func (c *api) GetImportLists(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/importlist")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import lists: %w", err)
	}
	return providers, nil
}

// GetImportList returns a single import list by ID.
func (c *api) GetImportList(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/importlist/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import list: %w", err)
	}
	return provider, nil
}

// CreateImportList creates a new import list.
func (c *api) CreateImportList(ctx context.Context, il *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/importlist", il)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create import list: %w", err)
	}
	return provider, nil
}

// UpdateImportList updates an existing import list.
func (c *api) UpdateImportList(ctx context.Context, il *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/importlist/%d", il.ID), il)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update import list: %w", err)
	}
	return provider, nil
}

// DeleteImportList deletes an import list by ID.
func (c *api) DeleteImportList(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/importlist/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete import list: %w", err)
	}
	return nil
}

// GetImportListSchema returns the schema for all import list types.
func (c *api) GetImportListSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/importlist/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import list schema: %w", err)
	}
	return providers, nil
}

// TestImportList tests an import list configuration.
func (c *api) TestImportList(ctx context.Context, il *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/importlist/test", il, nil); err != nil {
		return fmt.Errorf("whisparr: test import list: %w", err)
	}
	return nil
}

// TestAllImportLists tests all configured import lists.
func (c *api) TestAllImportLists(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/importlist/testall", nil, nil); err != nil {
		return fmt.Errorf("whisparr: test all import lists: %w", err)
	}
	return nil
}

// BulkUpdateImportLists updates multiple import lists.
func (c *api) BulkUpdateImportLists(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v3/importlist/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("whisparr: bulk update import lists: %w", err)
	}
	return providers, nil
}

// BulkDeleteImportLists deletes multiple import lists.
func (c *api) BulkDeleteImportLists(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/importlist/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete import lists: %w", err)
	}
	return nil
}
