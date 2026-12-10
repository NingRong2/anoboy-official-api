# Fair-Use Rate Limiting Guide

The **NingRong2 Anime Public Free API** is built for small websites, student projects, and personal anime portals. To keep the public tier free and reliable for everyone, every `/v1/*` request is evaluated against **3 fair-use layers** plus an **automatic abuse cooldown**.

## 1. The 3 Fair-Use Layers

| Layer | Window | Default Limit | HTTP Status on Exceed |
|---|---|---|---|
| **Burst Guard** | 10 seconds | `10` requests | `429 Too Many Requests` |
| **Sustained Window** | 1 minute | `30` requests | `429 Too Many Requests` |
| **Daily Quota** | 24 hours (sliding) | `1,500` requests | `429 Too Many Requests` |
| **Abuse Cooldown** | 5 minutes | Triggered after `5` violations in 5 min | `429 Too Many Requests` |

> **Exempt endpoints:** `/`, `/health`, `/docs`, and `/openapi.yaml` do not consume your `/v1/*` quota.

## 2. How Client IP Is Identified

The gateway resolves client IPs in the following priority order:
1. `CF-Connecting-IP` (when behind Cloudflare)
2. First IP in `X-Forwarded-For` (when behind Nginx / reverse proxy)
3. Direct TCP `RemoteAddr`

## 3. Response Headers

Always inspect these headers in your client:

- `X-RateLimit-Limit-Minute` / `X-RateLimit-Remaining-Minute` / `X-RateLimit-Reset-Minute`
- `X-RateLimit-Limit-Day` / `X-RateLimit-Remaining-Day` / `X-RateLimit-Reset-Day`
- `Retry-After` (present on `429` responses, in seconds)
- `X-Cache` (`HIT` or `MISS`)

## 4. Recommended Client-Side Caching Strategy

If you are building a small website:
- Cache `/latest`, `/ongoing`, and `/home` on your server for **3–5 minutes**.
- Cache `/series/{slug}` and `/episode/{slug}` for **15–30 minutes**.
- Cache `/genres` and `/schedule` for **1–6 hours**.
- Debounce `/search?q=...` inputs by **400–500ms** and require at least **2 characters**.

With proper caching, even a growing website with thousands of daily pageviews stays comfortably under `30 req/min` and `1,500 req/day`.
