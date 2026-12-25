#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
LOG="logs/tunnel.log"
LAST=""
TOKEN_FILE="$HOME/.zebo-market-secrets/cf_worker_token"
ACCOUNT_ID="90e3c38afcc3a2804f9bf3459479688c"
while true; do
  URL=$(grep -o 'https://[a-z0-9-]*\.trycloudflare\.com' "$LOG" | tail -1 || true)
  if [ -n "$URL" ] && [ "$URL" != "$LAST" ] && [ -f "$TOKEN_FILE" ]; then
    TOKEN=$(cat "$TOKEN_FILE")
    # update worker binding
    SCRIPT=$(cat <<'JS'
export default {
  async fetch(request, env) {
    const target = (env.API_ORIGIN || "https://localhost").replace(/\/$/, "");
    const url = new URL(request.url);
    const dest = new URL(target);
    url.protocol = dest.protocol;
    url.hostname = dest.hostname;
    url.port = dest.port;
    const headers = new Headers(request.headers);
    headers.set("Host", dest.hostname);
    const init = { method: request.method, headers, redirect: "follow" };
    if (request.method !== "GET" && request.method !== "HEAD") init.body = request.body;
    if (request.method === "OPTIONS") {
      return new Response(null, {status:204, headers:{"access-control-allow-origin":"*","access-control-allow-headers":"*","access-control-allow-methods":"GET,POST,PUT,PATCH,DELETE,OPTIONS"}});
    }
    const resp = await fetch(url.toString(), init);
    const outHeaders = new Headers(resp.headers);
    outHeaders.set("access-control-allow-origin", "*");
    outHeaders.set("access-control-allow-headers", "*");
    outHeaders.set("access-control-allow-methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS");
    return new Response(resp.body, {status: resp.status, headers: outHeaders});
  }
};
JS
)
    META=$(python3 -c "import json,sys; print(json.dumps({'main_module':'worker.js','bindings':[{'type':'plain_text','name':'API_ORIGIN','text':sys.argv[1]}]}))" "$URL")
    curl -s -X PUT "https://api.cloudflare.com/client/v4/accounts/$ACCOUNT_ID/workers/scripts/zebo-api-proxy" \
      -H "Authorization: Bearer $TOKEN" \
      -F "metadata=$META;type=application/json" \
      -F "worker.js=@-;type=application/javascript+module;filename=worker.js" <<< "$SCRIPT" >/tmp/zebo-worker-update.log 2>&1 || true
    echo "$(date): updated worker to $URL" >> logs/watchdog.log
    LAST="$URL"
  fi
  sleep 30
done
