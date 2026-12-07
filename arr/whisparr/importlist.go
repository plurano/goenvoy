package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetImportListExclusions returns all import list exclusions.
func (c *Client) GetImportListExclusions(ctx context.Context) ([]arr.ImportListExclusionResource, error) {
	exclusions, err := arr.GetList[arr.ImportListExclusionResource](ctx, c.base, "/api/v3/importlistexclusion")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import list exclusions: %w", err)
	}
	return exclusions, nil
}

// GetImportListExclusion returns a single import list exclusion by ID.
func (c *Client) GetImportListExclusion(ctx context.Context, id int) (*arr.ImportListExclusionResource, error) {
	exclusion, err := arr.GetOne[arr.ImportListExclusionResource](ctx, c.base, fmt.Sprintf("/api/v3/importlistexclusion/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import list exclusion: %w", err)
	}
	return exclusion, nil
}

// CreateImportListExclusion creates a new import list exclusion.
func (c *Client) CreateImportListExclusion(ctx context.Context, ex *arr.ImportListExclusionResource) (*arr.ImportListExclusionResource, error) {
	exclusion, err := arr.PostOne[arr.ImportListExclusionResource](ctx, c.base, "/api/v3/importlistexclusion", ex)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create import list exclusion: %w", err)
	}
	return exclusion, nil
}

// UpdateImportListExclusion updates an existing import list exclusion.
func (c *Client) UpdateImportListExclusion(ctx context.Context, ex *arr.ImportListExclusionResource) (*arr.ImportListExclusionResource, error) {
	exclusion, err := arr.PutOne[arr.ImportListExclusionResource](ctx, c.base, fmt.Sprintf("/api/v3/importlistexclusion/%d", ex.ID), ex)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update import list exclusion: %w", err)
	}
	return exclusion, nil
}

// DeleteImportListExclusion deletes an import list exclusion by ID.
func (c *Client) DeleteImportListExclusion(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/importlistexclusion/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete import list exclusion: %w", err)
	}
	return nil
}
