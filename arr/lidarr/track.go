package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetTracks returns tracks for the given artist and album.
func (c *Client) GetTracks(ctx context.Context, artistID, albumID int) ([]Track, error) {
	path := fmt.Sprintf("/api/v1/track?artistId=%d&albumId=%d", artistID, albumID)
	tracks, err := arr.GetList[Track](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get tracks: %w", err)
	}
	return tracks, nil
}

// GetTrack returns a single track by its database ID.
func (c *Client) GetTrack(ctx context.Context, id int) (*Track, error) {
	path := fmt.Sprintf("/api/v1/track/%d", id)
	track, err := arr.GetOne[Track](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get track: %w", err)
	}
	return track, nil
}

// GetTrackFiles returns all track files for the given artist.
func (c *Client) GetTrackFiles(ctx context.Context, artistID int) ([]TrackFile, error) {
	path := fmt.Sprintf("/api/v1/trackfile?artistId=%d", artistID)
	files, err := arr.GetList[TrackFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get track files: %w", err)
	}
	return files, nil
}

// GetTrackFile returns a single track file by its database ID.
func (c *Client) GetTrackFile(ctx context.Context, id int) (*TrackFile, error) {
	path := fmt.Sprintf("/api/v1/trackfile/%d", id)
	file, err := arr.GetOne[TrackFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get track file: %w", err)
	}
	return file, nil
}

// DeleteTrackFile removes a single track file by its database ID.
func (c *Client) DeleteTrackFile(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v1/trackfile/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete track file: %w", err)
	}
	return nil
}

// DeleteTrackFiles removes multiple track files by their IDs.
func (c *Client) DeleteTrackFiles(ctx context.Context, ids []int) error {
	body := TrackFileListResource{TrackFileIDs: ids}
	if err := c.base.Delete(ctx, "/api/v1/trackfile/bulk", &body, nil); err != nil {
		return fmt.Errorf("lidarr: delete track files: %w", err)
	}
	return nil
}

// UpdateTrackFile updates a single track file.
func (c *Client) UpdateTrackFile(ctx context.Context, tf *TrackFile) (*TrackFile, error) {
	file, err := arr.PutOne[TrackFile](ctx, c.base, fmt.Sprintf("/api/v1/trackfile/%d", tf.ID), tf)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update track file: %w", err)
	}
	return file, nil
}

// EditTrackFiles performs a bulk edit of track file properties.
func (c *Client) EditTrackFiles(ctx context.Context, editor *TrackFileEditorResource) ([]TrackFile, error) {
	files, err := arr.PutList[TrackFile](ctx, c.base, "/api/v1/trackfile/editor", editor)
	if err != nil {
		return nil, fmt.Errorf("lidarr: edit track files: %w", err)
	}
	return files, nil
}

// ---------- Album Studio ----------.
