package whisparr

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetEpisodes returns all episodes for seriesID in one GET /api/v3/episode?seriesId= request.
// Whisparr v2 rejects unfiltered GET /api/v3/episode calls with HTTP 400 unless seriesId,
// episodeIds, or episodeFileId is supplied, so full episode enumeration across S series takes S
// requests. Episode.TvdbID holds a numeric Whisparr metadata scene ID, not a Sonarr/TheTVDB ID.
func (c *Client) GetEpisodes(ctx context.Context, seriesID int) ([]Episode, error) {
	path := fmt.Sprintf("/api/v3/episode?seriesId=%d", seriesID)
	episodes, err := arr.GetList[Episode](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get episodes: %w", err)
	}
	return episodes, nil
}

// GetEpisode returns a single episode by ID.
func (c *Client) GetEpisode(ctx context.Context, id int) (*Episode, error) {
	path := fmt.Sprintf("/api/v3/episode/%d", id)
	episode, err := arr.GetOne[Episode](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get episode: %w", err)
	}
	return episode, nil
}

// EpisodeDetails is a read-only projection of an episode with optional nested data.
// It is distinct from [Episode], so [Client.UpdateEpisode] payloads are unchanged. Series and
// EpisodeFile are nil when Whisparr omits them or returns null. IDs and namespace values
// such as TvdbID are kept exactly as returned.
type EpisodeDetails struct {
	Episode
	Series      *Series      `json:"series,omitempty"`
	EpisodeFile *EpisodeFile `json:"episodeFile,omitempty"`
}

// EpisodeListOptions selects episodes for [Client.GetEpisodesWithOptions].
// SeriesID takes precedence over EpisodeIDs, as in Whisparr v2, so EpisodeIDs are not sent
// when SeriesID is set. One of them is required. Include flags are sent only when true.
type EpisodeListOptions struct {
	SeriesID           int
	EpisodeIDs         []int
	IncludeEpisodeFile bool
	IncludeSeries      bool
}

// GetEpisodeDetails returns a single episode by ID, including the nested series and
// episode file that Whisparr returns for GET /api/v3/episode/{id}.
func (c *Client) GetEpisodeDetails(ctx context.Context, id int) (*EpisodeDetails, error) {
	if err := checkEpisodeID(id); err != nil {
		return nil, err
	}
	ep, err := arr.GetOne[EpisodeDetails](ctx, c.base, fmt.Sprintf("/api/v3/episode/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get episode details %d: %w", id, err)
	}
	return ep, nil
}

// GetEpisodesWithOptions lists episodes for a series or for explicit episode IDs, optionally
// requesting nested episode files and series. It fails locally when no valid filter is given.
func (c *Client) GetEpisodesWithOptions(ctx context.Context, opts EpisodeListOptions) ([]EpisodeDetails, error) {
	q, err := episodeListQuery(opts)
	if err != nil {
		return nil, err
	}
	eps, err := arr.GetList[EpisodeDetails](ctx, c.base, "/api/v3/episode?"+q.Encode())
	if err != nil {
		return nil, fmt.Errorf("whisparr: list episodes with options: %w", err)
	}
	return eps, nil
}

// checkEpisodeID reports an error unless id is a positive episode ID.
func checkEpisodeID(id int) error {
	if id <= 0 {
		return fmt.Errorf("whisparr: episode id must be positive, got %d", id)
	}
	return nil
}

// episodeListQuery builds the validated query values for an episode list request.
func episodeListQuery(opts EpisodeListOptions) (url.Values, error) {
	q := url.Values{}
	switch {
	case opts.SeriesID < 0:
		return nil, fmt.Errorf("whisparr: series id must be positive, got %d", opts.SeriesID)
	case opts.SeriesID > 0:
		q.Set("seriesId", strconv.Itoa(opts.SeriesID))
	case len(opts.EpisodeIDs) == 0:
		return nil, errors.New("whisparr: series id or at least one episode id is required")
	default:
		for _, id := range opts.EpisodeIDs {
			if err := checkEpisodeID(id); err != nil {
				return nil, err
			}
			q.Add("episodeIds", strconv.Itoa(id))
		}
	}
	if opts.IncludeEpisodeFile {
		q.Set("includeEpisodeFile", "true")
	}
	if opts.IncludeSeries {
		q.Set("includeSeries", "true")
	}
	return q, nil
}

// GetEpisodeFiles returns all episode files for a series.
func (c *Client) GetEpisodeFiles(ctx context.Context, seriesID int) ([]EpisodeFile, error) {
	path := fmt.Sprintf("/api/v3/episodefile?seriesId=%d", seriesID)
	files, err := arr.GetList[EpisodeFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get episode files: %w", err)
	}
	return files, nil
}

// DeleteEpisodeFile deletes an episode file by ID.
func (c *Client) DeleteEpisodeFile(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v3/episodefile/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete episode file: %w", err)
	}
	return nil
}

// UpdateEpisode updates an episode's monitored status via PUT /api/v3/episode/{id}.
// Upstream EpisodeController.SetEpisodeMonitored reads only Monitored, so omitting
// Episode.TvdbID does not overwrite stored metadata.
func (c *Client) UpdateEpisode(ctx context.Context, ep *Episode) (*Episode, error) {
	episode, err := arr.PutOne[Episode](ctx, c.base, fmt.Sprintf("/api/v3/episode/%d", ep.ID), ep)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update episode: %w", err)
	}
	return episode, nil
}

// MonitorEpisodes sets the monitored status for multiple episodes.
func (c *Client) MonitorEpisodes(ctx context.Context, req *EpisodesMonitoredResource) ([]Episode, error) {
	episodes, err := arr.PutList[Episode](ctx, c.base, "/api/v3/episode/monitor", req)
	if err != nil {
		return nil, fmt.Errorf("whisparr: monitor episodes: %w", err)
	}
	return episodes, nil
}

// GetEpisodeFile returns a single episode file by ID.
func (c *Client) GetEpisodeFile(ctx context.Context, id int) (*EpisodeFile, error) {
	file, err := arr.GetOne[EpisodeFile](ctx, c.base, fmt.Sprintf("/api/v3/episodefile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get episode file: %w", err)
	}
	return file, nil
}

// UpdateEpisodeFile updates an episode file (quality, language).
func (c *Client) UpdateEpisodeFile(ctx context.Context, ef *EpisodeFile) (*EpisodeFile, error) {
	file, err := arr.PutOne[EpisodeFile](ctx, c.base, fmt.Sprintf("/api/v3/episodefile/%d", ef.ID), ef)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update episode file: %w", err)
	}
	return file, nil
}

// EditEpisodeFiles bulk edits episode files.
func (c *Client) EditEpisodeFiles(ctx context.Context, editor *EpisodeFileEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/episodefile/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: edit episode files: %w", err)
	}
	return nil
}

// BulkDeleteEpisodeFiles deletes multiple episode files.
func (c *Client) BulkDeleteEpisodeFiles(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/episodefile/bulk", struct {
		EpisodeFileIDs []int `json:"episodeFileIds"`
	}{EpisodeFileIDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete episode files: %w", err)
	}
	return nil
}

// BulkUpdateEpisodeFiles updates multiple episode files.
func (c *Client) BulkUpdateEpisodeFiles(ctx context.Context, editor *EpisodeFileEditorResource) ([]EpisodeFile, error) {
	files, err := arr.PutList[EpisodeFile](ctx, c.base, "/api/v3/episodefile/bulk", editor)
	if err != nil {
		return nil, fmt.Errorf("whisparr: bulk update episode files: %w", err)
	}
	return files, nil
}
