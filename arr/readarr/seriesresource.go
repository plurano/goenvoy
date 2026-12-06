package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetSeries returns book series for the given author.
func (c *Client) GetSeries(ctx context.Context, authorID int) ([]Series, error) {
	path := fmt.Sprintf("/api/v1/series?authorId=%d", authorID)
	series, err := arr.GetList[Series](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get series: %w", err)
	}
	return series, nil
}
