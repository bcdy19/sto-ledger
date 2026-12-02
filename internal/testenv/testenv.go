// Package testenv sets up what the integration tests share: a Postgres schema per test and a
// simulated chain with the contracts deployed. Only test code imports it.
package testenv

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/bcdy19/sto-ledger/internal/contracts"
	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/ethereum/go-ethereum/params"
	"github.com/jackc/pgx/v5"
)

// The tests need Postgres: STO_TEST_DATABASE_URL=postgres://sto:sto@127.0.0.1:54339/sto_ledger?sslmode=disable
// Each test works in its own schema, which is dropped afterwards.
func OpenStore(t *testing.T) *ledger.Store {
	t.Helper()
	url := os.Getenv("STO_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("STO_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("test_%d", rand.Uint64())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(context.Background())
	})
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	store, err := ledger.Open(ctx, url+sep+"search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.Close)
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return store
}

// World is a simulated chain with the two contracts deployed and three investors registered.
type World struct {
	t        *testing.T
	Sim      *simulated.Backend
	Operator *ecdsa.PrivateKey
	AgentA   *ecdsa.PrivateKey
	AgentB   *ecdsa.PrivateKey
	Keys     map[string]*ecdsa.PrivateKey
	Token    *contracts.SecurityToken
	Registry *contracts.IdentityRegistry
	TokenAt  common.Address
	RegAt    common.Address
	Start    uint64
	Seq      int
}

func NewWorld(t *testing.T) *World {
	t.Helper()
	w := &World{t: t, Keys: map[string]*ecdsa.PrivateKey{}}
	alloc := types.GenesisAlloc{}
	for _, name := range []string{"operator", "agentA", "agentB", "alice", "bob", "carol", "bank"} {
		key, _ := crypto.GenerateKey()
		w.Keys[name] = key
		alloc[crypto.PubkeyToAddress(key.PublicKey)] = types.Account{Balance: big.NewInt(params.Ether)}
	}
	w.Operator, w.AgentA, w.AgentB = w.Keys["operator"], w.Keys["agentA"], w.Keys["agentB"]
	w.Sim = simulated.NewBackend(alloc)
	t.Cleanup(func() { _ = w.Sim.Close() })

	operator := w.Addr("operator")
	var tx *types.Transaction
	var err error
	w.RegAt, tx, w.Registry, err = contracts.DeployIdentityRegistry(w.Auth(w.Operator), w.Sim.Client(), operator)
	w.Mined(tx, err)
	w.TokenAt, tx, w.Token, err = contracts.DeploySecurityToken(w.Auth(w.Operator), w.Sim.Client(), "Test", "TST", "KR0000000001", w.RegAt, operator)
	w.Mined(tx, err)
	w.Start = 1

	registrar := crypto.Keccak256Hash([]byte("REGISTRAR_ROLE"))
	w.Send(w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Registry.GrantRole(o, registrar, operator)
	})
	w.Send(w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.GrantRole(o, registrar, operator)
	})
	w.Send(w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.SetAgent(o, w.Addr("agentA"), chain.Bytes32("INST-A"))
	})
	w.Send(w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.SetAgent(o, w.Addr("agentB"), chain.Bytes32("INST-B"))
	})
	for name, inst := range map[string]string{"alice": "INST-A", "bob": "INST-A", "carol": "INST-B"} {
		w.Send(w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
			return w.Registry.Register(o, w.Addr(name), crypto.Keccak256Hash([]byte(name)), chain.Bytes32(inst))
		})
	}
	return w
}

func (w *World) Addr(name string) common.Address {
	return crypto.PubkeyToAddress(w.Keys[name].PublicKey)
}

func (w *World) Auth(key *ecdsa.PrivateKey) *bind.TransactOpts {
	opts, err := bind.NewKeyedTransactorWithChainID(key, big.NewInt(1337))
	if err != nil {
		w.t.Fatal(err)
	}
	return opts
}

func (w *World) Mined(tx *types.Transaction, err error) {
	w.t.Helper()
	if err != nil {
		w.t.Fatal(err)
	}
	w.Sim.Commit()
	receipt, err := w.Sim.Client().TransactionReceipt(context.Background(), tx.Hash())
	if err != nil || receipt.Status != types.ReceiptStatusSuccessful {
		w.t.Fatalf("tx %s failed: %v", tx.Hash().Hex(), err)
	}
}

func (w *World) Send(key *ecdsa.PrivateKey, fn func(*bind.TransactOpts) (*types.Transaction, error)) {
	w.t.Helper()
	tx, err := fn(w.Auth(key))
	w.Mined(tx, err)
}

func (w *World) ID() [32]byte {
	w.Seq++
	return chain.Bytes32(fmt.Sprintf("T-%03d", w.Seq))
}

func (w *World) Indexer(store *ledger.Store) *ledger.Indexer {
	decoder, err := ledger.NewDecoder(w.TokenAt, w.RegAt)
	if err != nil {
		w.t.Fatal(err)
	}
	return &ledger.Indexer{Chain: ledger.NewHeaderChain(w.Sim.Client()), Store: store, Decoder: decoder, ChainID: 1337,
		Token: w.TokenAt, StartBlock: w.Start, Span: 3}
}
