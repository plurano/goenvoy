package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// SearchReleases searches for available releases.
func (c *Client) SearchReleases(ctx context.Context, episodeID int) ([]arr.ReleaseResource, error) {
	path := fmt.Sprintf("/api/v3/release?episodeId=%d", episodeID)
	releases, err := arr.GetList[arr.ReleaseResource](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: search releases: %w", err)
	}
	return releases, nil
}

// GetReleaseProfiles returns all release profiles.
func (c *Client) GetReleaseProfiles(ctx context.Context) ([]arr.ReleaseProfileResource, error) {
	profiles, err := arr.GetList[arr.ReleaseProfileResource](ctx, c.base, "/api/v3/releaseprofile")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get release profiles: %w", err)
	}
	return profiles, nil
}

// GetReleaseProfile returns a release profile by ID.
func (c *Client) GetReleaseProfile(ctx context.Context, id int) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.GetOne[arr.ReleaseProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/releaseprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get release profile: %w", err)
	}
	return profile, nil
}

// CreateReleaseProfile creates a new release profile.
func (c *Client) CreateReleaseProfile(ctx context.Context, rp *arr.ReleaseProfileResource) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.PostOne[arr.ReleaseProfileResource](ctx, c.base, "/api/v3/releaseprofile", rp)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create release profile: %w", err)
	}
	return profile, nil
}

// UpdateReleaseProfile updates an existing release profile.
func (c *Client) UpdateReleaseProfile(ctx context.Context, rp *arr.ReleaseProfileResource) (*arr.ReleaseProfileResource, error) {
	profile, err := arr.PutOne[arr.ReleaseProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/releaseprofile/%d", rp.ID), rp)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update release profile: %w", err)
	}
	return profile, nil
}

// DeleteReleaseProfile deletes a release profile by ID.
func (c *Client) DeleteReleaseProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/releaseprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete release profile: %w", err)
	}
	return nil
}
