package ledger_test

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/bcdy19/sto-ledger/internal/testenv"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func n(v int64) *big.Int { return big.NewInt(v) }

// Runs every kind of operation, then checks that the book built from events matches the contract state.
func TestLedgerMatchesChain(t *testing.T) {
	store := testenv.OpenStore(t)
	w := testenv.NewWorld(t)
	ctx := context.Background()
	op := w.Operator
	alice, bob, carol, bank := w.Addr("alice"), w.Addr("bob"), w.Addr("carol"), w.Addr("bank")

	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.Issue(o, w.ID(), alice, n(1000))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) { return w.Token.Issue(o, w.ID(), bob, n(500)) })

	// Index part of the history first, so the second sync has to continue from the cursor.
	if _, err := w.Indexer(store).Sync(ctx); err != nil {
		t.Fatal(err)
	}

	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.Pledge(o, w.ID(), alice, bank, n(300))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.Restrict(o, w.ID(), bob, 7, n(100))
	})
	w.Send(w.AgentA, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.BookTransfer(o, w.ID(), alice, carol, n(400))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) { return w.Token.Seize(o, w.ID(), carol, n(50)) })
	w.Send(w.Keys["bob"], func(o *bind.TransactOpts) (*types.Transaction, error) { return w.Token.Transfer(o, alice, n(100)) })
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.ReleaseAndRedeem(o, w.ID(), bob, 7, n(100), n(250))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.ReleaseSeizure(o, w.ID(), carol, n(20))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.ReleasePledge(o, w.ID(), alice, bank, n(100))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) { return w.Registry.SetVerified(o, carol, false) })

	last, err := w.Indexer(store).Sync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	head, _ := w.Sim.Client().BlockNumber(ctx)
	if last != head {
		t.Fatalf("indexed to %d, head is %d", last, head)
	}

	call := &bind.CallOpts{Context: ctx}
	for name, wallet := range map[string]common.Address{"alice": alice, "bob": bob, "carol": carol} {
		h, err := store.Holding(ctx, wallet)
		if err != nil || h == nil {
			t.Fatalf("%s: holding missing (%v)", name, err)
		}
		for field, read := range map[string]func(*bind.CallOpts, common.Address) (*big.Int, error){
			"balance": w.Token.BalanceOf, "available": w.Token.AvailableOf, "pledged": w.Token.PledgedOf,
			"seized": w.Token.SeizedOf, "restricted": w.Token.RestrictedTotalOf,
		} {
			want, _ := read(call, wallet)
			got := map[string]string{"balance": h.Balance, "available": h.Available, "pledged": h.Pledged,
				"seized": h.Seized, "restricted": h.Restricted}[field]
			if got != want.String() {
				t.Errorf("%s %s: ledger %s, chain %s", name, field, got, want)
			}
		}
	}

	pledges, _ := store.Pledges(ctx, alice)
	onChain, _ := w.Token.PledgedTo(call, alice, bank)
	if len(pledges) != 1 || pledges[0].Pledgee != bank || pledges[0].Amount != onChain.String() {
		t.Errorf("pledges = %+v, chain %s", pledges, onChain)
	}
	if r, _ := store.Restrictions(ctx, bob); len(r) != 0 {
		t.Errorf("bob's released restriction is still in the book: %+v", r)
	}

	sum, err := store.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	supply, _ := w.Token.TotalSupply(call)
	if sum.TotalSupply != supply.String() {
		t.Errorf("supply: ledger %s, chain %s", sum.TotalSupply, supply)
	}
	for _, it := range sum.Institutions {
		want, _ := w.Token.InstitutionBalance(call, chain.Bytes32(it.Institution))
		if it.Balance != want.String() {
			t.Errorf("%s: ledger %s, chain %s", it.Institution, it.Balance, want)
		}
	}
	if sum.Instructions != w.Seq {
		t.Errorf("instructions: ledger %d, sent %d", sum.Instructions, w.Seq)
	}
	if h, _ := store.Holding(ctx, carol); h.Verified {
		t.Error("carol was suspended on chain but is verified in the book")
	}

	// The holder transfer has no domain event and must still show up in bob's history.
	events, _ := store.Events(ctx, &bob, 50)
	var plain int
	for _, e := range events {
		if e.Event == "Transfer" {
			plain++
		}
	}
	if plain != 1 {
		t.Errorf("bob's history has %d plain transfers, want 1", plain)
	}
}

func TestSyncIsIdempotent(t *testing.T) {
	store := testenv.OpenStore(t)
	w := testenv.NewWorld(t)
	ctx := context.Background()
	w.Send(w.Operator, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.Issue(o, w.ID(), w.Addr("alice"), n(10))
	})
	ix := w.Indexer(store)
	for range 3 {
		if _, err := ix.Sync(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// Applying an already stored range again (as after a crash before the cursor moved) changes nothing.
	logs, err := w.Sim.Client().FilterLogs(ctx, filterAll(w))
	if err != nil {
		t.Fatal(err)
	}
	var events []ledger.Event
	times := map[uint64]time.Time{}
	for _, l := range logs {
		if ev, ok, _ := ix.Decoder.Decode(l); ok {
			events = append(events, ev)
			times[l.BlockNumber] = time.Now()
		}
	}
	cursor, _ := store.Cursor(ctx, 1337, w.TokenAt)
	if err := store.Apply(ctx, 1337, w.TokenAt, cursor, events, times, *cursor); err != nil {
		t.Fatal(err)
	}
	h, _ := store.Holding(ctx, w.Addr("alice"))
	if h.Balance != "10" {
		t.Fatalf("balance after replay = %s, want 10", h.Balance)
	}
}

func TestSyncStopsWhenIndexedBlockDisappears(t *testing.T) {
	store := testenv.OpenStore(t)
	w := testenv.NewWorld(t)
	ctx := context.Background()
	ix := w.Indexer(store)
	if _, err := ix.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	// Pretend the chain was reset: the stored hash no longer matches the block at that height.
	cursor, _ := store.Cursor(ctx, 1337, w.TokenAt)
	if err := store.Apply(ctx, 1337, w.TokenAt, cursor, nil, nil, ledger.Cursor{Block: cursor.Block, Hash: common.HexToHash("0x01")}); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Sync(ctx); !errors.Is(err, ledger.ErrCursorMismatch) {
		t.Fatalf("err = %v, want ErrCursorMismatch", err)
	}
}

func filterAll(w *testenv.World) ethereum.FilterQuery {
	return ethereum.FilterQuery{FromBlock: big.NewInt(0), Addresses: []common.Address{w.TokenAt, w.RegAt}}
}

func TestStoreRefusesAnotherDeployment(t *testing.T) {
	store := testenv.OpenStore(t)
	ctx := context.Background()
	token := common.HexToAddress("0xc0652e2F83cd18bb477267A9024fFDC8eE53fAb2")
	if err := store.Bind(ctx, 3643, token); err != nil {
		t.Fatal(err)
	}
	if err := store.Bind(ctx, 3643, token); err != nil {
		t.Fatalf("binding the same deployment again: %v", err)
	}
	if err := store.Bind(ctx, 11155111, token); !errors.Is(err, ledger.ErrOtherDeployment) {
		t.Fatalf("err = %v, want ErrOtherDeployment", err)
	}
}

// With Finalized set, the indexer stops at the finalized block, never at the head.
func TestFinalizedModeStopsAtFinalizedBlock(t *testing.T) {
	store := testenv.OpenStore(t)
	w := testenv.NewWorld(t)
	ctx := context.Background()
	ix := w.Indexer(store)
	ix.Finalized = true
	last, err := ix.Sync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	finalized, err := ix.Chain.Finalized(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if last != max(finalized, ix.StartBlock-1) {
		t.Fatalf("indexed to %d, finalized block is %d", last, finalized)
	}
}
