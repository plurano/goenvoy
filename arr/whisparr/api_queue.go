package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQueue returns the download queue (paged).
func (c *api) GetQueue(ctx context.Context, page, pageSize int) (*arr.PagingResource[arr.QueueRecord], error) {
	path := fmt.Sprintf("/api/v3/queue?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[arr.QueueRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get queue: %w", err)
	}
	return out, nil
}

// DeleteQueueItem removes an item from the download queue.
func (c *api) DeleteQueueItem(ctx context.Context, id int, removeFromClient, blocklist bool) error {
	path := fmt.Sprintf("/api/v3/queue/%d?removeFromClient=%t&blocklist=%t", id, removeFromClient, blocklist)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete queue item: %w", err)
	}
	return nil
}

// BulkDeleteQueue removes multiple items from the download queue.
func (c *api) BulkDeleteQueue(ctx context.Context, bulk *arr.QueueBulkResource) error {
	if err := c.base.Delete(ctx, "/api/v3/queue/bulk", bulk, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete queue: %w", err)
	}
	return nil
}

// GrabQueueItem sends a queue item to the download client.
func (c *api) GrabQueueItem(ctx context.Context, id int) error {
	if err := c.base.Post(ctx, fmt.Sprintf("/api/v3/queue/grab/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: grab queue item: %w", err)
	}
	return nil
}

// BulkGrabQueue grabs multiple items from the queue.
func (c *api) BulkGrabQueue(ctx context.Context, ids []int) error {
	if err := c.base.Post(ctx, "/api/v3/queue/grab/bulk", struct {
		IDs []int `json:"ids"`
	}{IDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk grab queue: %w", err)
	}
	return nil
}

// GetQueueDetails returns detailed queue information.
func (c *api) GetQueueDetails(ctx context.Context) ([]arr.QueueRecord, error) {
	records, err := arr.GetList[arr.QueueRecord](ctx, c.base, "/api/v3/queue/details")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get queue details: %w", err)
	}
	return records, nil
}

// GetQueueStatus returns the queue status summary.
func (c *api) GetQueueStatus(ctx context.Context) (*arr.QueueStatusResource, error) {
	status, err := arr.GetOne[arr.QueueStatusResource](ctx, c.base, "/api/v3/queue/status")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get queue status: %w", err)
	}
	return status, nil
}
