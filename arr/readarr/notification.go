package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetNotifications returns all configured notifications.
func (c *Client) GetNotifications(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/notification")
	if err != nil {
		return nil, fmt.Errorf("readarr: get notifications: %w", err)
	}
	return providers, nil
}

// GetNotification returns a single notification by its ID.
func (c *Client) GetNotification(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/notification/%d", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get notification: %w", err)
	}
	return provider, nil
}

// CreateNotification creates a new notification.
func (c *Client) CreateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v1/notification", n)
	if err != nil {
		return nil, fmt.Errorf("readarr: create notification: %w", err)
	}
	return provider, nil
}

// UpdateNotification updates an existing notification.
func (c *Client) UpdateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v1/notification/%d", n.ID), n)
	if err != nil {
		return nil, fmt.Errorf("readarr: update notification: %w", err)
	}
	return provider, nil
}

// DeleteNotification deletes a notification by ID.
func (c *Client) DeleteNotification(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/notification/%d", id), nil, nil); err != nil {
		return fmt.Errorf("readarr: delete notification: %w", err)
	}
	return nil
}

// GetNotificationSchema returns the schema for all notification types.
func (c *Client) GetNotificationSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v1/notification/schema")
	if err != nil {
		return nil, fmt.Errorf("readarr: get notification schema: %w", err)
	}
	return providers, nil
}

// TestNotification tests a notification configuration.
func (c *Client) TestNotification(ctx context.Context, n *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v1/notification/test", n, nil); err != nil {
		return fmt.Errorf("readarr: test notification: %w", err)
	}
	return nil
}

// TestAllNotifications tests all configured notifications.
func (c *Client) TestAllNotifications(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/notification/testall", nil, nil); err != nil {
		return fmt.Errorf("readarr: test all notifications: %w", err)
	}
	return nil
}
