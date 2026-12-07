package whisparr

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/golusoris/goenvoy/arr/v2"
)

// GetAllMovies returns every movie/scene configured in the instance in one GET /api/v3/movie request.
// On Whisparr-Eros 3.6.x, Movie.PerformerForeignIDs holds cached StashDB performer UUIDs after
// per-item metadata refresh (nil when omitted or SQL NULL on pre-3.6 or unrefreshed pre-016 rows;
// []string{} on bulk MapMovie imports or refreshed items with zero Stash-linked cast); GetMovie
// reads the same MovieMetadata row without hydrating cast, so call GetCredits for stored credits.
func (c *ClientV3) GetAllMovies(ctx context.Context) ([]Movie, error) {
	movies, err := arr.GetList[Movie](ctx, c.base, "/api/v3/movie")
	if err != nil {
		return nil, fmt.Errorf("whisparr: get all movies: %w", err)
	}
	return movies, nil
}

// GetMovie returns a single movie/scene by its database ID.
func (c *ClientV3) GetMovie(ctx context.Context, id int) (*Movie, error) {
	path := fmt.Sprintf("/api/v3/movie/%d", id)
	movie, err := arr.GetOne[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get movie: %w", err)
	}
	return movie, nil
}

// AddMovie adds a new movie/scene.
func (c *ClientV3) AddMovie(ctx context.Context, movie *Movie) (*Movie, error) {
	created, err := arr.PostOne[Movie](ctx, c.base, "/api/v3/movie", movie)
	if err != nil {
		return nil, fmt.Errorf("whisparr: add movie: %w", err)
	}
	return created, nil
}

// UpdateMovie updates an existing movie/scene. Set moveFiles to true to relocate
// files when Path changes. Upstream Movie.ApplyChanges copies only Path,
// QualityProfileId, Monitored, RootFolderPath, Tags, and AddOptions, so omitting
// zero or empty metadata fields (ForeignID, StashID, TmdbID, ImdbID, TpdbID,
// PerformerForeignIDs, Credits, ItemType) leaves stored MovieMetadata intact;
// preserve editable fields and Tags from a prior read so they are not reset.
func (c *ClientV3) UpdateMovie(ctx context.Context, movie *Movie, moveFiles bool) (*Movie, error) {
	path := fmt.Sprintf("/api/v3/movie/%d?moveFiles=%t", movie.ID, moveFiles)
	updated, err := arr.PutOne[Movie](ctx, c.base, path, movie)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update movie: %w", err)
	}
	return updated, nil
}

// DeleteMovie removes a movie/scene by ID.
func (c *ClientV3) DeleteMovie(ctx context.Context, id int, deleteFiles, addImportExclusion bool) error {
	path := fmt.Sprintf("/api/v3/movie/%d?deleteFiles=%t&addImportExclusion=%t", id, deleteFiles, addImportExclusion)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete movie: %w", err)
	}
	return nil
}

// LookupMovie searches for a movie by term.
func (c *ClientV3) LookupMovie(ctx context.Context, term string) ([]Movie, error) {
	path := "/api/v3/lookup/movie?term=" + url.QueryEscape(term)
	movies, err := arr.GetList[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: lookup movie: %w", err)
	}
	return movies, nil
}

// GetMoviesByPerformer returns all movies associated with a performer foreign ID.
func (c *ClientV3) GetMoviesByPerformer(ctx context.Context, foreignID string) ([]Movie, error) {
	path := "/api/v3/movie/listbyperformerforeignid?performerForeignId=" + url.QueryEscape(foreignID)
	movies, err := arr.GetList[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get movies by performer: %w", err)
	}
	return movies, nil
}

// GetMoviesByStudio returns all movies associated with a studio foreign ID.
func (c *ClientV3) GetMoviesByStudio(ctx context.Context, foreignID string) ([]Movie, error) {
	path := "/api/v3/movie/listbystudioforeignid?studioForeignId=" + url.QueryEscape(foreignID)
	movies, err := arr.GetList[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get movies by studio: %w", err)
	}
	return movies, nil
}

// GetMovieFile returns a single movie file by ID.
func (c *ClientV3) GetMovieFile(ctx context.Context, id int) (*MovieFile, error) {
	path := fmt.Sprintf("/api/v3/moviefile/%d", id)
	file, err := arr.GetOne[MovieFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get movie file: %w", err)
	}
	return file, nil
}

// DeleteMovieFile deletes a movie file by ID.
func (c *ClientV3) DeleteMovieFile(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v3/moviefile/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("whisparr: delete movie file: %w", err)
	}
	return nil
}

// EditMovies applies bulk edits to multiple movies.
func (c *ClientV3) EditMovies(ctx context.Context, editor *MovieEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/movie/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: edit movies: %w", err)
	}
	return nil
}

// DeleteMovies deletes multiple movies according to the editor payload.
func (c *ClientV3) DeleteMovies(ctx context.Context, editor *MovieEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v3/movie/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: delete movies: %w", err)
	}
	return nil
}

// ImportMovie imports a movie.
func (c *ClientV3) ImportMovie(ctx context.Context, movies []Movie) error {
	if err := c.base.Post(ctx, "/api/v3/movie/import", movies, nil); err != nil {
		return fmt.Errorf("whisparr: import movie: %w", err)
	}
	return nil
}

// GetMovieFiles returns all movie files.
func (c *ClientV3) GetMovieFiles(ctx context.Context, movieID int) ([]MovieFile, error) {
	path := fmt.Sprintf("/api/v3/moviefile?movieId=%d", movieID)
	files, err := arr.GetList[MovieFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get movie files: %w", err)
	}
	return files, nil
}

// UpdateMovieFile updates a movie file.
func (c *ClientV3) UpdateMovieFile(ctx context.Context, mf *MovieFile) (*MovieFile, error) {
	file, err := arr.PutOne[MovieFile](ctx, c.base, fmt.Sprintf("/api/v3/moviefile/%d", mf.ID), mf)
	if err != nil {
		return nil, fmt.Errorf("whisparr: update movie file: %w", err)
	}
	return file, nil
}

// EditMovieFiles bulk edits movie files.
func (c *ClientV3) EditMovieFiles(ctx context.Context, editor *MovieFileEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/moviefile/editor", editor, nil); err != nil {
		return fmt.Errorf("whisparr: edit movie files: %w", err)
	}
	return nil
}

// LookupMovieByTMDB searches for a movie by TMDb ID.
func (c *ClientV3) LookupMovieByTMDB(ctx context.Context, tmdbID int) (*Movie, error) {
	path := fmt.Sprintf("/api/v3/lookup/movie/tmdb?tmdbId=%d", tmdbID)
	movie, err := arr.GetOne[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: lookup movie by tmdb: %w", err)
	}
	return movie, nil
}

// LookupMovieByIMDB searches for a movie by IMDb ID.
func (c *ClientV3) LookupMovieByIMDB(ctx context.Context, imdbID string) (*Movie, error) {
	path := "/api/v3/lookup/movie/imdb?imdbId=" + url.QueryEscape(imdbID)
	movie, err := arr.GetOne[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: lookup movie by imdb: %w", err)
	}
	return movie, nil
}

// GetMovieList returns all movies matching a list of IDs.
func (c *ClientV3) GetMovieList(ctx context.Context, movieIDs []int) ([]Movie, error) {
	vals := make(url.Values)
	for _, id := range movieIDs {
		vals.Add("movieIds", strconv.Itoa(id))
	}
	path := "/api/v3/movie?" + vals.Encode()
	movies, err := arr.GetList[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("whisparr: get movie list: %w", err)
	}
	return movies, nil
}

// BulkDeleteMovieFiles deletes multiple movie files.
func (c *ClientV3) BulkDeleteMovieFiles(ctx context.Context, ids []int) error {
	if err := c.base.Delete(ctx, "/api/v3/moviefile/bulk", struct {
		MovieFileIDs []int `json:"movieFileIds"`
	}{MovieFileIDs: ids}, nil); err != nil {
		return fmt.Errorf("whisparr: bulk delete movie files: %w", err)
	}
	return nil
}
