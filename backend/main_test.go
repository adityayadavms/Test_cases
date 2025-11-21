package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rr := httptest.NewRecorder()

	healthCheck(rr, req)

	
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	body := rr.Body.String()
	if !strings.Contains(body, `"status": "OK"`) {
		t.Errorf("expected body to contain status OK, got %s", body)
	}

	if !strings.Contains(body, GetAPIMessage()) {
		t.Errorf("expected body to contain API message %q, got %s", GetAPIMessage(), body)
	}
}
