package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDownloadClientConfig returns the download client configuration.
func (c *api) GetDownloadClientConfig(ctx context.Context) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.GetOne[arr.DownloadClientConfigResource](ctx, c.base, "/api/v3/config/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get download client config: %w", err)
	}
	return cfg, nil
}

// UpdateDownloadClientConfig updates the download client configuration.
func (c *api) UpdateDownloadClientConfig(ctx context.Context, cfg *arr.DownloadClientConfigResource) (*arr.DownloadClientConfigResource, error) {
	updated, err := arr.PutOne[arr.DownloadClientConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/downloadclient/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update download client config: %w", err)
	}
	return updated, nil
}

// GetHostConfig returns the host configuration.
func (c *api) GetHostConfig(ctx context.Context) (*arr.HostConfigResource, error) {
	cfg, err := arr.GetOne[arr.HostConfigResource](ctx, c.base, "/api/v3/config/host")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get host config: %w", err)
	}
	return cfg, nil
}

// UpdateHostConfig updates the host configuration.
func (c *api) UpdateHostConfig(ctx context.Context, cfg *arr.HostConfigResource) (*arr.HostConfigResource, error) {
	updated, err := arr.PutOne[arr.HostConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/host/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update host config: %w", err)
	}
	return updated, nil
}

// GetIndexerConfig returns the indexer configuration.
func (c *api) GetIndexerConfig(ctx context.Context) (*arr.IndexerConfigResource, error) {
	cfg, err := arr.GetOne[arr.IndexerConfigResource](ctx, c.base, "/api/v3/config/indexer")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get indexer config: %w", err)
	}
	return cfg, nil
}

// UpdateIndexerConfig updates the indexer configuration.
func (c *api) UpdateIndexerConfig(ctx context.Context, cfg *arr.IndexerConfigResource) (*arr.IndexerConfigResource, error) {
	updated, err := arr.PutOne[arr.IndexerConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/indexer/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update indexer config: %w", err)
	}
	return updated, nil
}

// GetMediaManagementConfig returns the media management configuration.
func (c *api) GetMediaManagementConfig(ctx context.Context) (*arr.MediaManagementConfigResource, error) {
	cfg, err := arr.GetOne[arr.MediaManagementConfigResource](ctx, c.base, "/api/v3/config/mediamanagement")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get media management config: %w", err)
	}
	return cfg, nil
}

// UpdateMediaManagementConfig updates the media management configuration.
func (c *api) UpdateMediaManagementConfig(ctx context.Context, cfg *arr.MediaManagementConfigResource) (*arr.MediaManagementConfigResource, error) {
	updated, err := arr.PutOne[arr.MediaManagementConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/mediamanagement/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update media management config: %w", err)
	}
	return updated, nil
}

// GetNamingConfig returns the naming configuration.
func (c *api) GetNamingConfig(ctx context.Context) (*arr.NamingConfigResource, error) {
	cfg, err := arr.GetOne[arr.NamingConfigResource](ctx, c.base, "/api/v3/config/naming")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get naming config: %w", err)
	}
	return cfg, nil
}

// UpdateNamingConfig updates the naming configuration.
func (c *api) UpdateNamingConfig(ctx context.Context, cfg *arr.NamingConfigResource) (*arr.NamingConfigResource, error) {
	updated, err := arr.PutOne[arr.NamingConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/naming/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update naming config: %w", err)
	}
	return updated, nil
}

// GetNamingExamples returns naming examples based on the current config.
func (c *api) GetNamingExamples(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := c.base.Get(ctx, "/api/v3/config/naming/examples", &out); err != nil {
		return nil, fmt.Errorf("whisparr: get naming examples: %w", err)
	}
	return out, nil
}

// GetUIConfig returns the UI configuration.
func (c *api) GetUIConfig(ctx context.Context) (*arr.UIConfigResource, error) {
	cfg, err := arr.GetOne[arr.UIConfigResource](ctx, c.base, "/api/v3/config/ui")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get ui config: %w", err)
	}
	return cfg, nil
}

// UpdateUIConfig updates the UI configuration.
func (c *api) UpdateUIConfig(ctx context.Context, cfg *arr.UIConfigResource) (*arr.UIConfigResource, error) {
	updated, err := arr.PutOne[arr.UIConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/ui/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update ui config: %w", err)
	}
	return updated, nil
}
