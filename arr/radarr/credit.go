package radarr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCredits returns cast and crew credits for a movie.
func (c *Client) GetCredits(ctx context.Context, movieID int) ([]Credit, error) {
	path := fmt.Sprintf("/api/v3/credit?movieId=%d", movieID)
	credits, err := arr.GetList[Credit](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get credits: %w", err)
	}
	return credits, nil
}

// GetCreditByID returns a single credit by its ID.
func (c *Client) GetCreditByID(ctx context.Context, id int) (*Credit, error) {
	credit, err := arr.GetOne[Credit](ctx, c.base, fmt.Sprintf("/api/v3/credit/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get credit by id: %w", err)
	}
	return credit, nil
}

// ---------- Config By-ID Gets ----------.
