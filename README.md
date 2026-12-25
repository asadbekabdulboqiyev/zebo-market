# Zebo-Market

Telegram Bot + Mini App marketplace (Go + Postgres + Next.js).

- Web: https://zebo-market.pages.dev
- API: https://asadbek0421-zebo-market-api.hf.space
- Bot: @zebomarket_bot

## Docs

- **Agentlar uchun to'liq yo'riqnoma:** [AGENTS.md](./AGENTS.md)
- Setup (local): [SETUP_UZ.md](./SETUP_UZ.md)

## Quick start

```bash
go run ./cmd/api
cd web && npm ci && npm run dev
```

## Tests

```bash
go test ./...
go build ./...
cd web && npm run build
```
