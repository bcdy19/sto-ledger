#!/usr/bin/env bash
# Puts demo data on a fresh deployment through the request API (make ledger-sepolia must be running).
# Every request has a fixed idempotency key, so running the script again changes nothing.
set -euo pipefail

API="${API:-http://127.0.0.1:8091}"
for _ in $(seq 1 60); do curl -sf "$API/api/overview" >/dev/null && break; sleep 1; done
addr() { curl -sf "$API/api/registry" | jq -r --arg n "$1" '.known[] | select(.label == $n) | .address'; }
alice=$(addr alice); bob=$(addr bob); carol=$(addr carol); bank=$(addr bank)

ids=()
send() { # key body
  local id
  id=$(curl -sf -X POST "$API/api/requests" -H 'Content-Type: application/json' -H "Idempotency-Key: seed-$1" -d "$2" | jq -r .id)
  echo "  $1 → request $id"
  ids+=("$id")
}

echo "requests:"
send register-alice "{\"kind\":\"registerInvestor\",\"wallet\":\"$alice\",\"investorRef\":\"INST-A/1001\",\"institution\":\"INST-A\"}"
send register-bob   "{\"kind\":\"registerInvestor\",\"wallet\":\"$bob\",\"investorRef\":\"INST-A/1002\",\"institution\":\"INST-A\"}"
send register-carol "{\"kind\":\"registerInvestor\",\"wallet\":\"$carol\",\"investorRef\":\"INST-B/2001\",\"institution\":\"INST-B\"}"
send issue-alice    "{\"kind\":\"issue\",\"wallet\":\"$alice\",\"amount\":\"1000\"}"
send issue-bob      "{\"kind\":\"issue\",\"wallet\":\"$bob\",\"amount\":\"500\"}"
send issue-carol    "{\"kind\":\"issue\",\"wallet\":\"$carol\",\"amount\":\"300\"}"
send pledge-alice   "{\"kind\":\"pledge\",\"wallet\":\"$alice\",\"counterparty\":\"$bank\",\"amount\":\"300\"}"
send restrict-bob   "{\"kind\":\"restrict\",\"wallet\":\"$bob\",\"amount\":\"200\",\"reason\":100}"
send seize-carol    "{\"kind\":\"seize\",\"wallet\":\"$carol\",\"amount\":\"50\"}"

echo "waiting for the chain (requests on the same wallet go one block after another)..."
for id in "${ids[@]}"; do
  for _ in $(seq 1 120); do
    status=$(curl -sf "$API/api/requests/$id" | jq -r .status)
    case "$status" in executed|failed|rejected) break ;; esac
    sleep 3
  done
  curl -sf "$API/api/requests/$id" | jq -r '"  #\(.id) \(.kind) \(.status) \(.txHash // "") \(.error // "")"'
done
echo "the console's holdings follow the finalized block, about 15 minutes behind the head on Sepolia."
