package whisparr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCalendar returns episodes airing between start and end dates.
func (c *Client) GetCalendar(ctx context.Context, start, end string, unmonitored bool) ([]Episode, error) {
	path := fmt.Sprintf("/api/v3/calendar?start=%s&end=%s&unmonitored=%t",
		url.QueryEscape(start), url.QueryEscape(end), unmonitored)
	episodes, err := arr.GetList[Episode](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get calendar: %w", err)
	}
	return episodes, nil
}

// Parse parses a title string and returns matched series and episodes.
func (c *Client) Parse(ctx context.Context, title string) (*V2ParseResult, error) {
	path := "/api/v3/parse?title=" + url.QueryEscape(title)
	resp, err := arr.GetOne[V2ParseResult](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: parse: %w", err)
	}
	return resp, nil
}

// GetCalendarByID returns a single calendar entry by ID.
func (c *Client) GetCalendarByID(ctx context.Context, id int) (*Episode, error) {
	episode, err := arr.GetOne[Episode](ctx, c.base, fmt.Sprintf("/api/v3/calendar/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get calendar by id: %w", err)
	}
	return episode, nil
}
