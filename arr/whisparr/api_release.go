package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GrabRelease sends a release to the download client.
func (c *api) GrabRelease(ctx context.Context, release *arr.ReleaseResource) (*arr.ReleaseResource, error) {
	out, err := arr.PostOne[arr.ReleaseResource](ctx, c.base, "/api/v3/release", release)
	if err != nil {
		return nil, fmt.Errorf("whisparr: grab release: %w", err)
	}
	return out, nil
}

// PushRelease pushes a release for processing.
func (c *api) PushRelease(ctx context.Context, push *arr.ReleasePushResource) ([]arr.ReleaseResource, error) {
	releases, err := arr.PostList[arr.ReleaseResource](ctx, c.base, "/api/v3/release/push", push)
	if err != nil {
		return nil, fmt.Errorf("whisparr: push release: %w", err)
	}
	return releases, nil
}
