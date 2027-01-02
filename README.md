<h1 align="center">eeRouter</h1>

<p align="center">
  <strong>Easy Enterprise AI Router</strong><br />
  Self-hosted, open-source AI gateway and management console for OpenAI-compatible and Anthropic APIs.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT License" /></a>
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" alt="Go 1.22+" />
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/MySQL-8-4479A1?logo=mysql&logoColor=white" alt="MySQL 8" />
  <img src="https://img.shields.io/badge/Redis-4+-DC382D?logo=redis&logoColor=white" alt="Redis 4+" />
</p>

<p align="center">
  <strong>English</strong> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.ru.md">Русский</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.ar.md">العربية</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">
  <a href="#what-is-eerouter">What is eeRouter</a> ·
  <a href="#key-features">Features</a> ·
  <a href="#use-cases">Use cases</a> ·
  <a href="#quick-start">Quick start</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="#api-reference">API reference</a> ·
  <a href="#contributing">Contributing</a>
</p>

---

## What is eeRouter

**eeRouter** is a self-hosted AI routing gateway and admin console, inspired by OpenRouter and LiteLLM but built from scratch with a **Go 1.22 backend** and a **Vue 3 (TypeScript) frontend**.

It decouples **virtual accounts + virtual models** from **real accounts + real models**:

- Clients only hold an eeRouter-issued **virtual API key** (`ee-...`), a single **BaseURL**, and a **virtual model ID**.
- eeRouter routes each request to a real model according to your routing strategy or custom rules, automatically fails over when an upstream fails, and records usage, request content, and responses.
- Real upstream API keys never leave the server and are never returned by the management API.

```
Client  →  {BaseURL}/v1/chat/completions  |  {BaseURL}/v1/messages
              │
              ▼
        eeRouter Gateway
        ├── virtual account / virtual model lookup
        ├── rule engine + routing strategy (priority / weighted / round robin / least latency)
        ├── failover + cooldown
        ├── protocol translation headers, usage extraction, SSE passthrough
        └── usage records + request/response capture (standard: Redis → MySQL; lite: local SQLite, no cache records)
              │
              ▼
        Real accounts (OpenAI BaseURL / Anthropic BaseURL)
```

**Tech stack**

| Layer | Technology |
| --- | --- |
| Backend | Go 1.22, standard library `net/http` (no web framework); supports standard mode (MySQL + Redis) and lite mode (SQLite, no Redis) |
| Frontend | Vue 3, TypeScript, Vite (custom design system, no heavy UI library) |
| Storage | standard: MySQL 8 for business data, usage and persisted cache; Redis 4+ for sessions, routing runtime state and the pending cache queue. lite: a local SQLite file for business data and usage (sessions and routing runtime state live in process memory); no cache records |
| Deployment | Single binary serving both API and SPA, or Docker Compose |

---

## Why eeRouter

Managing LLM calls across providers and teams gets complicated fast: different API formats, keys scattered across services, no failover, and no visibility into what was sent or spent.

eeRouter solves this in one lightweight, self-hosted service:

- **One gateway, two protocols** — accept both OpenAI Chat Completions and Anthropic Messages from clients, and forward each request in its native format to the right upstream.
- **Virtualize access** — issue independent virtual accounts and keys per team or application without sharing real upstream keys.
- **Smart routing** — route by priority, weight, round robin, latency, or safe custom rule expressions.
- **Automatic failover** — when an upstream errors or is rate-limited, move to the next candidate and cool down the failing mapping.
- **Full observability** — per-request usage records, dashboards and four-dimension usage statistics; standard mode also supports optional request/response capture for audit and debugging.
- **Multi-language console & API** — English (default), 中文, Français, Русский, Español, العربية, 日本語, and 한국어. The UI language is switchable on the sign-in page and inside the console; backend API messages follow the same `Accept-Language` preference, defaulting to English with English fallback.
- **Small footprint** — Go standard library backend, a single static binary, and MySQL + Redis you probably already run; or choose lite mode with just one local SQLite file and no external services.

---

## Key Features

### Entities

| Entity | Description | Key fields |
| --- | --- | --- |
| Virtual account | Client-facing entry point owned by a team or application | Name, API key (`ee-` + 32 alphanumeric characters), description, enabled |
| Virtual model | Belongs to a virtual account; this is the `model` value clients send | Model ID, context window (default 1,000,000), max output tokens (default 128,000), routing mode/strategy/rules |
| Real account | Upstream provider credentials | Name, API key, OpenAI BaseURL + format toggle, Anthropic BaseURL + format toggle |
| Real model | Callable upstream model under a real account | Upstream model ID, context window, max output tokens |
| Mapping | Virtual model ↔ real model (many-to-many) | Priority (lower is tried first), weight, enabled |

**Interface formats and BaseURLs**

| Client protocol | Virtual unified BaseURL | Appended path | Real account field used upstream |
| --- | --- | --- | --- |
| OpenAI Chat Completions | `{public_base_url}/v1` | `/chat/completions` | `openai_base_url` + `/chat/completions` |
| Anthropic Messages | `{public_base_url}` | `/v1/messages` | `anthropic_base_url` + `/v1/messages` (or `/messages` when the BaseURL already ends with `/v1`) |

### Gateway & routing

- **Protocol compatibility**
  - `POST /v1/chat/completions` → forwarded to the real account's OpenAI BaseURL + `/chat/completions`
  - `POST /v1/messages` → forwarded to the real account's Anthropic BaseURL + `/v1/messages` (or `/messages` when the BaseURL already ends with `/v1`)
  - `GET /v1/models` → lists enabled virtual models for the calling virtual account
  - CORS enabled for browser-based clients
- **Authentication**: `Authorization: Bearer ee-xxx` or `x-api-key: ee-xxx`; the virtual key is never passed upstream.
- **Request rewriting**: replaces `model` with the real model ID, swaps the auth header for the real account key, preserves other headers (e.g. `anthropic-beta`) and parameters.
- **Streaming**: SSE is passed through chunk-by-chunk and flushed immediately. For OpenAI streaming, `stream_options.include_usage=true` is added automatically to obtain real token usage.

### Routing strategies and custom rules

Every virtual model has a `routing_mode`:

- `preset` — apply one strategy to all enabled mappings that support the request protocol.
- `rules` — evaluate rules top to bottom; the **first matching rule** wins. Targets in the rule are tried in selection order. When `rule_fallback=true`, remaining available mappings are appended using the default strategy; when `false`, only the rule targets are tried. If no rule matches, all available mappings are used with the default strategy.

Built-in strategies:

| Strategy | Behavior |
| --- | --- |
| `priority` | Try mappings by ascending priority (tie-break by mapping ID). Predictable and most commonly used. |
| `weighted` | Random ordering without replacement by weight; higher weight means a higher chance to be tried first. |
| `round_robin` | Rotate the first choice per virtual model using a cursor stored in Redis. |
| `least_latency` | Prefer the mapping with the lowest recent average latency; unmeasured mappings are probed first. Latency is tracked with an EWMA in Redis (`gateway.latency_ewma_alpha`) with a 1-hour TTL. |

Custom rule expressions (safely parsed, no `eval`):

- Variables: `tokens` (estimated input tokens), `max_output_tokens`, `stream`, `has_tools`, `has_images`, `message_count`, `protocol` (`openai` / `anthropic`), `user`, `model`
- Functions: `header("x-name")`, `contains(a, b)`, `startsWith(a, b)`, `lower(a)`, `len(a)`
- Operators: `and` / `or` / `not` (also `&&` / `||` / `!`), `==` `!=` `>` `>=` `<` `<=`, infix `contains` / `startsWith`
- Examples: `tokens > 128000`, `tokens > 100000 and has_tools`, `protocol == "anthropic"`, `header("x-route") == "fast"`, `user contains "vip"`

Rules are validated by the backend on save (syntax, variables/functions, target ownership). The virtual model page includes a **route preview** that simulates a request context (protocol, tokens, stream, tools, images, headers, etc.) and shows the matched rule and candidate order without making a real call or advancing the round-robin cursor.

### Failover and cooldown

- Candidates are tried in order. On network/connection errors, response read errors, or upstream `401` `403` `404` `408` `409` `425` `429` and `5xx`, eeRouter tries the next candidate and cools down the failing mapping (`gateway.cooldown_seconds`, default 30 seconds, stored in Redis with a key prefix).
- Mappings in cooldown are skipped first; if all candidates are cooling down, all are still tried in order.
- Request errors such as `400` `413` `415` `422` are returned as-is from upstream and do not trigger failover.
- Non-streaming requests can fail over completely before the response is written. Streaming requests stop switching once upstream returns 2xx and response headers are written.
- If all candidates fail, the last upstream error response is returned; if all failed with network errors, a protocol-appropriate 502 is returned.

### Request / response capture (audit cache — standard mode only)

This "cache" is an **archive of request and response bodies** for auditing, replay inspection, and troubleshooting — it is not used to answer model calls.

> Lite mode does not provide cache records: the console hides the Cache records entry and `/api/cache/*` returns 404.

```
match filters → write to Redis queue (SET EX + ZSET index) → periodic/manual batch flush to MySQL → auto-clean past retention
```

- Redis keys (prefixed by `redis.key_prefix`): `cache:item:{id}`, `cache:index`.
- A background task flushes the queue to MySQL every `flush_interval_seconds` (default 30s) in batches of `batch_size`. Writes use `INSERT IGNORE` and are acknowledged only after success, so crashes neither lose nor duplicate records. A flush is also attempted on graceful shutdown.
- The **Cache records** page merges pending Redis records with persisted MySQL records (pending first) and supports manual "Flush now".
- Capture settings (editable in the console, stored in MySQL `settings`):
  - master switch, capture request body, capture response body, successful requests only
  - filters: virtual accounts, virtual models, content keyword (case-insensitive substring match on request/response), min/max total tokens
  - `ttl_seconds` (60s–30 days, default 86400), `retention_days` (0 = forever, default 30)
  - `flush_interval_seconds`, `batch_size`, `max_body_bytes` (default 256 KB; larger bodies are truncated and marked), `queue_max_items`
- Capture failures are logged as warnings and never affect proxying or usage accounting.

### Usage statistics

- Every valid call reaching a virtual model (success or final failure) writes a `usage_records` row: request ID, virtual account/model, real account/model, protocol, success, status code, input/output/total tokens, latency, time to first token, attempts and error message.
- Token accounting:
  - OpenAI non-streaming: `usage.prompt_tokens / completion_tokens`; streaming: the last chunk carrying `usage` (with `include_usage` enabled automatically).
  - Anthropic non-streaming: `usage.input_tokens / output_tokens`, including `cache_creation_input_tokens` and `cache_read_input_tokens` in input tokens; streaming: aggregated from `message_start` and `message_delta`.
  - If upstream omits usage, the gateway estimates (ASCII ≈ 4 chars/token, non-ASCII ≈ 1.33 chars/token, images ≈ 1000 input tokens).
- **Overview** page: KPIs with period-over-period comparison, daily token trend (chart/table with keyboard navigation and tooltips), protocol distribution, Top 5 virtual models / real models / real accounts, recent requests, and a 3-step onboarding guide when there is no traffic yet.
- **Usage statistics** page: four dimensions (virtual account, virtual model, real account, real model), arbitrary date ranges and keyword search, totals row and token share bars. It also supports cleaning up usage records older than a chosen date for all records or one entity of one dimension — preview the matching row count first, then confirm permanent deletion; accounts and model configuration are unaffected.
- Daily aggregation uses `server.stats_utc_offset_hours` (default +8).

### Admin console

| Page | Capabilities |
| --- | --- |
| Sign in | Admin login with HttpOnly session cookie (stored in Redis in standard mode, in process memory in lite mode); multilingual UI switcher |
| Overview | KPIs, token trend, protocol distribution, Top 5, recent requests, onboarding steps |
| Virtual accounts | Shared BaseURL display/copy, search, create/edit, generate/rotate API key, reveal/copy, enable/disable, delete |
| Virtual models | Search/filter by account, create/edit/enable/disable/delete, open routing configuration |
| Virtual model detail | Routing mode (fixed strategy / custom rules), four strategies, rule editor with presets, ordered target picker, fallback switch, inline mapping priority/weight/enabled edits, route preview with skip reasons, unsaved-change guard |
| Real accounts | Create/edit/enable/disable/delete; configure OpenAI and Anthropic formats, BaseURLs, and final URL preview |
| Real models | Search/filter by account, create/edit/enable/disable/delete; context and max output presets |
| Cache records | Capture status and queue summary, filters (search, protocol, result, source, date), paginated list, detail drawer with formatted JSON / raw SSE, manual flush, capture settings drawer (standard mode only) |
| Usage statistics | Four dimensions, quick/custom date ranges, keyword search, summary row and token share |
| System info | Unified BaseURLs, runtime status (MySQL/Redis in standard mode, SQLite in lite mode), config location, forwarding rules, OpenAI/Anthropic curl examples |

The UI is responsive (sidebar collapses to a drawer on narrow screens, horizontal table scroll), supports keyboard focus styles and `prefers-reduced-motion`, and keeps the left-to-right console layout for every language while rendering Arabic text with correct right-to-left bidi ordering.

**Supported UI languages**: English (default), 简体中文, Français, Русский, Español, العربية, 日本語, 한국어. Switch languages from the selector on the sign-in page or in the sidebar/mobile header of the console. The choice is saved in the browser. The console also sends the selected language as `Accept-Language`, so backend validation and API error messages are localized as well (untranslated messages fall back to English).

### Security posture

- Real account API keys are stored server-side and are never returned by the management API or rendered in the console.
- Admin session cookies are `HttpOnly`, `SameSite=Lax`, and `Secure` when served over HTTPS / trusted proxy headers.
- Custom rule expressions are parsed by a purpose-built parser; no dynamic code evaluation.
- Virtual API keys are generated with cryptographic randomness (`ee-` + 32 alphanumeric characters) and can be rotated at any time (old keys become invalid immediately).

---

## Use Cases

- **Multi-provider routing** — expose one OpenAI-compatible and/or Anthropic-compatible endpoint to applications while routing to different upstreams per model or per request rule.
- **Team / tenant isolation** — give each team or application its own virtual account and API key; revoke or rotate keys without touching real provider credentials.
- **Cost and reliability control** — prefer cheaper or faster models by default, fall back to premium models on failure, route long-context or tool-calling requests to specialized models.
- **High availability with failover** — configure multiple real accounts/mappings with priority or weighted strategies to survive upstream rate limits and outages.
- **Audit and debugging** — capture request/response bodies selectively (for example only failed requests, specific accounts, or keyword matches) and inspect them in the console.
- **Usage visibility** — track requests, tokens, success rate, and latency by team, model, or upstream without building your own billing/log pipeline.
- **Gradual migration** — move from one provider or model to another per rule or priority, while keeping your client code unchanged.

---

## Quick Start

### Option 0 — Download and run (recommended for a quick trial)

No Go, Node.js, MySQL, or Redis required: download the package for your platform, extract it, and run the launcher. The first start opens the setup wizard (defaults to lite mode with a local SQLite file) and then launches the browser automatically.

**One-line install (Linux / macOS):**

```bash
curl -fsSL https://raw.githubusercontent.com/omnishelley/eerouter/main/scripts/install.sh | sh
cd ~/.local/share/eerouter && ./start.sh
```

**Manual download**: get `eerouter-<version>-<os>-<arch>.tar.gz` (Linux/macOS) or `.zip` (Windows) from [GitHub Releases](https://github.com/omnishelley/eerouter/releases/latest):

- **Linux / macOS**: extract and run `./start.sh` (if it is not executable, run `chmod +x start.sh eerouter` first).
- **Windows**: extract and double-click `start.bat`.
- **macOS "cannot verify the developer" warning**: run `xattr -d com.apple.quarantine ./eerouter` and retry (installs via the script above are not quarantined).

> Lite mode has no request/response cache records and supports a single instance only; use Docker Compose below (standard mode) or the prebuilt image `ghcr.io/omnishelley/eerouter:latest` for production. Checksums are published as `checksums.txt` in each Release.

### Option A — Docker Compose (recommended)

Requirements: Docker and Docker Compose v2.

```bash
git clone https://github.com/omnishelley/eerouter.git
cd eerouter
docker compose up -d --build
```

This starts MySQL 8, Redis 7, and eeRouter on <http://localhost:8011>.

Default admin credentials: `admin` / `eerouter123` (change `EEROUTER_ADMIN_PASSWORD` in `docker-compose.yml` for any non-local deployment).

### Option B — Run from source

Requirements:

- Go 1.22+
- Node.js 20+ (with npm)
- MySQL 8 and Redis 4+ (standard mode only; lite mode needs only a local SQLite file and no external services)

1. Prepare the configuration file. You can start the server directly: if `config.yaml` is missing, an interactive **command-line setup wizard** runs in the terminal, asks for the run mode (standard/lite, default lite), listen address, admin credentials, and the corresponding storage settings (MySQL + Redis with connectivity checks, or a SQLite file path), writes `config.yaml`, and then continues starting. Alternatively copy `config.example.yaml` to `config.yaml` and edit it, or override with `EEROUTER_*` environment variables (`config.yaml` holds credentials and is git-ignored). Manual example:

```yaml
server:
  listen: ":8011"
  public_base_url: "auto"     # set a fixed URL in production, e.g. https://router.example.com
  dist_dir: "./web/dist"
admin:
  username: "admin"
  password: "eerouter123"     # change this
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "123456"
  database: "eerouter"
redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  key_prefix: "eerouter:"
```

The `eerouter` database and all tables are created automatically on first start.

2. Install dependencies, build, and run:

```bash
make deps      # go mod download + npm install
make build     # build web/dist and embed it into backend/bin/eerouter
make release   # cross-compile all platforms and package them into dist/ (VERSION=v0.1.0)
make run       # start the server on :8011
```

Or step by step:

```bash
cd web && npm install && npm run build && cd ..
make sync-web-dist
cd backend && go build -tags webdist -o bin/eerouter ./cmd/eerouter && cd ..
./backend/bin/eerouter -config config.yaml
# Add -open to launch the browser after startup; -version prints the build version
# Or run in the background with nohup: nohup ./backend/bin/eerouter -config config.yaml > eerouter.log 2>&1 & echo $! > eerouter.pid
```

Open <http://localhost:8011> and sign in with the admin account from `config.yaml`.

Development mode with frontend hot reload:

```bash
# Terminal 1 — backend on :8011
make dev-backend
# Terminal 2 — Vite on :5173 (proxies /api and /v1 to 127.0.0.1:8011)
make dev-web
```

---

### Option C — Simplified lite mode (SQLite, no Redis)

For lightweight single-instance deployments without MySQL or Redis:

- Uses a local SQLite file (WAL mode) created automatically on first start;
- Request/response cache capture is unavailable (the console hides it and `/api/cache/*` returns 404);
- Admin sessions and routing runtime state (round-robin cursors, latency EWMA, cooldowns) live in process memory and reset on restart; not shared across instances;
- Routing, failover, usage statistics and admin features are otherwise identical to standard mode.

Set in `config.yaml` (or `EEROUTER_MODE=lite`, `EEROUTER_SQLITE_PATH=./eerouter.db`):

```yaml
mode: "lite"
sqlite:
  path: "./eerouter.db"
admin:
  username: "admin"
  password: "eerouter123"     # change this
```

The interactive setup wizard also asks for the mode and skips MySQL/Redis prompts when `lite` is chosen.

## First Route in 3 Minutes

After signing in:

1. **Real accounts → New** — enter the upstream API key, OpenAI BaseURL (usually ending with `/v1`), and/or Anthropic BaseURL (service root URL), and enable the corresponding protocol format(s).
2. **Real models → New** — choose the real account and enter an upstream model ID (e.g. `gpt-4.1`, `claude-sonnet-4-5`), with context window and max output tokens (defaults 1,000,000 / 128,000).
3. **Virtual accounts → New** — eeRouter generates an `ee-` API key automatically.
4. **Virtual models → New** — choose the virtual account and enter the model ID clients will use (e.g. `smart-chat`). You are taken to the routing configuration page automatically.
5. On the routing page, **Add mapping** (select one or more real models), adjust priority/weight, choose a strategy or write custom rules, and validate the candidate order with **Route preview**.
6. Call it from a client:

```bash
# OpenAI format — BaseURL = http://localhost:8011/v1
curl http://localhost:8011/v1/chat/completions \
  -H "Authorization: Bearer ee-your-virtual-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","messages":[{"role":"user","content":"Hello!"}]}'

# Anthropic format — BaseURL = http://localhost:8011
curl http://localhost:8011/v1/messages \
  -H "x-api-key: ee-your-virtual-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","max_tokens":1024,"messages":[{"role":"user","content":"Hello!"}]}'
```

With SDKs:

```python
# OpenAI SDK
from openai import OpenAI

client = OpenAI(base_url="http://localhost:8011/v1", api_key="ee-your-virtual-key")
resp = client.chat.completions.create(
    model="smart-chat",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(resp.choices[0].message.content)
```

```python
# Anthropic SDK
import anthropic

client = anthropic.Anthropic(base_url="http://localhost:8011", api_key="ee-your-virtual-key")
msg = client.messages.create(
    model="smart-chat",
    max_tokens=1024,
    messages=[{"role": "user", "content": "Hello!"}],
)
print(msg.content[0].text)
```

---

## Configuration

All configuration lives in `config.yaml`; environment variables (`EEROUTER_*`) override the file. Restart the backend after changing settings.

| Key | Default | Description |
| --- | --- | --- |
| `mode` | `standard` | Run mode: `standard` uses MySQL + Redis and supports cache records; `lite` uses a local SQLite file with no Redis and no cache records |
| `sqlite.path` | `./eerouter.db` | SQLite file path for lite mode (parent directory is created automatically) |
| `server.listen` | `:8011` | Admin console and gateway listen address |
| `server.public_base_url` | `auto` | Public BaseURL shown/used for virtual accounts; `auto` derives it from the request host; set a fixed URL in production |
| `server.dist_dir` | `./web/dist` | Frontend build output directory (relative to working directory) |
| `server.stats_utc_offset_hours` | `8` | Timezone offset used for daily statistics aggregation |
| `server.trust_proxy_headers` | `false` | Trust `X-Forwarded-Proto` / `X-Forwarded-Host` from a reverse proxy |
| `admin.username` / `admin.password` | `admin` (password from config; Docker Compose sets `eerouter123`) | Single admin login (change in production) |
| `admin.session_ttl_hours` | `24` | Admin session lifetime |
| `mysql.host/port/user/password/database` | port `3306`, database `eerouter` (host/user/password from config) | MySQL connection; database is created automatically (standard mode only) |
| `mysql.max_open_conns/max_idle_conns/conn_max_lifetime_minutes` | `50` / `10` / `30` | Connection pool settings (standard mode only) |
| `redis.host/port/password/db` | port `6379`, DB `0` (host/password from config) | Redis connection (standard mode only) |
| `redis.key_prefix` | `eerouter:` | Prefix for all Redis keys (standard mode only) |
| `gateway.response_header_timeout_seconds` | `120` | Timeout waiting for upstream response headers (including first streaming byte) |
| `gateway.upstream_timeout_seconds` | `600` | Total timeout for non-streaming requests |
| `gateway.cooldown_seconds` | `30` | Cooldown for a mapping after a failover-eligible error |
| `gateway.max_request_body_bytes` | `20971520` | Max client request body (20 MB) |
| `gateway.max_upstream_error_bytes` | `1048576` | Max bytes read from an upstream error body |
| `gateway.latency_ewma_alpha` | `0.3` | EWMA smoothing factor for `least_latency` |
| `gateway.default_anthropic_version` | `2023-06-01` | Default `anthropic-version` sent upstream if the client omits it |

Environment overrides: `EEROUTER_MODE`, `EEROUTER_SQLITE_PATH`, `EEROUTER_LISTEN`, `EEROUTER_PUBLIC_BASE_URL`, `EEROUTER_ADMIN_USERNAME`, `EEROUTER_ADMIN_PASSWORD`, `EEROUTER_MYSQL_HOST/PORT/USER/PASSWORD/DATABASE`, `EEROUTER_REDIS_HOST/PORT/PASSWORD/DB/KEY_PREFIX`. The config file path itself can be set with `EEROUTER_CONFIG` (or `-config`).

**MySQL tables (standard mode)**: `virtual_accounts`, `virtual_models`, `virtual_model_targets`, `real_accounts`, `real_models`, `usage_records`, `cache_records`, `settings`.

**SQLite tables (lite mode)**: the same set minus `cache_records`; created automatically on first start.

**Redis keys (standard mode, all prefixed)**: `session:{token}`, `rr:{virtual_model_id}`, `latency:{target_id}`, `cooldown:{target_id}`, `cache:item:{record_id}`, `cache:index`. In lite mode, sessions and routing runtime state (round-robin cursors, latency EWMA, cooldowns) live in process memory.

**Production notes**: change the default admin password, run behind HTTPS (reverse proxy), configure a fixed `server.public_base_url` (or enable `trust_proxy_headers`), and use a dedicated MySQL user and a password-protected Redis instance in standard mode; in lite mode, put the SQLite file on persistent storage, back it up, and run a single instance.

---

## API Reference

### Gateway endpoints

| Method | Path | Notes |
| --- | --- | --- |
| `POST` | `/v1/chat/completions` | OpenAI Chat Completions; auth via `Authorization: Bearer ee-...` (also `x-api-key`) |
| `POST` | `/v1/messages` | Anthropic Messages; auth via `x-api-key: ee-...` (also `Authorization: Bearer`) |
| `GET` | `/v1/models` | Lists enabled virtual models for the calling virtual account |

BaseURLs shown to clients: OpenAI `{public_base_url}/v1`, Anthropic `{public_base_url}`.

### Management API

All endpoints except `/api/auth/login` and `/api/health` require the admin session cookie. Errors use `{"error":{"code":"...","message":"..."}}`.

| Method & path | Description |
| --- | --- |
| `POST /api/auth/login` / `POST /api/auth/logout` / `GET /api/auth/me` | Sign in, sign out, current user |
| `GET /api/health` / `GET /api/system/info` | Public health check / system and endpoint info; include `mode` (`standard`/`lite`) and the corresponding dependency status |
| `GET /api/virtual-accounts/generate-key` | Generate a unique `ee-` key |
| `GET/POST /api/virtual-accounts`, `GET/PUT/DELETE /api/virtual-accounts/{id}`, `POST .../rotate-key` | Virtual accounts |
| `GET/POST /api/real-accounts`, `GET/PUT/DELETE /api/real-accounts/{id}` | Real accounts |
| `GET/POST /api/real-models`, `GET/PUT/DELETE /api/real-models/{id}` | Real models |
| `GET/POST /api/virtual-models`, `GET/PUT/DELETE /api/virtual-models/{id}` | Virtual models and routing config (`GET` detail returns `{model, targets}`) |
| `POST /api/virtual-models/{id}/targets` | Batch add mappings |
| `PUT/DELETE /api/targets/{id}` | Update priority/weight/enabled or delete a mapping |
| `POST /api/virtual-models/{id}/route-preview` | Preview candidate order, matched rule, skipped mappings |
| `GET/PUT /api/cache/settings` | Read/save capture settings (standard mode only; 404 in lite mode) |
| `GET /api/cache/records`, `GET /api/cache/records/{id}`, `POST /api/cache/flush` | List (Redis + MySQL merged), detail, manual flush (standard mode only; 404 in lite mode) |
| `GET /api/stats/overview?days=7` | Overview metrics, trend, protocol distribution, Top 5, recent requests |
| `GET /api/stats/usage?dimension=...&from=YYYY-MM-DD&to=YYYY-MM-DD&q=` | Four-dimension usage statistics and totals |
| `GET /api/stats/usage/entities?dimension=...` | List entities that have usage records for this dimension (cleanup target picker) |
| `POST /api/stats/cleanup` | Delete usage records before a date: `{before, dimension?, entity_id?, dry_run?}`; `dry_run=true` only counts matches, empty `dimension` means all records |

---

## Project Structure

```
.
├── config.yaml                  # Runtime configuration
├── Dockerfile / docker-compose.yml
├── Makefile
├── backend/
│   ├── cmd/eerouter/main.go     # Entry: dependency init, routes, graceful shutdown, SPA hosting
│   ├── internal/
│   │   ├── config/              # YAML config + env overrides + validation
│   │   ├── database/            # MySQL / SQLite connections, auto-create database, embedded schemas
│   │   ├── domain/              # Entities and shared validation
│   │   ├── store/               # All data access (MySQL / SQLite dialect differences isolated)
│   │   ├── routing/             # Expression parser, routing engine and strategies
│   │   ├── gateway/             # /v1 proxy: context extraction, failover, SSE passthrough, usage parsing, Redis/memory routing runtime
│   │   ├── capture/             # Capture settings, filters, Redis queue, periodic flush (standard mode only)
│   │   ├── api/                 # Admin REST API and session auth (Redis/memory session stores)
│   │   ├── i18n/                # Localized API messages (en/zh/fr/ru/es/ar/ja/ko)
│   │   ├── idgen/               # API key / request ID / UUID generation
│   │   └── integration/         # End-to-end tests with real MySQL/Redis and mock upstreams
│   └── go.mod
└── web/
    └── src/
        ├── api/                 # Type definitions and request helpers
        ├── components/          # Modal, toggle, copy, pagination, trend chart, route preview, language switcher
        ├── composables/         # Auth state, toast, confirm dialog
        ├── data/                # Provider API presets
        ├── i18n/                # Locale core and en/zh/fr/ru/es/ar/ja/ko dictionaries
        ├── layouts/             # App shell with responsive sidebar
        ├── pages/               # Login, overview, accounts/models, routing, cache, usage, system info
        ├── router/  styles/  utils/
        └── vite.config.ts
```

---

## Internationalization (i18n)

The web console and backend API ship with eight languages:

| Language | Locale code |
| --- | --- |
| English (default) | `en` |
| 简体中文 | `zh` |
| Français | `fr` |
| Русский | `ru` |
| Español | `es` |
| العربية | `ar` |
| 日本語 | `ja` |
| 한국어 | `ko` |

- Switch languages from the globe selector on the **sign-in page** or in the **sidebar / mobile header** of the console.
- The selected language is saved in `localStorage` (`eerouter.locale`); with no saved preference, the UI defaults to English.
- Arabic keeps the same left-to-right layout as English (sidebar on the left, content left-aligned, icon before label); Arabic text itself renders with correct right-to-left bidi ordering.
- **Backend messages**: API responses are localized from the `Accept-Language` header (or a `?lang=` query parameter); supported values are `en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`. English is the default and fallback for unsupported languages.
- To add a UI language: create `web/src/i18n/locales/<code>.ts` with the same keys as `en.ts`, register it in `web/src/i18n/index.ts`, and add it to `localeOptions`. For backend messages, add `internal/i18n/messages_<code>.go` and register it in `internal/i18n/i18n.go`.

---

## Testing

```bash
# Backend tests (end-to-end integration tests need MySQL/Redis from config.yaml; lite mode needs no external services)
cd backend && go test ./...

# Tests without external services (includes SQLite lite store tests)
cd backend && go test ./internal/config/ ./internal/routing/ ./internal/gateway/ ./internal/store/

# Frontend type check and production build
cd web && npm run typecheck && npm run build
```

Integration tests in `internal/integration` use a separate database (`eerouter_it`) and ephemeral Redis key prefixes, so they never touch `eerouter` data. They cover login/auth, CRUD and validation, mapping/key leakage checks, route preview and custom rules, OpenAI failover and cooldown skipping, SSE passthrough and usage parsing, Anthropic non-streaming/streaming, 400 passthrough and failure stats, cache filter settings/merged list/detail/flush, four-dimension usage stats, key rotation, cascade deletes and rule cleanup, and logout.

---

## Known Limitations & Notes

- Implements **OpenAI Chat Completions** and **Anthropic Messages** only; Embeddings, Responses, Images, Files and other endpoints are not included yet.
- `tokens` in routing rules is a character-based **estimated** input token count, not exact tokenization; billing/statistics tokens prefer upstream `usage`.
- The "cache" is a request/response archive, not a semantic/prompt response cache.
- Single admin account from config; no multi-user RBAC yet. Use HTTPS in production.
- In standard mode, routing cursors, latency EWMA and cooldown state live in Redis and assume a single Redis instance; `least_latency` probes unmeasured mappings first. In lite mode they live in process memory, reset on restart, and are not shared across instances.
- Cache record capture is only available in standard mode; it is unavailable in lite mode. Cache keyword filtering applies to captured content; content exceeding `max_body_bytes` is truncated before storage and matching.
- Background cache flush is a serial task per instance coordinated through the Redis queue; graceful shutdown flushes only the current instance's pending items.
- Lite mode uses SQLite (WAL, single writer) and suits lightweight single-instance deployments; admin sessions are kept in memory and require signing in again after a restart.
- The frontend is served by the Go server from `server.dist_dir`; when behind a reverse proxy, set `server.public_base_url` (or `trust_proxy_headers`) so displayed BaseURLs are reachable by clients.
- Backend API messages cover the eight supported languages; messages without a translation fall back to English.

---

## Contributing

Thank you for considering contributing to the eeRouter program!

Please:

1. Fork the repository and create a feature branch.
2. Keep changes focused and follow the existing Go / Vue style (no new frontend frameworks, standard library `net/http` on the backend).
3. The system supports eight languages (`en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`); for UI text, add keys to **all** locale files — English is the source of truth.
4. Run `go test ./...`, `npm run typecheck`, and `npm run build` before opening a PR.
5. Open an issue first for large features so we can align on design.

---

## License

The eeRouter program is open-sourced software licensed under the [MIT license](LICENSE).
