package omdb_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/plurano/goenvoy/metadata"
	"github.com/plurano/goenvoy/metadata/video/omdb"
)

func setup(t *testing.T, handler http.HandlerFunc) *omdb.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return omdb.New("test-key", metadata.WithBaseURL(srv.URL))
}

// respond encodes a value as JSON into the response writer.
func respond(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Error(err)
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	c := omdb.New("key")
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

// TestGetByIMDbID tests fetching title details by IMDb ID.
func TestGetByIMDbID(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("i") != "tt0111161" {
			t.Errorf("unexpected i param: %s", r.URL.Query().Get("i"))
			return
		}
		if r.URL.Query().Get("apikey") != "test-key" {
			t.Error("missing apikey param")
			return
		}
		respond(t, w, omdb.Title{
			Title:      "The Shawshank Redemption",
			Year:       "1994",
			IMDbID:     "tt0111161",
			Type:       "movie",
			IMDbRating: "9.3",
			Response:   "True",
			Ratings: []omdb.Rating{
				{Source: "Internet Movie Database", Value: "9.3/10"},
			},
		})
	})

	result, err := c.GetByIMDbID(context.Background(), "tt0111161", "")
	assertNoError(t, err)
	if result.Title != "The Shawshank Redemption" {
		t.Fatalf("got title %q", result.Title)
	}
	if result.IMDbRating != "9.3" {
		t.Fatalf("got rating %q", result.IMDbRating)
	}
	if len(result.Ratings) != 1 {
		t.Fatalf("got %d ratings", len(result.Ratings))
	}
}

// TestGetByIMDbIDResponseTooLarge checks that the response limit stays identifiable without exposing the key.
func TestGetByIMDbIDResponseTooLarge(t *testing.T) {
	t.Parallel()

	const key = "omdb-limit-test-key"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write([]byte("{}")); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	c := omdb.New(key, metadata.WithBaseURL(srv.URL), metadata.WithMaxResponseBytes(1))

	_, err := c.GetByIMDbID(t.Context(), "tt0111161", "")
	assertNoKeyInChain(t, err, key)
	if !errors.Is(err, metadata.ErrResponseTooLarge) {
		t.Fatal("GetByIMDbID lost metadata.ErrResponseTooLarge")
	}
	if errors.Unwrap(errors.Unwrap(err)) != metadata.ErrResponseTooLarge { //nolint:errorlint // Why: errors.Is also matches through the private transport matcher.
		t.Fatal("expected the original response limit wrapper inside the get error")
	}
}

// TestGetByIMDbIDTransportError checks that a transport quoting the URL and wrapping the size sentinel stays redacted.
func TestGetByIMDbIDTransportError(t *testing.T) {
	t.Parallel()

	const key = "omdb-transport-test-key"
	hc := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("%s: %w: %w", r.URL, context.Canceled, metadata.ErrResponseTooLarge)
	})}
	c := omdb.New(key, metadata.WithHTTPClient(hc))

	_, err := c.GetByIMDbID(t.Context(), "tt0111161", "")
	if err == nil {
		t.Fatal("expected a transport error")
	}
	assertNoKeyInChain(t, err, key)
	wantCanceled(t, err)
	wantClass("canceled")(t, err)
}

// TestGetByIMDbIDWithPlot tests fetching title details by IMDb ID with full plot.
func TestGetByIMDbIDWithPlot(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("plot") != "full" {
			t.Errorf("unexpected plot param: %s", r.URL.Query().Get("plot"))
			return
		}
		respond(t, w, omdb.Title{
			Title:    "Test",
			Plot:     "A very long plot description...",
			Response: "True",
		})
	})

	result, err := c.GetByIMDbID(context.Background(), "tt0111161", omdb.PlotFull)
	assertNoError(t, err)
	if result.Plot != "A very long plot description..." {
		t.Fatalf("got plot %q", result.Plot)
	}
}

// TestGetByTitle tests fetching title details by exact title string.
func TestGetByTitle(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("t") != "Inception" {
			t.Errorf("unexpected t param: %s", r.URL.Query().Get("t"))
			return
		}
		respond(t, w, omdb.Title{
			Title:    "Inception",
			Year:     "2010",
			IMDbID:   "tt1375666",
			Type:     "movie",
			Response: "True",
		})
	})

	result, err := c.GetByTitle(context.Background(), "Inception", 0, "", "")
	assertNoError(t, err)
	if result.Title != "Inception" {
		t.Fatalf("got title %q", result.Title)
	}
}

// TestGetByTitleWithFilters tests fetching title details filtered by year and media type.
func TestGetByTitleWithFilters(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("y") != "2010" {
			t.Errorf("unexpected y param: %s", r.URL.Query().Get("y"))
			return
		}
		if r.URL.Query().Get("type") != "movie" {
			t.Errorf("unexpected type param: %s", r.URL.Query().Get("type"))
			return
		}
		respond(t, w, omdb.Title{
			Title:    "Inception",
			Response: "True",
		})
	})

	result, err := c.GetByTitle(context.Background(), "Inception", 2010, omdb.MediaTypeMovie, "")
	assertNoError(t, err)
	if result.Title != "Inception" {
		t.Fatalf("got title %q", result.Title)
	}
}

// TestSearch tests searching for titles matching a query string.
func TestSearch(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("s") != "Batman" {
			t.Errorf("unexpected s param: %s", r.URL.Query().Get("s"))
			return
		}
		respond(t, w, omdb.SearchResponse{
			Search: []omdb.SearchResult{
				{Title: "Batman Begins", Year: "2005", IMDbID: "tt0372784", Type: "movie"},
				{Title: "The Dark Knight", Year: "2008", IMDbID: "tt0468569", Type: "movie"},
			},
			TotalResults: "530",
			Response:     "True",
		})
	})

	result, err := c.Search(context.Background(), "Batman", 0, "", 0)
	assertNoError(t, err)
	if len(result.Search) != 2 {
		t.Fatalf("got %d results", len(result.Search))
	}
	if result.TotalResults != "530" {
		t.Fatalf("got totalResults %q", result.TotalResults)
	}
}

// TestSearchWithFilters tests searching for titles filtered by year, type, and page.
func TestSearchWithFilters(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("y") != "2005" {
			t.Errorf("unexpected y param: %s", r.URL.Query().Get("y"))
			return
		}
		if r.URL.Query().Get("type") != "series" {
			t.Errorf("unexpected type param: %s", r.URL.Query().Get("type"))
			return
		}
		if r.URL.Query().Get("page") != "2" {
			t.Errorf("unexpected page param: %s", r.URL.Query().Get("page"))
			return
		}
		respond(t, w, omdb.SearchResponse{
			Search:       []omdb.SearchResult{},
			TotalResults: "0",
			Response:     "True",
		})
	})

	result, err := c.Search(context.Background(), "Batman", 2005, omdb.MediaTypeSeries, 2)
	assertNoError(t, err)
	if len(result.Search) != 0 {
		t.Fatalf("got %d results", len(result.Search))
	}
}

// TestGetSeason tests fetching season details and episodes by IMDb ID and season number.
func TestGetSeason(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("i") != "tt0944947" {
			t.Errorf("unexpected i param: %s", r.URL.Query().Get("i"))
			return
		}
		if r.URL.Query().Get("Season") != "1" {
			t.Errorf("unexpected Season param: %s", r.URL.Query().Get("Season"))
			return
		}
		respond(t, w, omdb.SeasonResponse{
			Title:        "Game of Thrones",
			Season:       "1",
			TotalSeasons: "8",
			Episodes: []omdb.Episode{
				{Title: "Winter Is Coming", Released: "2011-04-17", Episode: "1", IMDbRating: "9.1", IMDbID: "tt1480055"},
				{Title: "The Kingsroad", Released: "2011-04-24", Episode: "2", IMDbRating: "8.8", IMDbID: "tt1668746"},
			},
			Response: "True",
		})
	})

	result, err := c.GetSeason(context.Background(), "tt0944947", 1)
	assertNoError(t, err)
	if result.Title != "Game of Thrones" {
		t.Fatalf("got title %q", result.Title)
	}
	if result.TotalSeasons != "8" {
		t.Fatalf("got totalSeasons %q", result.TotalSeasons)
	}
	if len(result.Episodes) != 2 {
		t.Fatalf("got %d episodes", len(result.Episodes))
	}
	if result.Episodes[0].Title != "Winter Is Coming" {
		t.Fatalf("got episode title %q", result.Episodes[0].Title)
	}
}

// TestGetEpisode tests fetching episode details by season and episode number.
func TestGetEpisode(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("Season") != "1" {
			t.Errorf("unexpected Season param: %s", r.URL.Query().Get("Season"))
			return
		}
		if r.URL.Query().Get("Episode") != "1" {
			t.Errorf("unexpected Episode param: %s", r.URL.Query().Get("Episode"))
			return
		}
		respond(t, w, omdb.Title{
			Title:    "Winter Is Coming",
			Year:     "2011",
			IMDbID:   "tt1480055",
			Type:     "episode",
			Response: "True",
		})
	})

	result, err := c.GetEpisode(context.Background(), "tt0944947", 1, 1)
	assertNoError(t, err)
	if result.Title != "Winter Is Coming" {
		t.Fatalf("got title %q", result.Title)
	}
	if result.Type != "episode" {
		t.Fatalf("got type %q", result.Type)
	}
}

func TestAPIErrorResponse(t *testing.T) {
	t.Parallel()

	c := setup(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Response":"False","Error":"Movie not found!"}`))
	})

	_, err := c.GetByIMDbID(context.Background(), "tt9999999", "")
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *omdb.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *omdb.APIError, got %T", err)
	}
	if apiErr.Message != "Movie not found!" {
		t.Fatalf("got message %q", apiErr.Message)
	}
}

// TestHTTPError checks a 401 echoing the request URL keeps the body out of Error() and the API key out of text.
func TestHTTPError(t *testing.T) {
	t.Parallel()

	echoed := make(chan string, 1)
	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		body := "401 Unauthorized for " + r.URL.RequestURI()
		echoed <- body
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write echo: %v", err)
		}
	})

	_, err := c.GetByIMDbID(context.Background(), "tt0111161", "")
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *omdb.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *omdb.APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("got status %d", apiErr.StatusCode)
	}
	body := <-echoed
	if apiErr.Message != body {
		t.Errorf("Message = %q, want echoed response %q", apiErr.Message, body)
	}
	text := apiErr.Error()
	if want := "omdb: HTTP 401"; text != want {
		t.Errorf("Error() = %q, want %q", text, want)
	}
	_, rawQuery, ok := strings.Cut(body, "?")
	if !ok {
		t.Fatalf("echoed response lacks request query: %q", body)
	}
	query, parseErr := url.ParseQuery(rawQuery)
	if parseErr != nil {
		t.Fatalf("parse echoed query: %v", parseErr)
	}
	key := query.Get("apikey")
	if key != "test-key" {
		t.Fatalf("request API key = %q, want test-key", key)
	}
	if strings.Contains(text, key) {
		t.Errorf("Error() = %q leaks the API key", text)
	}
}

func TestOptions(t *testing.T) {
	t.Parallel()

	c := omdb.New("key",
		metadata.WithUserAgent("custom-agent"),
		metadata.WithTimeout(60_000_000_000),
	)
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}
