package radarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCalendar returns movies with releases between start and end (RFC 3339 timestamps).
func (c *Client) GetCalendar(ctx context.Context, start, end string, unmonitored bool) ([]Movie, error) {
	path := fmt.Sprintf("/api/v3/calendar?start=%s&end=%s&unmonitored=%t",
		url.QueryEscape(start), url.QueryEscape(end), unmonitored)
	movies, err := arr.GetList[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get calendar: %w", err)
	}
	return movies, nil
}

// Parse parses a release title and returns the extracted information.
func (c *Client) Parse(ctx context.Context, title string) (*ParseResult, error) {
	path := "/api/v3/parse?title=" + url.QueryEscape(title)
	resp, err := arr.GetOne[ParseResult](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: parse: %w", err)
	}
	return resp, nil
}
