package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCustomFormats returns all custom formats.
func (c *Client) GetCustomFormats(ctx context.Context) ([]arr.CustomFormatResource, error) {
	formats, err := arr.GetList[arr.CustomFormatResource](ctx, c.base, "/api/v1/customformat")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get custom formats: %w", err)
	}
	return formats, nil
}

// GetCustomFormat returns a single custom format by ID.
func (c *Client) GetCustomFormat(ctx context.Context, id int) (*arr.CustomFormatResource, error) {
	format, err := arr.GetOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v1/customformat/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get custom format: %w", err)
	}
	return format, nil
}

// CreateCustomFormat creates a new custom format.
func (c *Client) CreateCustomFormat(ctx context.Context, cf *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	format, err := arr.PostOne[arr.CustomFormatResource](ctx, c.base, "/api/v1/customformat", cf)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create custom format: %w", err)
	}
	return format, nil
}

// UpdateCustomFormat updates an existing custom format.
func (c *Client) UpdateCustomFormat(ctx context.Context, cf *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	format, err := arr.PutOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v1/customformat/%d", cf.ID), cf)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update custom format: %w", err)
	}
	return format, nil
}

// DeleteCustomFormat deletes a custom format by ID.
func (c *Client) DeleteCustomFormat(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/customformat/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete custom format: %w", err)
	}
	return nil
}

// GetCustomFormatSchema returns the custom format schema.
func (c *Client) GetCustomFormatSchema(ctx context.Context) ([]arr.CustomFormatResource, error) {
	formats, err := arr.GetList[arr.CustomFormatResource](ctx, c.base, "/api/v1/customformat/schema")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get custom format schema: %w", err)
	}
	return formats, nil
}

// UpdateCustomFormatsBulk performs a bulk update of custom formats.
func (c *Client) UpdateCustomFormatsBulk(ctx context.Context, bulk *arr.CustomFormatBulkResource) (*arr.CustomFormatResource, error) {
	format, err := arr.PutOne[arr.CustomFormatResource](ctx, c.base, "/api/v1/customformat/bulk", bulk)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update custom formats bulk: %w", err)
	}
	return format, nil
}

// DeleteCustomFormatsBulk bulk-deletes custom formats by IDs.
func (c *Client) DeleteCustomFormatsBulk(ctx context.Context, ids []int) error {
	body := struct {
		IDs []int `json:"ids"`
	}{IDs: ids}
	if err := c.base.Delete(ctx, "/api/v1/customformat/bulk", body, nil); err != nil {
		return fmt.Errorf("lidarr: delete custom formats bulk: %w", err)
	}
	return nil
}

// ---------- Delay Profiles ----------.
