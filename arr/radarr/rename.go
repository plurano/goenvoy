package radarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetRenameList returns proposed renames for a movie.
func (c *Client) GetRenameList(ctx context.Context, movieID int) ([]arr.RenameMovieResource, error) {
	path := fmt.Sprintf("/api/v3/rename?movieId=%d", movieID)
	movies, err := arr.GetList[arr.RenameMovieResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get rename list: %w", err)
	}
	return movies, nil
}

// ---------- Manual Import ----------.

// GetManualImport returns files available for manual import.
func (c *Client) GetManualImport(ctx context.Context, folder, downloadID string) ([]arr.ManualImportResource, error) {
	path := fmt.Sprintf("/api/v3/manualimport?folder=%s&downloadId=%s",
		url.QueryEscape(folder), url.QueryEscape(downloadID))
	imports, err := arr.GetList[arr.ManualImportResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get manual import: %w", err)
	}
	return imports, nil
}

// ProcessManualImport re-evaluates manual import candidates (POST /api/v3/manualimport)
// and imports nothing; SendManualImport imports files.
func (c *Client) ProcessManualImport(ctx context.Context, imports []arr.ManualImportReprocessResource) error {
	if err := c.base.Post(ctx, "/api/v3/manualimport", imports, nil); err != nil {
		return fmt.Errorf("radarr: process manual import: %w", err)
	}
	return nil
}

// ---------- Logs ----------.
