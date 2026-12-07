package readarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// Client is a Readarr API client.
type Client struct {
	base *arr.BaseClient
}

// New creates a Readarr [Client] for the instance at baseURL.
func New(baseURL, apiKey string, opts ...arr.Option) (*Client, error) {
	c, err := arr.NewServiceClient(baseURL, apiKey, func(b *arr.BaseClient) *Client { return &Client{base: b} }, opts...)
	if err != nil {
		return nil, fmt.Errorf("readarr: new client: %w", err)
	}
	return c, nil
}

// Search searches for authors and books by term.
func (c *Client) Search(ctx context.Context, term string) ([]Author, error) {
	path := "/api/v1/search?term=" + url.QueryEscape(term)
	authors, err := arr.GetList[Author](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: search: %w", err)
	}
	return authors, nil
}

// ReprocessManualImport reprocesses manual imports.
func (c *Client) ReprocessManualImport(ctx context.Context, items []arr.ManualImportReprocessResource) ([]arr.ManualImportResource, error) {
	imports, err := arr.PostList[arr.ManualImportResource](ctx, c.base, "/api/v1/manualimport", items)
	if err != nil {
		return nil, fmt.Errorf("readarr: reprocess manual import: %w", err)
	}
	return imports, nil
}
