package navidrome_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/mediaserver/navidrome/v2"
)

// TestTransportErrorKeepsKeyOut checks that a failed connection keeps the username, token and salt out of the error chain.
func TestTransportErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "transport-probe-key-7f3a"
	// Why: port 0 never accepts a connection, while the port of a closed test server can be taken by a parallel test's server.
	closed := "http://127.0.0.1:0"
	c, err := navidrome.New(closed, key, "password", navidrome.WithHTTPClient(recordingClient(t)))
	if err != nil {
		t.Fatal("client creation failed")
	}
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "genres", call: func(ctx context.Context) error {
			_, err := c.GetGenres(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var record requestRecord
			ctx = context.WithValue(ctx, requestRecordKey{}, &record)
			err := tt.call(ctx)
			if err == nil {
				t.Fatal("expected a transport error")
			}
			assertNoKeyInChain(t, err, key, record.query)
			if !strings.HasPrefix(err.Error(), "navidrome: ") {
				t.Errorf("error lacks the module prefix: %v", err)
			}
		})
	}
}
