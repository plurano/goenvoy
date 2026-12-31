package kavita

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)
	c, err := New(ts.URL, "test-api-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.token = "test-token"
	return c
}

func TestAuthenticate(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/Plugin/authenticate" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["apiKey"] != "test-api-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"token": "jwt-token-123"})
	}))
	defer ts.Close()

	c, err := New(ts.URL, "test-api-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c.Authenticate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.token != "jwt-token-123" {
		t.Fatalf("unexpected token: %s", c.token)
	}
}

func TestAutoAuthenticate(t *testing.T) {
	t.Parallel()

	calls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/Plugin/authenticate" {
			calls++
			json.NewEncoder(w).Encode(map[string]string{"token": "auto-token"})
			return
		}
		if r.Header.Get("Authorization") != "Bearer auto-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode([]Library{{ID: 1, Name: "Manga"}})
	}))
	defer ts.Close()

	c, err := New(ts.URL, "test-api-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	libs, err := c.GetLibraries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 auth call, got %d", calls)
	}
	if len(libs) != 1 || libs[0].Name != "Manga" {
		t.Fatalf("unexpected libraries: %+v", libs)
	}
}

func TestAuthorizationHeader(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode([]Library{{ID: 1, Name: "Comics"}})
	})

	libs, err := c.GetLibraries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(libs) != 1 || libs[0].Name != "Comics" {
		t.Fatalf("unexpected libraries: %+v", libs)
	}
}

func TestGetLibraries(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode([]Library{{ID: 1, Name: "Comics"}, {ID: 2, Name: "Manga"}})
	})

	libs, err := c.GetLibraries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(libs) != 2 || libs[0].Name != "Comics" {
		t.Fatalf("unexpected libraries: %+v", libs)
	}
}

func TestGetLibrary(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(Library{ID: 1, Name: "Manga"})
	})

	lib, err := c.GetLibrary(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if lib.Name != "Manga" {
		t.Fatalf("unexpected library: %+v", lib)
	}
}

func TestScanLibrary(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	if err := c.ScanLibrary(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}

// filterSeries answers POST /api/Series/v2 as SeriesRepository.ApplyLibraryFilter does:
// it keeps the libraries named by an Equal statement on the Libraries field, and all series without one.
func filterSeries(t *testing.T, stored []Series) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/Series/v2" {
			t.Errorf("request = %s %s, want POST /api/Series/v2", r.Method, r.URL.Path)
		}
		var filter struct {
			Statements []map[string]any `json:"statements"`
		}
		if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
			t.Errorf("decode filter: %v", err)
		}
		json.NewEncoder(w).Encode(slices.DeleteFunc(slices.Clone(stored), func(s Series) bool {
			return !matchesLibrary(filter.Statements, s.LibraryID)
		}))
	}
}

// matchesLibrary reports whether every statement asks for the library with the given ID.
func matchesLibrary(statements []map[string]any, libraryID int) bool {
	for _, s := range statements {
		if s["field"] != 19.0 || s["comparison"] != 0.0 || s["value"] != strconv.Itoa(libraryID) {
			return false
		}
	}
	return true
}

// TestGetSeries checks that only the series of the requested library come back.
func TestGetSeries(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, filterSeries(t, []Series{
		{ID: 1, Name: "One Piece", LibraryID: 1},
		{ID: 2, Name: "Saga", LibraryID: 2},
		{ID: 3, Name: "Naruto", LibraryID: 1},
	}))
	tests := []struct {
		name      string
		libraryID int
		want      []int
	}{
		{"library with two series", 1, []int{1, 3}},
		{"library with one series", 2, []int{2}},
		{"unknown library", 12, []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			series, err := c.GetSeries(context.Background(), tt.libraryID)
			if err != nil {
				t.Fatal(err)
			}
			got := []int{}
			for i := range series {
				got = append(got, series[i].ID)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("series IDs = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestGetSeriesBody checks the request body against the fields that SeriesFilterV2Dto requires.
func TestGetSeriesBody(t *testing.T) {
	t.Parallel()

	bodies := make(chan string, 1)
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		bodies <- strings.TrimSpace(string(data))
		_, _ = w.Write([]byte("[]"))
	})
	if _, err := c.GetSeries(context.Background(), 7); err != nil {
		t.Fatal(err)
	}
	want := `{"id":0,"statements":[{"comparison":0,"field":19,"value":"7"}],"combination":1,"entityType":0,"limitTo":0}`
	if got := <-bodies; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}

// TestGetSeriesError checks that a refused request reaches the caller as an error.
func TestGetSeriesError(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	})
	_, err := c.GetSeries(context.Background(), 1)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want an APIError", err)
	}
}

func TestGetOneSeries(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(Series{ID: 1, Name: "Naruto"})
	})

	s, err := c.GetOneSeries(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "Naruto" {
		t.Fatalf("unexpected series: %+v", s)
	}
}

func TestGetVolumes(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode([]Volume{{ID: 1, Name: "Volume 1", SeriesID: 1}})
	})

	vols, err := c.GetVolumes(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(vols) != 1 || vols[0].Name != "Volume 1" {
		t.Fatalf("unexpected volumes: %+v", vols)
	}
}

func TestGetChapter(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(Chapter{ID: 1, Title: "Chapter 1", Number: "1"})
	})

	ch, err := c.GetChapter(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if ch.Title != "Chapter 1" {
		t.Fatalf("unexpected chapter: %+v", ch)
	}
}

func TestGetCollections(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode([]Collection{{ID: 1, Title: "Favorites"}})
	})

	cols, err := c.GetCollections(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 || cols[0].Title != "Favorites" {
		t.Fatalf("unexpected collections: %+v", cols)
	}
}

func TestGetReadingLists(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode([]ReadingList{{ID: 1, Title: "To Read"}})
	})

	rls, err := c.GetReadingLists(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rls) != 1 || rls[0].Title != "To Read" {
		t.Fatalf("unexpected reading lists: %+v", rls)
	}
}

func TestGetUsers(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode([]User{{ID: 1, Username: "admin", Email: "admin@example.com"}})
	})

	users, err := c.GetUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || users[0].Username != "admin" {
		t.Fatalf("unexpected users: %+v", users)
	}
}

func TestGetServerInfo(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(ServerInfo{Version: "0.7.0", Os: "linux"})
	})

	info, err := c.GetServerInfo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.Version != "0.7.0" {
		t.Fatalf("unexpected server info: %+v", info)
	}
}

func TestSearch(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(SearchResult{
			Series: []Series{{ID: 1, Name: "Bleach"}},
		})
	})

	sr, err := c.Search(context.Background(), "Bleach")
	if err != nil {
		t.Fatal(err)
	}
	if len(sr.Series) != 1 || sr.Series[0].Name != "Bleach" {
		t.Fatalf("unexpected search result: %+v", sr)
	}
}

func TestAPIError(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	})

	_, err := c.GetLibraries(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("unexpected status code: %d", apiErr.StatusCode)
	}
}

func TestWithHTTPClient(t *testing.T) {
	t.Parallel()

	custom := &http.Client{}
	c, err := New("http://localhost", "key", WithHTTPClient(custom))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.http != custom {
		t.Fatal("custom HTTP client not set")
	}
}

func TestWithUserAgent(t *testing.T) {
	t.Parallel()

	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{})
	}))
	defer ts.Close()

	c, err := New(ts.URL, "key", WithUserAgent("myapp/1.2.3"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.token = "t"
	if _, err := c.GetLibraries(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gotUA != "myapp/1.2.3" {
		t.Errorf("User-Agent = %q, want %q", gotUA, "myapp/1.2.3")
	}
}

func TestNew_invalidURL(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, url string
	}{
		{"empty", ""},
		{"malformed", "://x"},
		{"ftp", "ftp://x"},
		{"no-scheme", "no-scheme"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c, err := New(tc.url, "k")
			if err == nil {
				t.Fatal("expected error")
			}
			if c != nil {
				t.Fatal("expected nil client")
			}
		})
	}
}
