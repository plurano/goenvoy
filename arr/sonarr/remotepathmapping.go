package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetRemotePathMappings returns all remote path mappings.
func (c *Client) GetRemotePathMappings(ctx context.Context) ([]arr.RemotePathMappingResource, error) {
	mappings, err := arr.GetList[arr.RemotePathMappingResource](ctx, c.base, "/api/v3/remotepathmapping")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get remote path mappings: %w", err)
	}
	return mappings, nil
}

// GetRemotePathMapping returns a single remote path mapping by ID.
func (c *Client) GetRemotePathMapping(ctx context.Context, id int) (*arr.RemotePathMappingResource, error) {
	mapping, err := arr.GetOne[arr.RemotePathMappingResource](ctx, c.base, fmt.Sprintf("/api/v3/remotepathmapping/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get remote path mapping: %w", err)
	}
	return mapping, nil
}

// CreateRemotePathMapping creates a new remote path mapping.
func (c *Client) CreateRemotePathMapping(ctx context.Context, rpm *arr.RemotePathMappingResource) (*arr.RemotePathMappingResource, error) {
	mapping, err := arr.PostOne[arr.RemotePathMappingResource](ctx, c.base, "/api/v3/remotepathmapping", rpm)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create remote path mapping: %w", err)
	}
	return mapping, nil
}

// UpdateRemotePathMapping updates an existing remote path mapping.
func (c *Client) UpdateRemotePathMapping(ctx context.Context, rpm *arr.RemotePathMappingResource) (*arr.RemotePathMappingResource, error) {
	mapping, err := arr.PutOne[arr.RemotePathMappingResource](ctx, c.base, fmt.Sprintf("/api/v3/remotepathmapping/%d", rpm.ID), rpm)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update remote path mapping: %w", err)
	}
	return mapping, nil
}

// DeleteRemotePathMapping removes a remote path mapping.
func (c *Client) DeleteRemotePathMapping(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/remotepathmapping/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete remote path mapping: %w", err)
	}
	return nil
}

// ---------- Releases ----------.
