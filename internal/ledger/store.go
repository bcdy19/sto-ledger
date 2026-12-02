package ledger

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"sort"
	"time"

	"github.com/bcdy19/sto-ledger/internal/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db *pgxpool.Pool
}

func Open(ctx context.Context, url string) (*Store, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() { s.db.Close() }

// Migrate applies the embedded migrations that have not run yet, each in its own transaction.
func (s *Store) Migrate(ctx context.Context) error {
	if _, err := s.db.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, file := range files {
		var done bool
		if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, file).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		body, err := migrations.ReadFile(file)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(body)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, file)
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %s: %w", file, err)
		}
	}
	return nil
}

// Cursor is the last block whose events are fully applied.
type Cursor struct {
	Block     uint64
	Hash      common.Hash
	UpdatedAt time.Time
}

// Cursor returns nil when nothing has been indexed for this token yet.
func (s *Store) Cursor(ctx context.Context, chainID uint64, token common.Address) (*Cursor, error) {
	var c Cursor
	var hash string
	err := s.db.QueryRow(ctx,
		`SELECT block_number, block_hash, updated_at FROM indexer_cursor WHERE chain_id = $1 AND token = $2`,
		chainID, token.Hex()).Scan(&c.Block, &hash, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.Hash = common.HexToHash(hash)
	return &c, nil
}

// ErrCursorMoved means the cursor changed after the indexer read it, for example because the
// ledger was rebuilt in the meantime. The indexer drops the range and starts again from the new cursor.
var ErrCursorMoved = errors.New("ledger cursor moved during indexing")

// writeLock serialises everything that rewrites the book (indexing a range, rebuilding).
const writeLock = 364301

// Apply stores a block range's events and moves the cursor in one transaction,
// so a crash either keeps the whole range or none of it. prev is the cursor the range
// continues from (nil for the first range); if the stored cursor differs, nothing is written.
func (s *Store) Apply(ctx context.Context, chainID uint64, token common.Address, prev *Cursor, events []Event, blockTimes map[uint64]time.Time, to Cursor) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, writeLock); err != nil {
			return err
		}
		var current *uint64
		err := tx.QueryRow(ctx, `SELECT block_number FROM indexer_cursor WHERE chain_id = $1 AND token = $2`,
			chainID, token.Hex()).Scan(&current)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if (prev == nil) != (current == nil) || (prev != nil && *current != prev.Block) {
			return ErrCursorMoved
		}
		for _, ev := range events {
			inserted, err := insertEvent(ctx, tx, ev, blockTimes[ev.BlockNumber])
			if err != nil {
				return err
			}
			if !inserted {
				continue // already applied
			}
			if err := project(ctx, tx, ev); err != nil {
				return fmt.Errorf("apply %s (tx %s, log %d): %w", ev.Name, ev.TxHash.Hex(), ev.LogIndex, err)
			}
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO indexer_cursor (chain_id, token, block_number, block_hash, updated_at)
			VALUES ($1, $2, $3, $4, now())
			ON CONFLICT (chain_id, token) DO UPDATE
			SET block_number = EXCLUDED.block_number, block_hash = EXCLUDED.block_hash, updated_at = now()`,
			chainID, token.Hex(), to.Block, to.Hash.Hex())
		return err
	})
}

// Rebuild empties the book so the indexer replays it from the deployment block, and records why.
// Reconciliation history and earlier actions are kept.
func (s *Store) Rebuild(ctx context.Context, reason string, runID *int64) (int64, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, writeLock); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `TRUNCATE chain_events, investors, agents, holdings, pledges, restrictions,
			instructions, indexer_cursor`); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `INSERT INTO ledger_actions (action, reason, run_id) VALUES ('rebuild', $1, $2) RETURNING id`,
			reason, runID).Scan(&id)
	})
	return id, err
}

func insertEvent(ctx context.Context, tx pgx.Tx, ev Event, blockTime time.Time) (bool, error) {
	detail := map[string]any{}
	if ev.After != nil {
		detail["after"] = ev.After.String()
	}
	switch ev.Name {
	case "Restricted", "RestrictionReleased":
		detail["reason"] = ev.Reason
	case "AgentSet", "InvestorRegistered":
		detail["institution"] = chain.Text32(ev.Institution)
	}
	if ev.Name == "InvestorVerificationChanged" {
		detail["verified"] = ev.Verified
	}
	detailJSON, err := json.Marshal(detail)
	if err != nil {
		return false, err
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO chain_events (block_number, block_hash, block_time, tx_hash, log_index, event,
		                          instruction_id, wallet, counterparty, amount, detail)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::numeric, $11)
		ON CONFLICT (tx_hash, log_index) DO NOTHING`,
		ev.BlockNumber, ev.BlockHash.Hex(), blockTime, ev.TxHash.Hex(), ev.LogIndex, ev.Name,
		nullHash(ev.InstructionID), nullAddress(ev.Wallet), nullAddress(ev.Counterparty), nullAmount(ev.Amount), detailJSON)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// project applies one event to the account book tables.
func project(ctx context.Context, tx pgx.Tx, ev Event) error {
	var err error
	switch ev.Name {
	case "InvestorRegistered":
		if _, err = tx.Exec(ctx, `
			INSERT INTO investors (wallet, investor_id, institution, verified, registered_block, updated_block)
			VALUES ($1, $2, $3, true, $4, $4)`,
			ev.Wallet.Hex(), ev.InvestorID.Hex(), chain.Text32(ev.Institution), ev.BlockNumber); err != nil {
			return err
		}
		// Registered investors appear in the book with zero units until something is issued to them.
		_, err = tx.Exec(ctx, `INSERT INTO holdings (wallet, updated_block) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			ev.Wallet.Hex(), ev.BlockNumber)
	case "InvestorVerificationChanged":
		_, err = tx.Exec(ctx, `UPDATE investors SET verified = $2, updated_block = $3 WHERE wallet = $1`,
			ev.Wallet.Hex(), ev.Verified, ev.BlockNumber)
	case "AgentSet":
		_, err = tx.Exec(ctx, `
			INSERT INTO agents (agent, institution, updated_block) VALUES ($1, $2, $3)
			ON CONFLICT (agent) DO UPDATE SET institution = EXCLUDED.institution, updated_block = EXCLUDED.updated_block`,
			ev.Wallet.Hex(), chain.Text32(ev.Institution), ev.BlockNumber)
	case "Transfer":
		// Every balance change (issue, redeem, book transfer, holder transfer) emits Transfer,
		// so balances follow Transfer alone and the domain events only record the instruction.
		if ev.Wallet != (common.Address{}) {
			if err = addBalance(ctx, tx, ev.Wallet, new(big.Int).Neg(ev.Amount), ev.BlockNumber); err != nil {
				return err
			}
		}
		if ev.Counterparty != (common.Address{}) {
			err = addBalance(ctx, tx, ev.Counterparty, ev.Amount, ev.BlockNumber)
		}
	case "Issued", "Redeemed", "BookTransfer":
		err = recordInstruction(ctx, tx, ev)
	case "Pledged", "PledgeReleased":
		if err = recordInstruction(ctx, tx, ev); err != nil {
			return err
		}
		err = setPartition(ctx, tx, "pledges", "pledgee", ev.Wallet.Hex(), ev.Counterparty.Hex(), ev.After)
	case "Restricted", "RestrictionReleased":
		if err = recordInstruction(ctx, tx, ev); err != nil {
			return err
		}
		err = setPartition(ctx, tx, "restrictions", "reason", ev.Wallet.Hex(), int(ev.Reason), ev.After)
	case "Seized", "SeizureReleased":
		if err = recordInstruction(ctx, tx, ev); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO holdings (wallet, seized, updated_block) VALUES ($1, $2::numeric, $3)
			ON CONFLICT (wallet) DO UPDATE SET seized = EXCLUDED.seized, updated_block = EXCLUDED.updated_block`,
			ev.Wallet.Hex(), ev.After.String(), ev.BlockNumber)
	}
	return err
}

func addBalance(ctx context.Context, tx pgx.Tx, wallet common.Address, delta *big.Int, block uint64) error {
	if delta.Sign() < 0 {
		// A debit must hit a wallet the book already holds; anything else means events were missed.
		tag, err := tx.Exec(ctx, `UPDATE holdings SET balance = balance + $2::numeric, updated_block = $3 WHERE wallet = $1`,
			wallet.Hex(), delta.String(), block)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("debit from %s, which the book has never credited", wallet.Hex())
		}
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO holdings (wallet, balance, updated_block) VALUES ($1, $2::numeric, $3)
		ON CONFLICT (wallet) DO UPDATE SET balance = holdings.balance + EXCLUDED.balance, updated_block = EXCLUDED.updated_block`,
		wallet.Hex(), delta.String(), block)
	return err
}

// setPartition stores the amount the event reports after the operation; a zero amount removes the row.
func setPartition(ctx context.Context, tx pgx.Tx, table, keyColumn, wallet string, key any, after *big.Int) error {
	if after.Sign() == 0 {
		_, err := tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE wallet = $1 AND %s = $2`, table, keyColumn), wallet, key)
		return err
	}
	_, err := tx.Exec(ctx, fmt.Sprintf(`
		INSERT INTO %s (wallet, %s, amount) VALUES ($1, $2, $3::numeric)
		ON CONFLICT (wallet, %s) DO UPDATE SET amount = EXCLUDED.amount`, table, keyColumn, keyColumn),
		wallet, key, after.String())
	return err
}

func recordInstruction(ctx context.Context, tx pgx.Tx, ev Event) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO instructions (instruction_id, first_event, tx_hash, block_number) VALUES ($1, $2, $3, $4)
		ON CONFLICT (instruction_id) DO NOTHING`,
		ev.InstructionID.Hex(), ev.Name, ev.TxHash.Hex(), ev.BlockNumber)
	return err
}

func nullHash(h common.Hash) any {
	if h == (common.Hash{}) {
		return nil
	}
	return h.Hex()
}

func nullAddress(a common.Address) any {
	if a == (common.Address{}) {
		return nil
	}
	return a.Hex()
}

func nullAmount(v *big.Int) any {
	if v == nil {
		return nil
	}
	return v.String()
}

// DB exposes the pool to packages that keep their own tables in the same database (requests).
func (s *Store) DB() *pgxpool.Pool { return s.db }

// ErrOtherDeployment means the database already holds the book of another chain or token.
var ErrOtherDeployment = errors.New("this database belongs to another deployment")

// Bind records which deployment the database belongs to, or checks it against the stored one.
func (s *Store) Bind(ctx context.Context, chainID uint64, token common.Address) error {
	if _, err := s.db.Exec(ctx, `INSERT INTO ledger_deployment (chain_id, token) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		chainID, token.Hex()); err != nil {
		return err
	}
	var storedChain uint64
	var storedToken string
	if err := s.db.QueryRow(ctx, `SELECT chain_id, token FROM ledger_deployment`).Scan(&storedChain, &storedToken); err != nil {
		return err
	}
	if storedChain != chainID || storedToken != token.Hex() {
		return fmt.Errorf("%w: it holds chain %d token %s, not chain %d token %s",
			ErrOtherDeployment, storedChain, storedToken, chainID, token.Hex())
	}
	return nil
}
