package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCollections returns all movie collections.
func (c *Client) GetCollections(ctx context.Context) ([]Collection, error) {
	collections, err := arr.GetList[Collection](ctx, c.base, "/api/v3/collection")
	if err != nil {
		return nil, fmt.Errorf("radarr: get collections: %w", err)
	}
	return collections, nil
}

// GetCollection returns a single collection by its database ID.
func (c *Client) GetCollection(ctx context.Context, id int) (*Collection, error) {
	path := fmt.Sprintf("/api/v3/collection/%d", id)
	collection, err := arr.GetOne[Collection](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get collection: %w", err)
	}
	return collection, nil
}

// UpdateCollection updates an existing collection.
func (c *Client) UpdateCollection(ctx context.Context, collection *Collection) (*Collection, error) {
	path := fmt.Sprintf("/api/v3/collection/%d", collection.ID)
	updated, err := arr.PutOne[Collection](ctx, c.base, path, collection)
	if err != nil {
		return nil, fmt.Errorf("radarr: update collection: %w", err)
	}
	return updated, nil
}

// UpdateCollections performs a bulk update on multiple collections.
func (c *Client) UpdateCollections(ctx context.Context, collections []Collection) error {
	if err := c.base.Put(ctx, "/api/v3/collection", collections, nil); err != nil {
		return fmt.Errorf("radarr: update collections: %w", err)
	}
	return nil
}

// ---------- Command ----------.
