package radarr

import (
	"context"
	"fmt"
	"net/url"

	"github.com/golusoris/goenvoy/arr/v2"
)

// DeleteMovies performs a batch delete of multiple movies.
func (c *Client) DeleteMovies(ctx context.Context, editor *MovieEditorResource) error {
	if err := c.base.Delete(ctx, "/api/v3/movie/editor", editor, nil); err != nil {
		return fmt.Errorf("radarr: delete movies: %w", err)
	}
	return nil
}

// GetAlternativeTitles returns all alternative titles.
func (c *Client) GetAlternativeTitles(ctx context.Context) ([]AlternativeTitleResource, error) {
	titles, err := arr.GetList[AlternativeTitleResource](ctx, c.base, "/api/v3/alttitle")
	if err != nil {
		return nil, fmt.Errorf("radarr: get alternative titles: %w", err)
	}
	return titles, nil
}

// GetAlternativeTitle returns a single alternative title by ID.
func (c *Client) GetAlternativeTitle(ctx context.Context, id int) (*AlternativeTitleResource, error) {
	title, err := arr.GetOne[AlternativeTitleResource](ctx, c.base, fmt.Sprintf("/api/v3/alttitle/%d", id))
	if err != nil {
		return nil, fmt.Errorf("radarr: get alternative title: %w", err)
	}
	return title, nil
}

// GetAllMovies returns every movie configured in Radarr.
func (c *Client) GetAllMovies(ctx context.Context) ([]Movie, error) {
	movies, err := arr.GetList[Movie](ctx, c.base, "/api/v3/movie")
	if err != nil {
		return nil, fmt.Errorf("radarr: get all movies: %w", err)
	}
	return movies, nil
}

// GetMovie returns a single movie by its database ID.
func (c *Client) GetMovie(ctx context.Context, id int) (*Movie, error) {
	path := fmt.Sprintf("/api/v3/movie/%d", id)
	movie, err := arr.GetOne[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get movie: %w", err)
	}
	return movie, nil
}

// AddMovie adds a new movie to Radarr.
func (c *Client) AddMovie(ctx context.Context, movie *Movie) (*Movie, error) {
	created, err := arr.PostOne[Movie](ctx, c.base, "/api/v3/movie", movie)
	if err != nil {
		return nil, fmt.Errorf("radarr: add movie: %w", err)
	}
	return created, nil
}

// UpdateMovie updates an existing movie. Set moveFiles to true to relocate
// files when the movie path changes.
func (c *Client) UpdateMovie(ctx context.Context, movie *Movie, moveFiles bool) (*Movie, error) {
	path := fmt.Sprintf("/api/v3/movie/%d?moveFiles=%t", movie.ID, moveFiles)
	updated, err := arr.PutOne[Movie](ctx, c.base, path, movie)
	if err != nil {
		return nil, fmt.Errorf("radarr: update movie: %w", err)
	}
	return updated, nil
}

// DeleteMovie removes a movie. Set deleteFiles to true to also delete
// downloaded movie files from disk.
func (c *Client) DeleteMovie(ctx context.Context, id int, deleteFiles, addImportExclusion bool) error {
	path := fmt.Sprintf("/api/v3/movie/%d?deleteFiles=%t&addImportExclusion=%t", id, deleteFiles, addImportExclusion)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("radarr: delete movie: %w", err)
	}
	return nil
}

// LookupMovie searches for a movie by term (title).
func (c *Client) LookupMovie(ctx context.Context, term string) ([]Movie, error) {
	path := "/api/v3/movie/lookup?term=" + url.QueryEscape(term)
	movies, err := arr.GetList[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: lookup movie: %w", err)
	}
	return movies, nil
}

// LookupMovieByTmdbID looks up a movie by its TMDb ID.
func (c *Client) LookupMovieByTmdbID(ctx context.Context, tmdbID int) (*Movie, error) {
	path := fmt.Sprintf("/api/v3/movie/lookup/tmdb?tmdbId=%d", tmdbID)
	movie, err := arr.GetOne[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: lookup movie by tmdb id: %w", err)
	}
	return movie, nil
}

// LookupMovieByImdbID looks up a movie by its IMDb ID.
func (c *Client) LookupMovieByImdbID(ctx context.Context, imdbID string) (*Movie, error) {
	path := "/api/v3/movie/lookup/imdb?imdbId=" + url.QueryEscape(imdbID)
	movie, err := arr.GetOne[Movie](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: lookup movie by imdb id: %w", err)
	}
	return movie, nil
}

// GetMovieFiles returns all movie files for the given movie IDs.
func (c *Client) GetMovieFiles(ctx context.Context, movieID int) ([]MovieFile, error) {
	path := fmt.Sprintf("/api/v3/moviefile?movieId=%d", movieID)
	files, err := arr.GetList[MovieFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get movie files: %w", err)
	}
	return files, nil
}

// GetMovieFile returns a single movie file by its database ID.
func (c *Client) GetMovieFile(ctx context.Context, id int) (*MovieFile, error) {
	path := fmt.Sprintf("/api/v3/moviefile/%d", id)
	file, err := arr.GetOne[MovieFile](ctx, c.base, path)
	if err != nil {
		return nil, fmt.Errorf("radarr: get movie file: %w", err)
	}
	return file, nil
}

// DeleteMovieFile removes a single movie file by its database ID.
func (c *Client) DeleteMovieFile(ctx context.Context, id int) error {
	path := fmt.Sprintf("/api/v3/moviefile/%d", id)
	if err := c.base.Delete(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("radarr: delete movie file: %w", err)
	}
	return nil
}

// DeleteMovieFiles removes multiple movie files by their IDs.
func (c *Client) DeleteMovieFiles(ctx context.Context, ids []int) error {
	body := MovieFileListResource{MovieFileIDs: ids}
	if err := c.base.Delete(ctx, "/api/v3/moviefile/bulk", &body, nil); err != nil {
		return fmt.Errorf("radarr: delete movie files: %w", err)
	}
	return nil
}

// EditMovies performs a batch update on multiple movies.
func (c *Client) EditMovies(ctx context.Context, editor *MovieEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/movie/editor", editor, nil); err != nil {
		return fmt.Errorf("radarr: edit movies: %w", err)
	}
	return nil
}

// ImportMovies imports one or more movies in bulk.
func (c *Client) ImportMovies(ctx context.Context, movies []Movie) ([]Movie, error) {
	out, err := arr.PostList[Movie](ctx, c.base, "/api/v3/movie/import", movies)
	if err != nil {
		return nil, fmt.Errorf("radarr: import movies: %w", err)
	}
	return out, nil
}

// ---------- Wanted ----------.

// UpdateMovieFile updates an individual movie file's metadata
// (quality, language, etc.).
func (c *Client) UpdateMovieFile(ctx context.Context, mf *MovieFile) (*MovieFile, error) {
	path := fmt.Sprintf("/api/v3/moviefile/%d", mf.ID)
	file, err := arr.PutOne[MovieFile](ctx, c.base, path, mf)
	if err != nil {
		return nil, fmt.Errorf("radarr: update movie file: %w", err)
	}
	return file, nil
}

// EditMovieFiles performs a bulk update of movie file metadata
// (quality, language, release group).
func (c *Client) EditMovieFiles(ctx context.Context, editor *MovieFileEditorResource) error {
	if err := c.base.Put(ctx, "/api/v3/moviefile/editor", editor, nil); err != nil {
		return fmt.Errorf("radarr: edit movie files: %w", err)
	}
	return nil
}

// ---------- Custom Format Bulk ----------.

// UpdateMovieFilesBulk performs a bulk update of movie file properties.
func (c *Client) UpdateMovieFilesBulk(ctx context.Context, editor *MovieFileEditorResource) ([]MovieFile, error) {
	files, err := arr.PutList[MovieFile](ctx, c.base, "/api/v3/moviefile/bulk", editor)
	if err != nil {
		return nil, fmt.Errorf("radarr: update movie files bulk: %w", err)
	}
	return files, nil
}

// ---------- Movie Folder ----------.

// GetMovieFolder returns folder information for a movie.
func (c *Client) GetMovieFolder(ctx context.Context, movieID int) error {
	if err := c.base.Get(ctx, fmt.Sprintf("/api/v3/movie/%d/folder", movieID), nil); err != nil {
		return fmt.Errorf("radarr: get movie folder: %w", err)
	}
	return nil
}

// ---------- Naming Examples ----------.
