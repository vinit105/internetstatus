package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"internetstatus/internal/config"
)

func TestPingReturnsNoContent(t *testing.T) {
	h := New(config.Config{Version: "test"})
	req := httptest.NewRequest(http.MethodGet, "/v1/ping", nil)
	rec := httptest.NewRecorder()
	h.Ping(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d", http.StatusNoContent, rec.Code)
	}
}

func BenchmarkPing(b *testing.B) {
	h := New(config.Config{Version: "test"})
	req := httptest.NewRequest(http.MethodGet, "/v1/ping", nil)
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		h.Ping(rec, req)
	}
}
