package lidarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAlbums returns albums for the given artist.
func (c *Client) GetAlbums(ctx context.Context, artistID int) ([]Album, error) {
	path := fmt.Sprintf("/api/v1/album?artistId=%d", artistID)
	albums, err := arr.GetList[Album](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get albums: %w", err)
	}
	return albums, nil
}

// GetAlbum returns a single album by its database ID.
func (c *Client) GetAlbum(ctx context.Context, id int) (*Album, error) {
	path := fmt.Sprintf("/api/v1/album/%d", id)
	album, err := arr.GetOne[Album](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get album: %w", err)
	}
	return album, nil
}

// AddAlbum adds a new album to Lidarr.
func (c *Client) AddAlbum(ctx context.Context, album *Album) (*Album, error) {
	created, err := arr.PostOne[Album](ctx, c.base, "/api/v1/album", album)
	if err != nil {
		return nil, fmt.Errorf("lidarr: add album: %w", err)
	}
	return created, nil
}

// UpdateAlbum updates an existing album.
func (c *Client) UpdateAlbum(ctx context.Context, album *Album) (*Album, error) {
	path := fmt.Sprintf("/api/v1/album/%d", album.ID)
	updated, err := arr.PutOne[Album](ctx, c.base, path, album)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update album: %w", err)
	}
	return updated, nil
}

// DeleteAlbum removes an album.
func (c *Client) DeleteAlbum(ctx context.Context, id int, deleteFiles, addImportListExclusion bool) error {
	path := fmt.Sprintf("/api/v1/album/%d?deleteFiles=%t&addImportListExclusion=%t", id, deleteFiles, addImportListExclusion)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete album: %w", err)
	}
	return nil
}

// LookupAlbum searches for an album by name.
func (c *Client) LookupAlbum(ctx context.Context, term string) ([]Album, error) {
	path := "/api/v1/album/lookup?term=" + url.QueryEscape(term)
	albums, err := arr.GetList[Album](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: lookup album: %w", err)
	}
	return albums, nil
}

// MonitorAlbums sets the monitored status for a list of albums.
func (c *Client) MonitorAlbums(ctx context.Context, req *AlbumsMonitoredResource) error {
	if err := c.base.Put(ctx, "/api/v1/album/monitor", req, nil); err != nil {
		return fmt.Errorf("lidarr: monitor albums: %w", err)
	}
	return nil
}

// AlbumStudio performs batch monitoring changes on artists and albums.
func (c *Client) AlbumStudio(ctx context.Context, studio *AlbumStudioResource) error {
	if err := c.base.Post(ctx, "/api/v1/albumstudio", studio, nil); err != nil {
		return fmt.Errorf("lidarr: album studio: %w", err)
	}
	return nil
}

// ---------- Calendar By ID ----------.
