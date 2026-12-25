# Zebo-Market — Agent Handoff (to'liq)

Bu repo Jizzax Zebo savdo markazi (keyin boshqa mallar) uchun **Telegram Bot + Mini App (web)** + **Go API + Postgres** tizimi.

Maqsad: do'konlar telefon e'lonlarini bot/kanal orqali yuboradi, tizim parse qiladi, sayt (mini app)da xaridorlar qidiradi/ko'radi.

## Stack

- **API/Bot:** Go (`cmd/api`) — HTTP API + Telegram bot polling + billing worker
- **Parser:** `internal/parser` (deterministic, AI yo'q)
- **DB:** Postgres (migrations: `migrations/001..005`)
- **Web (Mini App):** Next.js static export (`web/`) — Cloudflare Pages uchun mos
- **Repo:** https://github.com/asadbekabdulboqiyev/zebo-market

## Hozirgi production (free)

- Web: https://zebo-market.pages.dev (Cloudflare Pages)
- API/Space: https://asadbek0421-zebo-market-api.hf.space (Hugging Face Docker Space)
- DB: Neon Postgres (free) — connection string HF Space secret ichida (`DATABASE_URL`)
- Bot: @zebomarket_bot (polling, HF Space ichida ishlaydi)

> Eslatma: HF Space birinchi build/start vaqt oladi. Secret o'zgarsa restart/rebuild kerak bo'lishi mumkin.

## Muhim papkalar

- `cmd/api/main.go` — API + bot + worker entrypoint
- `internal/transport/httptransport/` — HTTP route/handlerlar
- `internal/transport/telegram/` — Telegram bot handlerlari (admin komandalar shu yerda)
- `internal/repository/postgres/` — DB querylar
- `internal/parser/` — telefon matn parseri
- `migrations/` — SQL schema + seed
- `web/src/app/page.tsx` — asosiy UI (do'konlar + telefonlar + modal)
- `web/src/lib/api.ts` — frontend API client (`NEXT_PUBLIC_API_BASE_URL`, `?api=` override)

## API (asosiy)

- `GET /health`
- `GET /api/v1/malls`
- `GET /api/v1/shops?mall=zebo-jizzax`
- `GET /api/v1/shops/{id}`
- `GET /api/v1/shops/{id}/phones`
- `GET /api/v1/phones` (filter/search)
- `GET /api/v1/phones/{id}`
- `GET /api/v1/admin/stats`

## Telegram bot (admin komandalar)

Admin ID: `.env` dagi `ADMIN_TELEGRAM_IDS`.

- `/admin` — yordam
- `/stats` — statistika
- `/shops` — do'konlar
- `/shop <id>` — do'kon + telefonlar
- `/addshop <mall_id>|<raqam>|<nom>|<tel>|<owner_tg_id>`
- `/setowner <shop_id> <telegram_id>`
- `/rename <shop_id> <nom>`
- `/setdesc <shop_id> <tavsif>`
- `/sethours <shop_id> <09:00-21:00>`
- `/setmap <shop_id> <url>`
- `/setphone <shop_id> <+998...>`
- `/extend <shop_id> <kun>`
- `/phones` — oxirgi telefonlar
- `/price <phone_id> <usd>`
- `/sold <phone_id>`
- `/delphone <phone_id>`
- `/vip <phone_id> <kun>`

**E'lon qo'shish:** do'kon egasi/admin botga matn yuboradi:
`iPhone 15 Pro 256GB yangi karobka dok 1100$` → parser ajratadi → DBga yoziladi → saytda chiqadi.

## Lokal ishga tushirish

```bash
cp .env.example .env
# .env ni to'ldiring (BOT_TOKEN, DATABASE_URL, ...)

# DB
psql "$DATABASE_URL" -f migrations/001_init.sql
psql "$DATABASE_URL" -f migrations/002_seed_zebo.sql
psql "$DATABASE_URL" -f migrations/003_shop_phone_images.sql
psql "$DATABASE_URL" -f migrations/004_seed_remax.sql
psql "$DATABASE_URL" -f migrations/005_fill_shop_details.sql

# API + bot
go run ./cmd/api

# Web
cd web
npm ci
npm run dev
```

Tekshiruv:
```bash
go test ./...
go build ./...
cd web && npm run build
```

## Environment variables (asosiy)

- `DATABASE_URL` (secret)
- `BOT_TOKEN` (secret)
- `BOT_USERNAME`
- `ADMIN_TELEGRAM_IDS` (comma-separated)
- `BOT_POLLING=true`
- `HTTP_ADDR=:8080` (local) / `:7860` (HF Space)
- `WEBAPP_URL` (Cloudflare Pages URL)
- `DEFAULT_USD_TO_UZS`
- `PAYME_*`, `CLICK_*` (keyin prod to'lov uchun)

## Deploy

### Web (Cloudflare Pages)
- Static export: `web/next.config.ts` -> `output: "export"`
- Build: `cd web && npm ci && npm run build`
- Output: `web/out`
- Env: `NEXT_PUBLIC_API_BASE_URL=https://<api-host>/api/v1`

### API+Bot (Hugging Face Docker Space)
- Repo root `Dockerfile` ishlatiladi
- Space secrets: `DATABASE_URL`, `BOT_TOKEN`
- Space variables: `HTTP_ADDR=:7860`, `BOT_POLLING=true`, `WEBAPP_URL`, `ADMIN_TELEGRAM_IDS`, ...

## Qoidalar (agentlar uchun)

1. **Secretlarni commit qilmang** (`.env`, tokenlar, DB URL password).
2. O'zgarishdan keyin `go test ./...` va `go build ./...` ni ishga tushiring.
3. Web o'zgarsa `cd web && npm run build` tekshiring.
4. DB o'zgarishi bo'lsa yangi migration qo'shing (`migrations/006_...sql`), eski migrationni buzmaying.
5. Parserni deterministic qoldiring (AI qo'shmang).
6. Admin/bot command qo'shsangiz:
   - `internal/transport/telegram/handler.go` (routing + handler)
   - kerak bo'lsa `internal/repository/postgres/repo_admin.go` (query)
   - `AGENTS.md` va README ni yangilang
7. UI o'zgarishida mobil-first va oddiy UX saqlansin (bozor foydalanuvchilari uchun).

## Yaxshilash uchun navbat (priority)

1. Bot admin komandalarini kengaytirish (inline buttons, tasdiqlash, pagination)
2. Do'kon paneli (web-admin) — telefon CRUD, rasm upload
3. Rasm upload (Telegram file_id -> CDN/Cloudflare R2)
4. Kanal postlarini to'liq avtomatik sync (edit/delete handling yaxshilash)
5. Qidiruv relevance va filterlarni kuchaytirish
6. To'lov (Payme/Click) prod credentials bilan yakunlash
7. Monitoring/logging/alerts (Sentry, health checks)
8. Rate limit + anti-spam + audit log

## Tezkor debug

- API health: `curl https://asadbek0421-zebo-market-api.hf.space/health`
- Shops: `curl https://asadbek0421-zebo-market-api.hf.space/api/v1/shops`
- Web API override: `https://zebo-market.pages.dev/?api=https://.../api/v1`
