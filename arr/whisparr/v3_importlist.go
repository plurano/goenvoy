package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetImportListMovies returns movies available from import lists.
func (c *ClientV3) GetImportListMovies(ctx context.Context) ([]Movie, error) {
	movies, err := arr.GetList[Movie](ctx, c.base, "/api/v3/importlist/movie")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get import list movies: %w", err)
	}
	return movies, nil
}
