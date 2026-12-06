package whisparr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// DownloadClientAction triggers a named action on a download client.
func (c *api) DownloadClientAction(ctx context.Context, name string, body *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/downloadclient/action/"+url.PathEscape(name), body, nil); err != nil {
		return fmt.Errorf("whisparr: download client action: %w", err)
	}
	return nil
}

// ImportListAction triggers a named action on an import list.
func (c *api) ImportListAction(ctx context.Context, name string, body *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/importlist/action/"+url.PathEscape(name), body, nil); err != nil {
		return fmt.Errorf("whisparr: import list action: %w", err)
	}
	return nil
}

// IndexerAction triggers a named action on an indexer.
func (c *api) IndexerAction(ctx context.Context, name string, body *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/indexer/action/"+url.PathEscape(name), body, nil); err != nil {
		return fmt.Errorf("whisparr: indexer action: %w", err)
	}
	return nil
}

// MetadataAction triggers a named action on a metadata consumer.
func (c *api) MetadataAction(ctx context.Context, name string, body *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/metadata/action/"+url.PathEscape(name), body, nil); err != nil {
		return fmt.Errorf("whisparr: metadata action: %w", err)
	}
	return nil
}

// NotificationAction triggers a named action on a notification.
func (c *api) NotificationAction(ctx context.Context, name string, body *arr.ProviderResource) error {
	if err := c.base.Post(ctx, "/api/v3/notification/action/"+url.PathEscape(name), body, nil); err != nil {
		return fmt.Errorf("whisparr: notification action: %w", err)
	}
	return nil
}
