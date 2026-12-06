package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQualityDefinitions returns all quality definitions.
func (c *Client) GetQualityDefinitions(ctx context.Context) ([]arr.QualityDefinitionResource, error) {
	definitions, err := arr.GetList[arr.QualityDefinitionResource](ctx, c.base, "/api/v1/qualitydefinition")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get quality definitions: %w", err)
	}
	return definitions, nil
}

// GetQualityDefinition returns a single quality definition by ID.
func (c *Client) GetQualityDefinition(ctx context.Context, id int) (*arr.QualityDefinitionResource, error) {
	definition, err := arr.GetOne[arr.QualityDefinitionResource](ctx, c.base, fmt.Sprintf("/api/v1/qualitydefinition/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get quality definition: %w", err)
	}
	return definition, nil
}

// UpdateQualityDefinition updates a single quality definition.
func (c *Client) UpdateQualityDefinition(ctx context.Context, def *arr.QualityDefinitionResource) (*arr.QualityDefinitionResource, error) {
	definition, err := arr.PutOne[arr.QualityDefinitionResource](ctx, c.base, fmt.Sprintf("/api/v1/qualitydefinition/%d", def.ID), def)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update quality definition: %w", err)
	}
	return definition, nil
}

// UpdateQualityDefinitions performs a bulk update of quality definitions.
func (c *Client) UpdateQualityDefinitions(ctx context.Context, defs []arr.QualityDefinitionResource) ([]arr.QualityDefinitionResource, error) {
	definitions, err := arr.PutList[arr.QualityDefinitionResource](ctx, c.base, "/api/v1/qualitydefinition/update", defs)
	if err != nil {
		return nil, fmt.Errorf("lidarr: update quality definitions: %w", err)
	}
	return definitions, nil
}

// ---------- Metadata Profiles ----------.
