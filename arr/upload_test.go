package arr_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/arr/v2"
)

// TestBaseClient_UploadReader checks that Upload refuses a nil or typed-nil reader before any request and sends the file part otherwise.
func TestBaseClient_UploadReader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		data     io.Reader
		wantErr  string
		wantPart []string
	}{
		{name: "nil reader", data: nil, wantErr: "arr: upload: nil file data"},
		{name: "typed nil reader", data: (*bytes.Reader)(nil), wantErr: "arr: upload: nil file data"},
		{name: "empty reader", data: strings.NewReader(""), wantPart: []string{"backup.zip:"}},
		{name: "content", data: strings.NewReader("fake-zip-content"), wantPart: []string{"backup.zip:fake-zip-content"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			parts := make(chan string, 2)
			srv := newUploadServer(t, parts)

			c, err := arr.NewBaseClient(srv.URL, "test-key")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err = c.Upload(ctx, "/api/v3/system/backup/restore", "file", "backup.zip", tt.data)
			if got := errText(err); got != tt.wantErr {
				t.Fatalf("Upload error = %q, want %q", got, tt.wantErr)
			}
			if got := drain(parts); !slices.Equal(got, tt.wantPart) {
				t.Errorf("file parts = %q, want %q", got, tt.wantPart)
			}
		})
	}
}

// newUploadServer starts a server that sends each request's file part to parts and answers 400 when the part is missing.
func newUploadServer(t *testing.T, parts chan<- string) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		part, err := filePart(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		parts <- part
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// filePart reads the multipart "file" part of r and returns "<file name>:<content>".
func filePart(r *http.Request) (string, error) {
	f, hdr, err := r.FormFile("file")
	if err != nil {
		return "", err
	}
	defer f.Close()

	body, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	return hdr.Filename + ":" + string(body), nil
}

// drain returns the values buffered in ch without blocking.
func drain(ch chan string) []string {
	got := make([]string, 0, cap(ch))
	for range cap(ch) {
		select {
		case v := <-ch:
			got = append(got, v)
		default:
			return got
		}
	}
	return got
}

// errText returns the message of err, or "" for a nil error.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
