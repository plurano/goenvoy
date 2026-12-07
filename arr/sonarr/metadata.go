package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetMetadataConsumers returns all metadata consumer configurations.
func (c *Client) GetMetadataConsumers(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/metadata")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get metadata consumers: %w", err)
	}
	return providers, nil
}

// GetMetadataConsumer returns a single metadata consumer by ID.
func (c *Client) GetMetadataConsumer(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/metadata/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get metadata consumer: %w", err)
	}
	return provider, nil
}

// CreateMetadataConsumer creates a new metadata consumer.
func (c *Client) CreateMetadataConsumer(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/metadata", m)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create metadata consumer: %w", err)
	}
	return provider, nil
}

// UpdateMetadataConsumer updates an existing metadata consumer.
func (c *Client) UpdateMetadataConsumer(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/metadata/%d", m.ID), m)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update metadata consumer: %w", err)
	}
	return provider, nil
}

// DeleteMetadataConsumer removes a metadata consumer.
func (c *Client) DeleteMetadataConsumer(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/metadata/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete metadata consumer: %w", err)
	}
	return nil
}

// GetMetadataSchema returns available metadata consumer implementations.
func (c *Client) GetMetadataSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/metadata/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get metadata schema: %w", err)
	}
	return providers, nil
}

// TestMetadataConsumer sends a test for a metadata consumer configuration.
func (c *Client) TestMetadataConsumer(ctx context.Context, m *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/metadata/test", m, nil); err != nil {
		return fmt.Errorf("sonarr: test metadata consumer: %w", err)
	}
	return nil
}

// ---------- Auto Tagging ----------.

// TestAllMetadataConsumers tests all configured metadata consumers.
func (c *Client) TestAllMetadataConsumers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/metadata/testall", nil, nil); err != nil {
		return fmt.Errorf("sonarr: test all metadata consumers: %w", err)
	}
	return nil
}

// ---------- Language ----------.
