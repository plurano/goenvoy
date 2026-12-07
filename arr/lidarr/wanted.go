package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetWantedMissing returns albums with missing tracks (paginated).
func (c *Client) GetWantedMissing(ctx context.Context, page, pageSize int) (*arr.PagingResource[Album], error) {
	path := fmt.Sprintf("/api/v1/wanted/missing?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[Album]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get wanted missing: %w", err)
	}
	return out, nil
}

// GetWantedCutoff returns albums not meeting quality cutoff (paginated).
func (c *Client) GetWantedCutoff(ctx context.Context, page, pageSize int) (*arr.PagingResource[Album], error) {
	path := fmt.Sprintf("/api/v1/wanted/cutoff?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[Album]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get wanted cutoff: %w", err)
	}
	return out, nil
}

// GetWantedMissingByID returns a single wanted missing record by its ID.
func (c *Client) GetWantedMissingByID(ctx context.Context, id int) (*Album, error) {
	album, err := arr.GetOne[Album](ctx, c.base, fmt.Sprintf("/api/v1/wanted/missing/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get wanted missing by id: %w", err)
	}
	return album, nil
}

// GetWantedCutoffByID returns a single wanted cutoff record by its ID.
func (c *Client) GetWantedCutoffByID(ctx context.Context, id int) (*Album, error) {
	album, err := arr.GetOne[Album](ctx, c.base, fmt.Sprintf("/api/v1/wanted/cutoff/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get wanted cutoff by id: %w", err)
	}
	return album, nil
}

// ---------- Config By ID ----------.
