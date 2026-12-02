// Package recon compares the off-chain ledger with the contract state at the same block.
package recon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/bcdy19/sto-ledger/internal/contracts"
	"github.com/bcdy19/sto-ledger/internal/ledger"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

// ErrNotIndexed means there is no ledger to compare yet.
var ErrNotIndexed = errors.New("the ledger has not indexed any block yet")

type Reconciler struct {
	Store    *ledger.Store
	Token    *contracts.SecurityTokenCaller
	Registry *contracts.IdentityRegistryCaller
	ChainID  uint64
	Address  common.Address // token address, the key of the indexer cursor
}

func New(store *ledger.Store, backend bind.ContractCaller, chainID uint64, token, registry common.Address) (*Reconciler, error) {
	t, err := contracts.NewSecurityTokenCaller(token, backend)
	if err != nil {
		return nil, err
	}
	r, err := contracts.NewIdentityRegistryCaller(registry, backend)
	if err != nil {
		return nil, err
	}
	return &Reconciler{Store: store, Token: t, Registry: r, ChainID: chainID, Address: token}, nil
}

// Run checks every value the ledger holds against the chain at the ledger's cursor block and saves the result.
// The chain is read at that exact block, so blocks the indexer has not reached yet cannot show up as differences.
func (r *Reconciler) Run(ctx context.Context, trigger string) (*ledger.ReconRun, error) {
	started := time.Now()
	snap, err := r.Store.Snapshot(ctx, r.ChainID, r.Address)
	if err != nil {
		return nil, err
	}
	if snap == nil {
		return nil, ErrNotIndexed
	}
	run := &ledger.ReconRun{Block: snap.Cursor.Block, Trigger: trigger, StartedAt: started}
	c := &checker{opts: &bind.CallOpts{Context: ctx, BlockNumber: new(big.Int).SetUint64(snap.Cursor.Block)}}
	if err := r.compare(c, snap); err != nil {
		msg := err.Error()
		run.Error = &msg
	}
	run.Checks, run.Mismatches, run.Items = c.checks, len(c.items), c.items
	run.FinishedAt = time.Now()
	if run.ID, err = r.Store.SaveRun(ctx, *run); err != nil {
		return nil, err
	}
	if run.Error != nil {
		return run, fmt.Errorf("reconciliation incomplete: %s", *run.Error)
	}
	return run, nil
}

type checker struct {
	opts   *bind.CallOpts
	checks int
	items  []ledger.ReconItem
}

func (c *checker) same(scope, subject, field, ledgerValue, chainValue string) {
	c.checks++
	if ledgerValue != chainValue {
		c.items = append(c.items, ledger.ReconItem{Scope: scope, Subject: subject, Field: field, LedgerValue: ledgerValue, ChainValue: chainValue})
	}
}

func (r *Reconciler) compare(c *checker, snap *ledger.Snapshot) error {
	supply, err := r.Token.TotalSupply(c.opts)
	if err != nil {
		return err
	}
	c.same("supply", "token", "totalSupply", snap.TotalSupply.String(), supply.String())

	// Institutions known to either side: the book's totals, plus every agent's institution.
	institutions := map[string]string{}
	for _, it := range snap.Institutions {
		institutions[it.Institution] = it.Balance
	}
	for _, a := range snap.Agents {
		if _, ok := institutions[a.Institution]; !ok {
			institutions[a.Institution] = "0"
		}
	}
	for code, balance := range institutions {
		onChain, err := r.Token.InstitutionBalance(c.opts, chain.Bytes32(code))
		if err != nil {
			return err
		}
		c.same("institution", code, "balance", balance, onChain.String())
	}

	for _, h := range snap.Holdings {
		subject := h.Wallet.Hex()
		for _, f := range []struct {
			name   string
			ledger string
			read   func(*bind.CallOpts, common.Address) (*big.Int, error)
		}{
			{"balance", h.Balance, r.Token.BalanceOf},
			{"available", h.Available, r.Token.AvailableOf},
			{"pledged", h.Pledged, r.Token.PledgedOf},
			{"seized", h.Seized, r.Token.SeizedOf},
			{"restricted", h.Restricted, r.Token.RestrictedTotalOf},
		} {
			v, err := f.read(c.opts, h.Wallet)
			if err != nil {
				return err
			}
			c.same("wallet", subject, f.name, f.ledger, v.String())
		}
	}

	for _, p := range snap.PledgePairs {
		ledgerAmount := "0"
		for _, x := range snap.Pledges[p.Holder] {
			if x.Pledgee == p.Pledgee {
				ledgerAmount = x.Amount
			}
		}
		v, err := r.Token.PledgedTo(c.opts, p.Holder, p.Pledgee)
		if err != nil {
			return err
		}
		c.same("pledge", p.Holder.Hex(), "pledgee "+p.Pledgee.Hex(), ledgerAmount, v.String())
	}

	for _, p := range snap.RestrictionPairs {
		ledgerAmount := "0"
		for _, x := range snap.Restrictions[p.Holder] {
			if x.Reason == int(p.Reason) {
				ledgerAmount = x.Amount
			}
		}
		v, err := r.Token.RestrictedOf(c.opts, p.Holder, p.Reason)
		if err != nil {
			return err
		}
		c.same("restriction", p.Holder.Hex(), fmt.Sprintf("reason %d", p.Reason), ledgerAmount, v.String())
	}

	for _, inv := range snap.Investors {
		onChain, err := r.Registry.InvestorOf(c.opts, inv.Wallet)
		if err != nil {
			return err
		}
		c.same("investor", inv.Wallet.Hex(), "institution", inv.Institution, chain.Text32(onChain.Institution))
		c.same("investor", inv.Wallet.Hex(), "verified", fmt.Sprint(inv.Verified), fmt.Sprint(onChain.Verified))
	}

	// Request records against the chain: an executed request must have used its instruction id,
	// and a failed or rejected one must not have (otherwise it ran without the service noticing).
	for _, req := range snap.Requests {
		used, err := r.Token.InstructionUsed(c.opts, req.InstructionID)
		if err != nil {
			return err
		}
		c.same("request", req.Instruction, "instructionUsed", fmt.Sprint(req.Status == "executed"), fmt.Sprint(used))
	}

	for _, a := range snap.Agents {
		onChain, err := r.Token.AgentInstitution(c.opts, a.Agent)
		if err != nil {
			return err
		}
		c.same("agent", a.Agent.Hex(), "institution", a.Institution, chain.Text32(onChain))
	}
	return nil
}

// Loop reconciles after new events reach the ledger (checked every interval), and at least
// every idle period even when nothing new arrived, so a direct edit of the database is found too.
func (r *Reconciler) Loop(ctx context.Context, interval, idle time.Duration, log *slog.Logger) error {
	lastEvent := int64(-1)
	var lastRun time.Time
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
		eventID, err := r.Store.LastEventID(ctx)
		if err != nil || eventID == 0 {
			continue
		}
		if eventID == lastEvent && time.Since(lastRun) < idle {
			continue
		}
		run, err := r.Run(ctx, "schedule")
		if errors.Is(err, ErrNotIndexed) {
			continue
		}
		if err != nil && log != nil {
			log.Warn("reconciliation failed", "err", err)
		}
		lastEvent, lastRun = eventID, time.Now()
		if run != nil && run.Mismatches > 0 && log != nil {
			log.Warn("ledger does not match the chain", "run", run.ID, "block", run.Block, "mismatches", run.Mismatches)
		}
	}
}
