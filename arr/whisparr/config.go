package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetImportListConfig returns the import list configuration.
func (c *Client) GetImportListConfig(ctx context.Context) (*ImportListConfigResource, error) {
	cfg, err := arr.GetOne[ImportListConfigResource](ctx, c.base, "/api/v3/config/importlist")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import list config: %w", err)
	}
	return cfg, nil
}

// UpdateImportListConfig updates the import list configuration.
func (c *Client) UpdateImportListConfig(ctx context.Context, cfg *ImportListConfigResource) (*ImportListConfigResource, error) {
	updated, err := arr.PutOne[ImportListConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/importlist/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update import list config: %w", err)
	}
	return updated, nil
}
