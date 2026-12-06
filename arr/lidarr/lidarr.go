package lidarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// Client is a Lidarr API client.
type Client struct {
	base *arr.BaseClient
}

// New creates a Lidarr [Client] for the instance at baseURL.
func New(baseURL, apiKey string, opts ...arr.Option) (*Client, error) {
	c, err := arr.NewServiceClient(baseURL, apiKey, func(b *arr.BaseClient) *Client { return &Client{base: b} }, opts...)
	if err != nil {
		return nil, fmt.Errorf("lidarr: new client: %w", err)
	}
	return c, nil
}

// Search performs a general search and returns matching artists and albums.
func (c *Client) Search(ctx context.Context, term string) ([]SearchResult, error) {
	path := "/api/v1/search?term=" + url.QueryEscape(term)
	items, err := arr.GetList[SearchResult](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("lidarr: search: %w", err)
	}
	return items, nil
}
