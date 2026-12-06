package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetExtraFiles returns extra files for a given movie.
func (c *Client) GetExtraFiles(ctx context.Context, movieID int) ([]ExtraFileResource, error) {
	path := fmt.Sprintf("/api/v3/extrafile?movieId=%d", movieID)
	files, err := arr.GetList[ExtraFileResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get extra files: %w", err)
	}
	return files, nil
}

// ---------- Import List Exclusion extras ----------.
