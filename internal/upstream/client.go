package upstream

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NingRong2/anoboy-official-api/internal/config"
)

const (
	BrandName   = "anoBoy"
	OfficialURL = "https://anoboy.im"
	ContentType = "anime"
)

type Client struct {
	baseURL string
	apiKey  string
	referer string
	http    *http.Client
}

func New(cfg config.Config) *Client {
	return &Client{
		baseURL: cfg.UpstreamBaseURL,
		apiKey:  cfg.UpstreamAPIKey,
		referer: cfg.UpstreamReferer,
		http:    &http.Client{Timeout: cfg.UpstreamTimeout},
	}
}

func (c *Client) IsSandbox() bool {
	return c.baseURL == ""
}

func (c *Client) Fetch(ctx context.Context, action string, params map[string]string) (json.RawMessage, int, error) {
	if c.IsSandbox() {
		return sandboxResponse(action, params), http.StatusOK, nil
	}

	targetPath, query := mapRoute(action, params)
	u, err := url.Parse(c.baseURL + targetPath)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "anoboy-official-api/1.0")
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if c.referer != "" {
		req.Header.Set("Referer", c.referer)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, http.StatusBadGateway, fmt.Errorf("upstream unreachable: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, http.StatusBadGateway, err
	}
	if resp.StatusCode >= 400 {
		return nil, resp.StatusCode, fmt.Errorf("upstream returned status %d", resp.StatusCode)
	}
	if !json.Valid(body) {
		return nil, http.StatusBadGateway, fmt.Errorf("upstream returned non-JSON payload")
	}
	return json.RawMessage(body), http.StatusOK, nil
}

func mapRoute(action string, params map[string]string) (string, url.Values) {
	q := url.Values{}
	page := params["page"]
	if page == "" {
		page = "1"
	}
	limit := params["limit"]
	if limit == "" {
		limit = "20"
	}
	if ContentType == "donghua" {
		q.Set("type", "donghua")
	}
	switch action {
	case "home":
		q.Set("per_page", limit)
		return "/v1/episodes/latest", q
	case "latest":
		q.Set("page", page)
		q.Set("per_page", limit)
		return "/v1/episodes/latest", q
	case "ongoing":
		q.Set("page", page)
		q.Set("per_page", limit)
		q.Set("status", "Ongoing")
		return "/v1/series", q
	case "series":
		q.Set("page", page)
		q.Set("per_page", limit)
		return "/v1/series", q
	case "series_detail":
		return "/v1/series/" + url.PathEscape(params["slug"]), q
	case "episode_detail":
		return "/v1/posts/" + url.PathEscape(params["slug"]), q
	case "search":
		q.Set("q", params["q"])
		q.Set("page", page)
		q.Set("per_page", limit)
		return "/v1/search", q
	case "genres":
		return "/v1/genres", q
	case "genre_detail":
		q.Set("page", page)
		q.Set("per_page", limit)
		return "/v1/genres/" + url.PathEscape(params["slug"]), q
	case "schedule":
		return "/v1/schedule", q
	default:
		return "/v1/series", q
	}
}

func sandboxResponse(action string, params map[string]string) json.RawMessage {
	now := time.Now().UTC().Format(time.RFC3339)
	items := []map[string]any{
		{
			"slug":           "solo-leveling-season-2",
			"title":          "Solo Leveling Season 2",
			"type":           "TV",
			"status":         "Ongoing",
			"rating":         "8.9",
			"latest_episode": 12,
			"subtitle":       "Sub Indo",
			"genres":         []string{"Action", "Adventure", "Fantasy"},
			"updated_at":     now,
		},
	}

	var payload any
	switch action {
	case "series_detail":
		slug := params["slug"]
		payload = map[string]any{
			"mode":     "sandbox",
			"brand":    BrandName,
			"slug":     slug,
			"title":    strings.ReplaceAll(slug, "-", " "),
			"status":   "Ongoing",
			"subtitle": "Sub Indo",
			"synopsis": "Sandbox response from " + BrandName + " Official Public API. Set UPSTREAM_BASE_URL in .env to serve live catalog data.",
			"episodes": []map[string]any{
				{"episode_number": 2, "slug": slug + "-episode-2", "released_on": now},
				{"episode_number": 1, "slug": slug + "-episode-1", "released_on": now},
			},
		}
	case "episode_detail":
		slug := params["slug"]
		payload = map[string]any{
			"mode":        "sandbox",
			"brand":       BrandName,
			"slug":        slug,
			"title":       strings.ReplaceAll(slug, "-", " "),
			"subtitle":    "Sub Indo",
			"released_on": now,
			"servers": []map[string]string{
				{"name": "HD-1", "quality": "1080p", "status": "available"},
				{"name": "HD-2", "quality": "720p", "status": "available"},
			},
		}
	case "genres":
		payload = []map[string]string{
			{"slug": "action", "name": "Action"},
			{"slug": "adventure", "name": "Adventure"},
			{"slug": "fantasy", "name": "Fantasy"},
			{"slug": "isekai", "name": "Isekai"},
		}
	case "schedule":
		payload = map[string]any{
			"monday":    []string{"Solo Leveling Season 2"},
			"wednesday": []string{"One Piece"},
		}
	default:
		payload = map[string]any{
			"mode":   "sandbox",
			"brand":  BrandName,
			"action": action,
			"query":  params["q"],
			"items":  items,
		}
	}

	b, _ := json.Marshal(payload)
	return json.RawMessage(b)
}