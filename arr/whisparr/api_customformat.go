package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCustomFormats returns all custom formats.
func (c *api) GetCustomFormats(ctx context.Context) ([]arr.CustomFormatResource, error) {
	formats, err := arr.GetList[arr.CustomFormatResource](ctx, c.base, "/api/v3/customformat")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get custom formats: %w", err)
	}
	return formats, nil
}

// GetCustomFormat returns a custom format by ID.
func (c *api) GetCustomFormat(ctx context.Context, id int) (*arr.CustomFormatResource, error) {
	format, err := arr.GetOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v3/customformat/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get custom format: %w", err)
	}
	return format, nil
}

// CreateCustomFormat creates a new custom format.
func (c *api) CreateCustomFormat(ctx context.Context, cf *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	format, err := arr.PostOne[arr.CustomFormatResource](ctx, c.base, "/api/v3/customformat", cf)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create custom format: %w", err)
	}
	return format, nil
}

// UpdateCustomFormat updates an existing custom format.
func (c *api) UpdateCustomFormat(ctx context.Context, cf *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	format, err := arr.PutOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v3/customformat/%d", cf.ID), cf)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update custom format: %w", err)
	}
	return format, nil
}

// DeleteCustomFormat deletes a custom format by ID.
func (c *api) DeleteCustomFormat(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/customformat/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete custom format: %w", err)
	}
	return nil
}

// GetCustomFormatSchema returns the custom format schema.
func (c *api) GetCustomFormatSchema(ctx context.Context) ([]arr.CustomFormatSpecification, error) {
	specifications, err := arr.GetList[arr.CustomFormatSpecification](ctx, c.base, "/api/v3/customformat/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get custom format schema: %w", err)
	}
	return specifications, nil
}
