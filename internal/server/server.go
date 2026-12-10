package server

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NingRong2/anoboy-official-api/internal/cache"
	"github.com/NingRong2/anoboy-official-api/internal/config"
	"github.com/NingRong2/anoboy-official-api/internal/ratelimit"
	"github.com/NingRong2/anoboy-official-api/internal/upstream"
)

type Server struct {
	cfg       config.Config
	limiter   *ratelimit.Limiter
	cache     *cache.Store
	upstream  *upstream.Client
	openAPI   []byte
	startedAt time.Time
	mux       *http.ServeMux
}

func New(cfg config.Config, openAPISpec []byte) *Server {
	s := &Server{
		cfg: cfg,
		limiter: ratelimit.New(ratelimit.Policy{
			Burst10s:        cfg.BurstLimit10s,
			PerMinute:       cfg.LimitPerMinute,
			PerDay:          cfg.LimitPerDay,
			StrikeThreshold: cfg.StrikeThreshold,
			Cooldown:        cfg.CooldownPeriod,
		}),
		cache:     cache.New(2000),
		upstream:  upstream.New(cfg),
		openAPI:   openAPISpec,
		startedAt: time.Now().UTC(),
		mux:       http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) Close() { s.limiter.Close() }

func (s *Server) Handler() http.Handler { return s.corsMiddleware(s.mux) }

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /", s.handleRoot)
	s.mux.HandleFunc("GET /health", s.handleHealth)
	s.mux.HandleFunc("GET /openapi.yaml", s.handleOpenAPI)
	s.mux.HandleFunc("GET /docs", s.handleDocs)

	s.mux.Handle("GET /v1/home", s.withRateLimit(http.HandlerFunc(s.makeHandler("home", s.cfg.CacheTTLLatest))))
	s.mux.Handle("GET /v1/latest", s.withRateLimit(http.HandlerFunc(s.makeHandler("latest", s.cfg.CacheTTLLatest))))
	s.mux.Handle("GET /v1/ongoing", s.withRateLimit(http.HandlerFunc(s.makeHandler("ongoing", s.cfg.CacheTTLLatest))))
	s.mux.Handle("GET /v1/series", s.withRateLimit(http.HandlerFunc(s.makeHandler("series", s.cfg.CacheTTLDetail))))
	s.mux.Handle("GET /v1/series/{slug}", s.withRateLimit(http.HandlerFunc(s.makeHandler("series_detail", s.cfg.CacheTTLDetail))))
	s.mux.Handle("GET /v1/episode/{slug}", s.withRateLimit(http.HandlerFunc(s.makeHandler("episode_detail", s.cfg.CacheTTLDetail))))
	s.mux.Handle("GET /v1/search", s.withRateLimit(http.HandlerFunc(s.makeHandler("search", s.cfg.CacheTTLLatest))))
	s.mux.Handle("GET /v1/genres", s.withRateLimit(http.HandlerFunc(s.makeHandler("genres", s.cfg.CacheTTLStatic))))
	s.mux.Handle("GET /v1/genres/{slug}", s.withRateLimit(http.HandlerFunc(s.makeHandler("genre_detail", s.cfg.CacheTTLDetail))))
	s.mux.Handle("GET /v1/schedule", s.withRateLimit(http.HandlerFunc(s.makeHandler("schedule", s.cfg.CacheTTLStatic))))
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "not_found", "message": "Endpoint not found. See /docs for available endpoints."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name":             "anoBoy Official Public Free API",
		"brand":            "anoBoy",
		"official_website": "https://anoboy.im",
		"repository":       "https://github.com/NingRong2/anoboy-official-api",
		"version":          "1.0.0",
		"status":           "operational",
		"mode":             map[bool]string{true: "sandbox", false: "live"}[s.upstream.IsSandbox()],
		"docs_url":         s.cfg.PublicBaseURL + "/docs",
		"openapi_url":      s.cfg.PublicBaseURL + "/openapi.yaml",
		"fair_use_rate_limits": map[string]any{
			"burst_10s":        s.cfg.BurstLimit10s,
			"per_minute":       s.cfg.LimitPerMinute,
			"per_day":          s.cfg.LimitPerDay,
			"cooldown_seconds": int(s.cfg.CooldownPeriod.Seconds()),
		},
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"brand":          "anoBoy",
		"uptime_seconds": int(time.Since(s.startedAt).Seconds()),
	})
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(s.openAPI)
}

func (s *Server) handleDocs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"/><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"/><title>anoBoy Official Public API Docs</title></head><body><script id=\"api-reference\" data-url=\"/openapi.yaml\"></script><script src=\"https://cdn.jsdelivr.net/npm/@scalar/api-reference\"></script></body></html>"))
}

func (s *Server) makeHandler(action string, ttl time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := map[string]string{
			"slug":  strings.TrimSpace(r.PathValue("slug")),
			"page":  clampInt(r.URL.Query().Get("page"), 1, 1, 100),
			"limit": clampInt(r.URL.Query().Get("limit"), 20, 1, 40),
			"q":     strings.TrimSpace(r.URL.Query().Get("q")),
		}
		if action == "search" && len(params["q"]) < 2 {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error":   "invalid_query",
				"message": "Query parameter 'q' is required and must be at least 2 characters.",
			})
			return
		}

		key := action + ":" + params["slug"] + ":" + params["page"] + ":" + params["limit"] + ":" + strings.ToLower(params["q"])
		if cached, hit := s.cache.Get(key); hit {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("X-Cache", "HIT")
			w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(int(ttl.Seconds())))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(cached)
			return
		}

		raw, status, err := s.upstream.Fetch(r.Context(), action, params)
		if err != nil {
			code := status
			if code < 400 {
				code = http.StatusBadGateway
			}
			writeJSON(w, code, map[string]any{"error": "upstream_error", "message": err.Error()})
			return
		}

		envelope := map[string]any{
			"meta": map[string]any{
				"brand":            "anoBoy",
				"official_website": "https://anoboy.im",
				"action":           action,
				"subtitle":         "Sub Indo",
				"cache_ttl_s":      int(ttl.Seconds()),
				"generated_at":     time.Now().UTC().Format(time.RFC3339),
			},
			"data": raw,
		}
		encoded, _ := json.Marshal(envelope)
		s.cache.Set(key, encoded, ttl)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Cache", "MISS")
		w.Header().Set("Cache-Control", "public, max-age="+strconv.Itoa(int(ttl.Seconds())))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(encoded)
	}
}

func (s *Server) withRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := s.limiter.Allow(extractIP(r))
		w.Header().Set("X-RateLimit-Limit-Minute", strconv.Itoa(res.LimitMinute))
		w.Header().Set("X-RateLimit-Remaining-Minute", strconv.Itoa(res.RemainingMinute))
		w.Header().Set("X-RateLimit-Reset-Minute", strconv.FormatInt(res.ResetMinuteUnix, 10))
		w.Header().Set("X-RateLimit-Limit-Day", strconv.Itoa(res.LimitDay))
		w.Header().Set("X-RateLimit-Remaining-Day", strconv.Itoa(res.RemainingDay))
		w.Header().Set("X-RateLimit-Reset-Day", strconv.FormatInt(res.ResetDayUnix, 10))
		if !res.Allowed {
			w.Header().Set("Retry-After", strconv.Itoa(res.RetryAfterSec))
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error":               "rate_limit_exceeded",
				"reason":              res.Reason,
				"retry_after_seconds": res.RetryAfterSec,
				"message":             "Fair-use rate limit exceeded. Please cache responses on your side.",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", s.cfg.CORSAllowedOrigins)
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
		w.Header().Set("Access-Control-Expose-Headers", "X-Cache, Retry-After, X-RateLimit-Limit-Minute, X-RateLimit-Remaining-Minute, X-RateLimit-Limit-Day, X-RateLimit-Remaining-Day")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func extractIP(r *http.Request) string {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		return cf
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if p := strings.TrimSpace(strings.Split(xff, ",")[0]); p != "" {
			return p
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func clampInt(raw string, def, minV, maxV int) string {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return strconv.Itoa(def)
	}
	if n < minV {
		n = minV
	}
	if n > maxV {
		n = maxV
	}
	return strconv.Itoa(n)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}