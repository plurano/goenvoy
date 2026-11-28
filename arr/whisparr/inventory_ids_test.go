package whisparr_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/golusoris/goenvoy/arr/whisparr"
)

func newCountingServer(t *testing.T, wantURI, body string) (string, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if got := r.URL.RequestURI(); got != wantURI {
			t.Errorf("uri = %s, want %s", got, wantURI)
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(ts.Close)
	return ts.URL, &hits
}

func assertEqual[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func assertStrings(t *testing.T, name string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) || (got == nil) != (want == nil) {
		t.Errorf("%s = %#v, want %#v", name, got, want)
	}
}

func TestV3GetAllMoviesAdditiveFields(t *testing.T) {
	t.Parallel()
	url, hits := newCountingServer(t, "/api/v3/movie", `[
		{"id":1,"foreignId":"f-a","stashId":"s-a","tmdbId":1001,"imdbId":"tt1","tpdbId":"tp-a","performerForeignIds":["p3","p1"]},
		{"id":2,"foreignId":"f-b","stashId":"s-b"}]`)
	c, err := whisparr.NewV3(url, "test-key")
	if err != nil {
		t.Fatalf("NewV3: %v", err)
	}
	movies, err := c.GetAllMovies(t.Context())
	if err != nil || len(movies) != 2 {
		t.Fatalf("GetAllMovies() = %d movies, err %v; want 2, nil", len(movies), err)
	}

	// Row 0: every additive field populated.
	full := movies[0]
	assertEqual(t, "full.TmdbID", full.TmdbID, 1001)
	assertEqual(t, "full.ImdbID", full.ImdbID, "tt1")
	assertEqual(t, "full.TpdbID", full.TpdbID, "tp-a")
	assertEqual(t, "full.ForeignID", full.ForeignID, "f-a")
	assertEqual(t, "full.StashID", full.StashID, "s-a")
	assertStrings(t, "full.PerformerForeignIDs", full.PerformerForeignIDs, []string{"p3", "p1"})

	// Row 1: legacy payload; omitted fields stay zero-valued (nil slice).
	legacy := movies[1]
	assertEqual(t, "legacy.TmdbID", legacy.TmdbID, 0)
	assertEqual(t, "legacy.ImdbID", legacy.ImdbID, "")
	assertEqual(t, "legacy.TpdbID", legacy.TpdbID, "")
	assertEqual(t, "legacy.ForeignID", legacy.ForeignID, "f-b")
	assertEqual(t, "legacy.StashID", legacy.StashID, "s-b")
	assertStrings(t, "legacy.PerformerForeignIDs", legacy.PerformerForeignIDs, nil)

	assertEqual(t, "http requests", hits.Load(), 1)
}

func TestGetEpisodesAdditiveFields(t *testing.T) {
	t.Parallel()
	url, hits := newCountingServer(t, "/api/v3/episode?seriesId=1", `[{"id":1,"tvdbId":5001},{"id":2}]`)
	c, err := whisparr.New(url, "test-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	eps, err := c.GetEpisodes(t.Context(), 1)
	if err != nil || len(eps) != 2 {
		t.Fatalf("GetEpisodes() = %d episodes, err %v; want 2, nil", len(eps), err)
	}
	if eps[0].TvdbID != 5001 || eps[1].TvdbID != 0 {
		t.Errorf("tvdb ids = %d/%d, want 5001/0", eps[0].TvdbID, eps[1].TvdbID)
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("http requests = %d, want 1", got)
	}
}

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
		{"episode tvdbId string", "/api/v3/episode?seriesId=1", `[{"id":1,"tvdbId":"x"}]`, "tvdbId", episodes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			url, _ := newCountingServer(t, tt.uri, tt.body)
			err := tt.call(t, t.Context(), url)
			if err == nil || !strings.Contains(err.Error(), "cannot unmarshal") || !strings.Contains(err.Error(), tt.key) {
				t.Errorf("error = %v, want decode error mentioning %s", err, tt.key)
			}
		})
	}
}

func TestAdditiveFieldsOmittedOnWrite(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		value any
		keys  []string
	}{
		{"movie", whisparr.Movie{}, []string{"tmdbId", "imdbId", "tpdbId", "performerForeignIds"}},
		{"episode", whisparr.Episode{}, []string{"tvdbId"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			for _, key := range tt.keys {
				if strings.Contains(string(b), `"`+key+`"`) {
					t.Errorf("body contains %s when unset: %s", key, b)
				}
			}
		})
	}
}
