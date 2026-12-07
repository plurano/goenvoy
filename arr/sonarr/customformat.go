package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCustomFormats returns all custom formats.
func (c *Client) GetCustomFormats(ctx context.Context) ([]arr.CustomFormatResource, error) {
	formats, err := arr.GetList[arr.CustomFormatResource](ctx, c.base, "/api/v3/customformat")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get custom formats: %w", err)
	}
	return formats, nil
}

// GetCustomFormat returns a single custom format by ID.
func (c *Client) GetCustomFormat(ctx context.Context, id int) (*arr.CustomFormatResource, error) {
	format, err := arr.GetOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v3/customformat/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get custom format: %w", err)
	}
	return format, nil
}

// CreateCustomFormat creates a new custom format.
func (c *Client) CreateCustomFormat(ctx context.Context, cf *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	format, err := arr.PostOne[arr.CustomFormatResource](ctx, c.base, "/api/v3/customformat", cf)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create custom format: %w", err)
	}
	return format, nil
}

// UpdateCustomFormat updates an existing custom format.
func (c *Client) UpdateCustomFormat(ctx context.Context, cf *arr.CustomFormatResource) (*arr.CustomFormatResource, error) {
	format, err := arr.PutOne[arr.CustomFormatResource](ctx, c.base, fmt.Sprintf("/api/v3/customformat/%d", cf.ID), cf)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update custom format: %w", err)
	}
	return format, nil
}

// DeleteCustomFormat removes a custom format.
func (c *Client) DeleteCustomFormat(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/customformat/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete custom format: %w", err)
	}
	return nil
}

// GetCustomFormatSchema returns the schema for custom format specifications.
func (c *Client) GetCustomFormatSchema(ctx context.Context) ([]arr.CustomFormatSpecification, error) {
	specifications, err := arr.GetList[arr.CustomFormatSpecification](ctx, c.base, "/api/v3/customformat/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get custom format schema: %w", err)
	}
	return specifications, nil
}

// ---------- Delay Profiles ----------.

// UpdateCustomFormatsBulk performs a bulk update of custom formats.
func (c *Client) UpdateCustomFormatsBulk(ctx context.Context, body *arr.CustomFormatBulkResource) ([]arr.CustomFormatResource, error) {
	formats, err := arr.PutList[arr.CustomFormatResource](ctx, c.base, "/api/v3/customformat/bulk", body)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update custom formats bulk: %w", err)
	}
	return formats, nil
}

// DeleteCustomFormatsBulk bulk-deletes custom formats by IDs.
func (c *Client) DeleteCustomFormatsBulk(ctx context.Context, ids []int) error {
	body := &arr.CustomFormatBulkResource{IDs: ids}
	if err := c.base.Delete(ctx, "/api/v3/customformat/bulk", body, nil); err != nil {
		return fmt.Errorf("sonarr: delete custom formats bulk: %w", err)
	}
	return nil
}

// ---------- Download Client Bulk ----------.
