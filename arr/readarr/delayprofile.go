package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDelayProfiles returns all delay profiles.
func (c *Client) GetDelayProfiles(ctx context.Context) ([]arr.DelayProfileResource, error) {
	profiles, err := arr.GetList[arr.DelayProfileResource](ctx, c.base, "/api/v1/delayprofile")
	if err != nil {
		return nil, fmt.Errorf("readarr: get delay profiles: %w", err)
	}
	return profiles, nil
}

// GetDelayProfile returns a single delay profile by its ID.
func (c *Client) GetDelayProfile(ctx context.Context, id int) (*arr.DelayProfileResource, error) {
	profile, err := arr.GetOne[arr.DelayProfileResource](ctx, c.base, fmt.Sprintf("/api/v1/delayprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get delay profile: %w", err)
	}
	return profile, nil
}

// CreateDelayProfile creates a new delay profile.
func (c *Client) CreateDelayProfile(ctx context.Context, profile *arr.DelayProfileResource) (*arr.DelayProfileResource, error) {
	created, err := arr.PostOne[arr.DelayProfileResource](ctx, c.base, "/api/v1/delayprofile", profile)
	if err != nil {
		return nil, fmt.Errorf("readarr: create delay profile: %w", err)
	}
	return created, nil
}

// UpdateDelayProfile updates an existing delay profile.
func (c *Client) UpdateDelayProfile(ctx context.Context, profile *arr.DelayProfileResource) (*arr.DelayProfileResource, error) {
	updated, err := arr.PutOne[arr.DelayProfileResource](ctx, c.base, fmt.Sprintf("/api/v1/delayprofile/%d", profile.ID), profile)
	if err != nil {
		return nil, fmt.Errorf("readarr: update delay profile: %w", err)
	}
	return updated, nil
}

// DeleteDelayProfile deletes a delay profile by ID.
func (c *Client) DeleteDelayProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/delayprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete delay profile: %w", err)
	}
	return nil
}

// ReorderDelayProfile changes the order of a delay profile.
func (c *Client) ReorderDelayProfile(ctx context.Context, id, afterID int) ([]arr.DelayProfileResource, error) {
	path := fmt.Sprintf("/api/v1/delayprofile/reorder/%d?after=%d", id, afterID)
	profiles, err := arr.PutList[arr.DelayProfileResource](ctx, c.base, path, nil)
	if err != nil {
		return nil, fmt.Errorf("readarr: reorder delay profile: %w", err)
	}
	return profiles, nil
}

// ---------- Release Profiles ----------.
