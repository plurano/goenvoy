package whisparr_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/arr/whisparr"
)

const (
	detailsKey    = "test-key"
	detailsBase   = `"id":42,"seriesId":7,"seasonNumber":1,"episodeNumber":2,"title":"Episode One","episodeFileId":9,"hasFile":true,"monitored":true,"tvdbId":123456`
	detailsSeries = `"series":{"id":7,"title":"Series One","qualityProfileId":1,"monitored":true,"tvdbId":555}`
	detailsFile   = `"episodeFile":{"id":9,"seriesId":7,"seasonNumber":1,"relativePath":"a.mkv","path":"/media/a.mkv","size":1024}`

	// wantPutJSON is the legacy Episode wire contract for detailsBase after the
	// caller changed the monitored flag from true to false.
	wantPutJSON = `{"id":42,"seriesId":7,"seasonNumber":1,"episodeNumber":2,"title":"Episode One","episodeFileId":9,"hasFile":true,"monitored":false,"tvdbId":123456}`
)

// detailsBody joins JSON members into one object.
func detailsBody(parts ...string) string {
	return "{" + strings.Join(parts, ",") + "}"
}

// newDetailsClient starts a local test server and returns a client for it.
func newDetailsClient(t *testing.T, h http.HandlerFunc) *whisparr.Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	client, err := whisparr.New(srv.URL, detailsKey)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

// writeDetailsJSON writes a JSON response body and returns any write error.
func writeDetailsJSON(w http.ResponseWriter, body string) error {
	w.Header().Set("Content-Type", "application/json")
	_, err := io.WriteString(w, body)
	return err
}

// respond writes a JSON response and reports write failures on t.
func respond(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	if err := writeDetailsJSON(w, body); err != nil {
		t.Errorf("write response: %v", err)
	}
}

// checkRequest verifies method, path, query and header-based authentication.
func checkRequest(t *testing.T, r *http.Request, method, path, query string) bool {
	t.Helper()
	if r.Method != method || r.URL.Path != path || r.URL.RawQuery != query {
		t.Errorf("request = %s %s?%s, want %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery, method, path, query)
		return false
	}
	if r.Header.Get("X-Api-Key") != detailsKey {
		t.Error("incorrect X-Api-Key header")
		return false
	}
	return true
}

// readHandler checks a GET request and answers with body.
func readHandler(t *testing.T, path, query, body string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if !checkRequest(t, r, http.MethodGet, path, query) {
			return
		}
		respond(t, w, body)
	}
}

// rejectHandler fails the test when any request arrives.
func rejectHandler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
	}
}

// statusHandler answers every request with a fixed status and body.
func statusHandler(t *testing.T, status int, body string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write response: %v", err)
		}
	}
}

// TestGetEpisodesDefaultQuery checks the unchanged GetEpisodes request.
func TestGetEpisodesDefaultQuery(t *testing.T) {
	t.Parallel()
	client := newDetailsClient(t, readHandler(t, "/api/v3/episode", "seriesId=7", `[{"id":1,"seriesId":7}]`))
	eps, err := client.GetEpisodes(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetEpisodes: %v", err)
	}
	if len(eps) != 1 || eps[0].ID != 1 {
		t.Errorf("episodes = %+v", eps)
	}
}

// TestGetEpisodesWithOptionsWireShape checks selection and flag encoding.
func TestGetEpisodesWithOptionsWireShape(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		opts whisparr.EpisodeListOptions
		want string
	}{
		{"series only", whisparr.EpisodeListOptions{SeriesID: 7}, "seriesId=7"},
		{"both flags", whisparr.EpisodeListOptions{SeriesID: 7, IncludeEpisodeFile: true, IncludeSeries: true}, "includeEpisodeFile=true&includeSeries=true&seriesId=7"},
		{"file flag only", whisparr.EpisodeListOptions{SeriesID: 7, IncludeEpisodeFile: true}, "includeEpisodeFile=true&seriesId=7"},
		{"repeated ids", whisparr.EpisodeListOptions{EpisodeIDs: []int{3, 1, 2}}, "episodeIds=3&episodeIds=1&episodeIds=2"},
		{"ids with series flag", whisparr.EpisodeListOptions{EpisodeIDs: []int{5}, IncludeSeries: true}, "episodeIds=5&includeSeries=true"},
		{"series wins over ids", whisparr.EpisodeListOptions{SeriesID: 7, EpisodeIDs: []int{1, 2}}, "seriesId=7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			body := "[" + detailsBody(detailsBase, detailsFile) + "]"
			client := newDetailsClient(t, readHandler(t, "/api/v3/episode", tt.want, body))
			eps, err := client.GetEpisodesWithOptions(context.Background(), tt.opts)
			if err != nil {
				t.Fatalf("GetEpisodesWithOptions: %v", err)
			}
			if len(eps) != 1 || eps[0].ID != 42 || eps[0].EpisodeFile == nil || eps[0].EpisodeFile.ID != 9 {
				t.Errorf("episodes = %+v", eps)
			}
		})
	}
}

// TestGetEpisodesWithOptionsGuards checks invalid input fails before any request.
func TestGetEpisodesWithOptionsGuards(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		opts whisparr.EpisodeListOptions
	}{
		{"empty", whisparr.EpisodeListOptions{}},
		{"flags only", whisparr.EpisodeListOptions{IncludeSeries: true, IncludeEpisodeFile: true}},
		{"negative series", whisparr.EpisodeListOptions{SeriesID: -1}},
		{"negative series with ids", whisparr.EpisodeListOptions{SeriesID: -1, EpisodeIDs: []int{1}}},
		{"zero episode id", whisparr.EpisodeListOptions{EpisodeIDs: []int{1, 0}}},
		{"negative episode id", whisparr.EpisodeListOptions{EpisodeIDs: []int{-4}}},
		{"empty episode list", whisparr.EpisodeListOptions{EpisodeIDs: []int{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			client := newDetailsClient(t, rejectHandler(t))
			if _, err := client.GetEpisodesWithOptions(context.Background(), tt.opts); err == nil {
				t.Error("expected error")
			}
		})
	}
}

// TestGetEpisodeDetailsInvalidID checks non-positive IDs fail before any request.
func TestGetEpisodeDetailsInvalidID(t *testing.T) {
	t.Parallel()
	for _, id := range []int{0, -1} {
		t.Run(fmt.Sprintf("id %d", id), func(t *testing.T) {
			t.Parallel()
			client := newDetailsClient(t, rejectHandler(t))
			if _, err := client.GetEpisodeDetails(context.Background(), id); err == nil {
				t.Error("expected error")
			}
		})
	}
}

// checkEpisodeBase verifies the embedded episode fields decoded from detailsBase.
func checkEpisodeBase(t *testing.T, got whisparr.Episode) {
	t.Helper()
	if got.ID != 42 || got.SeriesID != 7 || got.EpisodeFileID != 9 || got.TvdbID != 123456 || got.Title != "Episode One" {
		t.Errorf("episode = %+v", got)
	}
}

// checkSeries verifies the nested series presence and values.
func checkSeries(t *testing.T, s *whisparr.Series, want bool) {
	t.Helper()
	if (s != nil) != want {
		t.Errorf("series = %+v, want present=%v", s, want)
		return
	}
	if s != nil && (s.ID != 7 || s.Title != "Series One" || s.TvdbID != 555) {
		t.Errorf("series = %+v", s)
	}
}

// checkEpisodeFile verifies the nested episode file presence and values.
func checkEpisodeFile(t *testing.T, f *whisparr.EpisodeFile, want bool) {
	t.Helper()
	if (f != nil) != want {
		t.Errorf("episode file = %+v, want present=%v", f, want)
		return
	}
	if f != nil && (f.ID != 9 || f.Path != "/media/a.mkv") {
		t.Errorf("episode file = %+v", f)
	}
}

// TestGetEpisodeDetailsDecoding checks present, absent and null nested values.
func TestGetEpisodeDetailsDecoding(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		body       string
		wantSeries bool
		wantFile   bool
	}{
		{"present", detailsBody(detailsBase, detailsSeries, detailsFile), true, true},
		{"missing", detailsBody(detailsBase), false, false},
		{"null", detailsBody(detailsBase, `"series":null`, `"episodeFile":null`), false, false},
		{"series only", detailsBody(detailsBase, detailsSeries), true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			client := newDetailsClient(t, readHandler(t, "/api/v3/episode/42", "", tt.body))
			got, err := client.GetEpisodeDetails(context.Background(), 42)
			if err != nil {
				t.Fatalf("GetEpisodeDetails: %v", err)
			}
			checkEpisodeBase(t, got.Episode)
			checkSeries(t, got.Series, tt.wantSeries)
			checkEpisodeFile(t, got.EpisodeFile, tt.wantFile)
		})
	}
}

// TestEpisodeDetailsErrors checks HTTP and decoding errors are returned.
func TestEpisodeDetailsErrors(t *testing.T) {
	t.Parallel()
	calls := []struct {
		name string
		call func(*whisparr.Client) error
	}{
		{"details", func(c *whisparr.Client) error {
			_, err := c.GetEpisodeDetails(context.Background(), 42)
			return err
		}},
		{"list", func(c *whisparr.Client) error {
			_, err := c.GetEpisodesWithOptions(context.Background(), whisparr.EpisodeListOptions{SeriesID: 7})
			return err
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"http error", http.StatusInternalServerError, `{"message":"boom"}`},
		{"bad json", http.StatusOK, `{"id":`},
	}
	for _, c := range calls {
		for _, resp := range responses {
			t.Run(c.name+"/"+resp.name, func(t *testing.T) {
				t.Parallel()
				client := newDetailsClient(t, statusHandler(t, resp.status, resp.body))
				if err := c.call(client); err == nil {
					t.Error("expected error")
				}
			})
		}
	}
}

// TestUpdateEpisodeKeepsPayload covers read-modify-write from both read representations.
func TestUpdateEpisodeKeepsPayload(t *testing.T) {
	t.Parallel()
	readers := map[string]func(context.Context, *whisparr.Client, int) (*whisparr.Episode, error){
		"legacy": func(ctx context.Context, c *whisparr.Client, id int) (*whisparr.Episode, error) {
			return c.GetEpisode(ctx, id)
		},
		"details": func(ctx context.Context, c *whisparr.Client, id int) (*whisparr.Episode, error) {
			details, err := c.GetEpisodeDetails(ctx, id)
			if err != nil {
				return nil, err
			}
			return &details.Episode, nil
		},
	}
	for name, read := range readers {
		t.Run(name, func(t *testing.T) { t.Parallel(); checkEpisodeUpdate(t, read) })
	}
}

// checkEpisodeUpdate compares the edited episode to the published PUT body.
func checkEpisodeUpdate(t *testing.T, read func(context.Context, *whisparr.Client, int) (*whisparr.Episode, error)) {
	t.Helper()
	const uri = "/api/v3/episode/42"
	base, bodies, hits := newSequenceServer(t, []exchangeStep{
		{method: http.MethodGet, uri: uri, resp: detailsBody(detailsBase, detailsSeries, detailsFile)},
		{method: http.MethodPut, uri: uri, resp: detailsBody(detailsBase)},
	})
	client, err := whisparr.New(base, detailsKey)
	if err != nil {
		t.Fatal(err)
	}
	episode, err := read(t.Context(), client, 42)
	if err != nil {
		t.Fatal(err)
	}
	episode.Monitored = false
	if _, err := client.UpdateEpisode(t.Context(), episode); err != nil {
		t.Fatal(err)
	}
	assertEqual(t, "HTTP requests", hits.Load(), int32(2))
	got := mustUnmarshalJSON[map[string]any](t, bodies[1])
	want := mustUnmarshalJSON[map[string]any](t, wantPutJSON)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PUT fields = %v, want %v", got, want)
	}
}

// ExampleClient_GetEpisodeDetails shows reading an episode with nested series and file.
func ExampleClient_GetEpisodeDetails() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := writeDetailsJSON(w, detailsBody(detailsBase, detailsSeries, detailsFile)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client, err := whisparr.New(server.URL, detailsKey)
	if err != nil {
		return
	}
	details, err := client.GetEpisodeDetails(context.Background(), 42)
	if err != nil {
		return
	}
	fmt.Println(details.Title)
	if details.Series != nil {
		fmt.Println(details.Series.Title)
	}
	if details.EpisodeFile != nil {
		fmt.Println(details.EpisodeFile.Path)
	}
	// Output:
	// Episode One
	// Series One
	// /media/a.mkv
}

// ExampleClient_GetEpisodesWithOptions shows listing a series' episodes with their files.
func ExampleClient_GetEpisodesWithOptions() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.URL.RawQuery)
		if err := writeDetailsJSON(w, "["+detailsBody(detailsBase, detailsFile)+"]"); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client, err := whisparr.New(server.URL, detailsKey)
	if err != nil {
		return
	}
	eps, err := client.GetEpisodesWithOptions(context.Background(), whisparr.EpisodeListOptions{
		SeriesID:           7,
		IncludeEpisodeFile: true,
	})
	if err != nil {
		return
	}
	for _, ep := range eps {
		fmt.Println(ep.Title)
		if ep.EpisodeFile != nil {
			fmt.Println(ep.EpisodeFile.Path)
		}
	}
	// Output:
	// includeEpisodeFile=true&seriesId=7
	// Episode One
	// /media/a.mkv
}
