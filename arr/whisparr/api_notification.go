package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetNotifications returns all configured notifications.
func (c *api) GetNotifications(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/notification")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get notifications: %w", err)
	}
	return providers, nil
}

// GetNotification returns a single notification by ID.
func (c *api) GetNotification(ctx context.Context, id int) (*arr.ProviderResource, error) {
	provider, err := arr.GetOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/notification/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get notification: %w", err)
	}
	return provider, nil
}

// CreateNotification creates a new notification.
func (c *api) CreateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PostOne[arr.ProviderResource](ctx, c.base, "/api/v3/notification", n)
	if err != nil {
		return nil, fmt.Errorf("whisparr: create notification: %w", err)
	}
	return provider, nil
}

// UpdateNotification updates an existing notification.
func (c *api) UpdateNotification(ctx context.Context, n *arr.ProviderResource) (*arr.ProviderResource, error) {
	provider, err := arr.PutOne[arr.ProviderResource](ctx, c.base, fmt.Sprintf("/api/v3/notification/%d", n.ID), n)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update notification: %w", err)
	}
	return provider, nil
}

// DeleteNotification deletes a notification by ID.
func (c *api) DeleteNotification(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/notification/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete notification: %w", err)
	}
	return nil
}

// GetNotificationSchema returns the schema for all notification types.
func (c *api) GetNotificationSchema(ctx context.Context) ([]arr.ProviderResource, error) {
	providers, err := arr.GetList[arr.ProviderResource](ctx, c.base, "/api/v3/notification/schema")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get notification schema: %w", err)
	}
	return providers, nil
}

// TestNotification tests a notification configuration.
func (c *api) TestNotification(ctx context.Context, n *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/notification/test", n, nil); err != nil {
		return fmt.Errorf("whisparr: test notification: %w", err)
	}
	return nil
}

// TestAllNotifications tests all configured notifications.
func (c *api) TestAllNotifications(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/notification/testall", nil, nil); err != nil {
		return fmt.Errorf("whisparr: test all notifications: %w", err)
	}
	return nil
}
