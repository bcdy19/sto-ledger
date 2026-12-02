#!/usr/bin/env bash
# Sends requests through a running ledger server (make ledger) and waits for their outcome:
# one that must execute, a retry with the same idempotency key, and one the preflight must refuse.
set -euo pipefail

API="${API:-http://127.0.0.1:8090}"
run="smoke-$(date +%s)"

for _ in $(seq 1 60); do curl -sf "$API/api/overview" >/dev/null && break; sleep 1; done
alice=$(curl -sf "$API/api/registry" | jq -r '.known[] | select(.label == "alice") | .address')
bob=$(curl -sf "$API/api/registry" | jq -r '.known[] | select(.label == "bob") | .address')

post() { # key body -> prints "status id"
  local out code
  out=$(curl -s -w '\n%{http_code}' -X POST "$API/api/requests" -H 'Content-Type: application/json' -H "Idempotency-Key: $1" -d "$2")
  code=$(tail -n1 <<<"$out")
  echo "$code $(sed '$d' <<<"$out" | jq -r '.id // empty')"
}

wait_final() { # id -> prints final status
  for _ in $(seq 1 60); do
    status=$(curl -sf "$API/api/requests/$1" | jq -r .status)
    case "$status" in executed|failed|rejected) echo "$status"; return ;; esac
    sleep 1
  done
  echo "timeout"
}

read -r code id <<<"$(post "$run-issue" "{\"kind\":\"issue\",\"wallet\":\"$alice\",\"amount\":\"10\"}")"
[ "$code" = 201 ] || { echo "create returned $code"; exit 1; }
read -r code again <<<"$(post "$run-issue" "{\"kind\":\"issue\",\"wallet\":\"$alice\",\"amount\":\"10\"}")"
[ "$code" = 200 ] && [ "$again" = "$id" ] || { echo "retry returned $code / request $again, want 200 / $id"; exit 1; }
read -r code _ <<<"$(post "$run-issue" "{\"kind\":\"issue\",\"wallet\":\"$alice\",\"amount\":\"11\"}")"
[ "$code" = 409 ] || { echo "reused key with another body returned $code, want 409"; exit 1; }

status=$(wait_final "$id")
[ "$status" = executed ] || { echo "request $id ended as $status"; exit 1; }
echo "request $id executed; retry with the same key returned the same request; a different body was refused"

balance=$(curl -sf "$API/api/wallets/$bob" | jq -r .holding.available)
read -r code refused <<<"$(post "$run-redeem" "{\"kind\":\"redeem\",\"wallet\":\"$bob\",\"amount\":\"$((balance + 1))\"}")"
status=$(wait_final "$refused")
error=$(curl -sf "$API/api/requests/$refused" | jq -r .error)
[ "$status" = rejected ] && [[ "$error" == InsufficientAvailable* ]] || { echo "overdraw ended as $status: $error"; exit 1; }
echo "request $refused rejected before signing: $error"
