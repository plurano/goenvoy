package sonarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetTags returns all tags.
func (c *Client) GetTags(ctx context.Context) ([]arr.Tag, error) {
	tags, err := arr.GetList[arr.Tag](ctx, c.base, "/api/v3/tag")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get tags: %w", err)
	}
	return tags, nil
}

// CreateTag creates a new tag and returns it with its assigned ID.
func (c *Client) CreateTag(ctx context.Context, label string) (*arr.Tag, error) {
	tag, err := arr.PostOne[arr.Tag](ctx, c.base, "/api/v3/tag", arr.Tag{Label: label})
	if err != nil {
		return nil, fmt.Errorf("sonarr: create tag: %w", err)
	}
	return tag, nil
}

// GetTag returns a single tag by ID.
func (c *Client) GetTag(ctx context.Context, id int) (*arr.Tag, error) {
	tag, err := arr.GetOne[arr.Tag](ctx, c.base, fmt.Sprintf("/api/v3/tag/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get tag: %w", err)
	}
	return tag, nil
}

// UpdateTag updates an existing tag.
func (c *Client) UpdateTag(ctx context.Context, tag *arr.Tag) (*arr.Tag, error) {
	updated, err := arr.PutOne[arr.Tag](ctx, c.base, fmt.Sprintf("/api/v3/tag/%d", tag.ID), tag)
	if err != nil {
		return nil, fmt.Errorf("sonarr: update tag: %w", err)
	}
	return updated, nil
}

// DeleteTag removes a tag.
func (c *Client) DeleteTag(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/tag/%d", id), nil, nil); err != nil {
		return fmt.Errorf("sonarr: delete tag: %w", err)
	}
	return nil
}

// GetTagDetails returns all tags with details about which resources use them.
func (c *Client) GetTagDetails(ctx context.Context) ([]arr.TagDetail, error) {
	details, err := arr.GetList[arr.TagDetail](ctx, c.base, "/api/v3/tag/detail")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get tag details: %w", err)
	}
	return details, nil
}

// GetTagDetail returns a single tag detail by ID.
func (c *Client) GetTagDetail(ctx context.Context, id int) (*arr.TagDetail, error) {
	detail, err := arr.GetOne[arr.TagDetail](ctx, c.base, fmt.Sprintf("/api/v3/tag/detail/%d", id))
	if err != nil {
		return nil, fmt.Errorf("sonarr: get tag detail: %w", err)
	}
	return detail, nil
}

// ---------- Root Folders (full CRUD) ----------.
