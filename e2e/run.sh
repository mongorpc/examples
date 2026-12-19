#!/usr/bin/env bash
# Runs the non-interactive examples against a MongoRPC server started with
# infra/docker-compose.yml settings (or the equivalent flags), and checks
# that security rules keep users apart. Used by CI; you can run it locally
# once the server is up.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
export MONGORPC_ADDRESS=${MONGORPC_ADDRESS:-localhost:50051}

step() { printf '\n== %s\n' "$*"; }
fail() { echo "FAIL: $*" >&2; exit 1; }

alice=$(node infra/token.mjs alice)
bob=$(node infra/token.mjs bob)

step "Go admin-tools (admin key)"
(cd go/admin-tools && go run .)

step "Go todo-cli as alice"
cd "$root/go/todo-cli"
out=$(MONGORPC_TOKEN=$alice go run . add "e2e go todo")
echo "$out"
id=$(grep -o '[0-9a-f]\{24\}' <<<"$out")
MONGORPC_TOKEN=$alice go run . done "$id"
MONGORPC_TOKEN=$alice go run . list | tee /dev/stderr | grep "\[x\] e2e go todo" >/dev/null || fail "alice cannot see her finished todo"

step "Rules: bob cannot read alice's todos"
if MONGORPC_TOKEN=$bob go run . list | grep -q "e2e go todo"; then fail "bob can read alice's todo"; fi
echo "ok"

step "Rules: bob cannot change or delete alice's todo"
if MONGORPC_TOKEN=$bob go run . done "$id" 2>/dev/null; then fail "bob updated alice's todo"; fi
if MONGORPC_TOKEN=$bob go run . delete "$id" 2>/dev/null; then fail "bob deleted alice's todo"; fi
MONGORPC_TOKEN=$alice go run . list | grep "e2e go todo" >/dev/null || fail "alice's todo is gone"
echo "ok"

step "Rules: no token, no access"
if MONGORPC_TOKEN=not.a.jwt go run . list 2>/dev/null; then fail "an invalid token was accepted"; fi
echo "ok"

MONGORPC_TOKEN=$alice go run . delete "$id"

step "TypeScript node-cli as alice"
cd "$root/ts/node-cli"
MONGORPC_TOKEN=$alice npx tsx index.ts add "e2e ts todo"
MONGORPC_TOKEN=$alice npx tsx index.ts list | tee /dev/stderr | grep "e2e ts todo" >/dev/null || fail "ts todo missing"

step "TypeScript admin-script"
(cd "$root/ts/admin-script" && npx tsx index.ts)

step "Dart console_crud"
(cd "$root/dart/console_crud" && MONGORPC_TOKEN=$alice dart run) | tee /dev/stderr | grep "Added visitor" >/dev/null || fail "dart insert failed"

step "Connect protocol: plain JSON over HTTP"
curl -fsS -H 'Content-Type: application/json' -H "Authorization: Bearer $alice" \
  -d '{"database":"examples","collection":"products"}' \
  "http://$MONGORPC_ADDRESS/mongorpc.v1.MongoRPC/ListDocuments" | tee /dev/stderr | grep "ABC-123" >/dev/null || fail "Connect JSON call failed"

step "MCP endpoint: tools/list and find"
mcp() {
  curl -fsS "http://$MONGORPC_ADDRESS/mcp" -H "Authorization: Bearer $alice" \
    -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -d "$1"
}
mcp '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | grep '"find"' >/dev/null || fail "MCP tools/list has no find tool"
mcp '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"find","arguments":{"database":"examples","collection":"products","filter":{"sku":"ABC-123"}}}}' \
  | tee /dev/stderr | grep "Gaming Mouse" >/dev/null || fail "MCP find failed"

printf '\nAll examples passed.\n'
