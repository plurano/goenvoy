package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQualityDefinitions returns all quality definitions.
func (c *api) GetQualityDefinitions(ctx context.Context) ([]arr.QualityDefinitionResource, error) {
	definitions, err := arr.GetList[arr.QualityDefinitionResource](ctx, c.base, "/api/v3/qualitydefinition")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get quality definitions: %w", err)
	}
	return definitions, nil
}

// GetQualityDefinition returns a quality definition by ID.
func (c *api) GetQualityDefinition(ctx context.Context, id int) (*arr.QualityDefinitionResource, error) {
	definition, err := arr.GetOne[arr.QualityDefinitionResource](ctx, c.base, fmt.Sprintf("/api/v3/qualitydefinition/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get quality definition: %w", err)
	}
	return definition, nil
}

// UpdateQualityDefinition updates a quality definition.
func (c *api) UpdateQualityDefinition(ctx context.Context, qd *arr.QualityDefinitionResource) (*arr.QualityDefinitionResource, error) {
	definition, err := arr.PutOne[arr.QualityDefinitionResource](ctx, c.base, fmt.Sprintf("/api/v3/qualitydefinition/%d", qd.ID), qd)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update quality definition: %w", err)
	}
	return definition, nil
}

// BulkUpdateQualityDefinitions updates multiple quality definitions.
func (c *api) BulkUpdateQualityDefinitions(ctx context.Context, defs []arr.QualityDefinitionResource) ([]arr.QualityDefinitionResource, error) {
	definitions, err := arr.PutList[arr.QualityDefinitionResource](ctx, c.base, "/api/v3/qualitydefinition/update", defs)
	if err != nil {
		return nil, fmt.Errorf("whisparr: bulk update quality definitions: %w", err)
	}
	return definitions, nil
}

// GetQualityDefinitionLimits returns the quality definition limits.
func (c *api) GetQualityDefinitionLimits(ctx context.Context) (*QualityDefinitionLimitsResource, error) {
	limits, err := arr.GetOne[QualityDefinitionLimitsResource](ctx, c.base, "/api/v3/qualitydefinition/limits")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get quality definition limits: %w", err)
	}
	return limits, nil
}
