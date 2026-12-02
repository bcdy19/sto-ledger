#!/usr/bin/env bash
# Generates the QBFT genesis and four validator keys under network/generated/.
# The keys are throwaway and only for the local network; the directory is gitignored.
set -euo pipefail

cd "$(dirname "$0")/.."
BESU_IMAGE="${BESU_IMAGE:-hyperledger/besu:25.11.0}"
OUT=network/generated
SUBNET_PREFIX=10.36.43

if [ -f "$OUT/genesis.json" ]; then
  echo "network/generated already exists (run 'make clean' to start over)"
  exit 0
fi

rm -rf "$OUT"
mkdir -p "$OUT"
# Run as the host user so the generated files are readable outside the container on Linux too.
docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/network:/network" "$BESU_IMAGE" \
  operator generate-blockchain-config \
  --config-file=/network/qbft-config.json \
  --to=/network/generated/raw \
  --private-key-file-name=key >/dev/null 2>&1 || true
# Besu 25.x writes the files and then exits non-zero ("Output directory already exists"),
# so success is judged by the output instead of the exit code.
if [ ! -f "$OUT/raw/genesis.json" ]; then
  echo "genesis generation failed" >&2
  exit 1
fi

cp "$OUT/raw/genesis.json" "$OUT/genesis.json"

enodes=()
i=1
for dir in "$OUT"/raw/keys/*/; do
  mkdir -p "$OUT/node$i"
  cp "$dir/key" "$dir/key.pub" "$OUT/node$i/"
  pub=$(sed 's/^0x//' "$dir/key.pub")
  enodes+=("enode://$pub@$SUBNET_PREFIX.1$i:30303")
  echo "validator $i: $(basename "$dir")"
  i=$((i + 1))
done
rm -rf "$OUT/raw"
# The Besu containers run as their own user and must read the (throwaway) node keys.
chmod -R a+rX "$OUT"

# Every node reads its peers from BESU_BOOTNODES (see compose.yaml).
(IFS=,; echo "BESU_BOOTNODES=${enodes[*]}") >"$OUT/besu.env"
echo "genesis and keys written to $OUT"
