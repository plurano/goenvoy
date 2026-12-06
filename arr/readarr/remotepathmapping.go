package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetRemotePathMappings returns all remote path mappings.
func (c *Client) GetRemotePathMappings(ctx context.Context) ([]arr.RemotePathMappingResource, error) {
	mappings, err := arr.GetList[arr.RemotePathMappingResource](ctx, c.base, "/api/v1/remotepathmapping")
	if err != nil {
		return nil, fmt.Errorf("readarr: get remote path mappings: %w", err)
	}
	return mappings, nil
}

// GetRemotePathMapping returns a single remote path mapping by its ID.
func (c *Client) GetRemotePathMapping(ctx context.Context, id int) (*arr.RemotePathMappingResource, error) {
	mapping, err := arr.GetOne[arr.RemotePathMappingResource](ctx, c.base, fmt.Sprintf("/api/v1/remotepathmapping/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get remote path mapping: %w", err)
	}
	return mapping, nil
}

// CreateRemotePathMapping creates a new remote path mapping.
func (c *Client) CreateRemotePathMapping(ctx context.Context, mapping *arr.RemotePathMappingResource) (*arr.RemotePathMappingResource, error) {
	created, err := arr.PostOne[arr.RemotePathMappingResource](ctx, c.base, "/api/v1/remotepathmapping", mapping)
	if err != nil {
		return nil, fmt.Errorf("readarr: create remote path mapping: %w", err)
	}
	return created, nil
}

// UpdateRemotePathMapping updates an existing remote path mapping.
func (c *Client) UpdateRemotePathMapping(ctx context.Context, mapping *arr.RemotePathMappingResource) (*arr.RemotePathMappingResource, error) {
	updated, err := arr.PutOne[arr.RemotePathMappingResource](ctx, c.base, fmt.Sprintf("/api/v1/remotepathmapping/%d", mapping.ID), mapping)
	if err != nil {
		return nil, fmt.Errorf("readarr: update remote path mapping: %w", err)
	}
	return updated, nil
}

// DeleteRemotePathMapping deletes a remote path mapping by ID.
func (c *Client) DeleteRemotePathMapping(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/remotepathmapping/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete remote path mapping: %w", err)
	}
	return nil
}

// ---------- Import List Exclusions extended ----------.
