package sonarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetHistory returns the download history with pagination.
func (c *Client) GetHistory(ctx context.Context, page, pageSize int) (*arr.PagingResource[HistoryRecord], error) {
	path := fmt.Sprintf("/api/v3/history?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[HistoryRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get history: %w", err)
	}
	return out, nil
}

// GetHistorySeries returns the history for a specific series.
func (c *Client) GetHistorySeries(ctx context.Context, seriesID int) ([]HistoryRecord, error) {
	path := fmt.Sprintf("/api/v3/history/series?seriesId=%d", seriesID)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get history series: %w", err)
	}
	return records, nil
}

// GetHistorySince returns history records since a given date.
func (c *Client) GetHistorySince(ctx context.Context, date string) ([]HistoryRecord, error) {
	path := "/api/v3/history/since?date=" + url.QueryEscape(date)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get history since: %w", err)
	}
	return records, nil
}

// MarkHistoryFailed marks a history record as failed to trigger re-download.
func (c *Client) MarkHistoryFailed(ctx context.Context, historyID int) error {
	if err := c.base.Post(ctx, fmt.Sprintf("/api/v3/history/failed/%d", historyID), nil, nil); err != nil {
		return fmt.Errorf("sonarr: mark history failed: %w", err)
	}
	return nil
}

// ---------- Languages ----------.
