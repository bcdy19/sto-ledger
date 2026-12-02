// Package app wires the node, the deployment file and the ledger database together
// for the ledger server and the ledgerctl tool.
package app

import (
	"context"
	"crypto/ecdsa"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/bcdy19/sto-ledger/internal/deployment"
	"github.com/bcdy19/sto-ledger/internal/devkeys"
	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/bcdy19/sto-ledger/internal/ops"
	"github.com/bcdy19/sto-ledger/internal/recon"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	LocalChainID   = 3643
	SepoliaChainID = 11155111
)

// Flags are the connection settings both commands share.
type Flags struct {
	RPC, Deployment, DB string
	Confirmations       uint64
	// Finality is "auto" (latest on the local QBFT chain, finalized elsewhere), "latest" or "finalized".
	Finality string
}

func (f *Flags) Register(fs *flag.FlagSet) {
	fs.StringVar(&f.RPC, "rpc", envOr("RPC_URL", "http://127.0.0.1:8645"), "JSON-RPC endpoint")
	fs.StringVar(&f.Deployment, "deployment", envOr("DEPLOYMENT_FILE", "deployments/3643.json"), "file written by Deploy.s.sol")
	fs.StringVar(&f.DB, "db", envOr("DATABASE_URL", "postgres://sto:sto@127.0.0.1:54339/sto_ledger?sslmode=disable"), "Postgres URL")
	fs.Uint64Var(&f.Confirmations, "confirmations", 0, "blocks to stay behind the head when finality is latest")
	fs.StringVar(&f.Finality, "finality", "auto", "auto, latest (QBFT: a block is final once it exists) or finalized (public chains)")
}

type Env struct {
	Deployment deployment.Deployment
	Client     *ethclient.Client
	Store      *ledger.Store
	Indexer    *ledger.Indexer
	Reconciler *recon.Reconciler
	Requests   *ops.Requests
	// Processor is nil when no signing keys are configured (requests are then stored but not sent).
	Processor      *ops.Processor
	CallbackSecret []byte
	// Finalized is true when the book follows the finalized block rather than the head.
	Finalized bool
	Labels    map[common.Address]string
	Explorer  string
}

// Open connects to the node and the database, checks they belong to the same deployment and migrates the schema.
func Open(ctx context.Context, f Flags, log *slog.Logger) (*Env, error) {
	dep, err := deployment.Load(f.Deployment)
	if err != nil {
		return nil, err
	}
	client, err := ethclient.DialContext(ctx, f.RPC)
	if err != nil {
		return nil, err
	}
	chainID, err := client.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("connect to node: %w", err)
	}
	if chainID.Uint64() != dep.ChainID {
		return nil, fmt.Errorf("node is on chain %s but the deployment file is for %d", chainID, dep.ChainID)
	}
	finalized, err := finality(f.Finality, dep.ChainID)
	if err != nil {
		return nil, err
	}
	keys, haveKeys, err := signingKeys(dep)
	if err != nil {
		return nil, err
	}

	store, err := ledger.Open(ctx, f.DB)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*Env, error) {
		store.Close()
		return nil, err
	}
	if err := store.Migrate(ctx); err != nil {
		return fail(err)
	}
	if err := store.Bind(ctx, dep.ChainID, dep.SecurityToken); err != nil {
		return fail(fmt.Errorf("%w (use a separate database per deployment, see make ledger-sepolia)", err))
	}
	decoder, err := ledger.NewDecoder(dep.SecurityToken, dep.IdentityRegistry)
	if err != nil {
		return fail(err)
	}
	reconciler, err := recon.New(store, client, dep.ChainID, dep.SecurityToken, dep.IdentityRegistry)
	if err != nil {
		return fail(err)
	}
	secret := []byte(envOr("CALLBACK_SECRET", "sto-ledger-local-callback-secret"))
	var processor *ops.Processor
	if haveKeys {
		processor = &ops.Processor{
			DB: store.DB(), Chain: client, ChainID: chainID,
			Token: dep.SecurityToken, Registry: dep.IdentityRegistry, FromBlock: dep.StartBlock,
			Keys: keys, RebroadcastAfter: rebroadcastAfter(dep.ChainID), Log: log,
			Callbacks: &ops.Deliverer{DB: store.DB(), Secret: secret},
		}
	}
	span := uint64(2000)
	if dep.ChainID != LocalChainID {
		span = 1000 // public RPC endpoints cap eth_getLogs ranges
	}
	return &Env{
		Deployment:     dep,
		Client:         client,
		Store:          store,
		Requests:       &ops.Requests{DB: store.DB()},
		Processor:      processor,
		CallbackSecret: secret,
		Finalized:      finalized,
		Labels:         labels(dep),
		Explorer:       explorers[dep.ChainID],
		Indexer: &ledger.Indexer{
			Chain: ledger.RPCChain{Client: client}, Store: store, Decoder: decoder,
			ChainID: dep.ChainID, Token: dep.SecurityToken, StartBlock: dep.StartBlock,
			Confirmations: f.Confirmations, Finalized: finalized, Span: span, Log: log,
		},
		Reconciler: reconciler,
	}, nil
}

func (e *Env) Close() {
	e.Store.Close()
	e.Client.Close()
}

var explorers = map[uint64]string{SepoliaChainID: "https://sepolia.etherscan.io"}

func finality(mode string, chainID uint64) (bool, error) {
	switch mode {
	case "auto", "":
		return chainID != LocalChainID, nil
	case "latest":
		return false, nil
	case "finalized":
		return true, nil
	}
	return false, fmt.Errorf("finality must be auto, latest or finalized, not %q", mode)
}

// Sepolia blocks come every 12 seconds; give a transaction a few blocks before sending it again.
func rebroadcastAfter(chainID uint64) time.Duration {
	if chainID == LocalChainID {
		return 30 * time.Second
	}
	return 2 * time.Minute
}

// signingKeys returns the keys the request processor signs with. The local chain uses the derived
// demo keys. Anywhere else the operator key comes from OPERATOR_PRIVATE_KEY, and agent keys from
// AGENT_INST_A_PRIVATE_KEY / AGENT_INST_B_PRIVATE_KEY; each must belong to the account the
// deployment file names, so a wrong key fails at start instead of at the first request.
func signingKeys(dep deployment.Deployment) (ops.Keys, bool, error) {
	if dep.ChainID == LocalChainID {
		return ops.LocalKeys(), true, nil
	}
	operator, err := envKey("OPERATOR_PRIVATE_KEY", dep.Operator)
	if err != nil || operator == nil {
		return ops.Keys{}, false, err
	}
	keys := ops.Keys{Operator: operator, Agents: map[string]*ecdsa.PrivateKey{}}
	for institution, agent := range map[string]common.Address{"INST-A": dep.AgentInstA, "INST-B": dep.AgentInstB} {
		name := "AGENT_" + strings.ReplaceAll(institution, "-", "_") + "_PRIVATE_KEY"
		key, err := envKey(name, agent)
		if err != nil {
			return ops.Keys{}, false, err
		}
		if key != nil {
			keys.Agents[institution] = key
		}
	}
	return keys, true, nil
}

// envKey reads a hex private key (with or without 0x) and checks its address. Unset returns nil.
func envKey(name string, want common.Address) (*ecdsa.PrivateKey, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(os.Getenv(name)), "0x")
	if raw == "" {
		return nil, nil
	}
	key, err := crypto.HexToECDSA(raw)
	if err != nil {
		return nil, fmt.Errorf("%s is not a valid private key", name) // never echo the value
	}
	if got := crypto.PubkeyToAddress(key.PublicKey); got != want {
		return nil, fmt.Errorf("%s belongs to %s, but the deployment file expects %s", name, got.Hex(), want.Hex())
	}
	return key, nil
}

// labels names the accounts the console shows. Local accounts come from devkeys; on a public chain
// the investors are keyless addresses and the operator and agents come from the deployment file.
func labels(dep deployment.Deployment) map[common.Address]string {
	if dep.ChainID == LocalChainID {
		return devkeys.Labels()
	}
	out := map[common.Address]string{dep.Operator: "operator"}
	for _, name := range devkeys.KeylessNames {
		out[devkeys.Keyless(name)] = name
	}
	if dep.AgentInstA != (common.Address{}) {
		out[dep.AgentInstA] = "agent-inst-a"
	}
	if dep.AgentInstB != (common.Address{}) {
		out[dep.AgentInstB] = "agent-inst-b"
	}
	return out
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
