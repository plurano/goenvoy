package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetEpisodes returns all episodes for the given series.
func (c *Client) GetEpisodes(ctx context.Context, seriesID int) ([]Episode, error) {
	path := fmt.Sprintf("/api/v3/episode?seriesId=%d", seriesID)
	episodes, err := arr.GetList[Episode](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get episodes: %w", err)
	}
	return episodes, nil
}

// GetEpisode returns a single episode by its database ID.
func (c *Client) GetEpisode(ctx context.Context, id int) (*Episode, error) {
	path := fmt.Sprintf("/api/v3/episode/%d", id)
	episode, err := arr.GetOne[Episode](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get episode: %w", err)
	}
	return episode, nil
}

// UpdateEpisode updates the metadata for an episode (typically the monitored flag).
func (c *Client) UpdateEpisode(ctx context.Context, episode *Episode) (*Episode, error) {
	path := fmt.Sprintf("/api/v3/episode/%d", episode.ID)
	updated, err := arr.PutOne[Episode](ctx, c.base, path, episode)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update episode: %w", err)
	}
	return updated, nil
}

// MonitorEpisodes sets the monitored flag for a batch of episode IDs.
func (c *Client) MonitorEpisodes(ctx context.Context, episodeIDs []int, monitored bool) error {
	body := EpisodesMonitoredResource{EpisodeIDs: episodeIDs, Monitored: monitored}
	if err := c.base.Put(ctx, "/api/v3/episode/monitor", body, nil); err != nil {
		return fmt.Errorf("sonarr: monitor episodes: %w", err)
	}
	return nil
}

// GetEpisodeFiles returns all episode files for the given series.
func (c *Client) GetEpisodeFiles(ctx context.Context, seriesID int) ([]EpisodeFile, error) {
	path := fmt.Sprintf("/api/v3/episodefile?seriesId=%d", seriesID)
	files, err := arr.GetList[EpisodeFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get episode files: %w", err)
	}
	return files, nil
}

// GetEpisodeFile returns a single episode file by its database ID.
func (c *Client) GetEpisodeFile(ctx context.Context, id int) (*EpisodeFile, error) {
	path := fmt.Sprintf("/api/v3/episodefile/%d", id)
	file, err := arr.GetOne[EpisodeFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get episode file: %w", err)
	}
	return file, nil
}

// DeleteEpisodeFile removes a single episode file by its database ID.
func (c *Client) DeleteEpisodeFile(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v3/episodefile/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete episode file: %w", err)
	}
	return nil
}

// DeleteEpisodeFiles removes multiple episode files by their IDs.
func (c *Client) DeleteEpisodeFiles(ctx context.Context, ids []int) error {
	body := EpisodeFileListResource{EpisodeFileIDs: ids}
	if err := c.base.Delete(ctx, "/api/v3/episodefile/bulk", &body, nil); err != nil {
		return fmt.Errorf("sonarr: delete episode files: %w", err)
	}
	return nil
}

// UpdateEpisodeFile updates an individual episode file's metadata
// (quality, language, etc.).
func (c *Client) UpdateEpisodeFile(ctx context.Context, ef *EpisodeFile) (*EpisodeFile, error) {
	path := fmt.Sprintf("/api/v3/episodefile/%d", ef.ID)
	file, err := arr.PutOne[EpisodeFile](ctx, c.base, path, ef)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update episode file: %w", err)
	}
	return file, nil
}

// EditEpisodeFiles performs a bulk update of episode file metadata
// (quality, language, release group).
func (c *Client) EditEpisodeFiles(ctx context.Context, editor *EpisodeFileEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/episodefile/editor", editor, nil); err != nil {
		return fmt.Errorf("sonarr: edit episode files: %w", err)
	}
	return nil
}

// ---------- Custom Format Bulk ----------.

// UpdateEpisodeFilesBulk performs a bulk update of episode file properties.
func (c *Client) UpdateEpisodeFilesBulk(ctx context.Context, editor *EpisodeFileEditorResource) ([]EpisodeFile, error) {
	files, err := arr.PutList[EpisodeFile](ctx, c.base, "/api/v3/episodefile/bulk", editor)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update episode files bulk: %w", err)
	}
	return files, nil
}

// ---------- Update Log File Content ----------.
