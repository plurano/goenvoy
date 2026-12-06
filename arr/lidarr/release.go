package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetReleaseProfiles returns all release profiles.
func (c *Client) GetReleaseProfiles(ctx context.Context) ([]arr.ReleaseProfileResource, error) {
	profiles, err := arr.GetList[arr.ReleaseProfileResource](ctx, c.base, "/api/v1/releaseprofile")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get release profiles: %w", err)
	}
	return profiles, nil
}

// GetReleaseProfile returns a single release profile by ID.
func (c *Client) GetReleaseProfile(ctx context.Context, id int) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.GetOne[arr.ReleaseProfileResource](ctx, c.base, fmt.Sprintf("/api/v1/releaseprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get release profile: %w", err)
	}
	return profile, nil
}

// CreateReleaseProfile creates a new release profile.
func (c *Client) CreateReleaseProfile(ctx context.Context, rp *arr.ReleaseProfileResource) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.PostOne[arr.ReleaseProfileResource](ctx, c.base, "/api/v1/releaseprofile", rp)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create release profile: %w", err)
	}
	return profile, nil
}

// UpdateReleaseProfile updates an existing release profile.
func (c *Client) UpdateReleaseProfile(ctx context.Context, rp *arr.ReleaseProfileResource) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.PutOne[arr.ReleaseProfileResource](ctx, c.base, fmt.Sprintf("/api/v1/releaseprofile/%d", rp.ID), rp)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update release profile: %w", err)
	}
	return profile, nil
}

// DeleteReleaseProfile deletes a release profile by ID.
func (c *Client) DeleteReleaseProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/releaseprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete release profile: %w", err)
	}
	return nil
}

// ---------- Remote Path Mappings ----------.

// SearchReleases searches for releases matching the given criteria.
func (c *Client) SearchReleases(ctx context.Context, albumID int) ([]arr.ReleaseResource, error) {
	path := fmt.Sprintf("/api/v1/release?albumId=%d", albumID)
	releases, err := arr.GetList[arr.ReleaseResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: search releases: %w", err)
	}
	return releases, nil
}

// GrabRelease grabs a release for download.
func (c *Client) GrabRelease(ctx context.Context, release *arr.ReleaseResource) (*arr.ReleaseResource, error) {
	out, err := arr.PostOne[arr.ReleaseResource](ctx, c.base, "/api/v1/release", release)
	if err != nil {
		return nil, fmt.Errorf("lidarr: grab release: %w", err)
	}
	return out, nil
}

// PushRelease pushes a release to the download client.
func (c *Client) PushRelease(ctx context.Context, release *arr.ReleasePushResource) ([]arr.ReleaseResource, error) {
	releases, err := arr.PostList[arr.ReleaseResource](ctx, c.base, "/api/v1/release/push", release)
	if err != nil {
		return nil, fmt.Errorf("lidarr: push release: %w", err)
	}
	return releases, nil
}

// ---------- Rename ----------.
