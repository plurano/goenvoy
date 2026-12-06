package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetStudios returns all studios.
func (c *ClientV3) GetStudios(ctx context.Context) ([]Studio, error) {
	studios, err := arr.GetList[Studio](ctx, c.base, "/api/v3/studio")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get studios: %w", err)
	}
	return studios, nil
}

// GetStudio returns a single studio by ID.
func (c *ClientV3) GetStudio(ctx context.Context, id int) (*Studio, error) {
	path := fmt.Sprintf("/api/v3/studio/%d", id)
	studio, err := arr.GetOne[Studio](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get studio: %w", err)
	}
	return studio, nil
}

// AddStudio adds a new studio to the instance.
func (c *ClientV3) AddStudio(ctx context.Context, studio *Studio) (*Studio, error) {
	created, err := arr.PostOne[Studio](ctx, c.base, "/api/v3/studio", studio)
	if err != nil {
		return nil, fmt.Errorf("whisparr: add studio: %w", err)
	}
	return created, nil
}

// UpdateStudio updates an existing studio.
func (c *ClientV3) UpdateStudio(ctx context.Context, studio *Studio) (*Studio, error) {
	path := fmt.Sprintf("/api/v3/studio/%d", studio.ID)
	updated, err := arr.PutOne[Studio](ctx, c.base, path, studio)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update studio: %w", err)
	}
	return updated, nil
}

// DeleteStudio removes a studio by ID.
func (c *ClientV3) DeleteStudio(ctx context.Context, id int, deleteFiles bool) error {
	path := fmt.Sprintf("/api/v3/studio/%d?deleteFiles=%t", id, deleteFiles)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete studio: %w", err)
	}
	return nil
}

// EditStudios applies bulk edits to multiple studios.
func (c *ClientV3) EditStudios(ctx context.Context, editor *StudioEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/studio/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: edit studios: %w", err)
	}
	return nil
}

// DeleteStudiosBulk deletes multiple studios according to the editor payload.
func (c *ClientV3) DeleteStudiosBulk(ctx context.Context, editor *StudioEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v3/studio/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: delete studios bulk: %w", err)
	}
	return nil
}
