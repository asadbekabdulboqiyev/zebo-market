#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
exec /opt/homebrew/bin/cloudflared tunnel --no-autoupdate --url http://localhost:8080 >> logs/tunnel.log 2>&1
