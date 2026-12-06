package sonarr

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAllSeries returns every series configured in Sonarr.
func (c *Client) GetAllSeries(ctx context.Context) ([]Series, error) {
	series, err := arr.GetList[Series](ctx, c.base, "/api/v3/series")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get all series: %w", err)
	}
	return series, nil
}

// ErrInvalidTVDBID is returned when a TVDB ID is non-positive.
var ErrInvalidTVDBID = errors.New("sonarr: invalid TVDB ID")

// GetSeriesByTVDBID returns the library series that carry the given TVDB ID (GET /api/v3/series?tvdbId=);
// the list is empty when the series is not in the library.
func (c *Client) GetSeriesByTVDBID(ctx context.Context, tvdbID int) ([]Series, error) {
	if tvdbID <= 0 {
		return nil, ErrInvalidTVDBID
	}
	series, err := arr.GetList[Series](ctx, c.base, "/api/v3/series?tvdbId="+strconv.Itoa(tvdbID))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get series by tvdb id: %w", err)
	}
	return series, nil
}

// GetSeries returns a single series by its database ID.
func (c *Client) GetSeries(ctx context.Context, id int) (*Series, error) {
	path := fmt.Sprintf("/api/v3/series/%d", id)
	series, err := arr.GetOne[Series](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get series: %w", err)
	}
	return series, nil
}

// AddSeries adds a new series to Sonarr.
func (c *Client) AddSeries(ctx context.Context, series *Series) (*Series, error) {
	created, err := arr.PostOne[Series](ctx, c.base, "/api/v3/series", series)
	if err != nil {
		return nil, fmt.Errorf("sonarr: add series: %w", err)
	}
	return created, nil
}

// UpdateSeries updates an existing series. Set moveFiles to true to relocate
// files when the series path changes.
func (c *Client) UpdateSeries(ctx context.Context, series *Series, moveFiles bool) (*Series, error) {
	path := fmt.Sprintf("/api/v3/series/%d?moveFiles=%t", series.ID, moveFiles)
	updated, err := arr.PutOne[Series](ctx, c.base, path, series)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update series: %w", err)
	}
	return updated, nil
}

// DeleteSeries removes a series. Set deleteFiles to true to also delete
// downloaded episode files from disk.
func (c *Client) DeleteSeries(ctx context.Context, id int, deleteFiles, addImportListExclusion bool) error {
	path := fmt.Sprintf("/api/v3/series/%d?deleteFiles=%t&addImportListExclusion=%t", id, deleteFiles, addImportListExclusion)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete series: %w", err)
	}
	return nil
}

// LookupSeries searches for a series by term (title or TVDB ID slug).
func (c *Client) LookupSeries(ctx context.Context, term string) ([]Series, error) {
	path := "/api/v3/series/lookup?term=" + url.QueryEscape(term)
	series, err := arr.GetList[Series](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: lookup series: %w", err)
	}
	return series, nil
}

// UpdateSeasonPass updates monitored status for multiple series and seasons.
func (c *Client) UpdateSeasonPass(ctx context.Context, pass SeasonPassResource) error {
	if err := c.base.Post(ctx, "/api/v3/seasonpass", pass, nil); err != nil {
		return fmt.Errorf("sonarr: update season pass: %w", err)
	}
	return nil
}

// ---------- Series Editor ----------.

// EditSeries applies bulk edits to multiple series.
func (c *Client) EditSeries(ctx context.Context, editor *SeriesEditorResource) ([]Series, error) {
	series, err := arr.PutList[Series](ctx, c.base, "/api/v3/series/editor", editor)
	if err != nil {
		return nil, fmt.Errorf("sonarr: edit series: %w", err)
	}
	return series, nil
}

// DeleteManySeries deletes multiple series at once.
func (c *Client) DeleteManySeries(ctx context.Context, editor *SeriesEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v3/series/editor", editor, nil); err != nil {
		return fmt.Errorf("sonarr: delete many series: %w", err)
	}
	return nil
}

// ImportSeries imports one or more series in bulk.
func (c *Client) ImportSeries(ctx context.Context, series []Series) ([]Series, error) {
	out, err := arr.PostList[Series](ctx, c.base, "/api/v3/series/import", series)
	if err != nil {
		return nil, fmt.Errorf("sonarr: import series: %w", err)
	}
	return out, nil
}

// ---------- Wanted ----------.

// GetSeriesFolder returns folder information for a series.
func (c *Client) GetSeriesFolder(ctx context.Context, seriesID int) error {
	if err := c.base.Get(ctx, fmt.Sprintf("/api/v3/series/%d/folder", seriesID), nil); err != nil {
		return fmt.Errorf("sonarr: get series folder: %w", err)
	}
	return nil
}

// ---------- Calendar By ID ----------.
