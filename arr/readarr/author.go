package readarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAllAuthors returns every author configured in Readarr.
func (c *Client) GetAllAuthors(ctx context.Context) ([]Author, error) {
	authors, err := arr.GetList[Author](ctx, c.base, "/api/v1/author")
	if err != nil {
		return nil, fmt.Errorf("readarr: get all authors: %w", err)
	}
	return authors, nil
}

// GetAuthor returns a single author by its database ID.
func (c *Client) GetAuthor(ctx context.Context, id int) (*Author, error) {
	path := fmt.Sprintf("/api/v1/author/%d", id)
	author, err := arr.GetOne[Author](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get author: %w", err)
	}
	return author, nil
}

// AddAuthor adds a new author to Readarr.
func (c *Client) AddAuthor(ctx context.Context, author *Author) (*Author, error) {
	created, err := arr.PostOne[Author](ctx, c.base, "/api/v1/author", author)
	if err != nil {
		return nil, fmt.Errorf("readarr: add author: %w", err)
	}
	return created, nil
}

// UpdateAuthor updates an existing author. Set moveFiles to true to relocate
// files when the author path changes.
func (c *Client) UpdateAuthor(ctx context.Context, author *Author, moveFiles bool) (*Author, error) {
	path := fmt.Sprintf("/api/v1/author/%d?moveFiles=%t", author.ID, moveFiles)
	updated, err := arr.PutOne[Author](ctx, c.base, path, author)
	if err != nil {
		return nil, fmt.Errorf("readarr: update author: %w", err)
	}
	return updated, nil
}

// DeleteAuthor removes an author. Set deleteFiles to true to also delete
// downloaded files from disk.
func (c *Client) DeleteAuthor(ctx context.Context, id int, deleteFiles, addImportListExclusion bool) error {
	path := fmt.Sprintf("/api/v1/author/%d?deleteFiles=%t&addImportListExclusion=%t", id, deleteFiles, addImportListExclusion)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("readarr: delete author: %w", err)
	}
	return nil
}

// LookupAuthor searches for an author by name.
func (c *Client) LookupAuthor(ctx context.Context, term string) ([]Author, error) {
	path := "/api/v1/author/lookup?term=" + url.QueryEscape(term)
	authors, err := arr.GetList[Author](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: lookup author: %w", err)
	}
	return authors, nil
}

// EditAuthors performs a batch update on multiple authors.
func (c *Client) EditAuthors(ctx context.Context, editor *AuthorEditorResource) error {
	if err := c.base.Put(ctx, "/api/v1/author/editor", editor, nil); err != nil {
		return fmt.Errorf("readarr: edit authors: %w", err)
	}
	return nil
}

// DeleteAuthors performs a batch delete of multiple authors.
func (c *Client) DeleteAuthors(ctx context.Context, editor *AuthorEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v1/author/editor", editor, nil); err != nil {
		return fmt.Errorf("readarr: delete authors: %w", err)
	}
	return nil
}
