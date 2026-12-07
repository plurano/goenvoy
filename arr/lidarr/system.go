package lidarr

import (
	"context"
	"fmt"
	"io"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetSystemStatus returns Lidarr system information.
func (c *Client) GetSystemStatus(ctx context.Context) (*arr.StatusResponse, error) {
	resp, err := arr.GetOne[arr.StatusResponse](ctx, c.base, "/api/v1/system/status")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get system status: %w", err)
	}
	return resp, nil
}

// GetHealth returns current health check results.
func (c *Client) GetHealth(ctx context.Context) ([]arr.HealthCheck, error) {
	checks, err := arr.GetList[arr.HealthCheck](ctx, c.base, "/api/v1/health")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get health: %w", err)
	}
	return checks, nil
}

// GetDiskSpace returns disk usage information for configured paths.
func (c *Client) GetDiskSpace(ctx context.Context) ([]arr.DiskSpace, error) {
	spaces, err := arr.GetList[arr.DiskSpace](ctx, c.base, "/api/v1/diskspace")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get disk space: %w", err)
	}
	return spaces, nil
}

// GetBackups returns all available backup files.
func (c *Client) GetBackups(ctx context.Context) ([]arr.Backup, error) {
	backups, err := arr.GetList[arr.Backup](ctx, c.base, "/api/v1/system/backup")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get backups: %w", err)
	}
	return backups, nil
}

// DeleteBackup removes a backup file by ID.
func (c *Client) DeleteBackup(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v1/system/backup/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: delete backup: %w", err)
	}
	return nil
}

// RestoreBackup triggers a restore from a backup by ID.
func (c *Client) RestoreBackup(ctx context.Context, id int) error {
	if err := c.base.Post(ctx, fmt.Sprintf("/api/v1/system/backup/restore/%d", id), nil, nil); err != nil {
		return fmt.Errorf("lidarr: restore backup: %w", err)
	}
	return nil
}

// ---------- Logs ----------.

// GetTasks returns all scheduled tasks.
func (c *Client) GetTasks(ctx context.Context) ([]arr.TaskResource, error) {
	tasks, err := arr.GetList[arr.TaskResource](ctx, c.base, "/api/v1/system/task")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get tasks: %w", err)
	}
	return tasks, nil
}

// GetTask returns a single task by ID.
func (c *Client) GetTask(ctx context.Context, id int) (*arr.TaskResource, error) {
	task, err := arr.GetOne[arr.TaskResource](ctx, c.base, fmt.Sprintf("/api/v1/system/task/%d", id))
	if err != nil {
		return nil, fmt.Errorf("lidarr: get task: %w", err)
	}
	return task, nil
}

// GetSystemRoutes returns all registered API routes.
func (c *Client) GetSystemRoutes(ctx context.Context) ([]arr.SystemRouteResource, error) {
	routes, err := arr.GetList[arr.SystemRouteResource](ctx, c.base, "/api/v1/system/routes")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get system routes: %w", err)
	}
	return routes, nil
}

// Shutdown sends a shutdown command to Lidarr.
func (c *Client) Shutdown(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/system/shutdown", nil, nil); err != nil {
		return fmt.Errorf("lidarr: shutdown: %w", err)
	}
	return nil
}

// Restart sends a restart command to Lidarr.
func (c *Client) Restart(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v1/system/restart", nil, nil); err != nil {
		return fmt.Errorf("lidarr: restart: %w", err)
	}
	return nil
}

// Ping checks connectivity to the Lidarr instance.
func (c *Client) Ping(ctx context.Context) error {
	if err := c.base.Get(ctx, "/ping", nil); err != nil {
		return fmt.Errorf("lidarr: ping: %w", err)
	}
	return nil
}

// ---------- File System ----------.

// BrowseFileSystem returns directory and file listings for a given path.
func (c *Client) BrowseFileSystem(ctx context.Context, path string, includeFiles bool) (*FileSystemResource, error) {
	endpoint := fmt.Sprintf("/api/v1/filesystem?path=%s&includeFiles=%t", url.QueryEscape(path), includeFiles)
	fs, err := arr.GetOne[FileSystemResource](ctx, c.base, endpoint)
	if err != nil {
		return nil, fmt.Errorf("lidarr: browse file system: %w", err)
	}
	return fs, nil
}

// GetFileSystemType returns the filesystem type for a path.
func (c *Client) GetFileSystemType(ctx context.Context, path string) (string, error) {
	val, err := arr.GetValue[string](ctx, c.base, "/api/v1/filesystem/type?path="+url.QueryEscape(path))
	if err != nil {
		return val, fmt.Errorf("lidarr: get file system type: %w", err)
	}
	return val, nil
}

// GetFileSystemMediaFiles returns media files at the given path.
func (c *Client) GetFileSystemMediaFiles(ctx context.Context, path string) ([]string, error) {
	endpoint := "/api/v1/filesystem/mediafiles?path=" + url.QueryEscape(path)
	items, err := arr.GetList[string](ctx, c.base, endpoint)
	if err != nil {
		return nil, fmt.Errorf("lidarr: get file system media files: %w", err)
	}
	return items, nil
}

// ---------- Track File Update ----------.

// GetSystemRoutesDuplicate returns duplicate API routes.
func (c *Client) GetSystemRoutesDuplicate(ctx context.Context) ([]arr.SystemRouteResource, error) {
	routes, err := arr.GetList[arr.SystemRouteResource](ctx, c.base, "/api/v1/system/routes/duplicate")
	if err != nil {
		return nil, fmt.Errorf("lidarr: get system routes duplicate: %w", err)
	}
	return routes, nil
}

// ---------- Log File Content ----------.

// HeadPing performs a lightweight HEAD request to /ping.
func (c *Client) HeadPing(ctx context.Context) error {
	if err := c.base.Head(ctx, "/ping"); err != nil {
		return fmt.Errorf("lidarr: head ping: %w", err)
	}
	return nil
}

// ---------- Backup Upload ----------.

// UploadBackup uploads a backup file via multipart form POST.
func (c *Client) UploadBackup(ctx context.Context, fileName string, data io.Reader) error {
	if err := c.base.Upload(ctx, "/api/v1/system/backup/upload", "file", fileName, data); err != nil {
		return fmt.Errorf("lidarr: upload backup: %w", err)
	}
	return nil
}
