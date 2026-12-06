package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQualityDefinitions returns all quality definitions with size limits.
func (c *Client) GetQualityDefinitions(ctx context.Context) ([]arr.QualityDefinitionResource, error) {
	definitions, err := arr.GetList[arr.QualityDefinitionResource](ctx, c.base, "/api/v3/qualitydefinition")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get quality definitions: %w", err)
	}
	return definitions, nil
}

// GetQualityDefinition returns a single quality definition by ID.
func (c *Client) GetQualityDefinition(ctx context.Context, id int) (*arr.QualityDefinitionResource, error) {
	definition, err := arr.GetOne[arr.QualityDefinitionResource](ctx, c.base, fmt.Sprintf("/api/v3/qualitydefinition/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get quality definition: %w", err)
	}
	return definition, nil
}

// UpdateQualityDefinition updates a quality definition.
func (c *Client) UpdateQualityDefinition(ctx context.Context, qd *arr.QualityDefinitionResource) (*arr.QualityDefinitionResource, error) {
	definition, err := arr.PutOne[arr.QualityDefinitionResource](ctx, c.base, fmt.Sprintf("/api/v3/qualitydefinition/%d", qd.ID), qd)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update quality definition: %w", err)
	}
	return definition, nil
}

// ---------- Tags (full CRUD) ----------.

// UpdateQualityDefinitions performs a bulk update of quality definitions.
func (c *Client) UpdateQualityDefinitions(ctx context.Context, defs []arr.QualityDefinitionResource) ([]arr.QualityDefinitionResource, error) {
	definitions, err := arr.PutList[arr.QualityDefinitionResource](ctx, c.base, "/api/v3/qualitydefinition/update", defs)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update quality definitions: %w", err)
	}
	return definitions, nil
}

// ---------- Quality Profile Schema ----------.

// GetQualityDefinitionLimits returns the min/max limits for quality definitions.
func (c *Client) GetQualityDefinitionLimits(ctx context.Context) (*QualityDefinitionLimitsResource, error) {
	limits, err := arr.GetOne[QualityDefinitionLimitsResource](ctx, c.base, "/api/v3/qualitydefinition/limits")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get quality definition limits: %w", err)
	}
	return limits, nil
}

// ---------- Episode File Bulk Update ----------.
