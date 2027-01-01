package retroachievements_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golusoris/goenvoy/metadata/game/retroachievements"
)

// TestAPIErrorDoesNotEchoRequestQuery checks a 401 echoing the request URL does not leak the API key in Error().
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
	_, err := c.GetGame(ctx, 1)
	if err == nil {
		t.Fatal("expected error")
	}
	var apiErr *retroachievements.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *retroachievements.APIError, got %T", err)
	}
	body := <-echoed
	if apiErr.Body != body {
		t.Errorf("Body = %q, want echoed response %q", apiErr.Body, body)
	}
	text := apiErr.Error()
	if want := "retroachievements: 401 Unauthorized"; text != want {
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
	key := query.Get("y")
	if key != "test-key" {
		t.Fatalf("request API key = %q, want test-key", key)
	}
	if strings.Contains(text, key) {
		t.Errorf("Error() = %q leaks the API key", text)
	}
}
