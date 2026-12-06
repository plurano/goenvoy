package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetUpdates returns available application updates.
func (c *Client) GetUpdates(ctx context.Context) ([]arr.UpdateResource, error) {
	updates, err := arr.GetList[arr.UpdateResource](ctx, c.base, "/api/v3/update")
	if err != nil {
		return nil, fmt.Errorf("radarr: get updates: %w", err)
	}
	return updates, nil
}

// ---------- Collections extras ----------.
