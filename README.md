# Zebo Market

Jizzax (Zebo savdo markazi) uchun telefon bozori vitrinasi.

- **Web (Mini App):** https://zebo-market.pages.dev
- **API:** https://zebo-market.onrender.com
- **API Proxy (Cloudflare Worker):** https://zebo-api-proxy.jyhbd2yc9p.workers.dev
- **Bot:** https://t.me/zebomarket_bot

## Nima qiladi

### Xaridor
- Telefonlarni qidirish/filtrlash (brend, narx, holat, xotira, batareya, bozor).
- Do‘kon profili va do‘kondagi telefonlar.
- Telefon detal sahifasi (`/phone?id=...`) va ulashish linki.
- Sotuvchiga Telegram/telefon orqali bog‘lanish.
- Bron/buyurtma qoldirish.
- Noto‘g‘ri e’lon haqida shikoyat yuborish.

### Do‘kon egasi (Telegram Mini App)
- O‘z do‘kon profilini tahrirlash.
- E’lon qo‘shish/tahrirlash/o‘chirish/sotildi.
- Rasm URL yoki telefondan rasm yuklash (Telegram Bot API orqali).
- Buyurtmalarni ko‘rish va statusini o‘zgartirish.

### Admin/Bot
- Telegram bot orqali do‘kon/e’lon/promo/billing boshqaruv buyruqlari.
- Admin API: stats, reports.
- Telegram webhook / channel post import oqimi.

## Texnologiya
- **Backend:** Go (chi), PostgreSQL (pgx), Telegram Bot API
- **Frontend:** Next.js (static export), Tailwind CSS
- **Infra (free):** Cloudflare Pages + Render Docker Web Service + Neon Postgres + Cloudflare Worker proxy + GitHub Actions keepalive

## Lokal ishga tushirish

```bash
cp .env.example .env   # yoki .env ni to'ldiring
go run ./cmd/api
```

Web:

```bash
cd web
npm ci
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080/api/v1 npm run dev
```

## Tekshiruv

```bash
go test ./...
go build ./...
cd web && npm run build
```

## Muhim env

- `DATABASE_URL`
- `BOT_TOKEN`
- `BOT_USERNAME`
- `WEBAPP_URL`
- `BASE_URL`
- `ADMIN_TELEGRAM_IDS`
- `INIT_DATA_MAX_AGE_SECONDS`

## Hozirgi cheklovlar (rost)

- **Rasm saqlash**: web upload Telegram file sifatida saqlanadi; bu MVP uchun ishlaydi, lekin CDN/media management (R2/S3) darajasida emas.
- **Render free**: cold-start bo‘lishi mumkin (keepalive bor, lekin 100% always-on kafolat yo‘q).
- **Admin panel**: to‘liq web admin dashboard yo‘q (asosiy boshqaruv bot + ayrim admin API orqali).
- **Monitoring**: bazaviy `health` va audit log bor, lekin Sentry/alerting/metrics to‘liq yo‘q.
- **SEO**: `/phone?id=` sahifasi bor, lekin har e’lon uchun server-side dynamic metadata/SSR yo‘q (static export cheklovi).
- **Test qamrovi**: bazaviy testlar bor, lekin end-to-end va ko‘proq integration testlar yetarli emas.
- **Order flow**: bron/so‘rov oqimi bor (vitrina modeli), to‘lov va yetkazib berish yo‘q.
- **Moderatsiya**: report tizimi bor, lekin katta hajm uchun to‘liq moderation workflow/UI kerak bo‘ladi.

## Loyiha holati

Bu loyiha **real ishlaydigan MVP**. Jizzax/Zebo bozorida pilot qilish uchun yetarli, lekin biznes sifatida o‘sishi uchun do‘konlar onboarding’i, muntazam moderatsiya va trafik (Telegram/QR/Instagram) kerak.
