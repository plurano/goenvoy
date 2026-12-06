package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDownloadClientConfig returns the download client global configuration.
func (c *Client) GetDownloadClientConfig(ctx context.Context) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.GetOne[arr.DownloadClientConfigResource](ctx, c.base, "/api/v3/config/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("radarr: get download client config: %w", err)
	}
	return cfg, nil
}

// UpdateDownloadClientConfig updates the download client global configuration.
func (c *Client) UpdateDownloadClientConfig(ctx context.Context, cfg *arr.DownloadClientConfigResource) (*arr.DownloadClientConfigResource, error) {
	updated, err := arr.PutOne[arr.DownloadClientConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/downloadclient/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update download client config: %w", err)
	}
	return updated, nil
}

// ---------- Indexers ----------.

// GetIndexerConfig returns the indexer global configuration.
func (c *Client) GetIndexerConfig(ctx context.Context) (*arr.IndexerConfigResource, error) {
	cfg, err := arr.GetOne[arr.IndexerConfigResource](ctx, c.base, "/api/v3/config/indexer")
	if err != nil {
		return nil, fmt.Errorf("radarr: get indexer config: %w", err)
	}
	return cfg, nil
}

// UpdateIndexerConfig updates the indexer global configuration.
func (c *Client) UpdateIndexerConfig(ctx context.Context, cfg *arr.IndexerConfigResource) (*arr.IndexerConfigResource, error) {
	updated, err := arr.PutOne[arr.IndexerConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/indexer/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update indexer config: %w", err)
	}
	return updated, nil
}

// GetNamingConfig returns the file naming configuration.
func (c *Client) GetNamingConfig(ctx context.Context) (*arr.NamingConfigResource, error) {
	cfg, err := arr.GetOne[arr.NamingConfigResource](ctx, c.base, "/api/v3/config/naming")
	if err != nil {
		return nil, fmt.Errorf("radarr: get naming config: %w", err)
	}
	return cfg, nil
}

// UpdateNamingConfig updates the file naming configuration.
func (c *Client) UpdateNamingConfig(ctx context.Context, cfg *arr.NamingConfigResource) (*arr.NamingConfigResource, error) {
	updated, err := arr.PutOne[arr.NamingConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/naming/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update naming config: %w", err)
	}
	return updated, nil
}

// GetHostConfig returns the host configuration.
func (c *Client) GetHostConfig(ctx context.Context) (*arr.HostConfigResource, error) {
	cfg, err := arr.GetOne[arr.HostConfigResource](ctx, c.base, "/api/v3/config/host")
	if err != nil {
		return nil, fmt.Errorf("radarr: get host config: %w", err)
	}
	return cfg, nil
}

// UpdateHostConfig updates the host configuration.
func (c *Client) UpdateHostConfig(ctx context.Context, cfg *arr.HostConfigResource) (*arr.HostConfigResource, error) {
	updated, err := arr.PutOne[arr.HostConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/host/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update host config: %w", err)
	}
	return updated, nil
}

// GetUIConfig returns the UI configuration.
func (c *Client) GetUIConfig(ctx context.Context) (*arr.UIConfigResource, error) {
	cfg, err := arr.GetOne[arr.UIConfigResource](ctx, c.base, "/api/v3/config/ui")
	if err != nil {
		return nil, fmt.Errorf("radarr: get ui config: %w", err)
	}
	return cfg, nil
}

// UpdateUIConfig updates the UI configuration.
func (c *Client) UpdateUIConfig(ctx context.Context, cfg *arr.UIConfigResource) (*arr.UIConfigResource, error) {
	updated, err := arr.PutOne[arr.UIConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/ui/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update ui config: %w", err)
	}
	return updated, nil
}

// GetMediaManagementConfig returns the media management configuration.
func (c *Client) GetMediaManagementConfig(ctx context.Context) (*arr.MediaManagementConfigResource, error) {
	cfg, err := arr.GetOne[arr.MediaManagementConfigResource](ctx, c.base, "/api/v3/config/mediamanagement")
	if err != nil {
		return nil, fmt.Errorf("radarr: get media management config: %w", err)
	}
	return cfg, nil
}

// UpdateMediaManagementConfig updates the media management configuration.
func (c *Client) UpdateMediaManagementConfig(ctx context.Context, cfg *arr.MediaManagementConfigResource) (*arr.MediaManagementConfigResource, error) {
	updated, err := arr.PutOne[arr.MediaManagementConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/mediamanagement/%d", cfg.ID), cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update media management config: %w", err)
	}
	return updated, nil
}

// ---------- Queue extras ----------.

// GetImportListConfig returns the global import list configuration.
func (c *Client) GetImportListConfig(ctx context.Context) (*ImportListConfigResource, error) {
	cfg, err := arr.GetOne[ImportListConfigResource](ctx, c.base, "/api/v3/config/importlist")
	if err != nil {
		return nil, fmt.Errorf("radarr: get import list config: %w", err)
	}
	return cfg, nil
}

// UpdateImportListConfig updates the global import list configuration.
func (c *Client) UpdateImportListConfig(ctx context.Context, cfg *ImportListConfigResource) (*ImportListConfigResource, error) {
	path := fmt.Sprintf("/api/v3/config/importlist/%d", cfg.ID)
	updated, err := arr.PutOne[ImportListConfigResource](ctx, c.base, path, cfg)
	if err != nil {
		return nil, fmt.Errorf("radarr: update import list config: %w", err)
	}
	return updated, nil
}

// ---------- Import List Exclusion Bulk ----------.

// GetDownloadClientConfigByID returns the download client config by its ID.
func (c *Client) GetDownloadClientConfigByID(ctx context.Context, id int) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.GetOne[arr.DownloadClientConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/downloadclient/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get download client config by id: %w", err)
	}
	return cfg, nil
}

// GetHostConfigByID returns the host config by its ID.
func (c *Client) GetHostConfigByID(ctx context.Context, id int) (*arr.HostConfigResource, error) {
	cfg, err := arr.GetOne[arr.HostConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/host/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get host config by id: %w", err)
	}
	return cfg, nil
}

// GetImportListConfigByID returns the import list config by its ID.
func (c *Client) GetImportListConfigByID(ctx context.Context, id int) (*ImportListConfigResource, error) {
	cfg, err := arr.GetOne[ImportListConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/importlist/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get import list config by id: %w", err)
	}
	return cfg, nil
}

// GetIndexerConfigByID returns the indexer config by its ID.
func (c *Client) GetIndexerConfigByID(ctx context.Context, id int) (*arr.IndexerConfigResource, error) {
	cfg, err := arr.GetOne[arr.IndexerConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/indexer/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get indexer config by id: %w", err)
	}
	return cfg, nil
}

// GetMediaManagementConfigByID returns the media management config by its ID.
func (c *Client) GetMediaManagementConfigByID(ctx context.Context, id int) (*arr.MediaManagementConfigResource, error) {
	cfg, err := arr.GetOne[arr.MediaManagementConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/mediamanagement/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get media management config by id: %w", err)
	}
	return cfg, nil
}

// GetNamingConfigByID returns the naming config by its ID.
func (c *Client) GetNamingConfigByID(ctx context.Context, id int) (*arr.NamingConfigResource, error) {
	cfg, err := arr.GetOne[arr.NamingConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/naming/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get naming config by id: %w", err)
	}
	return cfg, nil
}

// GetUIConfigByID returns the UI config by its ID.
func (c *Client) GetUIConfigByID(ctx context.Context, id int) (*arr.UIConfigResource, error) {
	cfg, err := arr.GetOne[arr.UIConfigResource](ctx, c.base, fmt.Sprintf("/api/v3/config/ui/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get ui config by id: %w", err)
	}
	return cfg, nil
}

// ---------- Extra Files ----------.

// GetNamingExamples returns naming format examples based on the current naming config.
func (c *Client) GetNamingExamples(ctx context.Context) (*arr.NamingConfigResource, error) {
	cfg, err := arr.GetOne[arr.NamingConfigResource](ctx, c.base, "/api/v3/config/naming/examples")
	if err != nil {
		return nil, fmt.Errorf("radarr: get naming examples: %w", err)
	}
	return cfg, nil
}

// ---------- Quality Definition Limits ----------.
