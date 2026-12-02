package ledger

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/jackc/pgx/v5"
)

// Snapshot is the whole book as of one cursor block, read in a single repeatable-read
// transaction so that the indexer cannot move it halfway through.
type Snapshot struct {
	Cursor       Cursor
	TotalSupply  *big.Int
	Holdings     []Holding
	Pledges      map[common.Address][]Pledge
	Restrictions map[common.Address][]Restriction
	Investors    []Investor
	Agents       []Agent
	Institutions []InstitutionTotal
	// Every (holder, pledgee) pair and (holder, reason) pair that ever appeared in an event, so that a
	// pledge or restriction missing from the book is still checked against the chain.
	PledgePairs      []PledgePair
	RestrictionPairs []RestrictionPair
	// Finished requests with an instruction id: executed ones up to the cursor block, and all
	// failed or rejected ones.
	Requests []RequestCheck
}

type RequestCheck struct {
	Instruction   string
	InstructionID common.Hash
	Status        string
}

type PledgePair struct{ Holder, Pledgee common.Address }

type RestrictionPair struct {
	Holder common.Address
	Reason uint16
}

type Investor struct {
	Wallet      common.Address
	Institution string
	Verified    bool
}

type Agent struct {
	Agent       common.Address
	Institution string
}

// Snapshot returns nil when nothing has been indexed yet.
func (s *Store) Snapshot(ctx context.Context, chainID uint64, token common.Address) (*Snapshot, error) {
	var snap *Snapshot
	err := pgx.BeginTxFunc(ctx, s.db, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var hash string
		c := Cursor{}
		err := tx.QueryRow(ctx, `SELECT block_number, block_hash, updated_at FROM indexer_cursor WHERE chain_id = $1 AND token = $2`,
			chainID, token.Hex()).Scan(&c.Block, &hash, &c.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		c.Hash = common.HexToHash(hash)
		snap = &Snapshot{Cursor: c, Pledges: map[common.Address][]Pledge{}, Restrictions: map[common.Address][]Restriction{}}

		var supply string
		if err := tx.QueryRow(ctx, `SELECT coalesce(sum(balance), 0)::text FROM holdings`).Scan(&supply); err != nil {
			return err
		}
		snap.TotalSupply, _ = new(big.Int).SetString(supply, 10)

		rows, err := tx.Query(ctx, `SELECT `+holdingColumns+` FROM holding_breakdown ORDER BY wallet`)
		if err != nil {
			return err
		}
		for rows.Next() {
			h, err := scanHolding(rows)
			if err != nil {
				return err
			}
			snap.Holdings = append(snap.Holdings, h)
		}
		if err := rows.Err(); err != nil {
			return err
		}

		if err := collect(ctx, tx, `SELECT wallet, pledgee, amount::text FROM pledges`, func(r pgx.Rows) error {
			var wallet, pledgee, amount string
			if err := r.Scan(&wallet, &pledgee, &amount); err != nil {
				return err
			}
			w := common.HexToAddress(wallet)
			snap.Pledges[w] = append(snap.Pledges[w], Pledge{Pledgee: common.HexToAddress(pledgee), Amount: amount})
			return nil
		}); err != nil {
			return err
		}
		if err := collect(ctx, tx, `SELECT wallet, reason, amount::text FROM restrictions`, func(r pgx.Rows) error {
			var wallet string
			var x Restriction
			if err := r.Scan(&wallet, &x.Reason, &x.Amount); err != nil {
				return err
			}
			w := common.HexToAddress(wallet)
			snap.Restrictions[w] = append(snap.Restrictions[w], x)
			return nil
		}); err != nil {
			return err
		}
		if err := collect(ctx, tx, `SELECT wallet, institution, verified FROM investors ORDER BY wallet`, func(r pgx.Rows) error {
			var wallet string
			var inv Investor
			if err := r.Scan(&wallet, &inv.Institution, &inv.Verified); err != nil {
				return err
			}
			inv.Wallet = common.HexToAddress(wallet)
			snap.Investors = append(snap.Investors, inv)
			return nil
		}); err != nil {
			return err
		}
		if err := collect(ctx, tx, `SELECT agent, institution FROM agents ORDER BY agent`, func(r pgx.Rows) error {
			var agent string
			var a Agent
			if err := r.Scan(&agent, &a.Institution); err != nil {
				return err
			}
			a.Agent = common.HexToAddress(agent)
			snap.Agents = append(snap.Agents, a)
			return nil
		}); err != nil {
			return err
		}
		if err := collect(ctx, tx, `SELECT DISTINCT wallet, counterparty FROM chain_events
			WHERE event IN ('Pledged', 'PledgeReleased')`, func(r pgx.Rows) error {
			var holder, pledgee string
			if err := r.Scan(&holder, &pledgee); err != nil {
				return err
			}
			snap.PledgePairs = append(snap.PledgePairs, PledgePair{common.HexToAddress(holder), common.HexToAddress(pledgee)})
			return nil
		}); err != nil {
			return err
		}
		if err := collect(ctx, tx, `SELECT DISTINCT wallet, (detail->>'reason')::int FROM chain_events
			WHERE event IN ('Restricted', 'RestrictionReleased')`, func(r pgx.Rows) error {
			var holder string
			var reason int
			if err := r.Scan(&holder, &reason); err != nil {
				return err
			}
			snap.RestrictionPairs = append(snap.RestrictionPairs, RestrictionPair{common.HexToAddress(holder), uint16(reason)})
			return nil
		}); err != nil {
			return err
		}
		if err := collect(ctx, tx, `SELECT instruction, instruction_id, status FROM requests
			WHERE instruction_id IS NOT NULL
			  AND ((status = 'executed' AND block_number <= $1) OR status IN ('failed', 'rejected'))
			ORDER BY id`, func(r pgx.Rows) error {
			var rc RequestCheck
			var id string
			if err := r.Scan(&rc.Instruction, &id, &rc.Status); err != nil {
				return err
			}
			rc.InstructionID = common.HexToHash(id)
			snap.Requests = append(snap.Requests, rc)
			return nil
		}, c.Block); err != nil {
			return err
		}
		return collect(ctx, tx, `SELECT institution, sum(balance)::text, count(*) FROM holding_breakdown
			WHERE institution IS NOT NULL GROUP BY 1 ORDER BY 1`, func(r pgx.Rows) error {
			var it InstitutionTotal
			if err := r.Scan(&it.Institution, &it.Balance, &it.Wallets); err != nil {
				return err
			}
			snap.Institutions = append(snap.Institutions, it)
			return nil
		})
	})
	return snap, err
}

func collect(ctx context.Context, tx pgx.Tx, query string, scan func(pgx.Rows) error, args ...any) error {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// ReconItem is one value where the ledger and the chain disagree.
type ReconItem struct {
	Scope       string `json:"scope"`
	Subject     string `json:"subject"`
	Field       string `json:"field"`
	LedgerValue string `json:"ledgerValue"`
	ChainValue  string `json:"chainValue"`
}

type ReconRun struct {
	ID         int64       `json:"id"`
	Block      uint64      `json:"block"`
	Trigger    string      `json:"trigger"`
	StartedAt  time.Time   `json:"startedAt"`
	FinishedAt time.Time   `json:"finishedAt"`
	Checks     int         `json:"checks"`
	Mismatches int         `json:"mismatches"`
	Error      *string     `json:"error"`
	Items      []ReconItem `json:"items,omitempty"`
}

func (s *Store) SaveRun(ctx context.Context, run ReconRun) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO reconciliation_runs (block_number, trigger, started_at, finished_at, checks, mismatches, error)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			run.Block, run.Trigger, run.StartedAt, run.FinishedAt, run.Checks, run.Mismatches, run.Error).Scan(&id); err != nil {
			return err
		}
		for _, it := range run.Items {
			if _, err := tx.Exec(ctx, `
				INSERT INTO reconciliation_items (run_id, scope, subject, field, ledger_value, chain_value)
				VALUES ($1, $2, $3, $4, $5, $6)`, id, it.Scope, it.Subject, it.Field, it.LedgerValue, it.ChainValue); err != nil {
				return err
			}
		}
		return nil
	})
	return id, err
}

const runColumns = `id, block_number, trigger, started_at, finished_at, checks, mismatches, error`

func scanRun(row pgx.Row) (ReconRun, error) {
	var r ReconRun
	err := row.Scan(&r.ID, &r.Block, &r.Trigger, &r.StartedAt, &r.FinishedAt, &r.Checks, &r.Mismatches, &r.Error)
	return r, err
}

func (s *Store) Runs(ctx context.Context, limit int) ([]ReconRun, error) {
	rows, err := s.db.Query(ctx, `SELECT `+runColumns+` FROM reconciliation_runs ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReconRun{}
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Run returns one run with its mismatches, or nil. id 0 means the latest run.
func (s *Store) Run(ctx context.Context, id int64) (*ReconRun, error) {
	query := `SELECT ` + runColumns + ` FROM reconciliation_runs WHERE id = $1`
	args := []any{id}
	if id == 0 {
		query, args = `SELECT `+runColumns+` FROM reconciliation_runs ORDER BY id DESC LIMIT 1`, nil
	}
	r, err := scanRun(s.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, `SELECT scope, subject, field, ledger_value, chain_value FROM reconciliation_items
		WHERE run_id = $1 ORDER BY scope, subject, field`, r.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	r.Items = []ReconItem{}
	for rows.Next() {
		var it ReconItem
		if err := rows.Scan(&it.Scope, &it.Subject, &it.Field, &it.LedgerValue, &it.ChainValue); err != nil {
			return nil, err
		}
		r.Items = append(r.Items, it)
	}
	return &r, rows.Err()
}

type Action struct {
	ID        int64     `json:"id"`
	Action    string    `json:"action"`
	Reason    string    `json:"reason"`
	RunID     *int64    `json:"runId"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) Actions(ctx context.Context, limit int) ([]Action, error) {
	rows, err := s.db.Query(ctx, `SELECT id, action, reason, run_id, created_at FROM ledger_actions ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Action{}
	for rows.Next() {
		var a Action
		if err := rows.Scan(&a.ID, &a.Action, &a.Reason, &a.RunID, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// InjectFaults edits the book directly the way a bad manual fix or a projection bug would,
// so that reconciliation has something to find in a demo. It never touches the chain.
func (s *Store) InjectFaults(ctx context.Context) ([]string, error) {
	var done []string
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, writeLock); err != nil {
			return err
		}
		var wallet string
		err := tx.QueryRow(ctx, `UPDATE holdings SET balance = balance + 7
			WHERE wallet = (SELECT wallet FROM holdings ORDER BY balance DESC, wallet LIMIT 1) RETURNING wallet`).Scan(&wallet)
		if err == nil {
			done = append(done, fmt.Sprintf("%s 잔고를 7주 늘림 (같은 입고를 두 번 반영한 경우)", wallet))
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var pledgee string
		err = tx.QueryRow(ctx, `DELETE FROM pledges WHERE (wallet, pledgee) =
			(SELECT wallet, pledgee FROM pledges ORDER BY amount DESC LIMIT 1) RETURNING wallet, pledgee`).Scan(&wallet, &pledgee)
		if err == nil {
			done = append(done, fmt.Sprintf("%s의 질권(질권자 %s) 삭제 (설정 이벤트를 놓친 경우)", wallet, pledgee))
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var institution string
		err = tx.QueryRow(ctx, `UPDATE investors SET institution = institution || '-X'
			WHERE wallet = (SELECT wallet FROM investors ORDER BY wallet DESC LIMIT 1) RETURNING wallet, institution`).Scan(&wallet, &institution)
		if err == nil {
			done = append(done, fmt.Sprintf("%s의 소속 기관을 %s로 바꿈 (기관 이관을 잘못 입력한 경우)", wallet, institution))
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		return nil
	})
	return done, err
}

// LastEventID changes whenever events are applied or the book is rebuilt, which is when a new
// reconciliation is worth running. Empty QBFT blocks move the cursor but not this value.
func (s *Store) LastEventID(ctx context.Context) (int64, error) {
	var id int64
	err := s.db.QueryRow(ctx, `SELECT coalesce(max(id), 0) FROM chain_events`).Scan(&id)
	return id, err
}
