package ledger

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/jackc/pgx/v5"
)

// Amounts are returned as decimal strings so that no uint256 loses precision in JSON.

type Holding struct {
	Wallet       common.Address `json:"wallet"`
	Institution  string         `json:"institution"`
	Verified     bool           `json:"verified"`
	Balance      string         `json:"balance"`
	Available    string         `json:"available"`
	Pledged      string         `json:"pledged"`
	Seized       string         `json:"seized"`
	Restricted   string         `json:"restricted"`
	UpdatedBlock uint64         `json:"updatedBlock"`
}

type InstitutionTotal struct {
	Institution string `json:"institution"`
	Balance     string `json:"balance"`
	Wallets     int    `json:"wallets"`
}

type Summary struct {
	TotalSupply  string             `json:"totalSupply"`
	Investors    int                `json:"investors"`
	Holders      int                `json:"holders"`
	Instructions int                `json:"instructions"`
	Events       int                `json:"events"`
	Institutions []InstitutionTotal `json:"institutions"`
}

type Pledge struct {
	Pledgee common.Address `json:"pledgee"`
	Amount  string         `json:"amount"`
}

type Restriction struct {
	Reason int    `json:"reason"`
	Amount string `json:"amount"`
}

type EventRow struct {
	BlockNumber   uint64          `json:"blockNumber"`
	BlockTime     time.Time       `json:"blockTime"`
	TxHash        string          `json:"txHash"`
	LogIndex      int             `json:"logIndex"`
	Event         string          `json:"event"`
	InstructionID *string         `json:"instructionId"`
	Wallet        *string         `json:"wallet"`
	Counterparty  *string         `json:"counterparty"`
	Amount        *string         `json:"amount"`
	Detail        json.RawMessage `json:"detail"`
}

const holdingColumns = `wallet, coalesce(institution, ''), verified, balance::text, available::text,
	pledged::text, seized::text, restricted::text, updated_block`

func scanHolding(row pgx.Row) (Holding, error) {
	var h Holding
	var wallet string
	err := row.Scan(&wallet, &h.Institution, &h.Verified, &h.Balance, &h.Available, &h.Pledged, &h.Seized, &h.Restricted, &h.UpdatedBlock)
	h.Wallet = common.HexToAddress(wallet)
	return h, err
}

func (s *Store) Holdings(ctx context.Context) ([]Holding, error) {
	rows, err := s.db.Query(ctx, `SELECT `+holdingColumns+` FROM holding_breakdown ORDER BY balance DESC, wallet`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Holding{}
	for rows.Next() {
		h, err := scanHolding(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// Holding returns nil when the ledger has never seen the wallet.
func (s *Store) Holding(ctx context.Context, wallet common.Address) (*Holding, error) {
	h, err := scanHolding(s.db.QueryRow(ctx, `SELECT `+holdingColumns+` FROM holding_breakdown WHERE wallet = $1`, wallet.Hex()))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &h, nil
}

func (s *Store) Summary(ctx context.Context) (Summary, error) {
	var sum Summary
	err := s.db.QueryRow(ctx, `
		SELECT coalesce(sum(balance), 0)::text,
		       (SELECT count(*) FROM investors),
		       count(*) FILTER (WHERE balance > 0),
		       (SELECT count(*) FROM instructions),
		       (SELECT count(*) FROM chain_events)
		FROM holdings`).Scan(&sum.TotalSupply, &sum.Investors, &sum.Holders, &sum.Instructions, &sum.Events)
	if err != nil {
		return sum, err
	}
	rows, err := s.db.Query(ctx, `
		SELECT coalesce(institution, '(미등록)'), sum(balance)::text, count(*)
		FROM holding_breakdown GROUP BY 1 ORDER BY 1`)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	sum.Institutions = []InstitutionTotal{}
	for rows.Next() {
		var it InstitutionTotal
		if err := rows.Scan(&it.Institution, &it.Balance, &it.Wallets); err != nil {
			return sum, err
		}
		sum.Institutions = append(sum.Institutions, it)
	}
	return sum, rows.Err()
}

func (s *Store) Pledges(ctx context.Context, wallet common.Address) ([]Pledge, error) {
	rows, err := s.db.Query(ctx, `SELECT pledgee, amount::text FROM pledges WHERE wallet = $1 ORDER BY amount DESC`, wallet.Hex())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Pledge{}
	for rows.Next() {
		var p Pledge
		var pledgee string
		if err := rows.Scan(&pledgee, &p.Amount); err != nil {
			return nil, err
		}
		p.Pledgee = common.HexToAddress(pledgee)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Restrictions(ctx context.Context, wallet common.Address) ([]Restriction, error) {
	rows, err := s.db.Query(ctx, `SELECT reason, amount::text FROM restrictions WHERE wallet = $1 ORDER BY reason`, wallet.Hex())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Restriction{}
	for rows.Next() {
		var r Restriction
		if err := rows.Scan(&r.Reason, &r.Amount); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Events returns the latest events, optionally only those touching one wallet.
// A Transfer that comes with a domain event (Issued, BookTransfer, ...) in the same transaction is left out
// as a duplicate; a plain holder-to-holder transfer has no domain event and is kept. Likewise the
// verification flag set by registration itself is not shown as a separate status change.
func (s *Store) Events(ctx context.Context, wallet *common.Address, limit int) ([]EventRow, error) {
	query := `SELECT e.block_number, e.block_time, e.tx_hash, e.log_index, e.event, e.instruction_id,
		       e.wallet, e.counterparty, e.amount::text, e.detail
		FROM chain_events e
		WHERE (e.event <> 'Transfer' OR NOT EXISTS (
			SELECT 1 FROM chain_events d WHERE d.tx_hash = e.tx_hash AND d.event <> 'Transfer'))
		  AND (e.event <> 'InvestorVerificationChanged' OR NOT EXISTS (
			SELECT 1 FROM chain_events d WHERE d.tx_hash = e.tx_hash AND d.event = 'InvestorRegistered'))`
	args := []any{limit}
	if wallet != nil {
		query += ` AND (e.wallet = $2 OR e.counterparty = $2)`
		args = append(args, wallet.Hex())
	}
	query += ` ORDER BY e.block_number DESC, e.log_index DESC LIMIT $1`
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EventRow{}
	for rows.Next() {
		var e EventRow
		if err := rows.Scan(&e.BlockNumber, &e.BlockTime, &e.TxHash, &e.LogIndex, &e.Event, &e.InstructionID,
			&e.Wallet, &e.Counterparty, &e.Amount, &e.Detail); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// RegistryInvestor is one row of the investor registry screen.
type RegistryInvestor struct {
	Wallet          common.Address `json:"wallet"`
	InvestorID      string         `json:"investorId"`
	Institution     string         `json:"institution"`
	Verified        bool           `json:"verified"`
	RegisteredBlock uint64         `json:"registeredBlock"`
	Balance         string         `json:"balance"`
}

type RegistryAgent struct {
	Agent       common.Address `json:"agent"`
	Institution string         `json:"institution"`
}

// Registry returns registered investors with their balances, and the agent of each institution.
func (s *Store) Registry(ctx context.Context) ([]RegistryInvestor, []RegistryAgent, error) {
	rows, err := s.db.Query(ctx, `
		SELECT i.wallet, i.investor_id, i.institution, i.verified, i.registered_block, coalesce(h.balance, 0)::text
		FROM investors i LEFT JOIN holdings h ON h.wallet = i.wallet
		ORDER BY i.institution, i.registered_block, i.wallet`)
	if err != nil {
		return nil, nil, err
	}
	investors := []RegistryInvestor{}
	for rows.Next() {
		var inv RegistryInvestor
		var wallet string
		if err := rows.Scan(&wallet, &inv.InvestorID, &inv.Institution, &inv.Verified, &inv.RegisteredBlock, &inv.Balance); err != nil {
			rows.Close()
			return nil, nil, err
		}
		inv.Wallet = common.HexToAddress(wallet)
		investors = append(investors, inv)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	rows, err = s.db.Query(ctx, `SELECT agent, institution FROM agents ORDER BY institution, agent`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	agents := []RegistryAgent{}
	for rows.Next() {
		var a RegistryAgent
		var agent string
		if err := rows.Scan(&agent, &a.Institution); err != nil {
			return nil, nil, err
		}
		a.Agent = common.HexToAddress(agent)
		agents = append(agents, a)
	}
	return investors, agents, rows.Err()
}
