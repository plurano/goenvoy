package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetImportListExclusions returns all import list exclusions.
func (c *Client) GetImportListExclusions(ctx context.Context) ([]ImportListExclusion, error) {
	exclusions, err := arr.GetList[ImportListExclusion](ctx, c.base, "/api/v1/importlistexclusion")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get import list exclusions: %w", err)
	}
	return exclusions, nil
}

// GetImportLists returns all import list configurations.
func (c *Client) GetImportLists(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/importlist")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get import lists: %w", err)
	}
	return providers, nil
}

// GetImportList returns a single import list by ID.
func (c *Client) GetImportList(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/importlist/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get import list: %w", err)
	}
	return provider, nil
}

// CreateImportList creates a new import list.
func (c *Client) CreateImportList(ctx context.Context, il *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/importlist", il)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create import list: %w", err)
	}
	return provider, nil
}

// UpdateImportList updates an existing import list.
func (c *Client) UpdateImportList(ctx context.Context, il *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/importlist/%d", il.ID), il)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update import list: %w", err)
	}
	return provider, nil
}

// DeleteImportList removes an import list.
func (c *Client) DeleteImportList(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/importlist/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete import list: %w", err)
	}
	return nil
}

// GetImportListSchema returns available import list implementations.
func (c *Client) GetImportListSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/importlist/schema")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get import list schema: %w", err)
	}
	return providers, nil
}

// TestImportList sends a test for an import list configuration.
func (c *Client) TestImportList(ctx context.Context, il *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/importlist/test", il, nil); err != nil {
		return fmt.Errorf("lidarr: test import list: %w", err)
	}
	return nil
}

// TestAllImportLists tests all configured import lists.
func (c *Client) TestAllImportLists(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/importlist/testall", nil, nil); err != nil {
		return fmt.Errorf("lidarr: test all import lists: %w", err)
	}
	return nil
}

// UpdateImportListsBulk performs a bulk update of import lists.
func (c *Client) UpdateImportListsBulk(ctx context.Context, bulk *arr.ProviderBulkResource) ([]arr.ProviderResource, error) {
	providers, err := arr.PutList[arr.ProviderResource](ctx, c.base, "/api/v1/importlist/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update import lists bulk: %w", err)
	}
	return providers, nil
}

// DeleteImportListsBulk bulk-deletes import lists by IDs.
func (c *Client) DeleteImportListsBulk(ctx context.Context, ids []int) error {
	body := struct {
		IDs []int `json:"ids"`
	}{IDs: ids}
	if err := c.base.Delete(ctx, "/api/v1/importlist/bulk", body, nil); err != nil {
		return fmt.Errorf("lidarr: delete import lists bulk: %w", err)
	}
	return nil
}

// ---------- Metadata Consumers ----------.

// GetImportListExclusion returns a single import list exclusion by ID.
func (c *Client) GetImportListExclusion(ctx context.Context, id int) (*ImportListExclusion, error) {
	exclusion, err := arr.GetOne[ImportListExclusion](ctx, c.base, fmt.Sprintf("/api/v1/importlistexclusion/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get import list exclusion: %w", err)
	}
	return exclusion, nil
}

// CreateImportListExclusion creates a new import list exclusion.
func (c *Client) CreateImportListExclusion(ctx context.Context, e *ImportListExclusion) (*ImportListExclusion, error) {
	exclusion, err := arr.PostOne[ImportListExclusion](ctx, c.base, "/api/v1/importlistexclusion", e)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create import list exclusion: %w", err)
	}
	return exclusion, nil
}

// UpdateImportListExclusion updates an existing import list exclusion.
func (c *Client) UpdateImportListExclusion(ctx context.Context, e *ImportListExclusion) (*ImportListExclusion, error) {
	exclusion, err := arr.PutOne[ImportListExclusion](ctx, c.base, fmt.Sprintf("/api/v1/importlistexclusion/%d", e.ID), e)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update import list exclusion: %w", err)
	}
	return exclusion, nil
}

// DeleteImportListExclusion deletes an import list exclusion by ID.
func (c *Client) DeleteImportListExclusion(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/importlistexclusion/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete import list exclusion: %w", err)
	}
	return nil
}

// GetImportListExclusionsPaged returns a paginated list of import list exclusions.
func (c *Client) GetImportListExclusionsPaged(ctx context.Context, page, pageSize int) (*arr.PagingResource[ImportListExclusion], error) {
	path := fmt.Sprintf("/api/v1/importlistexclusion/paged?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[ImportListExclusion]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get import list exclusions paged: %w", err)
	}
	return out, nil
}

// DeleteImportListExclusionsBulk bulk-deletes import list exclusions by IDs.
func (c *Client) DeleteImportListExclusionsBulk(ctx context.Context, ids []int) error {
	body := struct {
		IDs []int `json:"ids"`
	}{IDs: ids}
	if err := c.base.Delete(ctx, "/api/v1/importlistexclusion/bulk", body, nil); err != nil {
		return fmt.Errorf("lidarr: delete import list exclusions bulk: %w", err)
	}
	return nil
}

// ---------- Blocklist ----------.
