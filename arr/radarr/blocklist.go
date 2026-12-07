package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetBlocklist returns the blocklisted releases with pagination.
func (c *Client) GetBlocklist(ctx context.Context, page, pageSize int) (*arr.PagingResource[arr.BlocklistResource], error) {
	path := fmt.Sprintf("/api/v3/blocklist?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[arr.BlocklistResource]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get blocklist: %w", err)
	}
	return out, nil
}

// DeleteBlocklistItem removes a single blocklist entry.
func (c *Client) DeleteBlocklistItem(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/blocklist/%d", id), nil, nil); err != nil {
		return fmt.Errorf("radarr: delete blocklist item: %w", err)
	}
	return nil
}

// DeleteBlocklistBulk removes multiple blocklist entries at once.
func (c *Client) DeleteBlocklistBulk(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/blocklist/bulk", &arr.BlocklistBulkResource{IDs: ids}, nil); err != nil {
		return fmt.Errorf("radarr: delete blocklist bulk: %w", err)
	}
	return nil
}

// ---------- Custom Filters ----------.

// GetBlocklistMovies returns blocklisted movies.
func (c *Client) GetBlocklistMovies(ctx context.Context) ([]arr.BlocklistResource, error) {
	blocklists, err := arr.GetList[arr.BlocklistResource](ctx, c.base, "/api/v3/blocklist/movie")
	if err != nil {
		return nil, fmt.Errorf("radarr: get blocklist movies: %w", err)
	}
	return blocklists, nil
}

// ---------- Credit By ID ----------.
