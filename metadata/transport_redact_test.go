package metadata_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
)

// TestTransportErrorKeepsKeyOut checks that a failed connection never puts the query key into the error text.
func TestTransportErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "transport-probe-key-7f3a"
	// Why: port 0 never accepts a connection, while the port of a closed test server can be taken by a parallel test's server.
	closed := "http://127.0.0.1:0"
	c := metadata.NewBaseClient(closed+"/?apikey="+key, "metadata")
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "raw", call: func(ctx context.Context) error {
			_, _, err := c.DoRaw(ctx, http.MethodGet, "", http.NoBody)
			return err
		}},
		{name: "raw-url", call: func(ctx context.Context) error {
			_, _, err := c.DoRawURL(ctx, http.MethodGet, closed+"/?apikey="+key, http.NoBody)
			return err
		}},
		{name: "json", call: func(ctx context.Context) error {
			var out map[string]any
			return c.Get(ctx, "", &out)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := tt.call(ctx)
			if err == nil {
				t.Fatal("expected a transport error")
			}
			if strings.Contains(err.Error(), key) {
				t.Errorf("error leaks the key: %v", err)
			}
			if !strings.HasPrefix(err.Error(), "metadata: ") {
				t.Errorf("error lacks the module prefix: %v", err)
			}
		})
	}
}
