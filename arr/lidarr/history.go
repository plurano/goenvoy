package lidarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetHistory returns the download history with pagination.
func (c *Client) GetHistory(ctx context.Context, page, pageSize int) (*arr.PagingResource[HistoryRecord], error) {
	path := fmt.Sprintf("/api/v1/history?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[HistoryRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get history: %w", err)
	}
	return out, nil
}

// GetHistoryArtist returns history for a specific artist.
func (c *Client) GetHistoryArtist(ctx context.Context, artistID int) ([]HistoryRecord, error) {
	path := fmt.Sprintf("/api/v1/history/artist?artistId=%d", artistID)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get history artist: %w", err)
	}
	return records, nil
}

// GetHistorySince returns history records since a given date.
func (c *Client) GetHistorySince(ctx context.Context, date string) ([]HistoryRecord, error) {
	path := "/api/v1/history/since?date=" + url.QueryEscape(date)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get history since: %w", err)
	}
	return records, nil
}

// MarkHistoryFailed marks a history item as failed.
func (c *Client) MarkHistoryFailed(ctx context.Context, id int) error {
	if err := c.base.Post(ctx, fmt.Sprintf("/api/v1/history/failed/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: mark history failed: %w", err)
	}
	return nil
}

// ---------- Releases ----------.
