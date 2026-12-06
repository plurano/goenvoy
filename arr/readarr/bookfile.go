package readarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetBookFiles returns all book files for the given author.
func (c *Client) GetBookFiles(ctx context.Context, authorID int) ([]BookFile, error) {
	path := fmt.Sprintf("/api/v1/bookfile?authorId=%d", authorID)
	files, err := arr.GetList[BookFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get book files: %w", err)
	}
	return files, nil
}

// GetBookFile returns a single book file by its database ID.
func (c *Client) GetBookFile(ctx context.Context, id int) (*BookFile, error) {
	path := fmt.Sprintf("/api/v1/bookfile/%d", id)
	file, err := arr.GetOne[BookFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get book file: %w", err)
	}
	return file, nil
}

// DeleteBookFile removes a single book file by its database ID.
func (c *Client) DeleteBookFile(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v1/bookfile/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("readarr: delete book file: %w", err)
	}
	return nil
}

// DeleteBookFiles removes multiple book files by their IDs.
func (c *Client) DeleteBookFiles(ctx context.Context, ids []int) error {
	body := BookFileListResource{BookFileIDs: ids}
	if err := c.base.Delete(ctx, "/api/v1/bookfile/bulk", &body, nil); err != nil {
		return fmt.Errorf("readarr: delete book files: %w", err)
	}
	return nil
}

// UpdateBookFile updates a single book file.
func (c *Client) UpdateBookFile(ctx context.Context, file *BookFile) (*BookFile, error) {
	updated, err := arr.PutOne[BookFile](ctx, c.base, fmt.Sprintf("/api/v1/bookfile/%d", file.ID), file)
	if err != nil {
		return nil, fmt.Errorf("readarr: update book file: %w", err)
	}
	return updated, nil
}

// EditBookFilesBulk updates multiple book files at once.
func (c *Client) EditBookFilesBulk(ctx context.Context, editor *BookFileListResource) ([]BookFile, error) {
	files, err := arr.PutList[BookFile](ctx, c.base, "/api/v1/bookfile/editor", editor)
	if err != nil {
		return nil, fmt.Errorf("readarr: edit book files bulk: %w", err)
	}
	return files, nil
}

// ---------- Bookshelf ----------.
