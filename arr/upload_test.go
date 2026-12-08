package arr_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/golusoris/goenvoy/arr/v2"
)

// TestBaseClient_UploadReader checks that Upload refuses a nil reader before any request and still sends an empty one.
func TestBaseClient_UploadReader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		data     io.Reader
		wantErr  string
		wantHits int32
	}{
		{name: "nil reader", data: nil, wantErr: "arr: upload: nil file data", wantHits: 0},
		{name: "empty reader", data: strings.NewReader(""), wantHits: 1},
		{name: "content", data: strings.NewReader("fake-zip-content"), wantHits: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits.Add(1)
				w.WriteHeader(http.StatusOK)
			}))
			defer srv.Close()

			c, err := arr.NewBaseClient(srv.URL, "test-key")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			err = c.Upload(context.Background(), "/api/v3/system/backup/restore", "file", "backup.zip", tt.data)
			if got := errText(err); got != tt.wantErr {
				t.Fatalf("Upload error = %q, want %q", got, tt.wantErr)
			}
			if got := hits.Load(); got != tt.wantHits {
				t.Errorf("requests = %d, want %d", got, tt.wantHits)
			}
		})
	}
}

// errText returns the message of err, or "" for a nil error.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
