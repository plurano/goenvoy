package arr

import (
	"context"
	"net/url"
	"strconv"
)

// manualImportCommand is the body of the ManualImport command the *arr services accept.
type manualImportCommand[M ~string, F any] struct {
	Name       string `json:"name"`
	ImportMode M      `json:"importMode"`
	Files      []F    `json:"files"`
}

// SendManualImport posts a ManualImport command for files to the command endpoint at path.
// It returns errNoFiles when files is empty and errMode when mode is not auto, move or copy,
// so each service keeps its own sentinel errors.
func SendManualImport[M ~string, F any](ctx context.Context, c *BaseClient, path string, mode M, files []F, errNoFiles, errMode error) (*CommandResponse, error) {
	if len(files) == 0 {
		return nil, errNoFiles
	}
	switch string(mode) {
	case "auto", "move", "copy":
	default:
		return nil, errMode
	}
	body := manualImportCommand[M, F]{Name: "ManualImport", ImportMode: mode, Files: files}
	return PostOne[CommandResponse](ctx, c, path, body)
}

// ManualImportQuery selects the candidates GetManualImportCandidates lists.
//
// Field mappings to query parameters:
//   - Folder: folder (not sent when empty)
//   - DownloadID: downloadId (not sent when empty)
//   - SeriesID: seriesId (not sent when zero)
//   - SeasonNumber: seasonNumber (not sent when nil)
//   - FilterExistingFiles: filterExistingFiles (always sent)
type ManualImportQuery struct {
	Folder              string
	DownloadID          string
	SeriesID            int
	SeasonNumber        *int
	FilterExistingFiles bool
}

// GetManualImportCandidates lists the files a service offers for manual import,
// via a GET to path with the query built from q; each service passes its own candidate type T.
func GetManualImportCandidates[T any](ctx context.Context, c *BaseClient, path string, q ManualImportQuery) ([]T, error) {
	v := make(url.Values)
	if q.Folder != "" {
		v.Set("folder", q.Folder)
	}
	if q.DownloadID != "" {
		v.Set("downloadId", q.DownloadID)
	}
	if q.SeriesID != 0 {
		v.Set("seriesId", strconv.Itoa(q.SeriesID))
	}
	if q.SeasonNumber != nil {
		v.Set("seasonNumber", strconv.Itoa(*q.SeasonNumber))
	}
	v.Set("filterExistingFiles", strconv.FormatBool(q.FilterExistingFiles))

	return GetList[T](ctx, c, path+"?"+v.Encode())
}
