package readarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCalendar returns books with releases between start and end (RFC 3339 timestamps).
func (c *Client) GetCalendar(ctx context.Context, start, end string, unmonitored bool) ([]Book, error) {
	path := fmt.Sprintf("/api/v1/calendar?start=%s&end=%s&unmonitored=%t",
		url.QueryEscape(start), url.QueryEscape(end), unmonitored)
	books, err := arr.GetList[Book](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get calendar: %w", err)
	}
	return books, nil
}

// Parse parses a release title and returns the extracted information.
func (c *Client) Parse(ctx context.Context, title string) (*ParseResult, error) {
	path := "/api/v1/parse?title=" + url.QueryEscape(title)
	resp, err := arr.GetOne[ParseResult](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: parse: %w", err)
	}
	return resp, nil
}

// GetCalendarByID returns a single calendar entry by its ID.
func (c *Client) GetCalendarByID(ctx context.Context, id int) (*Book, error) {
	book, err := arr.GetOne[Book](ctx, c.base, fmt.Sprintf("/api/v1/calendar/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get calendar by id: %w", err)
	}
	return book, nil
}

// ---------- Wanted By ID ----------.
