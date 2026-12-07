package whisparr

import (
	"context"
	"fmt"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetCredits returns all credits for a movie/scene.
func (c *ClientV3) GetCredits(ctx context.Context, movieID int) ([]Credit, error) {
	path := fmt.Sprintf("/api/v3/credit?movieId=%d", movieID)
	credits, err := arr.GetList[Credit](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get credits: %w", err)
	}
	return credits, nil
}

// GetCredit returns a single credit by ID.
func (c *ClientV3) GetCredit(ctx context.Context, id int) (*Credit, error) {
	credit, err := arr.GetOne[Credit](ctx, c.base, fmt.Sprintf("/api/v3/credit/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get credit: %w", err)
	}
	return credit, nil
}
