package lidarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetRenameList returns a list of track files that would be renamed.
func (c *Client) GetRenameList(ctx context.Context, artistID int) ([]RenameTrackResource, error) {
	path := fmt.Sprintf("/api/v1/rename?artistId=%d", artistID)
	tracks, err := arr.GetList[RenameTrackResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get rename list: %w", err)
	}
	return tracks, nil
}

// ---------- Retag ----------.

// GetManualImport returns a list of items available for manual import.
func (c *Client) GetManualImport(ctx context.Context, folder string) ([]arr.ManualImportResource, error) {
	path := "/api/v1/manualimport?folder=" + url.QueryEscape(folder)
	imports, err := arr.GetList[arr.ManualImportResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get manual import: %w", err)
	}
	return imports, nil
}

// ProcessManualImport re-evaluates manual import candidates (POST /api/v1/manualimport)
// and imports nothing; importing is the ManualImport command.
func (c *Client) ProcessManualImport(ctx context.Context, imports []arr.ManualImportReprocessResource) error {
	if err := c.base.Post(ctx, "/api/v1/manualimport", imports, nil); err != nil {
		return fmt.Errorf("lidarr: process manual import: %w", err)
	}
	return nil
}

// ---------- Backups ----------.

// GetRetag returns a list of track files that would be retagged.
func (c *Client) GetRetag(ctx context.Context, artistID int) ([]RetagResource, error) {
	path := fmt.Sprintf("/api/v1/retag?artistId=%d", artistID)
	retags, err := arr.GetList[RetagResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get retag: %w", err)
	}
	return retags, nil
}
