package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetRootFolders returns all configured root folders.
func (c *api) GetRootFolders(ctx context.Context) ([]arr.RootFolder, error) {
	folders, err := arr.GetList[arr.RootFolder](ctx, c.base, "/api/v3/rootfolder")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get root folders: %w", err)
	}
	return folders, nil
}

// GetRootFolder returns a root folder by ID.
func (c *api) GetRootFolder(ctx context.Context, id int) (*arr.RootFolder, error) {
	folder, err := arr.GetOne[arr.RootFolder](ctx, c.base, fmt.Sprintf("/api/v3/rootfolder/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get root folder: %w", err)
	}
	return folder, nil
}

// CreateRootFolder creates a new root folder.
func (c *api) CreateRootFolder(ctx context.Context, rf *arr.RootFolder) (*arr.RootFolder, error) {
	folder, err := arr.PostOne[arr.RootFolder](ctx, c.base, "/api/v3/rootfolder", rf)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create root folder: %w", err)
	}
	return folder, nil
}

// DeleteRootFolder deletes a root folder by ID.
func (c *api) DeleteRootFolder(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/rootfolder/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete root folder: %w", err)
	}
	return nil
}
