package lidarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// SendCommand triggers a named command (e.g. "RefreshArtist", "AlbumSearch").
func (c *Client) SendCommand(ctx context.Context, cmd arr.CommandRequest) (*arr.CommandResponse, error) {
	resp, err := arr.PostOne[arr.CommandResponse](ctx, c.base, "/api/v1/command", cmd)
	if err != nil {
		return nil, fmt.Errorf("lidarr: send command: %w", err)
	}
	return resp, nil
}

// GetCommands returns all currently queued or running commands.
func (c *Client) GetCommands(ctx context.Context) ([]arr.CommandResponse, error) {
	items, err := arr.GetList[arr.CommandResponse](ctx, c.base, "/api/v1/command")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get commands: %w", err)
	}
	return items, nil
}

// GetCommand returns the status of a single command by its ID.
func (c *Client) GetCommand(ctx context.Context, id int) (*arr.CommandResponse, error) {
	path := fmt.Sprintf("/api/v1/command/%d", id)
	resp, err := arr.GetOne[arr.CommandResponse](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get command: %w", err)
	}
	return resp, nil
}

// DeleteCommand cancels a running command.
func (c *Client) DeleteCommand(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/command/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete command: %w", err)
	}
	return nil
}
