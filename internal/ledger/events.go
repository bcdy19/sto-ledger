// Package ledger keeps the off-chain account book: it decodes token and registry events,
// applies them to Postgres, and answers the queries behind the operations console.
package ledger

import (
	"fmt"
	"math/big"

	"github.com/bcdy19/sto-ledger/internal/contracts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Event is one decoded log in the shape the ledger stores. Fields that an event does not carry stay zero.
type Event struct {
	Name        string
	BlockNumber uint64
	BlockHash   common.Hash
	TxHash      common.Hash
	LogIndex    uint

	InstructionID common.Hash    // zero for events without one (Transfer, registry events)
	Wallet        common.Address // holder, sender, investor or agent
	Counterparty  common.Address // recipient or pledgee
	Amount        *big.Int
	After         *big.Int // pledged/seized/restricted amount after the operation
	Reason        uint16
	Institution   [32]byte
	InvestorID    common.Hash
	Verified      bool
}

// Decoder turns raw logs from the two contracts into Events.
type Decoder struct {
	token, registry common.Address
	tf              *contracts.SecurityTokenFilterer
	rf              *contracts.IdentityRegistryFilterer
	tokenTopics     map[common.Hash]string
	registryTopics  map[common.Hash]string
}

// Events the ledger applies. Others (Approval, role changes, pause) are ignored.
var (
	tokenEvents = []string{
		"Transfer", "Issued", "Redeemed", "BookTransfer",
		"Pledged", "PledgeReleased", "Seized", "SeizureReleased",
		"Restricted", "RestrictionReleased", "AgentSet",
	}
	registryEvents = []string{"InvestorRegistered", "InvestorVerificationChanged"}
)

func NewDecoder(token, registry common.Address) (*Decoder, error) {
	tf, err := contracts.NewSecurityTokenFilterer(token, nil)
	if err != nil {
		return nil, err
	}
	rf, err := contracts.NewIdentityRegistryFilterer(registry, nil)
	if err != nil {
		return nil, err
	}
	tokenABI, err := contracts.SecurityTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	registryABI, err := contracts.IdentityRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	d := &Decoder{token: token, registry: registry, tf: tf, rf: rf,
		tokenTopics: map[common.Hash]string{}, registryTopics: map[common.Hash]string{}}
	for _, name := range tokenEvents {
		d.tokenTopics[tokenABI.Events[name].ID] = name
	}
	for _, name := range registryEvents {
		d.registryTopics[registryABI.Events[name].ID] = name
	}
	return d, nil
}

// Addresses are the contracts whose logs the indexer should fetch.
func (d *Decoder) Addresses() []common.Address {
	return []common.Address{d.token, d.registry}
}

// Decode returns ok=false for logs the ledger does not use.
func (d *Decoder) Decode(l types.Log) (ev Event, ok bool, err error) {
	if len(l.Topics) == 0 {
		return ev, false, nil
	}
	var name string
	switch l.Address {
	case d.token:
		name = d.tokenTopics[l.Topics[0]]
	case d.registry:
		name = d.registryTopics[l.Topics[0]]
	}
	if name == "" {
		return ev, false, nil
	}
	ev = Event{Name: name, BlockNumber: l.BlockNumber, BlockHash: l.BlockHash, TxHash: l.TxHash, LogIndex: l.Index}
	if err := d.fill(&ev, l); err != nil {
		return ev, false, fmt.Errorf("decode %s in tx %s: %w", name, l.TxHash.Hex(), err)
	}
	return ev, true, nil
}

func (d *Decoder) fill(ev *Event, l types.Log) error {
	switch ev.Name {
	case "Transfer":
		e, err := d.tf.ParseTransfer(l)
		if err != nil {
			return err
		}
		ev.Wallet, ev.Counterparty, ev.Amount = e.From, e.To, e.Value
	case "Issued":
		e, err := d.tf.ParseIssued(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Amount, ev.After = e.InstructionId, e.To, e.Amount, e.BalanceAfter
	case "Redeemed":
		e, err := d.tf.ParseRedeemed(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Amount, ev.After = e.InstructionId, e.From, e.Amount, e.BalanceAfter
	case "BookTransfer":
		e, err := d.tf.ParseBookTransfer(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Counterparty, ev.Amount = e.InstructionId, e.From, e.To, e.Amount
	case "Pledged":
		e, err := d.tf.ParsePledged(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Counterparty, ev.Amount, ev.After = e.InstructionId, e.Holder, e.Pledgee, e.Amount, e.PledgedAfter
	case "PledgeReleased":
		e, err := d.tf.ParsePledgeReleased(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Counterparty, ev.Amount, ev.After = e.InstructionId, e.Holder, e.Pledgee, e.Amount, e.PledgedAfter
	case "Seized":
		e, err := d.tf.ParseSeized(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Amount, ev.After = e.InstructionId, e.Holder, e.Amount, e.SeizedAfter
	case "SeizureReleased":
		e, err := d.tf.ParseSeizureReleased(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Amount, ev.After = e.InstructionId, e.Holder, e.Amount, e.SeizedAfter
	case "Restricted":
		e, err := d.tf.ParseRestricted(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Reason, ev.Amount, ev.After = e.InstructionId, e.Holder, e.Reason, e.Amount, e.RestrictedAfter
	case "RestrictionReleased":
		e, err := d.tf.ParseRestrictionReleased(l)
		if err != nil {
			return err
		}
		ev.InstructionID, ev.Wallet, ev.Reason, ev.Amount, ev.After = e.InstructionId, e.Holder, e.Reason, e.Amount, e.RestrictedAfter
	case "AgentSet":
		e, err := d.tf.ParseAgentSet(l)
		if err != nil {
			return err
		}
		ev.Wallet, ev.Institution = e.Agent, e.Institution
	case "InvestorRegistered":
		e, err := d.rf.ParseInvestorRegistered(l)
		if err != nil {
			return err
		}
		ev.Wallet, ev.InvestorID, ev.Institution, ev.Verified = e.Wallet, e.InvestorId, e.Institution, true
	case "InvestorVerificationChanged":
		e, err := d.rf.ParseInvestorVerificationChanged(l)
		if err != nil {
			return err
		}
		ev.Wallet, ev.Verified = e.Wallet, e.Verified
	}
	return nil
}
