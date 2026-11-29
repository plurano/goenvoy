package whisparr_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/golusoris/goenvoy/arr/v2"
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

// detailsCall is one episode read replayed under failure, with the operation prefix it adds.
type detailsCall struct {
	name   string
	prefix string
	call   func(context.Context, *whisparr.Client) error
}

// detailsCalls lists the two episode reads that wrap shared helper errors.
func detailsCalls() []detailsCall {
	return []detailsCall{
		{"details", "whisparr: get episode details 42: ", func(ctx context.Context, c *whisparr.Client) error {
			_, err := c.GetEpisodeDetails(ctx, 42)
			return err
		}},
		{"list", "whisparr: list episodes with options: ", func(ctx context.Context, c *whisparr.Client) error {
			_, err := c.GetEpisodesWithOptions(ctx, whisparr.EpisodeListOptions{SeriesID: 7})
			return err
		}},
	}
}

// errorReplay is one failure mode and the typed cause it must leave reachable.
type errorReplay struct {
	name   string
	client func(*testing.T) *whisparr.Client
	cancel bool
	check  func(*testing.T, error)
}

// errorReplays lists HTTP, decode, transport and cancellation failures.
func errorReplays() []errorReplay {
	return []errorReplay{
		{"http error", statusClient(http.StatusInternalServerError, `{"message":"boom"}`), false, checkStatus500},
		{"bad json", statusClient(http.StatusOK, `{"id":`), false, func(t *testing.T, err error) {
			t.Helper()
			requireAs[*json.SyntaxError](t, err)
		}},
		{"network", droppingClient, false, func(t *testing.T, err error) {
			t.Helper()
			requireAs[*url.Error](t, err)
		}},
		{"canceled", func(t *testing.T) *whisparr.Client {
			t.Helper()
			return newDetailsClient(t, rejectHandler(t))
		}, true, checkCanceled},
	}
}

// statusClient returns a client factory whose server answers with status and body.
func statusClient(status int, body string) func(*testing.T) *whisparr.Client {
	return func(t *testing.T) *whisparr.Client {
		t.Helper()
		return newDetailsClient(t, statusHandler(t, status, body))
	}
}

// droppingURL returns an http URL whose port stays bound for the test and drops every connection.
// Why: a closed server's port can be taken by a parallel test's server, which then answers.
func droppingURL(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for range 256 {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()
	return "http://" + ln.Addr().String()
}

// droppingClient returns a client whose server closes every connection before answering.
func droppingClient(t *testing.T) *whisparr.Client {
	t.Helper()
	client, err := whisparr.New(droppingURL(t), detailsKey)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

// requireAs fails t unless the chain of err holds a T, and returns it.
func requireAs[T error](t *testing.T, err error) T {
	t.Helper()
	var target T
	if !errors.As(err, &target) {
		t.Fatalf("error %q holds no %T", err, target)
	}
	return target
}

// checkStatus500 requires the shared helper's *arr.APIError with status 500.
func checkStatus500(t *testing.T, err error) {
	t.Helper()
	if got := requireAs[*arr.APIError](t, err).StatusCode; got != http.StatusInternalServerError {
		t.Errorf("APIError.StatusCode = %d, want %d", got, http.StatusInternalServerError)
	}
}

// checkCanceled requires context.Canceled to stay reachable through errors.Is.
func checkCanceled(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("errors.Is(%q, context.Canceled) = false", err)
	}
}

// checkWrapped requires the operation prefix and keeps the API key out of the message.
func checkWrapped(t *testing.T, err error, prefix string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("error %q lacks operation prefix %q", err, prefix)
	}
	if strings.Contains(err.Error(), detailsKey) {
		t.Error("error text contains the API key")
	}
}

// TestEpisodeDetailsErrors replays each failure against both reads: the error carries the
// operation prefix and its typed cause stays reachable through errors.Is and errors.As.
func TestEpisodeDetailsErrors(t *testing.T) {
	t.Parallel()
	for _, c := range detailsCalls() {
		for _, r := range errorReplays() {
			t.Run(c.name+"/"+r.name, func(t *testing.T) {
				t.Parallel()
				ctx := t.Context()
				if r.cancel {
					var cancel context.CancelFunc
					ctx, cancel = context.WithCancel(ctx)
					cancel()
				}
				err := c.call(ctx, r.client(t))
				checkWrapped(t, err, c.prefix)
				r.check(t, err)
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
