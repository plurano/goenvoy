package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetRootFolders returns all configured root folders.
func (c *Client) GetRootFolders(ctx context.Context) ([]arr.RootFolder, error) {
	folders, err := arr.GetList[arr.RootFolder](ctx, c.base, "/api/v3/rootfolder")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get root folders: %w", err)
	}
	return folders, nil
}

// GetRootFolder returns a single root folder by ID.
func (c *Client) GetRootFolder(ctx context.Context, id int) (*arr.RootFolder, error) {
	folder, err := arr.GetOne[arr.RootFolder](ctx, c.base, fmt.Sprintf("/api/v3/rootfolder/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get root folder: %w", err)
	}
	return folder, nil
}

// CreateRootFolder adds a new root folder.
func (c *Client) CreateRootFolder(ctx context.Context, rf *arr.RootFolder) (*arr.RootFolder, error) {
	folder, err := arr.PostOne[arr.RootFolder](ctx, c.base, "/api/v3/rootfolder", rf)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create root folder: %w", err)
	}
	return folder, nil
}

// DeleteRootFolder removes a root folder.
func (c *Client) DeleteRootFolder(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/rootfolder/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete root folder: %w", err)
	}
	return nil
}

// ---------- Release Profiles ----------.

// UpdateRootFolder updates an existing root folder.
//
// Deprecated: Sonarr serves no PUT /api/v3/rootfolder/{id} (RootFolderController, v4.0.20);
// the call fails with 404 or 405. Delete and re-add the root folder instead.
func (c *Client) UpdateRootFolder(ctx context.Context, rf *arr.RootFolder) (*arr.RootFolder, error) {
	path := fmt.Sprintf("/api/v3/rootfolder/%d", rf.ID)
	folder, err := arr.PutOne[arr.RootFolder](ctx, c.base, path, rf)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update root folder: %w", err)
	}
	return folder, nil
}

// ---------- FileSystem ----------.
