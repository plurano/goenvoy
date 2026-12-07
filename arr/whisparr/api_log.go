package whisparr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetLogs returns log entries (paged).
func (c *api) GetLogs(ctx context.Context, page, pageSize int) (*arr.PagingResource[arr.LogRecord], error) {
	path := fmt.Sprintf("/api/v3/log?page=%d&pageSize=%d", page, pageSize)
	out, err := arr.GetOne[arr.PagingResource[arr.LogRecord]](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get logs: %w", err)
	}
	return out, nil
}

// GetLogFiles returns available log files.
func (c *api) GetLogFiles(ctx context.Context) ([]arr.LogFileResource, error) {
	files, err := arr.GetList[arr.LogFileResource](ctx, c.base, "/api/v3/log/file")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get log files: %w", err)
	}
	return files, nil
}

// GetLogFileContent returns the content of a specific log file.
func (c *api) GetLogFileContent(ctx context.Context, filename string) (string, error) {
	text, err := c.base.GetText(ctx, "/api/v3/log/file/"+url.PathEscape(filename))
	if err != nil {
		return text, fmt.Errorf("whisparr: get log file content: %w", err)
	}
	return text, nil
}

// GetUpdateLogFiles returns available update log files.
func (c *api) GetUpdateLogFiles(ctx context.Context) ([]arr.LogFileResource, error) {
	files, err := arr.GetList[arr.LogFileResource](ctx, c.base, "/api/v3/log/file/update")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get update log files: %w", err)
	}
	return files, nil
}

// GetUpdateLogFileContent returns the content of a specific update log file.
func (c *api) GetUpdateLogFileContent(ctx context.Context, filename string) (string, error) {
	text, err := c.base.GetText(ctx, "/api/v3/log/file/update/"+url.PathEscape(filename))
	if err != nil {
		return text, fmt.Errorf("whisparr: get update log file content: %w", err)
	}
	return text, nil
}
