package googlebooks_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/book/googlebooks/v2"
)

// TestTransportErrorKeepsKeyOut checks that a failed connection never puts the API key into the error text.
func TestTransportErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "transport-probe-key-7f3a"
	// Why: port 0 never accepts a connection, while the port of a closed test server can be taken by a parallel test's server.
	closed := "http://127.0.0.1:0"
	c := googlebooks.New(key, metadata.WithBaseURL(closed))
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "search", call: func(ctx context.Context) error {
			_, err := c.Search(ctx, "dune")
			return err
		}},
		{name: "post", call: func(ctx context.Context) error {
			return c.AddVolumeToBookshelf(ctx, 1, "vol1")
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
			if !strings.HasPrefix(err.Error(), "googlebooks: ") {
				t.Errorf("error lacks the module prefix: %v", err)
			}
		})
	}
}
