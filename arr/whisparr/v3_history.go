package whisparr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetHistory returns history records (paged).
func (c *ClientV3) GetHistory(ctx context.Context, page, pageSize int) (*arr.PagingResource[HistoryRecordV3], error) {
	path := fmt.Sprintf("/api/v3/history?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[HistoryRecordV3]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get history: %w", err)
	}
	return out, nil
}

// GetHistorySince returns history since a specific date.
func (c *ClientV3) GetHistorySince(ctx context.Context, date string) ([]HistoryRecordV3, error) {
	path := "/api/v3/history/since?date=" + url.QueryEscape(date)
	records, err := arr.GetList[HistoryRecordV3](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get history since: %w", err)
	}
	return records, nil
}

// GetHistoryMovie returns history for a specific movie.
func (c *ClientV3) GetHistoryMovie(ctx context.Context, movieID int) ([]HistoryRecordV3, error) {
	path := fmt.Sprintf("/api/v3/history/movie?movieId=%d", movieID)
	records, err := arr.GetList[HistoryRecordV3](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get history movie: %w", err)
	}
	return records, nil
}
