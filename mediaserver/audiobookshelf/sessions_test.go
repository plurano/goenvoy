package audiobookshelf_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"

	"github.com/golusoris/goenvoy/mediaserver/audiobookshelf/v2"
)

// queryInt returns the query parameter key as a number, or fallback when it is absent.
func queryInt(r *http.Request, key string, fallback int) int {
	if n, err := strconv.Atoi(r.URL.Query().Get(key)); err == nil {
		return n
	}
	return fallback
}

// sessionClient returns a client of a server that answers GET /api/sessions as
// SessionController.getAllWithUserData does for total stored sessions.
// change, when set, edits each payload before it is sent.
func sessionClient(t *testing.T, total int, change func(page int, payload map[string]any)) *audiobookshelf.Client {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/sessions" {
			t.Errorf("path = %q, want /api/sessions", r.URL.Path)
		}
		size, page := queryInt(r, "itemsPerPage", 10), queryInt(r, "page", 0)
		payload := map[string]any{
			"total": total, "numPages": (total + size - 1) / size, "page": page, "itemsPerPage": size,
			"sessions": sessionRows(page*size, min(total, (page+1)*size)),
		}
		if change != nil {
			change(page, payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	t.Cleanup(ts.Close)
	c, err := audiobookshelf.New(ts.URL, "test-token")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

// sessionRows returns the sessions s<from> up to, but not including, s<to>.
func sessionRows(from, to int) []map[string]any {
	rows := []map[string]any{}
	for i := from; i < to; i++ {
		rows = append(rows, map[string]any{"id": "s" + strconv.Itoa(i), "userId": "u1", "displayTitle": "Test Book"})
	}
	return rows
}

// checkSessionIDs fails the test unless got holds count sessions, s<first> and the ones after it in order.
func checkSessionIDs(t *testing.T, got []audiobookshelf.PlaybackSession, first, count int) {
	t.Helper()
	if len(got) != count {
		t.Fatalf("len(sessions) = %d, want %d", len(got), count)
	}
	for i := range got {
		if want := "s" + strconv.Itoa(first+i); got[i].ID != want {
			t.Fatalf("sessions[%d].ID = %q, want %q", i, got[i].ID, want)
		}
	}
}

// checkIncomplete fails the test unless got is empty and err is ErrIncompleteSessions with the text want.
func checkIncomplete(t *testing.T, got []audiobookshelf.PlaybackSession, err error, want string) {
	t.Helper()
	if !errors.Is(err, audiobookshelf.ErrIncompleteSessions) {
		t.Fatalf("err = %v, want ErrIncompleteSessions", err)
	}
	if err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
	if got != nil {
		t.Errorf("sessions = %d rows, want none next to an error", len(got))
	}
}

// checkSessionsError fails the test unless err is set and is an APIError exactly when isAPI is true.
func checkSessionsError(t *testing.T, err error, isAPI bool) {
	t.Helper()
	if err == nil {
		t.Fatal("err = nil, want an error")
	}
	var apiErr *audiobookshelf.APIError
	if errors.As(err, &apiErr) != isAPI {
		t.Errorf("err = %v, APIError wanted: %v", err, isAPI)
	}
}

// TestGetSessionsPage checks the rows and the page numbers of chosen pages, the last one and one past the end included.
func TestGetSessionsPage(t *testing.T) {
	t.Parallel()

	c := sessionClient(t, 11, nil)
	tests := []struct {
		name  string
		opts  *audiobookshelf.SessionsOptions
		first int
		want  audiobookshelf.SessionsPage
		rows  int
	}{
		{"server defaults", nil, 0, audiobookshelf.SessionsPage{Total: 11, NumPages: 2, ItemsPerPage: 10}, 10},
		{"last page", &audiobookshelf.SessionsOptions{Page: 1}, 10, audiobookshelf.SessionsPage{Total: 11, NumPages: 2, Page: 1, ItemsPerPage: 10}, 1},
		{"page size", &audiobookshelf.SessionsOptions{Page: 2, ItemsPerPage: 4}, 8, audiobookshelf.SessionsPage{Total: 11, NumPages: 3, Page: 2, ItemsPerPage: 4}, 3},
		{"past the end", &audiobookshelf.SessionsOptions{Page: 9}, 0, audiobookshelf.SessionsPage{Total: 11, NumPages: 2, Page: 9, ItemsPerPage: 10}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := c.GetSessionsPage(context.Background(), tt.opts)
			if err != nil {
				t.Fatal(err)
			}
			checkSessionIDs(t, got.Sessions, tt.first, tt.rows)
			got.Sessions = nil
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("page = %+v, want %+v", *got, tt.want)
			}
		})
	}
}

// TestGetSessionsPageQuery checks which options reach the server as query parameters.
func TestGetSessionsPageQuery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts *audiobookshelf.SessionsOptions
		want string
	}{
		{"no options", nil, ""},
		{"zero options", &audiobookshelf.SessionsOptions{}, ""},
		{"values below the range", &audiobookshelf.SessionsOptions{Page: -1, ItemsPerPage: -5}, ""},
		{"all options", &audiobookshelf.SessionsOptions{
			Page: 2, ItemsPerPage: 50, Sort: "startTime", Desc: true, UserID: "6f1c2d3e-0000-4000-8000-000000000001",
		}, "desc=1&itemsPerPage=50&page=2&sort=startTime&user=6f1c2d3e-0000-4000-8000-000000000001"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			queries := make(chan string, 1)
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				queries <- r.URL.RawQuery
				_, _ = w.Write([]byte(`{"total":0,"numPages":0,"page":0,"itemsPerPage":10,"sessions":[]}`))
			}))
			defer ts.Close()
			c, err := audiobookshelf.New(ts.URL, "test-token")
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			if _, err := c.GetSessionsPage(context.Background(), tt.opts); err != nil {
				t.Fatal(err)
			}
			if got := <-queries; got != tt.want {
				t.Errorf("query = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestGetAllSessions checks that every session arrives once and in order for totals around the page size.
func TestGetAllSessions(t *testing.T) {
	t.Parallel()

	for _, total := range []int{0, 1, 11, 100, 101, 250} {
		t.Run(strconv.Itoa(total), func(t *testing.T) {
			t.Parallel()
			got, err := sessionClient(t, total, nil).GetAllSessions(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			checkSessionIDs(t, got, 0, total)
		})
	}
}

// TestGetAllSessionsPages checks servers with small pages, a row that moves between pages and a new row.
func TestGetAllSessionsPages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change func(page int, payload map[string]any)
		want   int
	}{
		{"server caps the page at 10 rows", func(page int, payload map[string]any) {
			payload["total"], payload["numPages"], payload["itemsPerPage"] = 11, 2, 10
			payload["sessions"] = sessionRows(page*10, min(11, (page+1)*10))
		}, 11},
		{"a row moves to the next page during the read", func(page int, payload map[string]any) {
			payload["total"], payload["numPages"] = 150, 2
			payload["sessions"] = sessionRows(max(0, page*100-1), min(150, (page+1)*100))
		}, 150},
		{"a session is added during the read", func(page int, payload map[string]any) {
			payload["total"], payload["numPages"] = 100+page, 1+page
			payload["sessions"] = sessionRows(page*100, 100+page)
			if page == 0 {
				payload["numPages"] = 2
			}
		}, 101},
		{"the last page is the last one the bound allows", func(page int, payload map[string]any) {
			payload["total"], payload["numPages"] = 1000, 1000
			payload["sessions"] = sessionRows(page, page+1)
		}, 1000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := sessionClient(t, 0, tt.change).GetAllSessions(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			checkSessionIDs(t, got, 0, tt.want)
		})
	}
}

// TestGetAllSessionsOrder checks that the read sorts by creation time, which does not change while a session plays.
func TestGetAllSessionsOrder(t *testing.T) {
	t.Parallel()

	queries := make(chan string, 1)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries <- r.URL.RawQuery
		_, _ = w.Write([]byte(`{"total":0,"numPages":0,"page":0,"itemsPerPage":100,"sessions":[]}`))
	}))
	defer ts.Close()
	c, err := audiobookshelf.New(ts.URL, "test-token")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := c.GetAllSessions(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got, want := <-queries, "itemsPerPage=100&sort=createdAt"; got != want {
		t.Errorf("query = %q, want %q", got, want)
	}
}

// TestGetAllSessionsIncomplete checks that a read that cannot be complete fails instead of returning part of the sessions.
func TestGetAllSessionsIncomplete(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		total  int
		change func(page int, payload map[string]any)
		want   string
	}{
		{"repeated page", 250, func(_ int, payload map[string]any) {
			payload["sessions"] = sessionRows(0, 100)
		}, "audiobookshelf: get all sessions: page 1 holds no new session: not every session was read"},
		{"empty page before the end", 250, func(page int, payload map[string]any) {
			if page == 1 {
				payload["sessions"] = sessionRows(0, 0)
			}
		}, "audiobookshelf: get all sessions: read 100 of 250: not every session was read"},
		{"rows missing on the last page", 150, func(page int, payload map[string]any) {
			if page == 1 {
				payload["sessions"] = sessionRows(100, 101)
			}
		}, "audiobookshelf: get all sessions: read 101 of 150: not every session was read"},
		{"a session is deleted during the read", 0, func(page int, payload map[string]any) {
			payload["total"], payload["numPages"] = 150-page, 2
			payload["sessions"] = sessionRows(page*101, 100+page*50)
		}, "audiobookshelf: get all sessions: total fell from 150 to 149: not every session was read"},
		{"a deletion leaves the last page empty", 0, func(page int, payload map[string]any) {
			payload["total"], payload["numPages"] = 101-page, 2-page
			payload["sessions"] = sessionRows(page*101, 100+page)
		}, "audiobookshelf: get all sessions: total fell from 101 to 100: not every session was read"},
		{"more pages than the bound", 0, func(page int, payload map[string]any) {
			payload["total"], payload["numPages"] = page+2, page+2
			payload["sessions"] = sessionRows(page, page+1)
		}, "audiobookshelf: get all sessions: more than 1000 pages: not every session was read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := sessionClient(t, tt.total, tt.change).GetAllSessions(context.Background())
			checkIncomplete(t, got, err, tt.want)
		})
	}
}

// TestSessionsErrors checks that a refused request and a broken body reach the caller as errors.
func TestSessionsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status int
		body   string
		isAPI  bool
	}{
		{"not an admin", http.StatusNotFound, "Not Found", true},
		{"broken body", http.StatusOK, `{"sessions":`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer ts.Close()
			c, err := audiobookshelf.New(ts.URL, "test-token")
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			_, err = c.GetSessions(context.Background())
			checkSessionsError(t, err, tt.isAPI)
			_, err = c.GetAllSessions(context.Background())
			checkSessionsError(t, err, tt.isAPI)
		})
	}
}
