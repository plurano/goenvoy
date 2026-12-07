package whisparr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetManualImport returns items available for manual import.
func (c *api) GetManualImport(ctx context.Context, folder string) ([]arr.ManualImportResource, error) {
	path := "/api/v3/manualimport?folder=" + url.QueryEscape(folder)
	imports, err := arr.GetList[arr.ManualImportResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get manual import: %w", err)
	}
	return imports, nil
}

// ProcessManualImport re-evaluates manual import candidates (POST /api/v3/manualimport)
// and imports nothing; importing is the ManualImport command.
func (c *api) ProcessManualImport(ctx context.Context, items []arr.ManualImportReprocessResource) error {
	if err := c.base.Post(ctx, "/api/v3/manualimport", items, nil); err != nil {
		return fmt.Errorf("whisparr: process manual import: %w", err)
	}
	return nil
}
