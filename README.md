# anoBoy - Official Public Free API

[![Official Website](https://img.shields.io/badge/Official%20Website-anoBoy-16a34a?style=flat-square)](https://anoboy.im)
[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![OpenAPI](https://img.shields.io/badge/OpenAPI-3.1.0-6BA539?style=flat-square)](./openapi.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](./LICENSE)

**Official standalone Public Free API repository for [anoBoy](https://anoboy.im)** (Official Public Free API for anoBoy - Nonton Anime Ongoing Sub Indo Update Cepat).

- **Official Website (ID):** [https://anoboy.im](https://anoboy.im)
- **Official Website (EN):** [https://anoboy.im/en](https://anoboy.im/en)
- **Catalog Focus:** Ongoing anime episodes, completed series catalog, and weekly release schedules.
- **Architecture:** Completely isolated from our live production website - built for small websites, student projects, and hobby developers with strict **fair-use rate limiting** and **TTL response caching**.

---

## Fair-Use Rate Limiting

Designed for small websites while preventing continuous scraping or hammering:

| Layer | Default Limit | Purpose |
|---|---|---|
| **Burst Guard** | **10 requests / 10 seconds** per IP | Blocks rapid loops & client spikes |
| **Sustained Window** | **30 requests / minute** per IP | Comfortable for small cached websites |
| **Daily Quota** | **1,500 requests / day** per IP | Prevents 24/7 continuous scraping |
| **Abuse Cooldown** | **5-minute block** after 5 `429` strikes | Automatically cools down abusive clients |

See [docs/RATE_LIMITING.md](./docs/RATE_LIMITING.md) for header details & recommended caching setup.

---

## Endpoints

| Method | Endpoint | Query Params | Cache TTL | Description |
|---|---|---|---|---|
| `GET` | `/` | - | - | API info & official brand metadata |
| `GET` | `/health` | - | - | Health check (exempt from rate limits) |
| `GET` | `/docs` | - | - | Interactive OpenAPI UI (Scalar) |
| `GET` | `/openapi.yaml` | - | 60m | OpenAPI 3.1 Specification |
| `GET` | `/v1/home` | `limit` (1-40) | 2m | Homepage latest feed |
| `GET` | `/v1/latest` | `page` (1-100), `limit` (1-40) | 2m | Latest episode releases |
| `GET` | `/v1/ongoing` | `page`, `limit` | 2m | Ongoing series |
| `GET` | `/v1/series` | `page`, `limit` | 10m | Full series catalog |
| `GET` | `/v1/series/{slug}` | - | 10m | Series detail & episode list |
| `GET` | `/v1/episode/{slug}` | - | 10m | Episode detail & server info |
| `GET` | `/v1/search` | `q` (min 2 chars), `page`, `limit` | 2m | Search titles |
| `GET` | `/v1/genres` | - | 30m | All genres |
| `GET` | `/v1/genres/{slug}` | `page`, `limit` | 10m | Series filtered by genre |
| `GET` | `/v1/schedule` | - | 30m | Weekly airing schedule |

---

## Quick Start

`ash
git clone https://github.com/NingRong2/anoboy-official-api.git
cd anoboy-official-api
go run ./cmd/server
`

- Interactive Docs: `http://localhost:8085/docs`
- OpenAPI Spec: `http://localhost:8085/openapi.yaml`

### cURL Example
`ash
curl -i "http://localhost:8085/v1/latest?page=1&limit=10"
curl "http://localhost:8085/v1/search?q=solo+leveling"
`

### JavaScript / TypeScript Example
`	s
const res = await fetch("http://localhost:8085/v1/latest?page=1&limit=10", {
  next: { revalidate: 180 }, // Cache on your server to stay well under fair-use limits
});
const json = await res.json();
console.log(json.data);
`

### Docker Self-Hosting
`ash
cp .env.example .env
docker compose up -d --build
`

---

## Official Links

- Website (Bahasa Indonesia): [https://anoboy.im](https://anoboy.im)
- Website (English / Sub Indo): [https://anoboy.im/en](https://anoboy.im/en)
- License: [MIT](./LICENSE)