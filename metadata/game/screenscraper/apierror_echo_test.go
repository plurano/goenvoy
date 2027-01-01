package screenscraper_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata/game/screenscraper/v2"
)

// TestAPIErrorDoesNotEchoRequestQuery checks a 401 echoing the request URL does not leak credentials in Error().
func TestAPIErrorDoesNotEchoRequestQuery(t *testing.T) {
	t.Parallel()

	echoed := make(chan string, 1)
	c := setup(t, func(w http.ResponseWriter, r *http.Request) {
		body := "401 Unauthorized for " + r.URL.RequestURI()
		echoed <- body
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write echo: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := c.GetSystems(ctx)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *screenscraper.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *screenscraper.APIError, got %T", err)
	}
	body := <-echoed
	if apiErr.Body != body {
		t.Errorf("Body = %q, want echoed response %q", apiErr.Body, body)
	}
	text := apiErr.Error()
	if want := "screenscraper: 401 Unauthorized"; text != want {
		t.Errorf("Error() = %q, want %q", text, want)
	}
	_, rawQuery, ok := strings.Cut(body, "?")
	if !ok {
		t.Fatalf("echoed response lacks request query: %q", body)
	}
	query, parseErr := url.ParseQuery(rawQuery)
	if parseErr != nil {
		t.Fatalf("parse echoed query: %v", parseErr)
	}
	for _, name := range []string{"devid", "devpassword", "ssid", "sspassword"} {
		value := query.Get(name)
		if value == "" {
			t.Fatalf("request missing credential parameter %s", name)
		}
		if strings.Contains(text, value) {
			t.Errorf("Error() = %q leaks credential parameter %s", text, name)
		}
	}
}

// TestAPIErrorIgnoresReasonPhrase checks a credential in the server reason phrase stays out of Status and Error().
func TestAPIErrorIgnoresReasonPhrase(t *testing.T) {
	t.Parallel()

	const secret = "echoed-reason-secret"
	c := setup(t, func(w http.ResponseWriter, _ *http.Request) {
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
	})

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := c.GetSystems(ctx)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *screenscraper.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *screenscraper.APIError, got %T", err)
	}
	if apiErr.Status != "401 Unauthorized" {
		t.Errorf("Status = %q, want 401 Unauthorized", apiErr.Status)
	}
	if got := apiErr.Error(); got != "screenscraper: 401 Unauthorized" {
		t.Errorf("Error() = %q, want screenscraper: 401 Unauthorized", got)
	}
	if strings.Contains(apiErr.Status+apiErr.Error(), secret) {
		t.Errorf("reason phrase leaked: Status=%q Error()=%q", apiErr.Status, apiErr.Error())
	}
}
