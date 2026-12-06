package whisparr

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetQueueDetailsByMovieID returns detailed queue info for specific movie IDs.
func (c *ClientV3) GetQueueDetailsByMovieID(ctx context.Context, movieIDs []int) ([]arr.QueueRecord, error) {
	vals := make(url.Values)
	for _, id := range movieIDs {
		vals.Add("movieIds", strconv.Itoa(id))
	}
	path := "/api/v3/queue/details?" + vals.Encode()
	records, err := arr.GetList[arr.QueueRecord](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get queue details by movie id: %w", err)
	}
	return records, nil
}

// GetQueueWithOptions returns the download queue using advanced filtering and inclusion options for Whisparr v3.
func (c *ClientV3) GetQueueWithOptions(ctx context.Context, opts QueueOptions) (*arr.PagingResource[QueueRecord], error) {
	// opts.IncludeParent is ignored because Whisparr v3 (Radarr-based) has no parent entity in queue.
	page, err := arr.GetQueuePage[QueueRecord](ctx, c.base, "/api/v3/queue", opts.Page, opts.PageSize, map[string]bool{
		"includeUnknownMovieItems": opts.IncludeUnknown,
		"includeMovie":             opts.IncludeItem,
	})
	if err != nil {
		return nil, fmt.Errorf("whisparr: get queue with options: %w", err)
	}
	return page, nil
}

// DeleteQueueItemWithOptions removes an item from the download queue with extended options for Whisparr v3.
func (c *ClientV3) DeleteQueueItemWithOptions(ctx context.Context, id int, opts QueueDeleteOptions) error {
	path := fmt.Sprintf("/api/v3/queue/%d?removeFromClient=%t&blocklist=%t&skipRedownload=%t&changeCategory=%t",
		id, opts.RemoveFromClient, opts.Blocklist, opts.SkipRedownload, opts.ChangeCategory)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete queue item with options: %w", err)
	}
	return nil
}
