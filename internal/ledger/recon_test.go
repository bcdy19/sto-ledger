package ledger_test

import (
	"context"
	"errors"
	"testing"

	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/bcdy19/sto-ledger/internal/recon"
	"github.com/bcdy19/sto-ledger/internal/testenv"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/core/types"
)

// A small history with a pledge and a restriction, indexed into the store.
func indexedWorld(t *testing.T) (*testenv.World, *ledger.Store, *ledger.Indexer, *recon.Reconciler) {
	t.Helper()
	store := testenv.OpenStore(t)
	w := testenv.NewWorld(t)
	op := w.Operator
	alice, bob, carol, bank := w.Addr("alice"), w.Addr("bob"), w.Addr("carol"), w.Addr("bank")
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.Issue(o, w.ID(), alice, n(1000))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) { return w.Token.Issue(o, w.ID(), bob, n(300)) })
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.Pledge(o, w.ID(), alice, bank, n(200))
	})
	w.Send(op, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.Restrict(o, w.ID(), bob, 9, n(50))
	})
	w.Send(w.AgentA, func(o *bind.TransactOpts) (*types.Transaction, error) {
		return w.Token.BookTransfer(o, w.ID(), alice, carol, n(100))
	})
	ix := w.Indexer(store)
	if _, err := ix.Sync(context.Background()); err != nil {
		t.Fatal(err)
	}
	r, err := recon.New(store, w.Sim.Client(), 1337, w.TokenAt, w.RegAt)
	if err != nil {
		t.Fatal(err)
	}
	return w, store, ix, r
}

func TestReconcileCleanLedger(t *testing.T) {
	_, _, _, r := indexedWorld(t)
	run, err := r.Run(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	if run.Mismatches != 0 {
		t.Fatalf("clean ledger has %d mismatches: %+v", run.Mismatches, run.Items)
	}
	// supply + 2 institutions + 3 wallets x 5 + 1 pledge + 1 restriction + 3 investors x 2 + 2 agents
	if run.Checks != 1+2+15+1+1+6+2 {
		t.Fatalf("checks = %d", run.Checks)
	}
}

// Faults injected into the database must be found, and a rebuild from the chain must clear them.
func TestReconcileFindsFaultsAndRebuildClearsThem(t *testing.T) {
	_, store, ix, r := indexedWorld(t)
	ctx := context.Background()
	if _, err := store.InjectFaults(ctx); err != nil {
		t.Fatal(err)
	}
	run, err := r.Run(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, it := range run.Items {
		found[it.Scope+" "+it.Field] = true
	}
	for _, want := range []string{
		"supply totalSupply",   // 7 extra units
		"wallet balance",       // on the largest holder
		"wallet pledged",       // the deleted pledge
		"investor institution", // the moved investor
		"institution balance",  // both institutions involved in the move
	} {
		if !found[want] {
			t.Errorf("no %q mismatch in %+v", want, run.Items)
		}
	}
	var pledgeDetail bool
	for _, it := range run.Items {
		if it.Scope == "pledge" && it.LedgerValue == "0" && it.ChainValue == "200" {
			pledgeDetail = true
		}
	}
	if !pledgeDetail {
		t.Error("the missing pledge is not reported per pledgee")
	}

	stored, err := store.Run(ctx, run.ID)
	if err != nil || stored == nil || len(stored.Items) != run.Mismatches {
		t.Fatalf("stored run = %+v, %v", stored, err)
	}

	if _, err := store.Rebuild(ctx, "test", &run.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ix.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	after, err := r.Run(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	if after.Mismatches != 0 {
		t.Fatalf("after rebuild: %+v", after.Items)
	}
	actions, _ := store.Actions(ctx, 10)
	if len(actions) != 1 || actions[0].Action != "rebuild" || *actions[0].RunID != run.ID {
		t.Fatalf("actions = %+v", actions)
	}
}

// An indexer that read the cursor before a rebuild must not write its range on top of the emptied book.
func TestApplyRefusesAfterRebuild(t *testing.T) {
	w, store, _, _ := indexedWorld(t)
	ctx := context.Background()
	before, _ := store.Cursor(ctx, 1337, w.TokenAt)
	if _, err := store.Rebuild(ctx, "test", nil); err != nil {
		t.Fatal(err)
	}
	err := store.Apply(ctx, 1337, w.TokenAt, before, nil, nil, ledger.Cursor{Block: before.Block + 1})
	if !errors.Is(err, ledger.ErrCursorMoved) {
		t.Fatalf("err = %v, want ErrCursorMoved", err)
	}
	if c, _ := store.Cursor(ctx, 1337, w.TokenAt); c != nil {
		t.Fatalf("cursor after refused apply = %+v", c)
	}
}
