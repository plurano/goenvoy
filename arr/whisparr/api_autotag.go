package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAutoTags returns all auto tagging rules.
func (c *api) GetAutoTags(ctx context.Context) ([]arr.AutoTaggingResource, error) {
	taggings, err := arr.GetList[arr.AutoTaggingResource](ctx, c.base, "/api/v3/autotagging")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get auto tags: %w", err)
	}
	return taggings, nil
}

// GetAutoTag returns a single auto tag by ID.
func (c *api) GetAutoTag(ctx context.Context, id int) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.GetOne[arr.AutoTaggingResource](ctx, c.base, fmt.Sprintf("/api/v3/autotagging/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get auto tag: %w", err)
	}
	return tagging, nil
}

// CreateAutoTag creates a new auto tagging rule.
func (c *api) CreateAutoTag(ctx context.Context, tag *arr.AutoTaggingResource) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.PostOne[arr.AutoTaggingResource](ctx, c.base, "/api/v3/autotagging", tag)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create auto tag: %w", err)
	}
	return tagging, nil
}

// UpdateAutoTag updates an existing auto tagging rule.
func (c *api) UpdateAutoTag(ctx context.Context, tag *arr.AutoTaggingResource) (*arr.AutoTaggingResource, error) {
	tagging, err := arr.PutOne[arr.AutoTaggingResource](ctx, c.base, fmt.Sprintf("/api/v3/autotagging/%d", tag.ID), tag)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update auto tag: %w", err)
	}
	return tagging, nil
}

// DeleteAutoTag deletes an auto tagging rule by ID.
func (c *api) DeleteAutoTag(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/autotagging/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete auto tag: %w", err)
	}
	return nil
}

// GetAutoTagSchema returns the auto tagging schema.
func (c *api) GetAutoTagSchema(ctx context.Context) ([]arr.AutoTaggingSpecification, error) {
	specifications, err := arr.GetList[arr.AutoTaggingSpecification](ctx, c.base, "/api/v3/autotagging/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get auto tag schema: %w", err)
	}
	return specifications, nil
}
