#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
set -a
source .env
set +a
# Force local DB for local always-on mode (Neon used by HF; local is for this Mac)
export DATABASE_URL="postgres://zebo:zebo@localhost:5432/zebo?sslmode=disable"
export BOT_POLLING=true
export HTTP_ADDR=:8080
export WEBAPP_URL="${WEBAPP_URL:-https://zebo-market.pages.dev}"
exec ./bin/zebo-api >> logs/api.log 2>&1
