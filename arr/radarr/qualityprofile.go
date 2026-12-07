package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQualityProfiles returns all configured quality profiles.
func (c *Client) GetQualityProfiles(ctx context.Context) ([]arr.QualityProfile, error) {
	profiles, err := arr.GetList[arr.QualityProfile](ctx, c.base, "/api/v3/qualityprofile")
	if err != nil {
		return nil, fmt.Errorf("radarr: get quality profiles: %w", err)
	}
	return profiles, nil
}

// GetQualityProfile returns a single quality profile by ID.
func (c *Client) GetQualityProfile(ctx context.Context, id int) (*arr.QualityProfile, error) {
	profile, err := arr.GetOne[arr.QualityProfile](ctx, c.base, fmt.Sprintf("/api/v3/qualityprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get quality profile: %w", err)
	}
	return profile, nil
}

// CreateQualityProfile creates a new quality profile.
func (c *Client) CreateQualityProfile(ctx context.Context, qp *arr.QualityProfile) (*arr.QualityProfile, error) {
	profile, err := arr.PostOne[arr.QualityProfile](ctx, c.base, "/api/v3/qualityprofile", qp)
	if err != nil {
		return nil, fmt.Errorf("radarr: create quality profile: %w", err)
	}
	return profile, nil
}

// UpdateQualityProfile updates an existing quality profile.
func (c *Client) UpdateQualityProfile(ctx context.Context, qp *arr.QualityProfile) (*arr.QualityProfile, error) {
	profile, err := arr.PutOne[arr.QualityProfile](ctx, c.base, fmt.Sprintf("/api/v3/qualityprofile/%d", qp.ID), qp)
	if err != nil {
		return nil, fmt.Errorf("radarr: update quality profile: %w", err)
	}
	return profile, nil
}

// DeleteQualityProfile removes a quality profile.
func (c *Client) DeleteQualityProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/qualityprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("radarr: delete quality profile: %w", err)
	}
	return nil
}

// ---------- Quality Definitions ----------.

// GetQualityProfileSchema returns the schema for quality profiles.
func (c *Client) GetQualityProfileSchema(ctx context.Context) (*arr.QualityProfile, error) {
	profile, err := arr.GetOne[arr.QualityProfile](ctx, c.base, "/api/v3/qualityprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("radarr: get quality profile schema: %w", err)
	}
	return profile, nil
}

// ---------- Root Folder ----------.
