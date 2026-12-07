package whisparr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAllSeries returns every series configured in the instance in one GET /api/v3/series request.
// Series.TvdbID holds a numeric Whisparr metadata site ID, not a Sonarr/TheTVDB ID.
func (c *Client) GetAllSeries(ctx context.Context) ([]Series, error) {
	series, err := arr.GetList[Series](ctx, c.base, "/api/v3/series")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get all series: %w", err)
	}
	return series, nil
}

// GetSeries returns a single series by its database ID.
func (c *Client) GetSeries(ctx context.Context, id int) (*Series, error) {
	path := fmt.Sprintf("/api/v3/series/%d", id)
	series, err := arr.GetOne[Series](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get series: %w", err)
	}
	return series, nil
}

// AddSeries adds a new series.
func (c *Client) AddSeries(ctx context.Context, series *Series) (*Series, error) {
	created, err := arr.PostOne[Series](ctx, c.base, "/api/v3/series", series)
	if err != nil {
		return nil, fmt.Errorf("whisparr: add series: %w", err)
	}
	return created, nil
}

// UpdateSeries updates an existing series. Set moveFiles to true to relocate
// files when the path changes. Preserve Series.TvdbID from a prior read because
// Whisparr v2 Series.ApplyChanges copies TvdbId from the PUT payload.
func (c *Client) UpdateSeries(ctx context.Context, series *Series, moveFiles bool) (*Series, error) {
	path := fmt.Sprintf("/api/v3/series/%d?moveFiles=%t", series.ID, moveFiles)
	updated, err := arr.PutOne[Series](ctx, c.base, path, series)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update series: %w", err)
	}
	return updated, nil
}

// DeleteSeries removes a series by ID.
func (c *Client) DeleteSeries(ctx context.Context, id int, deleteFiles, addImportListExclusion bool) error {
	path := fmt.Sprintf("/api/v3/series/%d?deleteFiles=%t&addImportListExclusion=%t", id, deleteFiles, addImportListExclusion)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete series: %w", err)
	}
	return nil
}

// LookupSeries searches for a series by term.
func (c *Client) LookupSeries(ctx context.Context, term string) ([]Series, error) {
	path := "/api/v3/series/lookup?term=" + url.QueryEscape(term)
	series, err := arr.GetList[Series](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: lookup series: %w", err)
	}
	return series, nil
}

// UpdateSeasonPass updates monitoring for multiple series at once.
func (c *Client) UpdateSeasonPass(ctx context.Context, pass SeasonPassResource) error {
	if err := c.base.Post(ctx, "/api/v3/seasonpass", pass, nil); err != nil {
		return fmt.Errorf("whisparr: update season pass: %w", err)
	}
	return nil
}

// EditSeries applies bulk edits to multiple series.
func (c *Client) EditSeries(ctx context.Context, editor *SeriesEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/series/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: edit series: %w", err)
	}
	return nil
}

// ImportSeries imports one or more series.
func (c *Client) ImportSeries(ctx context.Context, series []Series) error {
	if err := c.base.Post(ctx, "/api/v3/series/import", series, nil); err != nil {
		return fmt.Errorf("whisparr: import series: %w", err)
	}
	return nil
}

// DeleteSeriesBulk deletes multiple series according to the editor payload.
func (c *Client) DeleteSeriesBulk(ctx context.Context, editor *SeriesEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v3/series/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: delete series bulk: %w", err)
	}
	return nil
}
