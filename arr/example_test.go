package arr_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/golusoris/goenvoy/arr/v2"
)

// ExampleGetManualImportCandidates lists the files Sonarr offers for manual import of one season.
func ExampleGetManualImportCandidates() {
	// Why: go/doc builds the playable example only from names declared in this file.
	type importCandidate struct {
		Path string `json:"path"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"path":"/downloads/show.s01e01.mkv"}]`))
	}))
	defer srv.Close()

	c, err := arr.NewBaseClient(srv.URL, "key")
	if err != nil {
		fmt.Println(err)
		return
	}

	season := 1
	list, err := arr.GetManualImportCandidates[importCandidate](context.Background(), c, "/api/v3/manualimport", arr.ManualImportQuery{SeriesID: 3, SeasonNumber: &season})
	if err != nil {
		fmt.Println(err)
		return
	}

	for _, f := range list {
		fmt.Println(f.Path)
	}
	// Output:
	// /downloads/show.s01e01.mkv
}
