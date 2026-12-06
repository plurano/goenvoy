package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetBlocklist returns the blocklist (paged).
func (c *api) GetBlocklist(ctx context.Context, page, pageSize int) (*arr.PagingResource[arr.BlocklistResource], error) {
	path := fmt.Sprintf("/api/v3/blocklist?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[arr.BlocklistResource]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get blocklist: %w", err)
	}
	return out, nil
}

// DeleteBlocklistItem deletes a single blocklist entry.
func (c *api) DeleteBlocklistItem(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/blocklist/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete blocklist item: %w", err)
	}
	return nil
}

// BulkDeleteBlocklist deletes multiple blocklist entries.
func (c *api) BulkDeleteBlocklist(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/blocklist/bulk", arr.BlocklistBulkResource{IDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete blocklist: %w", err)
	}
	return nil
}
