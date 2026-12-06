package lidarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetMetadataProfiles returns all configured metadata profiles.
func (c *Client) GetMetadataProfiles(ctx context.Context) ([]MetadataProfile, error) {
	profiles, err := arr.GetList[MetadataProfile](ctx, c.base, "/api/v1/metadataprofile")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata profiles: %w", err)
	}
	return profiles, nil
}

// GetMetadataConsumers returns all metadata consumer configurations.
func (c *Client) GetMetadataConsumers(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/metadata")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata consumers: %w", err)
	}
	return providers, nil
}

// GetMetadataConsumer returns a single metadata consumer by ID.
func (c *Client) GetMetadataConsumer(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/metadata/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata consumer: %w", err)
	}
	return provider, nil
}

// CreateMetadataConsumer creates a new metadata consumer.
func (c *Client) CreateMetadataConsumer(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/metadata", m)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create metadata consumer: %w", err)
	}
	return provider, nil
}

// UpdateMetadataConsumer updates an existing metadata consumer.
func (c *Client) UpdateMetadataConsumer(ctx context.Context, m *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/metadata/%d", m.ID), m)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update metadata consumer: %w", err)
	}
	return provider, nil
}

// DeleteMetadataConsumer removes a metadata consumer.
func (c *Client) DeleteMetadataConsumer(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/metadata/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete metadata consumer: %w", err)
	}
	return nil
}

// GetMetadataSchema returns available metadata consumer implementations.
func (c *Client) GetMetadataSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/metadata/schema")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata schema: %w", err)
	}
	return providers, nil
}

// TestMetadataConsumer sends a test for a metadata consumer configuration.
func (c *Client) TestMetadataConsumer(ctx context.Context, m *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/metadata/test", m, nil); err != nil {
		return fmt.Errorf("lidarr: test metadata consumer: %w", err)
	}
	return nil
}

// TestAllMetadataConsumers tests all configured metadata consumers.
func (c *Client) TestAllMetadataConsumers(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/metadata/testall", nil, nil); err != nil {
		return fmt.Errorf("lidarr: test all metadata consumers: %w", err)
	}
	return nil
}

// ---------- Config: Download Client ----------.

// GetMetadataProfile returns a single metadata profile by ID.
func (c *Client) GetMetadataProfile(ctx context.Context, id int) (*MetadataProfile, error) {
	profile, err := arr.GetOne[MetadataProfile](ctx, c.base, fmt.Sprintf("/api/v1/metadataprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata profile: %w", err)
	}
	return profile, nil
}

// CreateMetadataProfile creates a new metadata profile.
func (c *Client) CreateMetadataProfile(ctx context.Context, p *MetadataProfile) (*MetadataProfile, error) {
	profile, err := arr.PostOne[MetadataProfile](ctx, c.base, "/api/v1/metadataprofile", p)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create metadata profile: %w", err)
	}
	return profile, nil
}

// UpdateMetadataProfile updates an existing metadata profile.
func (c *Client) UpdateMetadataProfile(ctx context.Context, p *MetadataProfile) (*MetadataProfile, error) {
	profile, err := arr.PutOne[MetadataProfile](ctx, c.base, fmt.Sprintf("/api/v1/metadataprofile/%d", p.ID), p)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update metadata profile: %w", err)
	}
	return profile, nil
}

// DeleteMetadataProfile deletes a metadata profile by ID.
func (c *Client) DeleteMetadataProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/metadataprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete metadata profile: %w", err)
	}
	return nil
}

// ---------- Tags ----------.

// GetMetadataProviderConfig returns the metadata provider configuration.
func (c *Client) GetMetadataProviderConfig(ctx context.Context) (*MetadataProviderConfigResource, error) {
	cfg, err := arr.GetOne[MetadataProviderConfigResource](ctx, c.base, "/api/v1/config/metadataprovider")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata provider config: %w", err)
	}
	return cfg, nil
}

// GetMetadataProviderConfigByID returns the metadata provider config by its ID.
func (c *Client) GetMetadataProviderConfigByID(ctx context.Context, id int) (*MetadataProviderConfigResource, error) {
	cfg, err := arr.GetOne[MetadataProviderConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/metadataprovider/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata provider config by id: %w", err)
	}
	return cfg, nil
}

// UpdateMetadataProviderConfig updates the metadata provider configuration.
func (c *Client) UpdateMetadataProviderConfig(ctx context.Context, config *MetadataProviderConfigResource) (*MetadataProviderConfigResource, error) {
	cfg, err := arr.PutOne[MetadataProviderConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/metadataprovider/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update metadata provider config: %w", err)
	}
	return cfg, nil
}

// ---------- Indexer Flags ----------.

// GetMetadataProfileSchema returns the metadata profile schema.
func (c *Client) GetMetadataProfileSchema(ctx context.Context) (*MetadataProfile, error) {
	profile, err := arr.GetOne[MetadataProfile](ctx, c.base, "/api/v1/metadataprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get metadata profile schema: %w", err)
	}
	return profile, nil
}

// ---------- Naming Examples ----------.

// MetadataConsumerAction triggers a named action on a metadata consumer provider.
func (c *Client) MetadataConsumerAction(ctx context.Context, name string, body *arr.ProviderResource) error {
	path := "/api/v1/metadata/action/" + url.PathEscape(name)
	if err := c.base.Post(ctx, path, body, nil); err != nil {
		return fmt.Errorf("lidarr: metadata consumer action: %w", err)
	}
	return nil
}
