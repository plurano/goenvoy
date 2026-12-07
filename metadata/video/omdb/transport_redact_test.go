package omdb_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/video/omdb"
)

// TestTransportErrorKeepsKeyOut checks that a failed connection never puts the API key into the error text.
func TestTransportErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "transport-probe-key-7f3a"
	srv := httptest.NewServer(http.NotFoundHandler())
	closed := srv.URL
	srv.Close()
	c := omdb.New(key, metadata.WithBaseURL(closed))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := c.GetByIMDbID(ctx, "tt0000001", omdb.PlotShort)
	if err == nil {
		t.Fatal("expected a transport error")
	}
	if strings.Contains(err.Error(), key) {
		t.Errorf("error leaks the key: %v", err)
	}
	if !strings.HasPrefix(err.Error(), "omdb: ") {
		t.Errorf("error lacks the module prefix: %v", err)
	}
}
