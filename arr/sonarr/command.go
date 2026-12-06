package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// SendCommand triggers a named command (e.g. "RefreshSeries", "EpisodeSearch").
func (c *Client) SendCommand(ctx context.Context, cmd arr.CommandRequest) (*arr.CommandResponse, error) {
	resp, err := arr.PostOne[arr.CommandResponse](ctx, c.base, "/api/v3/command", cmd)
	if err != nil {
		return nil, fmt.Errorf("sonarr: send command: %w", err)
	}
	return resp, nil
}

// GetCommands returns all currently queued or running commands.
func (c *Client) GetCommands(ctx context.Context) ([]arr.CommandResponse, error) {
	items, err := arr.GetList[arr.CommandResponse](ctx, c.base, "/api/v3/command")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get commands: %w", err)
	}
	return items, nil
}

// GetCommand returns the status of a single command by its ID.
func (c *Client) GetCommand(ctx context.Context, id int) (*arr.CommandResponse, error) {
	path := fmt.Sprintf("/api/v3/command/%d", id)
	resp, err := arr.GetOne[arr.CommandResponse](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("sonarr: get command: %w", err)
	}
	return resp, nil
}

// DeleteCommand cancels/deletes a pending command by ID.
func (c *Client) DeleteCommand(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/command/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete command: %w", err)
	}
	return nil
}

// ---------- Episode File ----------.
