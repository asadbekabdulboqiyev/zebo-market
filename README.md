# Zebo-Market

Production-grade, real-time phone marketplace & inventory search platform built around **Telegram Bot + Telegram Mini App**.

Designed for electronics shopping malls in Uzbekistan (starting with **Zebo Mall, Jizzakh**), multi-tenant ready for **Malika Mall (Tashkent)** and nationwide scale.

## Stack

- **Backend:** Go 1.24+ (chi, pgx/v5), clean modular architecture
- **Telegram Bot:** Webhook/polling handler, channel post parser, inline seller menus, buyer request flow
- **Database:** PostgreSQL 16 (`pg_trgm` + GIN indexes for typo-tolerant search)
- **Cache/Rate limit:** Redis 7
- **Frontend:** Next.js 15 + React 19 + TypeScript + Tailwind CSS (Telegram Mini App)
- **Payments:** Payme (JSON-RPC Merchant API) + Click (Prepare/Complete) with idempotency + double-entry ledger
- **Deploy:** Docker Compose (Postgres, Redis, API, Web, optional Caddy auto-SSL)

## Key Features

- **Multi-tenant malls/shops registry** (`malls`, `shops`) with subscription tiers (FREE/START/PRO)
- **Zero-friction inventory ingestion:** deterministic Go parser (`internal/parser`) extracts brand/model/storage/condition/battery/box/price from Uzbek/Russian/English channel posts
- **Seller bot menu:** `📦 Mening telefonlarim` with `✅ Sotildi`, `✏️ Narx`, `🚀 TOPga chiqarish`
- **Buyer Mini App vitrina:** instant typo-tolerant search, filters (mall/brand/storage/condition/battery/price), VIP-first sorting
- **Reverse auction / "Jonli so'rov":** buyer request stored and ready for tiered broadcast (PRO instant, START 5 min, FREE 15 min)
- **Automated billing worker:** expires subscriptions hourly, hides excess FREE listings, sends 3-day/1-day reminders
- **Admin stats:** `/stats` bot command (shops, active phones, daily searches, daily revenue, top searched models)

## Project Structure

```text
cmd/
  api/            # HTTP API + Telegram webhook + worker bootstrap
  bot/            # Polling-only bot runner (local dev)
internal/
  auth/           # Telegram WebApp initData HMAC-SHA256 validation
  config/         # env config
  domain/         # core models
  parser/         # deterministic Uzbek/Russian/English phone parser + tests
  payment/        # Payme JSON-RPC + Click prepare/complete
  repository/postgres/ # pgx repository (search, upsert, payments, stats)
  transport/httptransport/ # chi router, handlers, auth middleware
  transport/telegram/      # bot API client + update handler
  worker/         # billing/expiry worker
migrations/
  001_init.sql    # complete PostgreSQL schema + indexes + seed malls
web/
  src/app/        # Next.js Mini App (search, filters, detail sheet)
deploy/
  Caddyfile       # auto-SSL reverse proxy
```

## Quick Start (Docker)

1. Copy env:
   ```bash
   cp .env.example .env
   # set BOT_TOKEN, WEBAPP_URL, BASE_URL, ADMIN_TELEGRAM_IDS
   ```
2. Start:
   ```bash
   docker compose up --build
   ```
3. API: `http://localhost:8080/health`  
   WebApp: `http://localhost:3000`

Postgres auto-applies `migrations/001_init.sql` on first boot.

## Local Dev (without Docker)

```bash
# 1) Postgres + Redis running locally
export DATABASE_URL='postgres://zebo:zebo@localhost:5432/zebo?sslmode=disable'
export REDIS_URL='redis://localhost:6379/0'
export BOT_TOKEN='...'
export BOT_POLLING=true

# 2) Run API (includes bot polling mode if BOT_POLLING=true)
go run ./cmd/api

# 3) Run web
cd web
npm install
npm run dev
```

## Tests

```bash
go test ./internal/parser/... ./internal/auth/... -v
```

Covers Uzbek/Russian/English slang parsing (`ayfon`, `b/u`, `karobka dok`, `imei o'tgan`, mln sums, `$`, etc.) and Telegram initData HMAC validation.

## Telegram WebApp Auth

Backend validates `Authorization: tma <initData>` using Telegram's official algorithm:
- `data_check_string` = sorted `key=value` lines excluding `hash`
- `secret_key = HMAC_SHA256("WebAppData", bot_token)`
- `expected_hash = HMAC_SHA256(secret_key, data_check_string)`
- constant-time compare + `auth_date` freshness check

## Payments

- **Payme:** JSON-RPC endpoint `/api/v1/payments/payme` (CheckPerform/Create/Perform/Cancel/CheckTransaction), Basic auth, tiyin amounts, idempotent by provider tx id.
- **Click:** `/api/v1/payments/click/prepare` and `/api/v1/payments/click/complete` with MD5 signature verification and idempotent completion.
- **Ledger:** double-entry `ledger_entries` written atomically on completion.
- **Effects:** subscription extension/reactivation or VIP boost (`vip_until + 24h`).

## Notes for Production

- Set real Payme/Click merchant credentials and enable webhook secret checks.
- Put Caddy/Nginx in front with HTTPS (Telegram Mini App requires HTTPS).
- Run migrations via a migration tool (goose/tern) in CI/CD; SQL is compatible.
- Add Redis-backed rate limiting and delayed job queue for tiered buyer-request broadcast (PRO 0s / START 5m / FREE 15m).
- Add image proxy/CDN for Telegram file IDs and observability (Prometheus/OpenTelemetry).
