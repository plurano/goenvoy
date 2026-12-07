package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetReleaseProfiles returns all release profiles.
func (c *Client) GetReleaseProfiles(ctx context.Context) ([]arr.ReleaseProfileResource, error) {
	profiles, err := arr.GetList[arr.ReleaseProfileResource](ctx, c.base, "/api/v3/releaseprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get release profiles: %w", err)
	}
	return profiles, nil
}

// GetReleaseProfile returns a single release profile by ID.
func (c *Client) GetReleaseProfile(ctx context.Context, id int) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.GetOne[arr.ReleaseProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/releaseprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get release profile: %w", err)
	}
	return profile, nil
}

// CreateReleaseProfile creates a new release profile.
func (c *Client) CreateReleaseProfile(ctx context.Context, rp *arr.ReleaseProfileResource) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.PostOne[arr.ReleaseProfileResource](ctx, c.base, "/api/v3/releaseprofile", rp)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create release profile: %w", err)
	}
	return profile, nil
}

// UpdateReleaseProfile updates an existing release profile.
func (c *Client) UpdateReleaseProfile(ctx context.Context, rp *arr.ReleaseProfileResource) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.PutOne[arr.ReleaseProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/releaseprofile/%d", rp.ID), rp)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update release profile: %w", err)
	}
	return profile, nil
}

// DeleteReleaseProfile removes a release profile.
func (c *Client) DeleteReleaseProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/releaseprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete release profile: %w", err)
	}
	return nil
}

// ---------- Remote Path Mappings ----------.

// SearchReleases searches for releases matching the given episode IDs.
func (c *Client) SearchReleases(ctx context.Context, episodeID int) ([]arr.ReleaseResource, error) {
	path := fmt.Sprintf("/api/v3/release?episodeId=%d", episodeID)
	releases, err := arr.GetList[arr.ReleaseResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: search releases: %w", err)
	}
	return releases, nil
}

// PushRelease manually pushes a download for a release.
func (c *Client) PushRelease(ctx context.Context, release *arr.ReleasePushResource) error {
	if err := c.base.Post(ctx, "/api/v3/release/push", release, nil); err != nil {
		return fmt.Errorf("sonarr: push release: %w", err)
	}
	return nil
}

// GrabRelease grabs a release by its GUID.
func (c *Client) GrabRelease(ctx context.Context, guid string, indexerID int) error {
	body := map[string]any{"guid": guid, "indexerId": indexerID}
	if err := c.base.Post(ctx, "/api/v3/release", body, nil); err != nil {
		return fmt.Errorf("sonarr: grab release: %w", err)
	}
	return nil
}

// ---------- Rename ----------.
