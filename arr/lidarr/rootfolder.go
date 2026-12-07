package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetRootFolders returns all configured root folders.
func (c *Client) GetRootFolders(ctx context.Context) ([]arr.RootFolder, error) {
	folders, err := arr.GetList[arr.RootFolder](ctx, c.base, "/api/v1/rootfolder")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get root folders: %w", err)
	}
	return folders, nil
}

// GetRootFolder returns a single root folder by ID.
func (c *Client) GetRootFolder(ctx context.Context, id int) (*arr.RootFolder, error) {
	folder, err := arr.GetOne[arr.RootFolder](ctx, c.base, fmt.Sprintf("/api/v1/rootfolder/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get root folder: %w", err)
	}
	return folder, nil
}

// CreateRootFolder creates a new root folder.
func (c *Client) CreateRootFolder(ctx context.Context, rf *arr.RootFolder) (*arr.RootFolder, error) {
	folder, err := arr.PostOne[arr.RootFolder](ctx, c.base, "/api/v1/rootfolder", rf)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create root folder: %w", err)
	}
	return folder, nil
}

// UpdateRootFolder updates an existing root folder.
func (c *Client) UpdateRootFolder(ctx context.Context, rf *arr.RootFolder) (*arr.RootFolder, error) {
	folder, err := arr.PutOne[arr.RootFolder](ctx, c.base, fmt.Sprintf("/api/v1/rootfolder/%d", rf.ID), rf)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update root folder: %w", err)
	}
	return folder, nil
}

// DeleteRootFolder deletes a root folder by ID.
func (c *Client) DeleteRootFolder(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/rootfolder/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete root folder: %w", err)
	}
	return nil
}

// ---------- Custom Filters ----------.
