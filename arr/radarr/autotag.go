package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAutoTagging returns all auto-tag rules.
func (c *Client) GetAutoTagging(ctx context.Context) ([]arr.AutoTaggingResource, error) {
	taggings, err := arr.GetList[arr.AutoTaggingResource](ctx, c.base, "/api/v3/autotagging")
	if err != nil {
		return nil, fmt.Errorf("radarr: get auto tagging: %w", err)
	}
	return taggings, nil
}

// GetAutoTag returns a single auto-tag rule by ID.
func (c *Client) GetAutoTag(ctx context.Context, id int) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.GetOne[arr.AutoTaggingResource](ctx, c.base, fmt.Sprintf("/api/v3/autotagging/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get auto tag: %w", err)
	}
	return tagging, nil
}

// CreateAutoTag creates a new auto-tag rule.
func (c *Client) CreateAutoTag(ctx context.Context, at *arr.AutoTaggingResource) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.PostOne[arr.AutoTaggingResource](ctx, c.base, "/api/v3/autotagging", at)
	if err != nil {
		return nil, fmt.Errorf("radarr: create auto tag: %w", err)
	}
	return tagging, nil
}

// UpdateAutoTag updates an existing auto-tag rule.
func (c *Client) UpdateAutoTag(ctx context.Context, at *arr.AutoTaggingResource) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.PutOne[arr.AutoTaggingResource](ctx, c.base, fmt.Sprintf("/api/v3/autotagging/%d", at.ID), at)
	if err != nil {
		return nil, fmt.Errorf("radarr: update auto tag: %w", err)
	}
	return tagging, nil
}

// DeleteAutoTag removes an auto-tag rule.
func (c *Client) DeleteAutoTag(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/autotagging/%d", id), nil, nil); err != nil {
		return fmt.Errorf("radarr: delete auto tag: %w", err)
	}
	return nil
}

// GetAutoTagSchema returns available auto-tag specification implementations.
func (c *Client) GetAutoTagSchema(ctx context.Context) ([]arr.AutoTaggingSpecification, error) {
	specifications, err := arr.GetList[arr.AutoTaggingSpecification](ctx, c.base, "/api/v3/autotagging/schema")
	if err != nil {
		return nil, fmt.Errorf("radarr: get auto tag schema: %w", err)
	}
	return specifications, nil
}

// ---------- Backup ----------.
