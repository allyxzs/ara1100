package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":11000`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"count":7`) {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	h := handler()
	body := `{"entries":[{"date":"2026-12-17","bedtime":"23:00","wake":"07:00","quality":4,"awakenings":1,"screen_min":10,"caffeine_h":-1}],"target_h":8}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"avg_duration_h":8`) {
		t.Fatalf("analyze: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(`{"entries":[]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty should be 400, got %d", rec.Code)
	}
}
