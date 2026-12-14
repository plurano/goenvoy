package retroachievements_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/game/retroachievements"
)

// TestTransportErrorKeepsKeyOut checks that a failed connection never puts the API key into the error text.
func TestTransportErrorKeepsKeyOut(t *testing.T) {
	t.Parallel()
	const key = "transport-probe-key-7f3a"
	// Why: port 0 never accepts a connection, while the port of a closed test server can be taken by a parallel test's server.
	closed := "http://127.0.0.1:0"
	c := retroachievements.New(key, metadata.WithBaseURL(closed))
	tests := []struct {
		name string
		call func(ctx context.Context) error
	}{
		{name: "game", call: func(ctx context.Context) error {
			_, err := c.GetGame(ctx, 1)
			return err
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
			if !strings.HasPrefix(err.Error(), "retroachievements: ") {
				t.Errorf("error lacks the module prefix: %v", err)
			}
		})
	}
}
