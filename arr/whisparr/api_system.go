package whisparr

import (
	"context"
	"fmt"
	"io"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetSystemStatus returns system information.
func (c *api) GetSystemStatus(ctx context.Context) (*arr.StatusResponse, error) {
	resp, err := arr.GetOne[arr.StatusResponse](ctx, c.base, "/api/v3/system/status")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get system status: %w", err)
	}
	return resp, nil
}

// GetHealth returns a list of health check results.
func (c *api) GetHealth(ctx context.Context) ([]arr.HealthCheck, error) {
	checks, err := arr.GetList[arr.HealthCheck](ctx, c.base, "/api/v3/health")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get health: %w", err)
	}
	return checks, nil
}

// GetDiskSpace returns disk space information for all root folders.
func (c *api) GetDiskSpace(ctx context.Context) ([]arr.DiskSpace, error) {
	spaces, err := arr.GetList[arr.DiskSpace](ctx, c.base, "/api/v3/diskspace")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get disk space: %w", err)
	}
	return spaces, nil
}

// GetBackups returns all available backups.
func (c *api) GetBackups(ctx context.Context) ([]arr.Backup, error) {
	backups, err := arr.GetList[arr.Backup](ctx, c.base, "/api/v3/system/backup")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get backups: %w", err)
	}
	return backups, nil
}

// DeleteBackup deletes a backup by ID.
func (c *api) DeleteBackup(ctx context.Context, id int) error {
	if err := c.base.Delete(ctx, fmt.Sprintf("/api/v3/system/backup/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete backup: %w", err)
	}
	return nil
}

// RestoreBackup restores from a backup by ID.
func (c *api) RestoreBackup(ctx context.Context, id int) error {
	if err := c.base.Post(ctx, fmt.Sprintf("/api/v3/system/backup/restore/%d", id), nil, nil); err != nil {
		return fmt.Errorf("whisparr: restore backup: %w", err)
	}
	return nil
}

// BrowseFileSystem returns a directory listing.
func (c *api) BrowseFileSystem(ctx context.Context, path string) (map[string]any, error) {
	var out map[string]any
	reqPath := "/api/v3/filesystem?path=" + url.QueryEscape(path)
	if err := c.base.Get(ctx, reqPath, &out); err != nil {
		return nil, fmt.Errorf("whisparr: browse file system: %w", err)
	}
	return out, nil
}

// GetFileSystemType returns the filesystem type for a path.
func (c *api) GetFileSystemType(ctx context.Context, path string) (string, error) {
	val, err := arr.GetValue[string](ctx, c.base, "/api/v3/filesystem/type?path="+url.QueryEscape(path))
	if err != nil {
		return val, fmt.Errorf("whisparr: get file system type: %w", err)
	}
	return val, nil
}

// GetFileSystemMediaFiles returns media files in a path.
func (c *api) GetFileSystemMediaFiles(ctx context.Context, path string) ([]map[string]any, error) {
	reqPath := "/api/v3/filesystem/mediafiles?path=" + url.QueryEscape(path)
	items, err := arr.GetList[map[string]any](ctx, c.base, reqPath)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get file system media files: %w", err)
	}
	return items, nil
}

// GetSystemRoutes returns all API routes.
func (c *api) GetSystemRoutes(ctx context.Context) ([]arr.SystemRouteResource, error) {
	routes, err := arr.GetList[arr.SystemRouteResource](ctx, c.base, "/api/v3/system/routes")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get system routes: %w", err)
	}
	return routes, nil
}

// GetSystemRoutesDuplicate returns duplicate API routes.
func (c *api) GetSystemRoutesDuplicate(ctx context.Context) ([]arr.SystemRouteResource, error) {
	routes, err := arr.GetList[arr.SystemRouteResource](ctx, c.base, "/api/v3/system/routes/duplicate")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get system routes duplicate: %w", err)
	}
	return routes, nil
}

// Shutdown sends a shutdown command.
func (c *api) Shutdown(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/system/shutdown", nil, nil); err != nil {
		return fmt.Errorf("whisparr: shutdown: %w", err)
	}
	return nil
}

// Restart sends a restart command.
func (c *api) Restart(ctx context.Context) error {
	if err := c.base.Post(ctx, "/api/v3/system/restart", nil, nil); err != nil {
		return fmt.Errorf("whisparr: restart: %w", err)
	}
	return nil
}

// GetTasks returns all scheduled tasks.
func (c *api) GetTasks(ctx context.Context) ([]arr.TaskResource, error) {
	tasks, err := arr.GetList[arr.TaskResource](ctx, c.base, "/api/v3/system/task")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get tasks: %w", err)
	}
	return tasks, nil
}

// GetTask returns a scheduled task by ID.
func (c *api) GetTask(ctx context.Context, id int) (*arr.TaskResource, error) {
	task, err := arr.GetOne[arr.TaskResource](ctx, c.base, fmt.Sprintf("/api/v3/system/task/%d", id))
	if err != nil {
		return nil, fmt.Errorf("whisparr: get task: %w", err)
	}
	return task, nil
}

// Ping checks if the Whisparr instance is reachable.
func (c *api) Ping(ctx context.Context) error {
	if err := c.base.Get(ctx, "/ping", nil); err != nil {
		return fmt.Errorf("whisparr: ping: %w", err)
	}
	return nil
}

// HeadPing performs a lightweight HEAD request to /ping.
func (c *api) HeadPing(ctx context.Context) error {
	if err := c.base.Head(ctx, "/ping"); err != nil {
		return fmt.Errorf("whisparr: head ping: %w", err)
	}
	return nil
}

// UploadBackup uploads a backup file via multipart form POST.
func (c *api) UploadBackup(ctx context.Context, fileName string, data io.Reader) error {
	if err := c.base.Upload(ctx, "/api/v3/system/backup/upload", "file", fileName, data); err != nil {
		return fmt.Errorf("whisparr: upload backup: %w", err)
	}
	return nil
}
