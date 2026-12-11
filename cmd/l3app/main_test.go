package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSetup runs setup() as main() does at startup, so a panic there (such
// as a write to a nil map) fails the build instead of crash-looping pods.
func TestSetup(t *testing.T) {
	t.Setenv("L3_MAX_NUMBERS", "/=3")
	if err := setup(); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if got := maxNumbers["/readyz"]; got != defaultMaxNumbers {
		t.Errorf("maxNumbers[/readyz] = %d, want %d", got, defaultMaxNumbers)
	}
	if got := maxNumbers["/"]; got != 3 {
		t.Errorf("maxNumbers[/] = %d, want 3", got)
	}

	for _, tc := range []struct {
		url  string
		code int
		body string
	}{
		{"/readyz", http.StatusOK, "ok"},
		{"/?n=1,2,3", http.StatusOK, "6"},
		{"/?n=1,2,3,4", http.StatusRequestEntityTooLarge, "too many numbers"},
	} {
		rec := httptest.NewRecorder()
		http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.url, nil))
		if rec.Code != tc.code || strings.TrimSpace(rec.Body.String()) != tc.body {
			t.Errorf("GET %s = %d %q, want %d %q", tc.url, rec.Code, rec.Body.String(), tc.code, tc.body)
		}
	}
}
