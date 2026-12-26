package fixture

import (
	"context"
	"net/http"
)

// pageClient holds fields whose names end in a pagination word and token.
type pageClient struct {
	base              string
	StatuspageToken   string
	homepageToken     string
	AsyncToken        string
	rsyncToken        string
	ASyncToken        string
	pageToken         string
	NextPageToken     string
	next_page_token   string
	nextCursorToken   string
	ContinuationToken string
	SyncToken         string
	sync_token        string
	http              *http.Client
}

// statuspage sends StatuspageToken, which holds page inside one word.
func (c *pageClient) statuspage(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.StatuspageToken, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// homepage sends homepageToken, a lower-case credential name with page inside one word.
func (c *pageClient) homepage(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.homepageToken, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// async sends AsyncToken, which holds sync inside one word.
func (c *pageClient) async(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.AsyncToken, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// rsync sends rsyncToken, a lower-case credential name with sync inside one word.
func (c *pageClient) rsync(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.rsyncToken, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// ambiguousSync sends ASyncToken, whose capital prefix leaves the word boundary in doubt.
func (c *pageClient) ambiguousSync(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.ASyncToken, http.NoBody)
	_, err := c.http.Do(req)
	return err // $ Alert
}

// page sends pageToken, which starts with the pagination word page.
func (c *pageClient) page(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.pageToken, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// nextPage sends NextPageToken, where Page follows the Next prefix.
func (c *pageClient) nextPage(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.NextPageToken, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// nextPageSnake sends next_page_token, where an underscore precedes page.
func (c *pageClient) nextPageSnake(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.next_page_token, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// nextCursor sends nextCursorToken, where Cursor follows a lower-case letter.
func (c *pageClient) nextCursor(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.nextCursorToken, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// continuation sends ContinuationToken, which starts with Continuation.
func (c *pageClient) continuation(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.ContinuationToken, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// syncWord sends SyncToken, which starts with Sync.
func (c *pageClient) syncWord(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.SyncToken, http.NoBody)
	_, err := c.http.Do(req)
	return err
}

// syncSnake sends sync_token, which starts with sync before an underscore.
func (c *pageClient) syncSnake(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"?t="+c.sync_token, http.NoBody)
	_, err := c.http.Do(req)
	return err
}
