# Zebo-Market — Siz to'ldiradigan joylar (qisqa instruktsiya)

Bu fayl sizga nima qayerga kiritishni ko'rsatadi. Kod tayyor, siz faqat tashqi sozlamalarni kiritasiz.

## 1) `.env` faylini to'ldiring (eng muhim)

Fayl: `/Users/asadbek/zebo-market/.env` (men ochib qo'ydim).

### Majburiy (bot ishlashi uchun)
- `BOT_TOKEN=` — @BotFather bergan token.
  - Misol: `BOT_TOKEN=7123456789:AAHxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx`
- `BOT_USERNAME=` — bot username (@siz).
  - Misol: `BOT_USERNAME=zebo_jizzakh_bot`
- `ADMIN_TELEGRAM_IDS=` — o'zingizning Telegram ID.
  - Misol: `ADMIN_TELEGRAM_IDS=123456789`
  - (ID ni @userinfobot yoki shunga o'xshash botdan olishingiz mumkin)

### Local test uchun tavsiya
- `BOT_POLLING=true` (webhook kerak emas)
- `WEBAPP_URL=http://localhost:3000`
- `BASE_URL=http://localhost:8080`
- `APP_ENV=development`

### Production uchun (keyinroq)
- `APP_ENV=production`
- `BASE_URL=https://api.sizning-domain.uz` (HTTPS majburiy)
- `WEBAPP_URL=https://app.sizning-domain.uz` (HTTPS majburiy)
- `BOT_POLLING=false`
- `SET_WEBHOOK=true`
- `WEBHOOK_SECRET=` uzun random qiymat qo'ying

## 2) Qayerdan olasiz (tashqi xizmatlar)

### Telegram Bot
1. Telegramda @BotFather -> `/newbot`
2. Tokenni oling -> `.env` dagi `BOT_TOKEN` ga qo'ying
3. Bot username -> `BOT_USERNAME`
4. Mini App URL (prod): @BotFather -> Bot Settings -> Menu Button / Web App -> `WEBAPP_URL`

### Admin Telegram ID
- O'zingizning ID ni kiriting (`ADMIN_TELEGRAM_IDS`).
- Bu `/stats` va admin endpointlarni himoya qiladi.

### Payme (ixtiyoriy, to'lov kerak bo'lganda)
`.env`:
- `PAYME_MERCHANT_ID=...`
- `PAYME_KEY=...` (prod)
- `PAYME_TEST_KEY=...` (test)

Payme kabinetida webhook URL:
- `https://API_DOMAININGIZ/api/v1/payments/payme`

### Click (ixtiyoriy, to'lov kerak bo'lganda)
`.env`:
- `CLICK_SERVICE_ID=...`
- `CLICK_MERCHANT_ID=...`
- `CLICK_SECRET_KEY=...`
- `CLICK_MERCHANT_USER_ID=...`

Click kabinetida:
- Prepare URL: `https://API_DOMAININGIZ/api/v1/payments/click/prepare`
- Complete URL: `https://API_DOMAININGIZ/api/v1/payments/click/complete`

## 3) Ishga tushirish

### Docker bilan (tavsiya)
```bash
cd /Users/asadbek/zebo-market
# .env ni to'ldirgandan keyin:
docker compose up --build
```
- API: http://localhost:8080/health
- Web: http://localhost:3000

### Local (Docker siz)
```bash
cd /Users/asadbek/zebo-market
go run ./cmd/api
# boshqa terminalda:
cd /Users/asadbek/zebo-market/web
npm run dev
```
(`BOT_POLLING=true` bo'lsa bot ham shu jarayonda ishlaydi)

## 4) DBga qo'lda kiritiladigan narsa (birinchi ishga tushirishda)

Siz kamida 1 ta **shop** ni DBga bog'lashingiz kerak, shunda kanal postinglari avtomatik parsing bo'ladi.

Kerak maydonlar (`shops` jadvali):
- `mall_id` (Zebo Jizzax = migrations seed'dagi 1-chi mall)
- `owner_user_id` (`users` jadvalidagi sotuvchi)
- `shop_name`, `shop_number`, `floor`, `phone_number`
- `telegram_channel_id` (kanal ID, odatda `-100...`)

Misol (psql orqali):
```sql
-- 1) Sotuvchi user (telegram_id ni sotuvchining real ID siga almashtiring)
INSERT INTO users (telegram_id, username, first_name)
VALUES (111111111, 'seller_username', 'Sotuvchi')
ON CONFLICT (telegram_id) DO UPDATE SET username=EXCLUDED.username
RETURNING id;

-- 2) Shop (owner_user_id ni yuqoridagi id bilan almashtiring)
INSERT INTO shops (mall_id, owner_user_id, shop_name, floor, shop_number, phone_number, telegram_channel_id, telegram_channel_title)
VALUES (
  (SELECT id FROM malls WHERE slug='zebo-jizzakh'),
  1,               -- <-- owner_user_id
  'Ali Phones',
  '2',
  '18',
  '+998901234567',
  -1001234567890,  -- <-- sotuvchi kanal ID
  'Ali Phones Channel'
);
```

Shundan keyin shu kanalga telefon post yozsangiz, bot parser qilib `phones` jadvaliga qo'shadi.

## 5) Tekshiruv buyruqlari

```bash
cd /Users/asadbek/zebo-market
make test     # parser + webapp auth testlar
make build    # Go build
cd web && npm run build
```

## Eslatma
- `.env` ni hech qachon gitga push qilmang.
- `go.sum` bor, build/test o'tgan.
- Paymentlarni kiritmasangiz ham search/bot/parser ishlayveradi (Payme/Click maydonlarini bo'sh qoldirsa bo'ladi).
