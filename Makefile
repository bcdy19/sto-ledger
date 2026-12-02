# Local workflow: make network → make deploy → make ledger (console) → make demo
COMPOSE  := docker compose
CHAIN_ID := 3643
DATABASE_URL ?= postgres://sto:sto@127.0.0.1:54339/sto_ledger?sslmode=disable
# Local-only keys are derived from public labels (keccak256("sto-ledger/local/<name>")).
# Anyone can recompute them, so they must never hold anything outside this network.
OPERATOR_KEY = $(shell $(COMPOSE) run --rm --no-deps --entrypoint cast forge keccak sto-ledger/local/operator)

.PHONY: network deploy demo ledger console smoke reconcile break-ledger rebuild deploy-sepolia ledger-sepolia seed-sepolia down clean test test-go test-contracts bindings

network:
	./scripts/network-init.sh
	$(COMPOSE) up -d --wait besu-1 besu-2 besu-3 besu-4 postgres

deploy:
	DEPLOYER_PRIVATE_KEY=$(OPERATOR_KEY) $(COMPOSE) run --rm -e DEPLOYER_PRIVATE_KEY \
		-e DEPLOYMENT_FILE=../deployments/$(CHAIN_ID).json forge \
		script script/Deploy.s.sol --rpc-url http://besu-1:8545 --broadcast --legacy --with-gas-price 0

demo:
	go run ./cmd/demo

# Indexer + API + console on http://127.0.0.1:8090
ledger: console
	go run ./cmd/ledger -db '$(DATABASE_URL)'

# Send requests through the running ledger server and check how they end.
smoke:
	./scripts/request-smoke.sh

# Compare the ledger with the chain (exit 1 on a mismatch).
reconcile:
	go run ./cmd/ledgerctl reconcile -db '$(DATABASE_URL)'

# Corrupt the ledger database on purpose to see reconciliation catch it. The chain is not touched.
break-ledger:
	go run ./cmd/ledgerctl break -db '$(DATABASE_URL)'

REASON ?= make rebuild
rebuild:
	go run ./cmd/ledgerctl rebuild -db '$(DATABASE_URL)' -reason '$(REASON)'

console: web/node_modules
	cd web && npm run build

web/node_modules: web/package-lock.json
	cd web && npm ci
	touch web/node_modules

down:
	$(COMPOSE) down

# Removes chain data, the ledger database, validator keys and the local deployment record.
clean:
	$(COMPOSE) down -v
	rm -rf network/generated deployments/$(CHAIN_ID).json

test: test-contracts test-go

# The ledger tests need Postgres (make network starts it).
test-go:
	STO_TEST_DATABASE_URL='$(DATABASE_URL)' go test ./...

test-contracts:
	$(COMPOSE) run --rm forge fmt --check
	$(COMPOSE) run --rm forge test

# Regenerates internal/contracts after a contract change.
bindings:
	./scripts/bindings.sh

# --- Sepolia ---------------------------------------------------------------------------------
# Keys are never passed on a command line. Export them in your own shell first:
#   read -r -s DEPLOYER_PRIVATE_KEY && export DEPLOYER_PRIVATE_KEY
SEPOLIA_RPC_URL      ?= https://ethereum-sepolia-rpc.publicnode.com
SEPOLIA_DATABASE_URL ?= postgres://sto:sto@127.0.0.1:54339/sto_ledger_sepolia?sslmode=disable
SEPOLIA_ADDR         ?= 127.0.0.1:8091

# Optional: AGENT_INST_A=0x... AGENT_INST_B=0x... appoint institution agents in the same run.
# Gas comes from the node's eth_estimateGas, not Foundry's local simulation: Sepolia charges far more
# for storing contract code than the local EVM rules assume (the first attempt ran out of gas).
# The margin stays at 10% because the token's estimate is close to the per-transaction gas cap.
deploy-sepolia:
	@test -n "$$DEPLOYER_PRIVATE_KEY" || { echo "DEPLOYER_PRIVATE_KEY is not set: read -r -s DEPLOYER_PRIVATE_KEY && export DEPLOYER_PRIVATE_KEY"; exit 1; }
	$(COMPOSE) run --rm -e DEPLOYER_PRIVATE_KEY -e AGENT_INST_A -e AGENT_INST_B \
		-e DEPLOYMENT_FILE=../deployments/11155111.json forge \
		script script/Deploy.s.sol --rpc-url $(SEPOLIA_RPC_URL) --broadcast --slow \
		--skip-simulation --gas-estimate-multiplier 110

# Ledger, request processor and console for Sepolia on http://127.0.0.1:8091, in its own database.
# Requests are signed with OPERATOR_PRIVATE_KEY (and AGENT_INST_A_PRIVATE_KEY for book transfers).
ledger-sepolia: console
	$(COMPOSE) up -d --wait postgres
	$(COMPOSE) exec -T postgres sh -c "psql -U sto -d sto_ledger -tAc \"SELECT 1 FROM pg_database WHERE datname = 'sto_ledger_sepolia'\" | grep -q 1 || createdb -U sto sto_ledger_sepolia"
	@test -n "$$OPERATOR_PRIVATE_KEY" || echo "OPERATOR_PRIVATE_KEY is not set: requests will be stored but not sent"
	go run ./cmd/ledger -rpc $(SEPOLIA_RPC_URL) -deployment deployments/11155111.json \
		-db '$(SEPOLIA_DATABASE_URL)' -addr $(SEPOLIA_ADDR)

# Registers the demo investors and gives them holdings through the request API (safe to run twice).
seed-sepolia:
	API=http://$(SEPOLIA_ADDR) ./scripts/seed.sh
