package radarr

import (
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// Client is a Radarr API client.
type Client struct {
	base *arr.BaseClient
}

// New creates a Radarr [Client] for the instance at baseURL.
func New(baseURL, apiKey string, opts ...arr.Option) (*Client, error) {
	c, err := arr.NewServiceClient(baseURL, apiKey, func(b *arr.BaseClient) *Client { return &Client{base: b} }, opts...)
	if err != nil {
		return nil, fmt.Errorf("radarr: new client: %w", err)
	}
	return c, nil
}
