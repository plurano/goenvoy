package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetIndexerFlags returns all available indexer flags.
func (c *ClientV3) GetIndexerFlags(ctx context.Context) ([]arr.IndexerFlagResource, error) {
	flags, err := arr.GetList[arr.IndexerFlagResource](ctx, c.base, "/api/v3/indexerflag")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get indexer flags: %w", err)
	}
	return flags, nil
}
