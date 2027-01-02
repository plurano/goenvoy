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

// newTestServer returns a client of a test server that answers with handler.
func newTestServer(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)
	c, err := New(ts.URL, "test-api-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

// liveRoutes returns the routes of Kavita 0.9.2 that the client uses with answers of a live server, cut to the fields in use.
func liveRoutes() map[string]string {
	return map[string]string{
		"GET /api/Account":                           `{"id":1,"username":"tester"}`,
		"GET /api/Library/libraries":                 `[{"id":1,"name":"Library one","type":0,"folders":["/data/one","/data/more"]},{"id":2,"name":"Library two","type":0,"folders":[]}]`,
		"GET /api/Library?libraryId=2":               `{"id":2,"name":"Library two","type":0,"folders":["/data/two"]}`,
		"POST /api/ReadingList/lists":                `[{"id":1,"title":"Planted list","summary":"","promoted":false,"itemCount":0}]`,
		"GET /api/Server/server-info-slim":           `{"installId":"fab505f9","isDocker":true,"isWindows":false,"kavitaVersion":"0.9.2.0"}`,
		"GET /api/Search/search?queryString=Planted": `{"libraries":[],"series":[{"seriesId":7,"name":"Planted Alpha","originalName":"Planted Alpha","sortName":"Planted Alpha","format":1,"libraryName":"Library one","libraryId":1}],"collections":[],"readingLists":[{"id":1,"title":"Planted list"}]}`,
	}
}

// kavitaHandler answers as Kavita does: it takes the key from the X-Api-Key header only and knows no other route.
func kavitaHandler(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Api-Key") != "test-api-key" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	answer, ok := liveRoutes()[r.Method+" "+r.URL.RequestURI()]
	if !ok {
		http.Error(w, "no such route: "+r.URL.RequestURI(), http.StatusNotFound)
		return
	}
	_, _ = w.Write([]byte(answer))
}

// TestAuthenticate checks that a valid key passes and that the error for a wrong one does not hold the key.
func TestAuthenticate(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, kavitaHandler)
	if err := c.Authenticate(context.Background()); err != nil {
		t.Fatal(err)
	}
	bad, err := New(c.baseURL, "wrong-secret-key")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = bad.Authenticate(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("err = %v, want an APIError with status 401", err)
	}
	if strings.Contains(err.Error(), "wrong-secret-key") {
		t.Error("error holds the API key")
	}
}

// TestUnreachableServerHidesKey checks that the error of a failed connection does not hold the key.
func TestUnreachableServerHidesKey(t *testing.T) {
	t.Parallel()

	fail := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})
	c, err := New("http://localhost", "wrong-secret-key", WithHTTPClient(&http.Client{Transport: fail}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = c.Authenticate(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "wrong-secret-key") {
		t.Error("error holds the API key")
	}
}

// roundTripFunc is a function that serves as an [http.RoundTripper].
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f.
func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestKeyStaysInHeader checks that a request carries the key once, in its header, and no session token.
func TestKeyStaysInHeader(t *testing.T) {
	t.Parallel()

	requests := make(chan http.Header, 1)
	uris := make(chan string, 1)
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Header.Clone()
		uris <- r.URL.RequestURI()
		_, _ = w.Write([]byte("[]"))
	})
	if _, err := c.GetLibraries(context.Background()); err != nil {
		t.Fatal(err)
	}
	header := <-requests
	if got := header.Get("X-Api-Key"); got != "test-api-key" {
		t.Errorf("X-Api-Key = %q, want the key", got)
	}
	if got := header.Get("Authorization"); got != "" {
		t.Errorf("Authorization = %q, want none", got)
	}
	if strings.Contains(<-uris, "test-api-key") {
		t.Error("URL holds the API key")
	}
}

// TestGetLibraries checks the route and that the first folder becomes the path.
func TestGetLibraries(t *testing.T) {
	t.Parallel()

	libs, err := newTestServer(t, kavitaHandler).GetLibraries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []Library{{ID: 1, Name: "Library one", FolderPath: "/data/one"}, {ID: 2, Name: "Library two"}}
	if !slices.Equal(libs, want) {
		t.Errorf("libraries = %+v, want %+v", libs, want)
	}
}

// TestGetLibrary checks that the ID goes into the query, where Kavita reads it.
func TestGetLibrary(t *testing.T) {
	t.Parallel()

	lib, err := newTestServer(t, kavitaHandler).GetLibrary(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := (Library{ID: 2, Name: "Library two", FolderPath: "/data/two"}); *lib != want {
		t.Errorf("library = %+v, want %+v", *lib, want)
	}
}

// TestUnknownID checks that the empty 204 answer of Kavita for an unknown ID is an error.
func TestUnknownID(t *testing.T) {
	t.Parallel()

	// Why: the status depends on the version of Kavita and on whether the user is an admin.
	for _, status := range []int{http.StatusNoContent, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()
			c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
			_, libErr := c.GetLibrary(context.Background(), 99)
			_, seriesErr := c.GetOneSeries(context.Background(), 99)
			_, chapterErr := c.GetChapter(context.Background(), 99)
			for _, err := range []error{libErr, seriesErr, chapterErr} {
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.StatusCode != status {
					t.Errorf("err = %v, want an APIError with status %d", err, status)
				} else if apiErr.Body != "" {
					t.Errorf("Body = %q, want the empty body of the answer", apiErr.Body)
				}
			}
		})
	}
}

// TestGetVolumesUnknownID checks both answers of Kavita for an unknown series: an empty list and status 404.
func TestGetVolumesUnknownID(t *testing.T) {
	t.Parallel()

	empty := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("[]")) })
	if vols, err := empty.GetVolumes(context.Background(), 99); err != nil || len(vols) != 0 {
		t.Errorf("GetVolumes = %v, %v, want an empty list", vols, err)
	}
	refused := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	_, err := refused.GetVolumes(context.Background(), 99)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("err = %v, want an APIError with status 404", err)
	}
}

// TestRowErrors checks that the methods that convert rows pass on a refusal.
func TestRowErrors(t *testing.T) {
	t.Parallel()

	c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) })
	ctx := context.Background()
	calls := map[string]func() error{
		"GetLibraries":  func() error { _, err := c.GetLibraries(ctx); return err },
		"GetLibrary":    func() error { _, err := c.GetLibrary(ctx, 2); return err },
		"GetServerInfo": func() error { _, err := c.GetServerInfo(ctx); return err },
		"Search":        func() error { _, err := c.Search(ctx, "Planted"); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var apiErr *APIError
			if err := call(); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
				t.Errorf("err = %v, want an APIError with status 403", err)
			}
		})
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

// filterSeries answers POST /api/Series/v2 for filters that hold only Equal statements on the Libraries field.
// Without a statement it returns all series, as Kavita does.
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
// It rejects any other statement; Kavita would apply the filter of that field instead.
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

// TestGetReadingLists checks the route of the reading lists.
func TestGetReadingLists(t *testing.T) {
	t.Parallel()

	rls, err := newTestServer(t, kavitaHandler).GetReadingLists(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rls) != 1 || rls[0].Title != "Planted list" {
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

// TestGetServerInfo checks the route and that kavitaVersion becomes the version.
func TestGetServerInfo(t *testing.T) {
	t.Parallel()

	info, err := newTestServer(t, kavitaHandler).GetServerInfo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := (ServerInfo{Version: "0.9.2.0", InstallID: "fab505f9"}); *info != want {
		t.Errorf("server info = %+v, want %+v", *info, want)
	}
}

// TestSearch checks that a series in the result keeps its ID.
func TestSearch(t *testing.T) {
	t.Parallel()

	sr, err := newTestServer(t, kavitaHandler).Search(context.Background(), "Planted")
	if err != nil {
		t.Fatal(err)
	}
	if len(sr.Series) != 1 || sr.Series[0].ID != 7 || sr.Series[0].Name != "Planted Alpha" || sr.Series[0].LibraryID != 1 {
		t.Errorf("series = %+v, want Planted Alpha with ID 7", sr.Series)
	}
	if len(sr.ReadingLists) != 1 || sr.ReadingLists[0].ID != 1 {
		t.Errorf("reading lists = %+v, want one with ID 1", sr.ReadingLists)
	}
}

// TestAPIError checks the status code, body and text of an APIError with and without a body.
func TestAPIError(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		body, want string
	}{
		"with body":  {"forbidden", "kavita: 403 Forbidden: forbidden"},
		"empty body": {"", "kavita: 403 Forbidden"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newTestServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(tc.body))
			})
			_, err := c.GetLibraries(context.Background())
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
				t.Fatalf("err = %v, want an APIError with status 403", err)
			}
			if apiErr.Body != tc.body || apiErr.Error() != tc.want {
				t.Errorf("Body = %q, Error() = %q, want %q and %q", apiErr.Body, apiErr.Error(), tc.body, tc.want)
			}
		})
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
