#!/usr/bin/env bash
# Regenerates the Go bindings in internal/contracts from the Foundry build output.
set -euo pipefail

cd "$(dirname "$0")/.."
docker compose run --rm forge build >/dev/null
# Same go-ethereum version as go.mod, run outside the module so abigen's own deps stay out of go.sum.
GETH_VERSION=$(go list -m -f '{{.Version}}' github.com/ethereum/go-ethereum)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

for name in IdentityRegistry SecurityToken; do
  artifact="contracts/out/$name.sol/$name.json"
  jq '.abi' "$artifact" >"$tmp/$name.abi"
  jq -r '.bytecode.object' "$artifact" >"$tmp/$name.bin"
  out=$(echo "$name" | sed -E 's/([a-z])([A-Z])/\1_\2/g' | tr '[:upper:]' '[:lower:]')
  go run "github.com/ethereum/go-ethereum/cmd/abigen@$GETH_VERSION" \
    --abi "$tmp/$name.abi" --bin "$tmp/$name.bin" \
    --pkg contracts --type "$name" --out "internal/contracts/$out.go"
  echo "internal/contracts/$out.go"
done
