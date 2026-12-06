package whisparr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetHistory returns history records (paged).
func (c *Client) GetHistory(ctx context.Context, page, pageSize int) (*arr.PagingResource[V2HistoryRecord], error) {
	path := fmt.Sprintf("/api/v3/history?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[V2HistoryRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get history: %w", err)
	}
	return out, nil
}

// GetHistorySince returns history since a specific date.
func (c *Client) GetHistorySince(ctx context.Context, date string) ([]V2HistoryRecord, error) {
	path := "/api/v3/history/since?date=" + url.QueryEscape(date)
	records, err := arr.GetList[V2HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get history since: %w", err)
	}
	return records, nil
}

// GetHistorySeries returns history for a specific series.
func (c *Client) GetHistorySeries(ctx context.Context, seriesID int) ([]V2HistoryRecord, error) {
	path := fmt.Sprintf("/api/v3/history/series?seriesId=%d", seriesID)
	records, err := arr.GetList[V2HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get history series: %w", err)
	}
	return records, nil
}
