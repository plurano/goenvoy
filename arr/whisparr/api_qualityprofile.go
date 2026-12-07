package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQualityProfiles returns all quality profiles.
func (c *api) GetQualityProfiles(ctx context.Context) ([]arr.QualityProfile, error) {
	profiles, err := arr.GetList[arr.QualityProfile](ctx, c.base, "/api/v3/qualityprofile")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get quality profiles: %w", err)
	}
	return profiles, nil
}

// GetQualityProfile returns a quality profile by ID.
func (c *api) GetQualityProfile(ctx context.Context, id int) (*arr.QualityProfile, error) {
	profile, err := arr.GetOne[arr.QualityProfile](ctx, c.base, fmt.Sprintf("/api/v3/qualityprofile/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get quality profile: %w", err)
	}
	return profile, nil
}

// CreateQualityProfile creates a new quality profile.
func (c *api) CreateQualityProfile(ctx context.Context, qp *arr.QualityProfile) (*arr.QualityProfile, error) {
	profile, err := arr.PostOne[arr.QualityProfile](ctx, c.base, "/api/v3/qualityprofile", qp)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create quality profile: %w", err)
	}
	return profile, nil
}

// UpdateQualityProfile updates an existing quality profile.
func (c *api) UpdateQualityProfile(ctx context.Context, qp *arr.QualityProfile) (*arr.QualityProfile, error) {
	profile, err := arr.PutOne[arr.QualityProfile](ctx, c.base, fmt.Sprintf("/api/v3/qualityprofile/%d", qp.ID), qp)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update quality profile: %w", err)
	}
	return profile, nil
}

// DeleteQualityProfile deletes a quality profile by ID.
func (c *api) DeleteQualityProfile(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/qualityprofile/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete quality profile: %w", err)
	}
	return nil
}

// GetQualityProfileSchema returns the quality profile schema.
func (c *api) GetQualityProfileSchema(ctx context.Context) (*arr.QualityProfile, error) {
	profile, err := arr.GetOne[arr.QualityProfile](ctx, c.base, "/api/v3/qualityprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get quality profile schema: %w", err)
	}
	return profile, nil
}
