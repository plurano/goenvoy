package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCustomFilters returns all custom filters.
func (c *api) GetCustomFilters(ctx context.Context) ([]arr.CustomFilterResource, error) {
	filters, err := arr.GetList[arr.CustomFilterResource](ctx, c.base, "/api/v3/customfilter")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get custom filters: %w", err)
	}
	return filters, nil
}

// GetCustomFilter returns a single custom filter by ID.
func (c *api) GetCustomFilter(ctx context.Context, id int) (*arr.CustomFilterResource, error) {
	filter, err := arr.GetOne[arr.CustomFilterResource](ctx, c.base, fmt.Sprintf("/api/v3/customfilter/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get custom filter: %w", err)
	}
	return filter, nil
}

// CreateCustomFilter creates a new custom filter.
func (c *api) CreateCustomFilter(ctx context.Context, f *arr.CustomFilterResource) (*arr.CustomFilterResource, error) {
	filter, err := arr.PostOne[arr.CustomFilterResource](ctx, c.base, "/api/v3/customfilter", f)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create custom filter: %w", err)
	}
	return filter, nil
}

// UpdateCustomFilter updates an existing custom filter.
func (c *api) UpdateCustomFilter(ctx context.Context, f *arr.CustomFilterResource) (*arr.CustomFilterResource, error) {
	filter, err := arr.PutOne[arr.CustomFilterResource](ctx, c.base, fmt.Sprintf("/api/v3/customfilter/%d", f.ID), f)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update custom filter: %w", err)
	}
	return filter, nil
}

// DeleteCustomFilter deletes a custom filter by ID.
func (c *api) DeleteCustomFilter(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/customfilter/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete custom filter: %w", err)
	}
	return nil
}
