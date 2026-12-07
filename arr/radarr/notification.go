package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetNotifications returns all notification configurations.
func (c *Client) GetNotifications(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/notification")
	if err != nil {
		return nil, fmt.Errorf("radarr: get notifications: %w", err)
	}
	return providers, nil
}

// GetNotification returns a single notification by ID.
func (c *Client) GetNotification(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/notification/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get notification: %w", err)
	}
	return provider, nil
}

// CreateNotification creates a new notification.
func (c *Client) CreateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/notification", n)
	if err != nil {
		return nil, fmt.Errorf("radarr: create notification: %w", err)
	}
	return provider, nil
}

// UpdateNotification updates an existing notification.
func (c *Client) UpdateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/notification/%d", n.ID), n)
	if err != nil {
		return nil, fmt.Errorf("radarr: update notification: %w", err)
	}
	return provider, nil
}

// DeleteNotification removes a notification.
func (c *Client) DeleteNotification(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/notification/%d", id), nil, nil); err != nil {
		return fmt.Errorf("radarr: delete notification: %w", err)
	}
	return nil
}

// GetNotificationSchema returns available notification implementations.
func (c *Client) GetNotificationSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/notification/schema")
	if err != nil {
		return nil, fmt.Errorf("radarr: get notification schema: %w", err)
	}
	return providers, nil
}

// TestNotification sends a test for a notification configuration.
func (c *Client) TestNotification(ctx context.Context, n *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/notification/test", n, nil); err != nil {
		return fmt.Errorf("radarr: test notification: %w", err)
	}
	return nil
}

// ---------- Download Clients ----------.

// TestAllNotifications tests all configured notifications.
func (c *Client) TestAllNotifications(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/notification/testall", nil, nil); err != nil {
		return fmt.Errorf("radarr: test all notifications: %w", err)
	}
	return nil
}
