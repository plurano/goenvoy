package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCustomFilters returns all custom filters.
func (c *Client) GetCustomFilters(ctx context.Context) ([]arr.CustomFilterResource, error) {
	filters, err := arr.GetList[arr.CustomFilterResource](ctx, c.base, "/api/v1/customfilter")
	if err != nil {
		return nil, fmt.Errorf("readarr: get custom filters: %w", err)
	}
	return filters, nil
}

// GetCustomFilter returns a single custom filter by its ID.
func (c *Client) GetCustomFilter(ctx context.Context, id int) (*arr.CustomFilterResource, error) {
	filter, err := arr.GetOne[arr.CustomFilterResource](ctx, c.base, fmt.Sprintf("/api/v1/customfilter/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get custom filter: %w", err)
	}
	return filter, nil
}

// CreateCustomFilter creates a new custom filter.
func (c *Client) CreateCustomFilter(ctx context.Context, filter *arr.CustomFilterResource) (*arr.CustomFilterResource, error) {
	created, err := arr.PostOne[arr.CustomFilterResource](ctx, c.base, "/api/v1/customfilter", filter)
	if err != nil {
		return nil, fmt.Errorf("readarr: create custom filter: %w", err)
	}
	return created, nil
}

// UpdateCustomFilter updates an existing custom filter.
func (c *Client) UpdateCustomFilter(ctx context.Context, filter *arr.CustomFilterResource) (*arr.CustomFilterResource, error) {
	updated, err := arr.PutOne[arr.CustomFilterResource](ctx, c.base, fmt.Sprintf("/api/v1/customfilter/%d", filter.ID), filter)
	if err != nil {
		return nil, fmt.Errorf("readarr: update custom filter: %w", err)
	}
	return updated, nil
}

// DeleteCustomFilter deletes a custom filter by ID.
func (c *Client) DeleteCustomFilter(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/customfilter/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete custom filter: %w", err)
	}
	return nil
}

// ---------- Custom Formats ----------.
