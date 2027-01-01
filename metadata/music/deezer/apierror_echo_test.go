package deezer_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata"
	"github.com/golusoris/goenvoy/metadata/music/deezer"
)

// TestAPIErrorDoesNotEchoRequestQuery checks a 401 echoing the request URL does not leak the access token in Error().
func TestAPIErrorDoesNotEchoRequestQuery(t *testing.T) {
	t.Parallel()

	const accessToken = "test-access-token"
	echoed := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := "401 Unauthorized for " + r.URL.RequestURI()
		echoed <- body
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write echo: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	c := deezer.NewWithToken(accessToken, metadata.WithBaseURL(srv.URL))

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := c.Search(ctx, "private-query", 1, 0)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *deezer.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *deezer.APIError, got %T", err)
	}
	body := <-echoed
	if apiErr.Body != body {
		t.Errorf("Body = %q, want echoed response %q", apiErr.Body, body)
	}
	text := apiErr.Error()
	if want := "deezer: 401 Unauthorized"; text != want {
		t.Errorf("Error() = %q, want %q", text, want)
	}
	if !strings.Contains(body, accessToken) || !strings.Contains(body, "private-query") {
		t.Fatalf("echoed body lacks request URL: %q", body)
	}
	if strings.Contains(text, accessToken) {
		t.Errorf("Error() = %q leaks the access token", text)
	}
	if strings.Contains(text, "private-query") {
		t.Errorf("Error() = %q leaks the request query", text)
	}
}

// TestAPIErrorIgnoresReasonPhrase checks a credential in the server reason phrase stays out of Status and Error().
func TestAPIErrorIgnoresReasonPhrase(t *testing.T) {
	t.Parallel()

	const secret = "echoed-reason-secret"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("response writer cannot hijack")
			return
		}
		conn, buf, err := hj.Hijack()
		if err != nil {
			t.Errorf("hijack: %v", err)
			return
		}
		defer conn.Close()
		body := "denied"
		if _, err := fmt.Fprintf(buf, "HTTP/1.1 401 %s\r\nContent-Type: text/plain\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", secret, len(body), body); err != nil {
			t.Errorf("write raw response: %v", err)
			return
		}
		if err := buf.Flush(); err != nil {
			t.Errorf("flush raw response: %v", err)
		}
	}))
	t.Cleanup(srv.Close)
	c := deezer.NewWithToken("test-access-token", metadata.WithBaseURL(srv.URL))

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := c.Search(ctx, "private-query", 1, 0)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *deezer.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *deezer.APIError, got %T", err)
	}
	if apiErr.Status != "401 Unauthorized" {
		t.Errorf("Status = %q, want 401 Unauthorized", apiErr.Status)
	}
	if got := apiErr.Error(); got != "deezer: 401 Unauthorized" {
		t.Errorf("Error() = %q, want deezer: 401 Unauthorized", got)
	}
	if strings.Contains(apiErr.Status+apiErr.Error(), secret) {
		t.Errorf("reason phrase leaked: Status=%q Error()=%q", apiErr.Status, apiErr.Error())
	}
}
