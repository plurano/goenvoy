package readarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetLogs returns log entries with pagination.
func (c *Client) GetLogs(ctx context.Context, page, pageSize int) (*arr.PagingResource[arr.LogRecord], error) {
	path := fmt.Sprintf("/api/v1/log?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[arr.LogRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("readarr: get logs: %w", err)
	}
	return out, nil
}

// GetLogFiles returns a list of log files.
func (c *Client) GetLogFiles(ctx context.Context) ([]arr.LogFileResource, error) {
	files, err := arr.GetList[arr.LogFileResource](ctx, c.base, "/api/v1/log/file")
	if err != nil {
		return nil, fmt.Errorf("readarr: get log files: %w", err)
	}
	return files, nil
}

// GetLogFileContent returns the content of a specific log file by filename.
func (c *Client) GetLogFileContent(ctx context.Context, filename string) (string, error) {
	text, err := c.base.GetText(ctx, "/api/v1/log/file/"+url.PathEscape(filename))
	if err != nil {
		return text, fmt.Errorf("readarr: get log file content: %w", err)
	}
	return text, nil
}

// GetUpdateLogFiles returns a list of update log files.
func (c *Client) GetUpdateLogFiles(ctx context.Context) ([]arr.LogFileResource, error) {
	files, err := arr.GetList[arr.LogFileResource](ctx, c.base, "/api/v1/log/file/update")
	if err != nil {
		return nil, fmt.Errorf("readarr: get update log files: %w", err)
	}
	return files, nil
}

// GetUpdateLogFileContent returns the content of a specific update log file.
func (c *Client) GetUpdateLogFileContent(ctx context.Context, filename string) (string, error) {
	text, err := c.base.GetText(ctx, "/api/v1/log/file/update/"+url.PathEscape(filename))
	if err != nil {
		return text, fmt.Errorf("readarr: get update log file content: %w", err)
	}
	return text, nil
}

// ---------- System ----------.
