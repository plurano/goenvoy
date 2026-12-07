package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetImportListExclusions returns all import list exclusions.
func (c *Client) GetImportListExclusions(ctx context.Context) ([]ImportListExclusion, error) {
	exclusions, err := arr.GetList[ImportListExclusion](ctx, c.base, "/api/v1/importlistexclusion")
	if err != nil {
		return nil, fmt.Errorf("readarr: get import list exclusions: %w", err)
	}
	return exclusions, nil
}

// GetImportLists returns all configured import lists.
func (c *Client) GetImportLists(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/importlist")
	if err != nil {
		return nil, fmt.Errorf("readarr: get import lists: %w", err)
	}
	return providers, nil
}

// GetImportList returns a single import list by its ID.
func (c *Client) GetImportList(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/importlist/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get import list: %w", err)
	}
	return provider, nil
}

// CreateImportList creates a new import list.
func (c *Client) CreateImportList(ctx context.Context, il *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/importlist", il)
	if err != nil {
		return nil, fmt.Errorf("readarr: create import list: %w", err)
	}
	return provider, nil
}

// UpdateImportList updates an existing import list.
func (c *Client) UpdateImportList(ctx context.Context, il *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/importlist/%d", il.ID), il)
	if err != nil {
		return nil, fmt.Errorf("readarr: update import list: %w", err)
	}
	return provider, nil
}

// DeleteImportList deletes an import list by ID.
func (c *Client) DeleteImportList(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/importlist/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete import list: %w", err)
	}
	return nil
}

// GetImportListSchema returns the schema for all import list types.
func (c *Client) GetImportListSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/importlist/schema")
	if err != nil {
		return nil, fmt.Errorf("readarr: get import list schema: %w", err)
	}
	return providers, nil
}

// TestImportList tests an import list configuration.
func (c *Client) TestImportList(ctx context.Context, il *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/importlist/test", il, nil); err != nil {
		return fmt.Errorf("readarr: test import list: %w", err)
	}
	return nil
}

// TestAllImportLists tests all configured import lists.
func (c *Client) TestAllImportLists(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/importlist/testall", nil, nil); err != nil {
		return fmt.Errorf("readarr: test all import lists: %w", err)
	}
	return nil
}

// BulkUpdateImportLists updates multiple import lists at once.
func (c *Client) BulkUpdateImportLists(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v1/importlist/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("readarr: bulk update import lists: %w", err)
	}
	return providers, nil
}

// BulkDeleteImportLists deletes multiple import lists at once.
func (c *Client) BulkDeleteImportLists(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v1/importlist/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("readarr: bulk delete import lists: %w", err)
	}
	return nil
}

// GetImportListExclusion returns a single import list exclusion by its ID.
func (c *Client) GetImportListExclusion(ctx context.Context, id int) (*ImportListExclusion, error) {
	exclusion, err := arr.GetOne[ImportListExclusion](ctx, c.base, fmt.Sprintf("/api/v1/importlistexclusion/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get import list exclusion: %w", err)
	}
	return exclusion, nil
}

// CreateImportListExclusion creates a new import list exclusion.
func (c *Client) CreateImportListExclusion(ctx context.Context, exclusion *ImportListExclusion) (*ImportListExclusion, error) {
	created, err := arr.PostOne[ImportListExclusion](ctx, c.base, "/api/v1/importlistexclusion", exclusion)
	if err != nil {
		return nil, fmt.Errorf("readarr: create import list exclusion: %w", err)
	}
	return created, nil
}

// UpdateImportListExclusion updates an existing import list exclusion.
func (c *Client) UpdateImportListExclusion(ctx context.Context, exclusion *ImportListExclusion) (*ImportListExclusion, error) {
	updated, err := arr.PutOne[ImportListExclusion](ctx, c.base, fmt.Sprintf("/api/v1/importlistexclusion/%d", exclusion.ID), exclusion)
	if err != nil {
		return nil, fmt.Errorf("readarr: update import list exclusion: %w", err)
	}
	return updated, nil
}

// DeleteImportListExclusion deletes an import list exclusion by ID.
func (c *Client) DeleteImportListExclusion(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/importlistexclusion/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete import list exclusion: %w", err)
	}
	return nil
}

// ---------- Blocklist ----------.
