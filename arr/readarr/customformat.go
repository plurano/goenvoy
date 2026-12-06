package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCustomFormats returns all custom formats.
func (c *Client) GetCustomFormats(ctx context.Context) ([]arr.CustomFormatResource, error) {
	formats, err := arr.GetList[arr.CustomFormatResource](ctx, c.base, "/api/v1/customformat")
	if err != nil {
		return nil, fmt.Errorf("readarr: get custom formats: %w", err)
	}
	return formats, nil
}

// GetCustomFormat returns a single custom format by its ID.
func (c *Client) GetCustomFormat(ctx context.Context, id int) (*arr.CustomFormatResource, error) {
	format, err := arr.GetOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v1/customformat/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get custom format: %w", err)
	}
	return format, nil
}

// CreateCustomFormat creates a new custom format.
func (c *Client) CreateCustomFormat(ctx context.Context, format *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	created, err := arr.PostOne[arr.CustomFormatResource](ctx, c.base, "/api/v1/customformat", format)
	if err != nil {
		return nil, fmt.Errorf("readarr: create custom format: %w", err)
	}
	return created, nil
}

// UpdateCustomFormat updates an existing custom format.
func (c *Client) UpdateCustomFormat(ctx context.Context, format *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	updated, err := arr.PutOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v1/customformat/%d", format.ID), format)
	if err != nil {
		return nil, fmt.Errorf("readarr: update custom format: %w", err)
	}
	return updated, nil
}

// DeleteCustomFormat deletes a custom format by ID.
func (c *Client) DeleteCustomFormat(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/customformat/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete custom format: %w", err)
	}
	return nil
}

// GetCustomFormatSchema returns the custom format schema.
func (c *Client) GetCustomFormatSchema(ctx context.Context) ([]arr.CustomFormatResource, error) {
	formats, err := arr.GetList[arr.CustomFormatResource](ctx, c.base, "/api/v1/customformat/schema")
	if err != nil {
		return nil, fmt.Errorf("readarr: get custom format schema: %w", err)
	}
	return formats, nil
}

// ---------- Delay Profiles ----------.
