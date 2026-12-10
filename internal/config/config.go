package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime settings for the standalone public API gateway.
type Config struct {
	Port            string
	PublicBaseURL   string
	UpstreamBaseURL string
	UpstreamAPIKey  string
	UpstreamReferer string
	UpstreamTimeout time.Duration

	// Fair-use rate limits (per client IP)
	BurstLimit10s   int
	LimitPerMinute  int
	LimitPerDay     int
	StrikeThreshold int
	CooldownPeriod  time.Duration

	// Cache TTLs
	CacheTTLLatest time.Duration
	CacheTTLDetail time.Duration
	CacheTTLStatic time.Duration

	CORSAllowedOrigins string
}

func Load() Config {
	return Config{
		Port:               envStr("PORT", "8080"),
		PublicBaseURL:      strings.TrimRight(envStr("PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		UpstreamBaseURL:    strings.TrimRight(envStr("UPSTREAM_BASE_URL", ""), "/"),
		UpstreamAPIKey:     envStr("UPSTREAM_API_KEY", ""),
		UpstreamReferer:    envStr("UPSTREAM_REFERER", ""),
		UpstreamTimeout:    time.Duration(envInt("UPSTREAM_TIMEOUT_SECONDS", 12)) * time.Second,
		BurstLimit10s:      envInt("RATE_LIMIT_BURST_10S", 10),
		LimitPerMinute:     envInt("RATE_LIMIT_PER_MINUTE", 30),
		LimitPerDay:        envInt("RATE_LIMIT_PER_DAY", 1500),
		StrikeThreshold:    envInt("RATE_LIMIT_STRIKE_THRESHOLD", 5),
		CooldownPeriod:     time.Duration(envInt("RATE_LIMIT_COOLDOWN_SECONDS", 300)) * time.Second,
		CacheTTLLatest:     time.Duration(envInt("CACHE_TTL_LATEST_SECONDS", 120)) * time.Second,
		CacheTTLDetail:     time.Duration(envInt("CACHE_TTL_DETAIL_SECONDS", 600)) * time.Second,
		CacheTTLStatic:     time.Duration(envInt("CACHE_TTL_STATIC_SECONDS", 1800)) * time.Second,
		CORSAllowedOrigins: envStr("CORS_ALLOWED_ORIGINS", "*"),
	}
}

func envStr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
