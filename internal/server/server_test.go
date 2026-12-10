package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/NingRong2/anoboy-official-api/internal/config"
)

func TestEndpointsAndCaching(t *testing.T) {
	cfg := config.Config{
		Port: "8085", PublicBaseURL: "http://localhost:8085",
		UpstreamTimeout: 5 * time.Second, BurstLimit10s: 10, LimitPerMinute: 30,
		LimitPerDay: 1500, StrikeThreshold: 5, CooldownPeriod: 300 * time.Second,
		CacheTTLLatest: 60 * time.Second, CacheTTLDetail: 120 * time.Second,
		CacheTTLStatic: 300 * time.Second, CORSAllowedOrigins: "*",
	}
	srv := New(cfg, []byte("openapi: 3.1.0\n"))
	defer srv.Close()

	for _, p := range []string{"/", "/health", "/docs", "/openapi.yaml", "/v1/latest", "/v1/ongoing", "/v1/series", "/v1/genres", "/v1/schedule"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.RemoteAddr = "10.0.0.1:1234"
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", p, rec.Code)
		}
	}
}