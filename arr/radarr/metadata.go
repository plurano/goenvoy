package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetMetadataConsumers returns all metadata consumer configurations.
func (c *Client) GetMetadataConsumers(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/metadata")
	if err != nil {
		return nil, fmt.Errorf("radarr: get metadata consumers: %w", err)
	}
	return providers, nil
}

// GetMetadataConsumer returns a single metadata consumer by ID.
func (c *Client) GetMetadataConsumer(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/metadata/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get metadata consumer: %w", err)
	}
	return provider, nil
}

// CreateMetadataConsumer creates a new metadata consumer.
func (c *Client) CreateMetadataConsumer(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/metadata", m)
	if err != nil {
		return nil, fmt.Errorf("radarr: create metadata consumer: %w", err)
	}
	return provider, nil
}

// UpdateMetadataConsumer updates an existing metadata consumer.
func (c *Client) UpdateMetadataConsumer(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/metadata/%d", m.ID), m)
	if err != nil {
		return nil, fmt.Errorf("radarr: update metadata consumer: %w", err)
	}
	return provider, nil
}

// DeleteMetadataConsumer removes a metadata consumer.
func (c *Client) DeleteMetadataConsumer(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/metadata/%d", id), nil, nil); err != nil {
		return fmt.Errorf("radarr: delete metadata consumer: %w", err)
	}
	return nil
}

// GetMetadataSchema returns available metadata consumer implementations.
func (c *Client) GetMetadataSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/metadata/schema")
	if err != nil {
		return nil, fmt.Errorf("radarr: get metadata schema: %w", err)
	}
	return providers, nil
}

// TestMetadataConsumer sends a test for a metadata consumer configuration.
func (c *Client) TestMetadataConsumer(ctx context.Context, m *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/metadata/test", m, nil); err != nil {
		return fmt.Errorf("radarr: test metadata consumer: %w", err)
	}
	return nil
}

// ---------- Auto Tagging ----------.

// TestAllMetadataConsumers tests all configured metadata consumers.
func (c *Client) TestAllMetadataConsumers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/metadata/testall", nil, nil); err != nil {
		return fmt.Errorf("radarr: test all metadata consumers: %w", err)
	}
	return nil
}

// ---------- Language ----------.

// GetMetadataConfig returns the metadata global configuration.
func (c *Client) GetMetadataConfig(ctx context.Context) (*MetadataConfigResource, error) {
	cfg, err := arr.GetOne[MetadataConfigResource](ctx, c.base, "/api/v3/config/metadata")
	if err != nil {
		return nil, fmt.Errorf("radarr: get metadata config: %w", err)
	}
	return cfg, nil
}

// GetMetadataConfigByID returns the metadata config by its ID.
func (c *Client) GetMetadataConfigByID(ctx context.Context, id int) (*MetadataConfigResource, error) {
	cfg, err := arr.GetOne[MetadataConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/metadata/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get metadata config by id: %w", err)
	}
	return cfg, nil
}

// UpdateMetadataConfig updates the metadata global configuration.
func (c *Client) UpdateMetadataConfig(ctx context.Context, cfg *MetadataConfigResource) (*MetadataConfigResource, error) {
	updated, err := arr.PutOne[MetadataConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/metadata/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update metadata config: %w", err)
	}
	return updated, nil
}

// ---------- Movie File Bulk Update ----------.
