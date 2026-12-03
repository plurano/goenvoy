package radarr_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golusoris/goenvoy/arr/radarr"
	"github.com/golusoris/goenvoy/arr/v2"
)

// statusCase is one Radarr v7 reply: the request line the client must send and the status and body it gets back.
type statusCase struct {
	name, method, uri string
	status            int
	body              string
	call              func(t *testing.T, c *radarr.Client) error
	wantErrStatus     int
}

// v7StatusCases lists the v7 success codes the client must accept and the codes it must reject.
func v7StatusCases() []statusCase {
	return []statusCase{
		{
			name: "send command 200 boundary", method: http.MethodPost, uri: "/api/v3/command",
			status: http.StatusOK, body: `{"id":3,"status":"started"}`, call: sendCommand(3, "started"),
		},
		{
			name: "send command 201", method: http.MethodPost, uri: "/api/v3/command",
			status: http.StatusCreated, body: `{"id":42,"name":"RefreshMovie","status":"queued"}`,
			call: sendCommand(42, "queued"),
		},
		{
			name: "add movie 201", method: http.MethodPost, uri: "/api/v3/movie",
			status: http.StatusCreated, body: `{"id":5,"title":"Inception","tmdbId":27205}`, call: addMovie,
		},
		{
			name: "update movie 202", method: http.MethodPut, uri: "/api/v3/movie/5?moveFiles=false",
			status: http.StatusAccepted, body: `{"id":5,"title":"Inception (2010)"}`, call: updateMovie,
		},
		{
			name: "test indexer 204", method: http.MethodPost, uri: "/api/v3/indexer/test",
			status: http.StatusNoContent, call: testIndexer,
		},
		{
			name: "test download client 204", method: http.MethodPost, uri: "/api/v3/downloadclient/test",
			status: http.StatusNoContent, call: testDownloadClient,
		},
		{
			name: "send command 299 boundary", method: http.MethodPost, uri: "/api/v3/command",
			status: 299, body: `{"id":7}`, call: sendCommand(7, ""),
		},
		{
			name: "send command 300 rejected", method: http.MethodPost, uri: "/api/v3/command",
			status: http.StatusMultipleChoices, body: `{"message":"choose"}`, call: sendRefresh,
			wantErrStatus: http.StatusMultipleChoices,
		},
		{
			name: "test indexer 400 rejected", method: http.MethodPost, uri: "/api/v3/indexer/test",
			status: http.StatusBadRequest, body: `[{"propertyName":"BaseUrl","errorMessage":"Unable to connect"}]`,
			call: testIndexer, wantErrStatus: http.StatusBadRequest,
		},
		{
			name: "test download client 500 rejected", method: http.MethodPost, uri: "/api/v3/downloadclient/test",
			status: http.StatusInternalServerError, body: `{"message":"boom"}`,
			call: testDownloadClient, wantErrStatus: http.StatusInternalServerError,
		},
	}
}

// statusServer starts a Radarr stub that checks the request line and answers with tc.status and tc.body.
func statusServer(t *testing.T, tc statusCase) *radarr.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != tc.method || r.URL.RequestURI() != tc.uri {
			t.Errorf("request = %s %s; want %s %s", r.Method, r.URL.RequestURI(), tc.method, tc.uri)
		}
		if tc.body != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(tc.status)
		if tc.body == "" {
			return
		}
		if _, err := io.WriteString(w, tc.body); err != nil {
			t.Errorf("write body: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := radarr.New(srv.URL, "test-key")
	if err != nil {
		t.Fatalf("radarr.New: %v", err)
	}
	return c
}

// sendCommand returns a call that sends RefreshMovie and checks the decoded command ID and status.
func sendCommand(wantID int, wantStatus string) func(t *testing.T, c *radarr.Client) error {
	return func(t *testing.T, c *radarr.Client) error {
		t.Helper()
		got, err := c.SendCommand(t.Context(), arr.CommandRequest{Name: "RefreshMovie"})
		if err != nil {
			return err
		}
		if got == nil || got.ID != wantID || got.Status != wantStatus {
			t.Errorf("SendCommand = %+v; want ID %d and status %q", got, wantID, wantStatus)
		}
		return nil
	}
}

// sendRefresh sends RefreshMovie for rows that expect an error, so it checks no decoded value.
func sendRefresh(t *testing.T, c *radarr.Client) error {
	t.Helper()
	_, err := c.SendCommand(t.Context(), arr.CommandRequest{Name: "RefreshMovie"})
	return err
}

// addMovie adds Inception and checks the decoded movie ID.
func addMovie(t *testing.T, c *radarr.Client) error {
	t.Helper()
	got, err := c.AddMovie(t.Context(), &radarr.Movie{Title: "Inception", TmdbID: 27205})
	if err != nil {
		return err
	}
	if got == nil || got.ID != 5 {
		t.Errorf("AddMovie = %+v; want ID 5", got)
	}
	return nil
}

// updateMovie renames movie 5 without moving files and checks the decoded title.
func updateMovie(t *testing.T, c *radarr.Client) error {
	t.Helper()
	got, err := c.UpdateMovie(t.Context(), &radarr.Movie{ID: 5, Title: "Inception (2010)"}, false)
	if err != nil {
		return err
	}
	if got == nil || got.Title != "Inception (2010)" {
		t.Errorf("UpdateMovie = %+v; want title %q", got, "Inception (2010)")
	}
	return nil
}

// testIndexer sends an indexer test, which Radarr v7 answers without a body.
func testIndexer(t *testing.T, c *radarr.Client) error {
	t.Helper()
	return c.TestIndexer(t.Context(), &arr.ProviderResource{Name: "idx"})
}

// testDownloadClient sends a download client test, which Radarr v7 answers without a body.
func testDownloadClient(t *testing.T, c *radarr.Client) error {
	t.Helper()
	return c.TestDownloadClient(t.Context(), &arr.ProviderResource{Name: "dl"})
}

// TestV7SuccessStatuses checks that the client accepts the 2xx codes Radarr v7 sends (201, 202, 204, bounded by
// 200 and 299) and rejects 300, 400 and 500 with an APIError that keeps the status and body.
func TestV7SuccessStatuses(t *testing.T) {
	t.Parallel()
	for _, tc := range v7StatusCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.call(t, statusServer(t, tc))
			if tc.wantErrStatus == 0 {
				if err != nil {
					t.Errorf("error = %v; want nil", err)
				}
				return
			}
			var apiErr *arr.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.wantErrStatus || string(apiErr.Body) != tc.body {
				t.Errorf("error = %v; want *arr.APIError with status %d and body %s", err, tc.wantErrStatus, tc.body)
			}
		})
	}
}
