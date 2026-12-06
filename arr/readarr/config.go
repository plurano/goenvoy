package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDownloadClientConfig returns the download client configuration.
func (c *Client) GetDownloadClientConfig(ctx context.Context) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.GetOne[arr.DownloadClientConfigResource](ctx, c.base, "/api/v1/config/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("readarr: get download client config: %w", err)
	}
	return cfg, nil
}

// UpdateDownloadClientConfig updates the download client configuration.
func (c *Client) UpdateDownloadClientConfig(ctx context.Context, config *arr.DownloadClientConfigResource) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.PutOne[arr.DownloadClientConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/downloadclient/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("readarr: update download client config: %w", err)
	}
	return cfg, nil
}

// GetDownloadClientConfigByID returns the download client config by its ID.
func (c *Client) GetDownloadClientConfigByID(ctx context.Context, id int) (*arr.DownloadClientConfigResource, error) {
	cfg, err := arr.GetOne[arr.DownloadClientConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/downloadclient/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get download client config by id: %w", err)
	}
	return cfg, nil
}

// GetIndexerConfig returns the indexer configuration.
func (c *Client) GetIndexerConfig(ctx context.Context) (*arr.IndexerConfigResource, error) {
	cfg, err := arr.GetOne[arr.IndexerConfigResource](ctx, c.base, "/api/v1/config/indexer")
	if err != nil {
		return nil, fmt.Errorf("readarr: get indexer config: %w", err)
	}
	return cfg, nil
}

// UpdateIndexerConfig updates the indexer configuration.
func (c *Client) UpdateIndexerConfig(ctx context.Context, config *arr.IndexerConfigResource) (*arr.IndexerConfigResource, error) {
	cfg, err := arr.PutOne[arr.IndexerConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/indexer/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("readarr: update indexer config: %w", err)
	}
	return cfg, nil
}

// GetIndexerConfigByID returns the indexer config by its ID.
func (c *Client) GetIndexerConfigByID(ctx context.Context, id int) (*arr.IndexerConfigResource, error) {
	cfg, err := arr.GetOne[arr.IndexerConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/indexer/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get indexer config by id: %w", err)
	}
	return cfg, nil
}

// GetNamingConfig returns the naming configuration.
func (c *Client) GetNamingConfig(ctx context.Context) (*arr.NamingConfigResource, error) {
	cfg, err := arr.GetOne[arr.NamingConfigResource](ctx, c.base, "/api/v1/config/naming")
	if err != nil {
		return nil, fmt.Errorf("readarr: get naming config: %w", err)
	}
	return cfg, nil
}

// UpdateNamingConfig updates the naming configuration.
func (c *Client) UpdateNamingConfig(ctx context.Context, config *arr.NamingConfigResource) (*arr.NamingConfigResource, error) {
	cfg, err := arr.PutOne[arr.NamingConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/naming/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("readarr: update naming config: %w", err)
	}
	return cfg, nil
}

// GetNamingConfigByID returns the naming config by its ID.
func (c *Client) GetNamingConfigByID(ctx context.Context, id int) (*arr.NamingConfigResource, error) {
	cfg, err := arr.GetOne[arr.NamingConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/naming/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get naming config by id: %w", err)
	}
	return cfg, nil
}

// GetNamingExamples returns naming format examples based on the current naming config.
func (c *Client) GetNamingExamples(ctx context.Context) (*arr.NamingConfigResource, error) {
	cfg, err := arr.GetOne[arr.NamingConfigResource](ctx, c.base, "/api/v1/config/naming/examples")
	if err != nil {
		return nil, fmt.Errorf("readarr: get naming examples: %w", err)
	}
	return cfg, nil
}

// GetHostConfig returns the host configuration.
func (c *Client) GetHostConfig(ctx context.Context) (*arr.HostConfigResource, error) {
	cfg, err := arr.GetOne[arr.HostConfigResource](ctx, c.base, "/api/v1/config/host")
	if err != nil {
		return nil, fmt.Errorf("readarr: get host config: %w", err)
	}
	return cfg, nil
}

// UpdateHostConfig updates the host configuration.
func (c *Client) UpdateHostConfig(ctx context.Context, config *arr.HostConfigResource) (*arr.HostConfigResource, error) {
	cfg, err := arr.PutOne[arr.HostConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/host/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("readarr: update host config: %w", err)
	}
	return cfg, nil
}

// GetHostConfigByID returns the host config by its ID.
func (c *Client) GetHostConfigByID(ctx context.Context, id int) (*arr.HostConfigResource, error) {
	cfg, err := arr.GetOne[arr.HostConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/host/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get host config by id: %w", err)
	}
	return cfg, nil
}

// GetUIConfig returns the UI configuration.
func (c *Client) GetUIConfig(ctx context.Context) (*arr.UIConfigResource, error) {
	cfg, err := arr.GetOne[arr.UIConfigResource](ctx, c.base, "/api/v1/config/ui")
	if err != nil {
		return nil, fmt.Errorf("readarr: get ui config: %w", err)
	}
	return cfg, nil
}

// UpdateUIConfig updates the UI configuration.
func (c *Client) UpdateUIConfig(ctx context.Context, config *arr.UIConfigResource) (*arr.UIConfigResource, error) {
	cfg, err := arr.PutOne[arr.UIConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/ui/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("readarr: update ui config: %w", err)
	}
	return cfg, nil
}

// GetUIConfigByID returns the UI config by its ID.
func (c *Client) GetUIConfigByID(ctx context.Context, id int) (*arr.UIConfigResource, error) {
	cfg, err := arr.GetOne[arr.UIConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/ui/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get ui config by id: %w", err)
	}
	return cfg, nil
}

// GetMediaManagementConfig returns the media management configuration.
func (c *Client) GetMediaManagementConfig(ctx context.Context) (*arr.MediaManagementConfigResource, error) {
	cfg, err := arr.GetOne[arr.MediaManagementConfigResource](ctx, c.base, "/api/v1/config/mediamanagement")
	if err != nil {
		return nil, fmt.Errorf("readarr: get media management config: %w", err)
	}
	return cfg, nil
}

// UpdateMediaManagementConfig updates the media management configuration.
func (c *Client) UpdateMediaManagementConfig(ctx context.Context, config *arr.MediaManagementConfigResource) (*arr.MediaManagementConfigResource, error) {
	cfg, err := arr.PutOne[arr.MediaManagementConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/mediamanagement/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("readarr: update media management config: %w", err)
	}
	return cfg, nil
}

// GetMediaManagementConfigByID returns the media management config by its ID.
func (c *Client) GetMediaManagementConfigByID(ctx context.Context, id int) (*arr.MediaManagementConfigResource, error) {
	cfg, err := arr.GetOne[arr.MediaManagementConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/mediamanagement/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get media management config by id: %w", err)
	}
	return cfg, nil
}

// ---------- Development Config ----------.

// GetDevelopmentConfig returns the development configuration.
func (c *Client) GetDevelopmentConfig(ctx context.Context) (*DevelopmentConfigResource, error) {
	cfg, err := arr.GetOne[DevelopmentConfigResource](ctx, c.base, "/api/v1/config/development")
	if err != nil {
		return nil, fmt.Errorf("readarr: get development config: %w", err)
	}
	return cfg, nil
}

// GetDevelopmentConfigByID returns the development config by its ID.
func (c *Client) GetDevelopmentConfigByID(ctx context.Context, id int) (*DevelopmentConfigResource, error) {
	cfg, err := arr.GetOne[DevelopmentConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/development/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get development config by id: %w", err)
	}
	return cfg, nil
}

// UpdateDevelopmentConfig updates the development configuration.
func (c *Client) UpdateDevelopmentConfig(ctx context.Context, config *DevelopmentConfigResource) (*DevelopmentConfigResource, error) {
	cfg, err := arr.PutOne[DevelopmentConfigResource](ctx, c.base, fmt.Sprintf("/api/v1/config/development/%d", config.ID), config)
	if err != nil {
		return nil, fmt.Errorf("readarr: update development config: %w", err)
	}
	return cfg, nil
}
