package whisparr_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/golusoris/goenvoy/arr/whisparr"
)

// exchangeStep describes one expected HTTP request and canned JSON response.
type exchangeStep struct {
	method, uri, resp string
}

// newCountingServer starts an httptest server that checks each GET request URI against wantURI,
// replies with body as JSON, and returns the server URL and a request counter.
func newCountingServer(t *testing.T, wantURI, body string) (string, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != http.MethodGet || r.URL.RequestURI() != wantURI {
			t.Errorf("request = %s %s, want GET %s", r.Method, r.URL.RequestURI(), wantURI)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(ts.Close)
	return ts.URL, &hits
}

// newSequenceServer starts an httptest server that serves steps in order, records each request
// body, and returns the base URL, captured request bodies, and total request counter.
func newSequenceServer(t *testing.T, steps []exchangeStep) (string, []string, *atomic.Int32) {
	t.Helper()
	bodies := make([]string, len(steps))
	var hits atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(hits.Add(1)) - 1
		if i >= len(steps) {
			t.Errorf("unexpected request %d: %s %s", i+1, r.Method, r.URL.RequestURI())
			http.Error(w, `{"error":"unexpected"}`, http.StatusInternalServerError)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			t.Errorf("read request %d: %v", i+1, err)
		}
		bodies[i] = string(raw)
		if r.Method != steps[i].method || r.URL.RequestURI() != steps[i].uri {
			t.Errorf("request %d = %s %s, want %s %s", i+1, r.Method, r.URL.RequestURI(), steps[i].method, steps[i].uri)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(steps[i].resp)); err != nil {
			t.Errorf("write response %d: %v", i+1, err)
		}
	}))
	t.Cleanup(ts.Close)
	return ts.URL, bodies, &hits
}

// mustUnmarshalJSON decodes raw JSON into T or fails the test.
func mustUnmarshalJSON[T any](t *testing.T, raw string) T {
	t.Helper()
	var out T
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("unmarshal %q: %v", raw, err)
	}
	return out
}

// assertEqual reports a test error when got and want are not equal, labeling the failure with
// name.
func assertEqual[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

// assertStrings reports a test error unless got and want hold the same elements and are both
// nil or both non-nil.
func assertStrings(t *testing.T, name string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) || (got == nil) != (want == nil) {
		t.Errorf("%s = %#v, want %#v", name, got, want)
	}
}

// assertMovieIDs checks all identifier and performer fields on got against want.
func assertMovieIDs(t *testing.T, label string, got, want whisparr.Movie) {
	t.Helper()
	assertEqual(t, label+".ItemType", got.ItemType, want.ItemType)
	assertEqual(t, label+".ForeignID", got.ForeignID, want.ForeignID)
	assertEqual(t, label+".StashID", got.StashID, want.StashID)
	assertEqual(t, label+".TmdbID", got.TmdbID, want.TmdbID)
	assertEqual(t, label+".ImdbID", got.ImdbID, want.ImdbID)
	assertEqual(t, label+".TpdbID", got.TpdbID, want.TpdbID)
	assertStrings(t, label+".PerformerForeignIDs", got.PerformerForeignIDs, want.PerformerForeignIDs)
}

// assertNoJSONKeys reports a test error if raw JSON contains any key in keys.
func assertNoJSONKeys(t *testing.T, raw string, keys []string) {
	t.Helper()
	doc := mustUnmarshalJSON[map[string]any](t, raw)
	for _, key := range keys {
		if _, exists := doc[key]; exists {
			t.Errorf("request body unexpectedly contains %q: %s", key, raw)
		}
	}
}

// assertJSONFields reports a test error unless raw JSON contains every key in want with exactly
// the given JSON value, so an absent key is never mistaken for a zero value.
func assertJSONFields(t *testing.T, raw string, want map[string]string) {
	t.Helper()
	doc := mustUnmarshalJSON[map[string]json.RawMessage](t, raw)
	for key, w := range want {
		got, ok := doc[key]
		if !ok {
			t.Errorf("request body missing %q: %s", key, raw)
			continue
		}
		assertEqual(t, "request body "+key, string(got), w)
	}
}

// TestV3GetAllMoviesAdditiveFields checks that ClientV3.GetAllMovies decodes TMDb, TPDB, and
// StashDB rows across populated, empty non-nil, omitted v3.1.0 inline-credits, and explicit-null
// shapes in one request.
func TestV3GetAllMoviesAdditiveFields(t *testing.T) {
	t.Parallel()
	const payload = `[
		{"id":1,"title":"Feature A","qualityProfileId":1,"monitored":true,"itemType":"movie","foreignId":"1001","tmdbId":1001,"imdbId":"tt0100001","performerForeignIds":["f47ac10b-58cc-4372-a567-0e02b2c3d479","a1111111-2222-4333-8444-555555555555"]},
		{"id":2,"title":"TPDB Feature","qualityProfileId":1,"monitored":true,"itemType":"movie","foreignId":"tpdbid:9b5f2a10-1234-4ef0-8abc-000000000002","tmdbId":0,"imdbId":"","tpdbId":"9b5f2a10-1234-4ef0-8abc-000000000002","performerForeignIds":[]},
		{"id":3,"title":"Scene C","qualityProfileId":1,"monitored":true,"itemType":"scene","foreignId":"3d6f0e12-7788-499a-bcde-000000000003","stashId":"3d6f0e12-7788-499a-bcde-000000000003","tmdbId":0,"credits":[{"id":7,"personName":"Performer S","performerForeignId":"f47ac10b-58cc-4372-a567-0e02b2c3d479"}]},
		{"id":4,"title":"Legacy TPDB","qualityProfileId":1,"monitored":false,"itemType":"movie","foreignId":"tpdbId:legacy-slug","imdbId":null,"tpdbId":null,"stashId":null,"performerForeignIds":null}
	]`
	url, hits := newCountingServer(t, "/api/v3/movie", payload)
	c, err := whisparr.NewV3(url, "test-key")
	if err != nil {
		t.Fatalf("NewV3: %v", err)
	}
	movies, err := c.GetAllMovies(t.Context())
	if err != nil || len(movies) != 4 {
		t.Fatalf("GetAllMovies() = %d movies, err %v; want 4, nil", len(movies), err)
	}

	assertMovieIDs(t, "tmdb", movies[0], whisparr.Movie{
		ItemType:  "movie",
		ForeignID: "1001",
		TmdbID:    1001,
		ImdbID:    "tt0100001",
		PerformerForeignIDs: []string{
			"f47ac10b-58cc-4372-a567-0e02b2c3d479",
			"a1111111-2222-4333-8444-555555555555",
		},
	})
	assertMovieIDs(t, "tpdbEmptyCast", movies[1], whisparr.Movie{
		ItemType:            "movie",
		ForeignID:           "tpdbid:9b5f2a10-1234-4ef0-8abc-000000000002",
		TpdbID:              "9b5f2a10-1234-4ef0-8abc-000000000002",
		PerformerForeignIDs: []string{},
	})
	assertMovieIDs(t, "v31StashScene", movies[2], whisparr.Movie{
		ItemType:  "scene",
		ForeignID: "3d6f0e12-7788-499a-bcde-000000000003",
		StashID:   "3d6f0e12-7788-499a-bcde-000000000003",
	})
	if len(movies[2].Credits) != 1 || movies[2].Credits[0].PerformerForeignID != "f47ac10b-58cc-4372-a567-0e02b2c3d479" {
		t.Errorf("movies[2].Credits = %#v, want 1 inline v3.1.0 credit", movies[2].Credits)
	}
	assertMovieIDs(t, "legacyNulls", movies[3], whisparr.Movie{
		ItemType:  "movie",
		ForeignID: "tpdbId:legacy-slug",
	})
	assertEqual(t, "http requests", hits.Load(), 1)
}

// TestGetAllSeriesTvdbID checks that Client.GetAllSeries decodes numeric Whisparr SkyHook TvdbID
// values alongside zero, explicit-null, and omitted fields in one request.
func TestGetAllSeriesTvdbID(t *testing.T) {
	t.Parallel()
	const payload = `[
		{"id":1,"title":"Site Alpha","titleSlug":"site-alpha","qualityProfileId":1,"monitored":true,"tvdbId":8421},
		{"id":2,"title":"Zero Wire","qualityProfileId":1,"monitored":false,"tvdbId":0},
		{"id":3,"title":"Null Wire","qualityProfileId":1,"monitored":false,"tvdbId":null},
		{"id":4,"title":"Omitted","qualityProfileId":1,"monitored":false}
	]`
	url, hits := newCountingServer(t, "/api/v3/series", payload)
	c, err := whisparr.New(url, "test-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	series, err := c.GetAllSeries(t.Context())
	if err != nil || len(series) != 4 {
		t.Fatalf("GetAllSeries() = %d series, err %v; want 4, nil", len(series), err)
	}
	assertEqual(t, "series[0].TvdbID", series[0].TvdbID, 8421)
	assertEqual(t, "series[1].TvdbID", series[1].TvdbID, 0)
	assertEqual(t, "series[2].TvdbID", series[2].TvdbID, 0)
	assertEqual(t, "series[3].TvdbID", series[3].TvdbID, 0)
	assertEqual(t, "http requests", hits.Load(), 1)
}

// TestGetEpisodesAdditiveFields checks that Client.GetEpisodes decodes numeric Whisparr SkyHook
// TvdbID and Actor.TpdbID values while preserving non-nil empty vs nil Actors slices in one
// request.
func TestGetEpisodesAdditiveFields(t *testing.T) {
	t.Parallel()
	const payload = `[
		{"id":10,"seriesId":1,"seasonNumber":2026,"episodeNumber":1,"title":"Scene One","hasFile":true,"monitored":true,"tvdbId":5001,"actors":[{"tpdbId":901,"name":"Performer A","gender":"female"}]},
		{"id":11,"seriesId":1,"seasonNumber":2026,"episodeNumber":2,"hasFile":false,"monitored":false,"tvdbId":0,"actors":[]},
		{"id":12,"seriesId":1,"seasonNumber":2026,"episodeNumber":3,"hasFile":false,"monitored":false,"tvdbId":null,"actors":null},
		{"id":13,"seriesId":1,"seasonNumber":2026,"episodeNumber":4,"hasFile":false,"monitored":false}
	]`
	url, hits := newCountingServer(t, "/api/v3/episode?seriesId=1", payload)
	c, err := whisparr.New(url, "test-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	eps, err := c.GetEpisodes(t.Context(), 1)
	if err != nil || len(eps) != 4 {
		t.Fatalf("GetEpisodes() = %d episodes, err %v; want 4, nil", len(eps), err)
	}
	assertEqual(t, "eps[0].TvdbID", eps[0].TvdbID, 5001)
	if len(eps[0].Actors) != 1 || eps[0].Actors[0].TpdbID != 901 {
		t.Errorf("eps[0].Actors = %#v, want 1 actor with TpdbID 901", eps[0].Actors)
	}
	assertEqual(t, "eps[1].TvdbID", eps[1].TvdbID, 0)
	assertEqual(t, "eps[1].Actors empty non-nil", eps[1].Actors != nil && len(eps[1].Actors) == 0, true)
	assertEqual(t, "eps[2].TvdbID", eps[2].TvdbID, 0)
	assertEqual(t, "eps[2].Actors nil", eps[2].Actors == nil, true)
	assertEqual(t, "eps[3].TvdbID", eps[3].TvdbID, 0)
	assertEqual(t, "eps[3].Actors nil", eps[3].Actors == nil, true)
	assertEqual(t, "http requests", hits.Load(), 1)
}

// TestMalformedAdditiveFields checks that wrongly typed movie, series, and episode identifier
// fields (including malformed performerForeignIds elements and trailing batch rows) fail decode.
func TestMalformedAdditiveFields(t *testing.T) {
	t.Parallel()
	movies := func(t *testing.T, ctx context.Context, url string) error {
		t.Helper()
		c, err := whisparr.NewV3(url, "test-key")
		if err != nil {
			t.Fatalf("NewV3: %v", err)
		}
		_, err = c.GetAllMovies(ctx)
		return err
	}
	series := func(t *testing.T, ctx context.Context, url string) error {
		t.Helper()
		c, err := whisparr.New(url, "test-key")
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		_, err = c.GetAllSeries(ctx)
		return err
	}
	episodes := func(t *testing.T, ctx context.Context, url string) error {
		t.Helper()
		c, err := whisparr.New(url, "test-key")
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		_, err = c.GetEpisodes(ctx, 1)
		return err
	}
	tests := []struct {
		name, uri, body, key string
		call                 func(*testing.T, context.Context, string) error
	}{
		{"movie tmdbId string", "/api/v3/movie", `[{"id":1,"tmdbId":"x"}]`, "tmdbId", movies},
		{"movie imdbId number", "/api/v3/movie", `[{"id":1,"imdbId":12}]`, "imdbId", movies},
		{"movie tpdbId number", "/api/v3/movie", `[{"id":1,"tpdbId":34}]`, "tpdbId", movies},
		{"movie performers string", "/api/v3/movie", `[{"id":1,"performerForeignIds":"p1"}]`, "performerForeignIds", movies},
		{"movie performers numeric element", "/api/v3/movie", `[{"id":1,"performerForeignIds":[123]}]`, "performerForeignIds", movies},
		{"movie performers object element", "/api/v3/movie", `[{"id":1,"performerForeignIds":[{"foreignId":"p1"}]}]`, "performerForeignIds", movies},
		{"movie trailing row malformed", "/api/v3/movie", `[{"id":1,"tmdbId":1001},{"id":2,"tmdbId":"bad"}]`, "tmdbId", movies},
		{"series tvdbId string", "/api/v3/series", `[{"id":1,"tvdbId":"8421"}]`, "tvdbId", series},
		{"episode tvdbId string", "/api/v3/episode?seriesId=1", `[{"id":1,"tvdbId":"x"}]`, "tvdbId", episodes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			url, hits := newCountingServer(t, tt.uri, tt.body)
			err := tt.call(t, t.Context(), url)
			if err == nil || !strings.Contains(err.Error(), "cannot unmarshal") || !strings.Contains(err.Error(), tt.key) {
				t.Errorf("error = %v, want decode error mentioning %s", err, tt.key)
			}
			assertEqual(t, "http requests", hits.Load(), 1)
		})
	}
}

// TestAdditiveFieldsOmittedOnWrite checks that outbound AddMovie, UpdateMovie, UpdateSeries, and
// UpdateEpisode payloads omit unset and empty-slice additive identifier keys.
func TestAdditiveFieldsOmittedOnWrite(t *testing.T) {
	t.Parallel()
	t.Run("v3 AddMovie and UpdateMovie", func(t *testing.T) {
		t.Parallel()
		url, bodies, hits := newSequenceServer(t, []exchangeStep{
			{http.MethodPost, "/api/v3/movie", `{"id":1,"title":"Scene","qualityProfileId":1,"monitored":true}`},
			{http.MethodPut, "/api/v3/movie/2?moveFiles=false", `{"id":2,"title":"Scene","path":"/movies/scene","qualityProfileId":1,"monitored":false}`},
		})
		c, err := whisparr.NewV3(url, "test-key")
		if err != nil {
			t.Fatalf("NewV3: %v", err)
		}
		if _, err := c.AddMovie(t.Context(), &whisparr.Movie{Title: "Scene", QualityProfileID: 1, Monitored: true}); err != nil {
			t.Fatalf("AddMovie: %v", err)
		}
		m := &whisparr.Movie{ID: 2, Title: "Scene", Path: "/movies/scene", QualityProfileID: 1, PerformerForeignIDs: []string{}}
		if _, err := c.UpdateMovie(t.Context(), m, false); err != nil {
			t.Fatalf("UpdateMovie: %v", err)
		}
		assertJSONFields(t, bodies[0], map[string]string{"title": `"Scene"`, "qualityProfileId": "1", "monitored": "true"})
		assertNoJSONKeys(t, bodies[0], []string{"tmdbId", "imdbId", "tpdbId", "performerForeignIds"})
		assertJSONFields(t, bodies[1], map[string]string{"id": "2", "title": `"Scene"`, "path": `"/movies/scene"`, "qualityProfileId": "1", "monitored": "false"})
		assertNoJSONKeys(t, bodies[1], []string{"foreignId", "stashId", "tmdbId", "imdbId", "tpdbId", "performerForeignIds"})
		assertEqual(t, "http requests", hits.Load(), 2)
	})
	t.Run("v2 UpdateSeries and UpdateEpisode", func(t *testing.T) {
		t.Parallel()
		url, bodies, hits := newSequenceServer(t, []exchangeStep{
			{http.MethodPut, "/api/v3/series/1?moveFiles=false", `{"id":1,"title":"Site","qualityProfileId":1,"monitored":true}`},
			{http.MethodPut, "/api/v3/episode/10", `{"id":10,"seriesId":1,"monitored":true}`},
		})
		c, err := whisparr.New(url, "test-key")
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if _, err := c.UpdateSeries(t.Context(), &whisparr.Series{ID: 1, Title: "Site", QualityProfileID: 1, Monitored: true}, false); err != nil {
			t.Fatalf("UpdateSeries: %v", err)
		}
		if _, err := c.UpdateEpisode(t.Context(), &whisparr.Episode{ID: 10, SeriesID: 1, Monitored: true}); err != nil {
			t.Fatalf("UpdateEpisode: %v", err)
		}
		assertJSONFields(t, bodies[0], map[string]string{"id": "1", "title": `"Site"`, "qualityProfileId": "1", "monitored": "true"})
		assertNoJSONKeys(t, bodies[0], []string{"tvdbId"})
		assertJSONFields(t, bodies[1], map[string]string{"id": "10", "seriesId": "1", "monitored": "true"})
		assertNoJSONKeys(t, bodies[1], []string{"tvdbId"})
		assertEqual(t, "http requests", hits.Load(), 2)
	})
}

// TestV3UpdateMovieRoundTrip checks that a Movie decoded from GetAllMovies preserves editable
// fields and populated TMDb, IMDb, and StashDB performer IDs across UpdateMovie while omitting
// unset keys.
func TestV3UpdateMovieRoundTrip(t *testing.T) {
	t.Parallel()
	const item = `{"id":1,"title":"Feature A","path":"/movies/feature-a","qualityProfileId":1,"monitored":true,"itemType":"movie","foreignId":"1001","tmdbId":1001,"imdbId":"tt0100001","performerForeignIds":["f47ac10b-58cc-4372-a567-0e02b2c3d479"]}`
	url, bodies, hits := newSequenceServer(t, []exchangeStep{
		{http.MethodGet, "/api/v3/movie", `[` + item + `]`},
		{http.MethodPut, "/api/v3/movie/1?moveFiles=false", item},
	})
	c, err := whisparr.NewV3(url, "test-key")
	if err != nil {
		t.Fatalf("NewV3: %v", err)
	}
	movies, err := c.GetAllMovies(t.Context())
	if err != nil || len(movies) != 1 {
		t.Fatalf("GetAllMovies() = %d, err %v; want 1, nil", len(movies), err)
	}
	movies[0].Monitored = false
	if _, err := c.UpdateMovie(t.Context(), &movies[0], false); err != nil {
		t.Fatalf("UpdateMovie: %v", err)
	}
	sent := mustUnmarshalJSON[whisparr.Movie](t, bodies[1])
	assertMovieIDs(t, "sent", sent, whisparr.Movie{
		ItemType:            "movie",
		ForeignID:           "1001",
		TmdbID:              1001,
		ImdbID:              "tt0100001",
		PerformerForeignIDs: []string{"f47ac10b-58cc-4372-a567-0e02b2c3d479"},
	})
	assertEqual(t, "sent.Path", sent.Path, "/movies/feature-a")
	assertEqual(t, "sent.QualityProfileID", sent.QualityProfileID, 1)
	assertEqual(t, "sent.Monitored", sent.Monitored, false)
	assertNoJSONKeys(t, bodies[1], []string{"tpdbId", "stashId"})
	assertEqual(t, "http requests", hits.Load(), 2)
}

// TestV3LookupAddMovieRoundTrip checks that a TPDB Movie decoded from LookupMovie preserves
// ForeignID, TpdbID, and PerformerForeignIDs across AddMovie while omitting zero TmdbID.
func TestV3LookupAddMovieRoundTrip(t *testing.T) {
	t.Parallel()
	const cand = `{"title":"TPDB Feature","qualityProfileId":0,"monitored":true,"itemType":"movie","foreignId":"tpdbid:9b5f2a10-1234-4ef0-8abc-000000000002","tmdbId":0,"tpdbId":"9b5f2a10-1234-4ef0-8abc-000000000002","performerForeignIds":["a1111111-2222-4333-8444-555555555555"]}`
	url, bodies, hits := newSequenceServer(t, []exchangeStep{
		{http.MethodGet, "/api/v3/lookup/movie?term=tpdb", `[` + cand + `]`},
		{http.MethodPost, "/api/v3/movie", cand},
	})
	c, err := whisparr.NewV3(url, "test-key")
	if err != nil {
		t.Fatalf("NewV3: %v", err)
	}
	found, err := c.LookupMovie(t.Context(), "tpdb")
	if err != nil || len(found) != 1 {
		t.Fatalf("LookupMovie() = %d, err %v; want 1, nil", len(found), err)
	}
	found[0].QualityProfileID = 1
	found[0].RootFolderPath = "/movies"
	if _, err := c.AddMovie(t.Context(), &found[0]); err != nil {
		t.Fatalf("AddMovie: %v", err)
	}
	sent := mustUnmarshalJSON[whisparr.Movie](t, bodies[1])
	assertMovieIDs(t, "sent", sent, whisparr.Movie{
		ItemType:            "movie",
		ForeignID:           "tpdbid:9b5f2a10-1234-4ef0-8abc-000000000002",
		TpdbID:              "9b5f2a10-1234-4ef0-8abc-000000000002",
		PerformerForeignIDs: []string{"a1111111-2222-4333-8444-555555555555"},
	})
	assertNoJSONKeys(t, bodies[1], []string{"tmdbId", "imdbId", "stashId"})
	assertEqual(t, "http requests", hits.Load(), 2)
}

// TestV2RoundTripWriteCompatibility checks that Series and Episode values decoded from
// GetAllSeries and GetEpisodes preserve TvdbID across UpdateSeries and UpdateEpisode.
func TestV2RoundTripWriteCompatibility(t *testing.T) {
	t.Parallel()
	const seriesJSON = `{"id":1,"title":"Site Alpha","path":"/series/site-alpha","qualityProfileId":1,"monitored":true,"tvdbId":8421}`
	const epJSON = `{"id":10,"seriesId":1,"seasonNumber":2026,"episodeNumber":1,"hasFile":true,"monitored":true,"tvdbId":5001}`
	url, bodies, hits := newSequenceServer(t, []exchangeStep{
		{http.MethodGet, "/api/v3/series", `[` + seriesJSON + `]`},
		{http.MethodPut, "/api/v3/series/1?moveFiles=false", seriesJSON},
		{http.MethodGet, "/api/v3/episode?seriesId=1", `[` + epJSON + `]`},
		{http.MethodPut, "/api/v3/episode/10", epJSON},
	})
	c, err := whisparr.New(url, "test-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	series, err := c.GetAllSeries(t.Context())
	if err != nil || len(series) != 1 {
		t.Fatalf("GetAllSeries() = %d, err %v; want 1, nil", len(series), err)
	}
	series[0].Monitored = false
	if _, err := c.UpdateSeries(t.Context(), &series[0], false); err != nil {
		t.Fatalf("UpdateSeries: %v", err)
	}
	eps, err := c.GetEpisodes(t.Context(), 1)
	if err != nil || len(eps) != 1 {
		t.Fatalf("GetEpisodes() = %d, err %v; want 1, nil", len(eps), err)
	}
	eps[0].Monitored = false
	if _, err := c.UpdateEpisode(t.Context(), &eps[0]); err != nil {
		t.Fatalf("UpdateEpisode: %v", err)
	}
	sentSeries := mustUnmarshalJSON[whisparr.Series](t, bodies[1])
	sentEp := mustUnmarshalJSON[whisparr.Episode](t, bodies[3])
	assertEqual(t, "sentSeries.TvdbID", sentSeries.TvdbID, 8421)
	assertEqual(t, "sentSeries.Monitored", sentSeries.Monitored, false)
	assertEqual(t, "sentEp.TvdbID", sentEp.TvdbID, 5001)
	assertEqual(t, "sentEp.Monitored", sentEp.Monitored, false)
	assertEqual(t, "http requests", hits.Load(), 4)
}
