package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetDelayProfiles returns all delay profiles.
func (c *Client) GetDelayProfiles(ctx context.Context) ([]arr.DelayProfileResource, error) {
	profiles, err := arr.GetList[arr.DelayProfileResource](ctx, c.base, "/api/v3/delayprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get delay profiles: %w", err)
	}
	return profiles, nil
}

// GetDelayProfile returns a single delay profile by ID.
func (c *Client) GetDelayProfile(ctx context.Context, id int) (*arr.DelayProfileResource, error) {
	profile, err := arr.GetOne[arr.DelayProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/delayprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get delay profile: %w", err)
	}
	return profile, nil
}

// CreateDelayProfile creates a new delay profile.
func (c *Client) CreateDelayProfile(ctx context.Context, dp *arr.DelayProfileResource) (*arr.DelayProfileResource, error) {
	profile, err := arr.PostOne[arr.DelayProfileResource](ctx, c.base, "/api/v3/delayprofile", dp)
	if err != nil {
		return nil, fmt.Errorf("sonarr: create delay profile: %w", err)
	}
	return profile, nil
}

// UpdateDelayProfile updates an existing delay profile.
func (c *Client) UpdateDelayProfile(ctx context.Context, dp *arr.DelayProfileResource) (*arr.DelayProfileResource, error) {
	profile, err := arr.PutOne[arr.DelayProfileResource](ctx, c.base, fmt.Sprintf("/api/v3/delayprofile/%d", dp.ID), dp)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update delay profile: %w", err)
	}
	return profile, nil
}

// DeleteDelayProfile removes a delay profile.
func (c *Client) DeleteDelayProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/delayprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete delay profile: %w", err)
	}
	return nil
}

// ReorderDelayProfile moves a delay profile to a new position.
func (c *Client) ReorderDelayProfile(ctx context.Context, id, afterID int) ([]arr.DelayProfileResource, error) {
	path := fmt.Sprintf("/api/v3/delayprofile/reorder/%d?after=%d", id, afterID)
	profiles, err := arr.PutList[arr.DelayProfileResource](ctx, c.base, path, nil)
	if err != nil {
		return nil, fmt.Errorf("sonarr: reorder delay profile: %w", err)
	}
	return profiles, nil
}

// ---------- Notifications ----------.
