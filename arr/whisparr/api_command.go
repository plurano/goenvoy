package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// SendCommand sends a command to the instance.
func (c *api) SendCommand(ctx context.Context, cmd arr.CommandRequest) (*arr.CommandResponse, error) {
	resp, err := arr.PostOne[arr.CommandResponse](ctx, c.base, "/api/v3/command", cmd)
	if err != nil {
		return nil, fmt.Errorf("whisparr: send command: %w", err)
	}
	return resp, nil
}

// GetCommands returns all current commands.
func (c *api) GetCommands(ctx context.Context) ([]arr.CommandResponse, error) {
	items, err := arr.GetList[arr.CommandResponse](ctx, c.base, "/api/v3/command")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get commands: %w", err)
	}
	return items, nil
}

// GetCommand returns a command by ID.
func (c *api) GetCommand(ctx context.Context, id int) (*arr.CommandResponse, error) {
	resp, err := arr.GetOne[arr.CommandResponse](ctx, c.base, fmt.Sprintf("/api/v3/command/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get command: %w", err)
	}
	return resp, nil
}

// DeleteCommand cancels a command by ID.
func (c *api) DeleteCommand(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/command/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete command: %w", err)
	}
	return nil
}
