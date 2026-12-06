package readarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetBooks returns books for the given author.
func (c *Client) GetBooks(ctx context.Context, authorID int) ([]Book, error) {
	path := fmt.Sprintf("/api/v1/book?authorId=%d", authorID)
	books, err := arr.GetList[Book](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get books: %w", err)
	}
	return books, nil
}

// GetBook returns a single book by its database ID.
func (c *Client) GetBook(ctx context.Context, id int) (*Book, error) {
	path := fmt.Sprintf("/api/v1/book/%d", id)
	book, err := arr.GetOne[Book](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get book: %w", err)
	}
	return book, nil
}

// AddBook adds a new book to Readarr.
func (c *Client) AddBook(ctx context.Context, book *Book) (*Book, error) {
	created, err := arr.PostOne[Book](ctx, c.base, "/api/v1/book", book)
	if err != nil {
		return nil, fmt.Errorf("readarr: add book: %w", err)
	}
	return created, nil
}

// UpdateBook updates an existing book.
func (c *Client) UpdateBook(ctx context.Context, book *Book) (*Book, error) {
	path := fmt.Sprintf("/api/v1/book/%d", book.ID)
	updated, err := arr.PutOne[Book](ctx, c.base, path, book)
	if err != nil {
		return nil, fmt.Errorf("readarr: update book: %w", err)
	}
	return updated, nil
}

// DeleteBook removes a book.
func (c *Client) DeleteBook(ctx context.Context, id int, deleteFiles, addImportListExclusion bool) error {
	path := fmt.Sprintf("/api/v1/book/%d?deleteFiles=%t&addImportListExclusion=%t", id, deleteFiles, addImportListExclusion)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("readarr: delete book: %w", err)
	}
	return nil
}

// LookupBook searches for a book by term.
func (c *Client) LookupBook(ctx context.Context, term string) ([]Book, error) {
	path := "/api/v1/book/lookup?term=" + url.QueryEscape(term)
	books, err := arr.GetList[Book](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: lookup book: %w", err)
	}
	return books, nil
}

// MonitorBooks sets the monitored status for a list of books.
func (c *Client) MonitorBooks(ctx context.Context, req *BooksMonitoredResource) error {
	if err := c.base.Put(ctx, "/api/v1/book/monitor", req, nil); err != nil {
		return fmt.Errorf("readarr: monitor books: %w", err)
	}
	return nil
}

// EditBooks performs a batch update on multiple books.
func (c *Client) EditBooks(ctx context.Context, editor *BookEditorResource) error {
	if err := c.base.Put(ctx, "/api/v1/book/editor", editor, nil); err != nil {
		return fmt.Errorf("readarr: edit books: %w", err)
	}
	return nil
}

// DeleteBooks performs a batch delete of multiple books.
func (c *Client) DeleteBooks(ctx context.Context, editor *BookEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v1/book/editor", editor, nil); err != nil {
		return fmt.Errorf("readarr: delete books: %w", err)
	}
	return nil
}

// Bookshelf performs batch monitoring changes on authors and books.
func (c *Client) Bookshelf(ctx context.Context, shelf *BookshelfResource) error {
	if err := c.base.Post(ctx, "/api/v1/bookshelf", shelf, nil); err != nil {
		return fmt.Errorf("readarr: bookshelf: %w", err)
	}
	return nil
}

// GetBookOverview returns an overview for a specific book.
func (c *Client) GetBookOverview(ctx context.Context, id int) (*Book, error) {
	book, err := arr.GetOne[Book](ctx, c.base, fmt.Sprintf("/api/v1/book/%d/overview", id))
	if err != nil {
		return nil, fmt.Errorf("readarr: get book overview: %w", err)
	}
	return book, nil
}
