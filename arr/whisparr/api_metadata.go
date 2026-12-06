package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetMetadata returns all metadata consumers.
func (c *api) GetMetadata(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/metadata")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get metadata: %w", err)
	}
	return providers, nil
}

// GetMetadataByID returns a metadata consumer by ID.
func (c *api) GetMetadataByID(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/metadata/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get metadata by id: %w", err)
	}
	return provider, nil
}

// CreateMetadata creates a new metadata consumer.
func (c *api) CreateMetadata(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/metadata", m)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create metadata: %w", err)
	}
	return provider, nil
}

// UpdateMetadata updates an existing metadata consumer.
func (c *api) UpdateMetadata(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/metadata/%d", m.ID), m)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update metadata: %w", err)
	}
	return provider, nil
}

// DeleteMetadata deletes a metadata consumer by ID.
func (c *api) DeleteMetadata(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/metadata/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete metadata: %w", err)
	}
	return nil
}

// GetMetadataSchema returns the schema for all metadata consumer types.
func (c *api) GetMetadataSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/metadata/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get metadata schema: %w", err)
	}
	return providers, nil
}

// TestMetadata tests a metadata consumer configuration.
func (c *api) TestMetadata(ctx context.Context, m *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/metadata/test", m, nil); err != nil {
		return fmt.Errorf("whisparr: test metadata: %w", err)
	}
	return nil
}

// TestAllMetadata tests all configured metadata consumers.
func (c *api) TestAllMetadata(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/metadata/testall", nil, nil); err != nil {
		return fmt.Errorf("whisparr: test all metadata: %w", err)
	}
	return nil
}
