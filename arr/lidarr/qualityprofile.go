package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQualityProfiles returns all configured quality profiles.
func (c *Client) GetQualityProfiles(ctx context.Context) ([]arr.QualityProfile, error) {
	profiles, err := arr.GetList[arr.QualityProfile](ctx, c.base, "/api/v1/qualityprofile")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get quality profiles: %w", err)
	}
	return profiles, nil
}

// GetQualityProfile returns a single quality profile by ID.
func (c *Client) GetQualityProfile(ctx context.Context, id int) (*arr.QualityProfile, error) {
	profile, err := arr.GetOne[arr.QualityProfile](ctx, c.base, fmt.Sprintf("/api/v1/qualityprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get quality profile: %w", err)
	}
	return profile, nil
}

// CreateQualityProfile creates a new quality profile.
func (c *Client) CreateQualityProfile(ctx context.Context, p *arr.QualityProfile) (*arr.QualityProfile, error) {
	profile, err := arr.PostOne[arr.QualityProfile](ctx, c.base, "/api/v1/qualityprofile", p)
	if err != nil {
		return nil, fmt.Errorf("lidarr: create quality profile: %w", err)
	}
	return profile, nil
}

// UpdateQualityProfile updates an existing quality profile.
func (c *Client) UpdateQualityProfile(ctx context.Context, p *arr.QualityProfile) (*arr.QualityProfile, error) {
	profile, err := arr.PutOne[arr.QualityProfile](ctx, c.base, fmt.Sprintf("/api/v1/qualityprofile/%d", p.ID), p)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update quality profile: %w", err)
	}
	return profile, nil
}

// DeleteQualityProfile deletes a quality profile by ID.
func (c *Client) DeleteQualityProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/qualityprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete quality profile: %w", err)
	}
	return nil
}

// GetQualityProfileSchema returns the quality profile schema.
func (c *Client) GetQualityProfileSchema(ctx context.Context) (*arr.QualityProfile, error) {
	profile, err := arr.GetOne[arr.QualityProfile](ctx, c.base, "/api/v1/qualityprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get quality profile schema: %w", err)
	}
	return profile, nil
}

// ---------- Quality Definitions ----------.
