package readarr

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
		return nil, fmt.Errorf("readarr: get history: %w", err)
	}
	return out, nil
}

// GetHistoryByAuthor returns history for a specific author.
func (c *Client) GetHistoryByAuthor(ctx context.Context, authorID int) ([]HistoryRecord, error) {
	path := fmt.Sprintf("/api/v1/history/author?authorId=%d", authorID)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get history by author: %w", err)
	}
	return records, nil
}

// GetHistorySince returns history since a given date.
func (c *Client) GetHistorySince(ctx context.Context, date string) ([]HistoryRecord, error) {
	path := "/api/v1/history/since?date=" + url.QueryEscape(date)
	records, err := arr.GetList[HistoryRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get history since: %w", err)
	}
	return records, nil
}

// MarkHistoryFailed marks a history item as failed.
func (c *Client) MarkHistoryFailed(ctx context.Context, id int) error {
	if err := c.base.Post(ctx, fmt.Sprintf("/api/v1/history/failed/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: mark history failed: %w", err)
	}
	return nil
}

// ---------- Releases ----------.
