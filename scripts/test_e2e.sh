#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

if [[ -d "${HOME:-}/.local/bin" && ":$PATH:" != *":${HOME}/.local/bin:"* ]]; then
  export PATH="${HOME}/.local/bin:$PATH"
fi

export GOMODCACHE="${GOMODCACHE:-${WS_ROOT:-$HOME/ws}/ws-cache/go/mod}"
mkdir -p "$GOMODCACHE"

UI_IMAGE="${AGENT_WS_UI_IMAGE:-agent-ws-ui:dev}"
PNPM_STORE_HOST="${PNPM_STORE_DIR:-${WS_ROOT:-$HOME/ws}/ws-cache/pnpm}"
mkdir -p "$PNPM_STORE_HOST"
DOCKER_MEM_LIMIT="${WS_MEMORY_LIMIT:-4g}"

# 1. Build UI and pure-Go binaries cleanly.
"$ROOT_DIR/scripts/build.sh"

# 2. Confirm built binaries report their versions cleanly.
ws_version="$("$ROOT_DIR/build/ws" --version)"
echo "e2e: ws --version => $ws_version"
if [[ "$ws_version" != ws\ version\ * ]]; then
  echo "e2e: unexpected ws --version output: $ws_version" >&2
  exit 1
fi

libcheck_version="$("$ROOT_DIR/build/ws-libcheck" --version)"
echo "e2e: ws-libcheck --version => $libcheck_version"
if [[ "$libcheck_version" != ws-libcheck\ version\ * ]]; then
  echo "e2e: unexpected ws-libcheck --version output: $libcheck_version" >&2
  exit 1
fi

# 3. Confirm ui.DistFS embeds dist/index.html and production assets.
CGO_ENABLED=1 go test -race -timeout 60s -v -run '^TestUIDistFSEmbedsIndexHTML$' ./tests/...

# 4. Confirm Playwright Chromium launches inside agent-ws-ui:dev and renders ui/dist/.
docker run --rm \
  --memory "$DOCKER_MEM_LIMIT" --memory-swap "$DOCKER_MEM_LIMIT" \
  --user "$(id -u):$(id -g)" \
  -e PNPM_STORE_DIR=/pnpm-store \
  -e PNPM_CONFIG_STORE_DIR=/pnpm-store \
  -v "$ROOT_DIR:/workspace" \
  -v "$PNPM_STORE_HOST:/pnpm-store" \
  "$UI_IMAGE" \
  node --input-type=module -e '
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import { chromium } from "@playwright/test";

const distDir = path.resolve("/workspace/ui/dist");
const mimeTypes = {
  ".html": "text/html; charset=utf-8",
  ".js": "application/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".svg": "image/svg+xml",
  ".json": "application/json; charset=utf-8",
};

const server = http.createServer((req, res) => {
  const reqPath = (req.url || "/").split("?")[0];
  const relPath = reqPath === "/" ? "index.html" : reqPath.replace(/^\/+/, "");
  const fullPath = path.resolve(distDir, relPath);
  if (!fullPath.startsWith(distDir + path.sep) && fullPath !== path.join(distDir, "index.html")) {
    res.writeHead(403);
    res.end("forbidden");
    return;
  }
  if (!fs.existsSync(fullPath)) {
    res.writeHead(404);
    res.end("not found");
    return;
  }
  const ext = path.extname(fullPath);
  res.writeHead(200, { "content-type": mimeTypes[ext] || "application/octet-stream" });
  fs.createReadStream(fullPath).pipe(res);
});

await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
const address = server.address();
if (!address || typeof address === "string") {
  throw new Error("failed to bind ephemeral HTTP server");
}
const baseUrl = `http://127.0.0.1:${address.port}/`;

let browser;
try {
  browser = await chromium.launch({ headless: true });
  const page = await browser.newPage();
  const pageErrors = [];
  page.on("pageerror", (err) => pageErrors.push(err.message));

  await page.goto(baseUrl, { waitUntil: "networkidle" });
  const heading = (await page.locator("h1").first().textContent())?.trim();
  if (heading !== "agent-ws") {
    throw new Error(`expected <h1>agent-ws</h1>, got ${JSON.stringify(heading)}`);
  }
  if (pageErrors.length > 0) {
    throw new Error(`unexpected page errors: ${pageErrors.join("; ")}`);
  }
  console.log(`e2e: Playwright Chromium rendered ${baseUrl} (<h1>${heading}</h1>)`);
} finally {
  if (browser) {
    await browser.close();
  }
  await new Promise((resolve) => server.close(resolve));
}
'
