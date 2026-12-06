package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetPerformers returns all performers.
func (c *ClientV3) GetPerformers(ctx context.Context) ([]Performer, error) {
	performers, err := arr.GetList[Performer](ctx, c.base, "/api/v3/performer")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get performers: %w", err)
	}
	return performers, nil
}

// GetPerformer returns a single performer by ID.
func (c *ClientV3) GetPerformer(ctx context.Context, id int) (*Performer, error) {
	path := fmt.Sprintf("/api/v3/performer/%d", id)
	performer, err := arr.GetOne[Performer](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get performer: %w", err)
	}
	return performer, nil
}

// AddPerformer adds a new performer to the instance.
func (c *ClientV3) AddPerformer(ctx context.Context, performer *Performer) (*Performer, error) {
	created, err := arr.PostOne[Performer](ctx, c.base, "/api/v3/performer", performer)
	if err != nil {
		return nil, fmt.Errorf("whisparr: add performer: %w", err)
	}
	return created, nil
}

// UpdatePerformer updates an existing performer.
func (c *ClientV3) UpdatePerformer(ctx context.Context, performer *Performer) (*Performer, error) {
	path := fmt.Sprintf("/api/v3/performer/%d", performer.ID)
	updated, err := arr.PutOne[Performer](ctx, c.base, path, performer)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update performer: %w", err)
	}
	return updated, nil
}

// DeletePerformer removes a performer by ID.
func (c *ClientV3) DeletePerformer(ctx context.Context, id int, deleteFiles bool) error {
	path := fmt.Sprintf("/api/v3/performer/%d?deleteFiles=%t", id, deleteFiles)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete performer: %w", err)
	}
	return nil
}

// EditPerformers applies bulk edits to multiple performers.
func (c *ClientV3) EditPerformers(ctx context.Context, editor *PerformerEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/performer/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: edit performers: %w", err)
	}
	return nil
}

// DeletePerformersBulk deletes multiple performers according to the editor payload.
func (c *ClientV3) DeletePerformersBulk(ctx context.Context, editor *PerformerEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v3/performer/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: delete performers bulk: %w", err)
	}
	return nil
}
