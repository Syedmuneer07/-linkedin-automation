package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStaticCompatibilityRoutes(t *testing.T) {
	// Use a simple sender so NewWithSender uses store fallback but still returns routes
	s := NewWithSender(nil)
	h := s.routes()
	ts := httptest.NewServer(h)
	defer ts.Close()

	// Test root app.js
	resp, err := http.Get(ts.URL + "/app.js")
	if err != nil {
		t.Fatalf("GET /app.js failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for /app.js, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "React") {
		t.Fatalf("unexpected /app.js content")
	}

	// Test compatibility /web/app.js
	resp2, err := http.Get(ts.URL + "/web/app.js")
	if err != nil {
		t.Fatalf("GET /web/app.js failed: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != 200 {
		t.Fatalf("expected 200 for /web/app.js, got %d", resp2.StatusCode)
	}
	b2, _ := io.ReadAll(resp2.Body)
	if !strings.Contains(string(b2), "React") {
		t.Fatalf("unexpected /web/app.js content")
	}
}
