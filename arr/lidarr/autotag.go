package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAutoTagging returns all auto tagging rules.
func (c *Client) GetAutoTagging(ctx context.Context) ([]arr.AutoTaggingResource, error) {
	taggings, err := arr.GetList[arr.AutoTaggingResource](ctx, c.base, "/api/v1/autotagging")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get auto tagging: %w", err)
	}
	return taggings, nil
}

// GetAutoTag returns a single auto tagging rule by ID.
func (c *Client) GetAutoTag(ctx context.Context, id int) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.GetOne[arr.AutoTaggingResource](ctx, c.base, fmt.Sprintf("/api/v1/autotagging/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get auto tag: %w", err)
	}
	return tagging, nil
}

// CreateAutoTag creates a new auto tagging rule.
func (c *Client) CreateAutoTag(ctx context.Context, at *arr.AutoTaggingResource) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.PostOne[arr.AutoTaggingResource](ctx, c.base, "/api/v1/autotagging", at)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create auto tag: %w", err)
	}
	return tagging, nil
}

// UpdateAutoTag updates an existing auto tagging rule.
func (c *Client) UpdateAutoTag(ctx context.Context, at *arr.AutoTaggingResource) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.PutOne[arr.AutoTaggingResource](ctx, c.base, fmt.Sprintf("/api/v1/autotagging/%d", at.ID), at)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update auto tag: %w", err)
	}
	return tagging, nil
}

// DeleteAutoTag deletes an auto tagging rule by ID.
func (c *Client) DeleteAutoTag(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/autotagging/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete auto tag: %w", err)
	}
	return nil
}

// GetAutoTagSchema returns the auto tagging schema.
func (c *Client) GetAutoTagSchema(ctx context.Context) ([]arr.AutoTaggingResource, error) {
	taggings, err := arr.GetList[arr.AutoTaggingResource](ctx, c.base, "/api/v1/autotagging/schema")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get auto tag schema: %w", err)
	}
	return taggings, nil
}

// ---------- Import List Exclusions Extended ----------.
