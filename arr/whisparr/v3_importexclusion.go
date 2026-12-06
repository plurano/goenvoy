package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetImportExclusions returns all import exclusions.
func (c *ClientV3) GetImportExclusions(ctx context.Context) ([]ImportExclusion, error) {
	exclusions, err := arr.GetList[ImportExclusion](ctx, c.base, "/api/v3/exclusions")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import exclusions: %w", err)
	}
	return exclusions, nil
}

// GetImportExclusion returns a single import exclusion by ID.
func (c *ClientV3) GetImportExclusion(ctx context.Context, id int) (*ImportExclusion, error) {
	exclusion, err := arr.GetOne[ImportExclusion](ctx, c.base, fmt.Sprintf("/api/v3/exclusions/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import exclusion: %w", err)
	}
	return exclusion, nil
}

// CreateImportExclusion creates a new import exclusion.
func (c *ClientV3) CreateImportExclusion(ctx context.Context, ex *ImportExclusion) (*ImportExclusion, error) {
	exclusion, err := arr.PostOne[ImportExclusion](ctx, c.base, "/api/v3/exclusions", ex)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create import exclusion: %w", err)
	}
	return exclusion, nil
}

// UpdateImportExclusion updates an existing import exclusion.
func (c *ClientV3) UpdateImportExclusion(ctx context.Context, ex *ImportExclusion) (*ImportExclusion, error) {
	exclusion, err := arr.PutOne[ImportExclusion](ctx, c.base, fmt.Sprintf("/api/v3/exclusions/%d", ex.ID), ex)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update import exclusion: %w", err)
	}
	return exclusion, nil
}

// DeleteImportExclusion deletes an import exclusion by ID.
func (c *ClientV3) DeleteImportExclusion(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/exclusions/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete import exclusion: %w", err)
	}
	return nil
}

// BulkCreateImportExclusions creates multiple import exclusions.
func (c *ClientV3) BulkCreateImportExclusions(ctx context.Context, exs []ImportExclusion) ([]ImportExclusion, error) {
	exclusions, err := arr.PostList[ImportExclusion](ctx, c.base, "/api/v3/exclusions/bulk", exs)
	if err != nil {
		return nil, fmt.Errorf("whisparr: bulk create import exclusions: %w", err)
	}
	return exclusions, nil
}

// BulkDeleteImportExclusions deletes multiple import exclusions.
func (c *ClientV3) BulkDeleteImportExclusions(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/exclusions/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete import exclusions: %w", err)
	}
	return nil
}
