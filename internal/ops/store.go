package ops

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Requests stores requests and answers the API's queries about them.
type Requests struct {
	DB *pgxpool.Pool
}

// Create stores a new request. A repeated key with the same body returns the stored request
// (replayed = true); a repeated key with a different body fails with ErrKeyReused.
func (r *Requests) Create(ctx context.Context, key string, in Input) (req *Request, replayed bool, err error) {
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 200 {
		return nil, false, invalid("Idempotency-Key header is required (1 to 200 characters)")
	}
	if err := in.Normalize(); err != nil {
		return nil, false, err
	}
	hash := in.Hash()
	params, err := json.Marshal(in)
	if err != nil {
		return nil, false, err
	}

	// Answer a retry before touching the id sequence, so retries leave no gaps in request numbers.
	// The insert below still guards against two first attempts racing each other.
	if req, replayed, err := r.existing(ctx, key, hash); err != errNoExisting {
		return req, replayed, err
	}

	var id int64
	err = pgx.BeginFunc(ctx, r.DB, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT nextval(pg_get_serial_sequence('requests', 'id'))`).Scan(&id); err != nil {
			return err
		}
		var instructionID, instruction *string
		if in.HasInstruction() {
			label := InstructionLabel(id, time.Now())
			hexID := InstructionID(label).Hex()
			instructionID, instruction = &hexID, &label
		}
		var callback *string
		if in.CallbackURL != "" {
			callback = &in.CallbackURL
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO requests (id, idempotency_key, body_hash, kind, params, instruction_id, instruction, callback_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (idempotency_key) DO NOTHING`,
			id, key, hash, in.Kind, params, instructionID, instruction, callback)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errDuplicateKey
		}
		_, err = tx.Exec(ctx, `INSERT INTO request_events (request_id, status) VALUES ($1, 'requested')`, id)
		return err
	})
	if errors.Is(err, errDuplicateKey) {
		return r.existing(ctx, key, hash)
	}
	if err != nil {
		return nil, false, err
	}
	req, err = r.Get(ctx, id)
	return req, false, err
}

var (
	errDuplicateKey = errors.New("duplicate idempotency key")
	errNoExisting   = errors.New("no request with this key")
)

// existing resolves a key that may already be stored: the same body is a replay, a different body is refused.
func (r *Requests) existing(ctx context.Context, key, hash string) (*Request, bool, error) {
	var id int64
	var storedHash string
	err := r.DB.QueryRow(ctx, `SELECT id, body_hash FROM requests WHERE idempotency_key = $1`, key).Scan(&id, &storedHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, errNoExisting
	}
	if err != nil {
		return nil, false, err
	}
	if storedHash != hash {
		return nil, false, ErrKeyReused
	}
	req, err := r.Get(ctx, id)
	return req, true, err
}

// Requests that sit in serial-id gaps (a rolled-back insert) are simply never seen; ids stay unique.
const requestColumns = `id, kind, params, instruction, status, signer, nonce, tx_hash, block_number, gas_used, error,
	created_at, signed_at, sent_at, finished_at`

func scanRequest(row pgx.Row) (*Request, error) {
	var req Request
	var params []byte
	if err := row.Scan(&req.ID, &req.Kind, &params, &req.Instruction, &req.Status, &req.Signer, &req.Nonce, &req.TxHash,
		&req.BlockNumber, &req.GasUsed, &req.Error, &req.CreatedAt, &req.SignedAt, &req.SentAt, &req.FinishedAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(params, &req.Params); err != nil {
		return nil, err
	}
	return &req, nil
}

// Get returns a request with its timeline and callback deliveries, or nil.
func (r *Requests) Get(ctx context.Context, id int64) (*Request, error) {
	req, err := scanRequest(r.DB.QueryRow(ctx, `SELECT `+requestColumns+` FROM requests WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := r.DB.Query(ctx, `SELECT status, note, at FROM request_events WHERE request_id = $1 ORDER BY at, status`, id)
	if err != nil {
		return nil, err
	}
	req.Timeline = []TimelineEntry{}
	for rows.Next() {
		var e TimelineEntry
		if err := rows.Scan(&e.Status, &e.Note, &e.At); err != nil {
			rows.Close()
			return nil, err
		}
		req.Timeline = append(req.Timeline, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = r.DB.Query(ctx, `SELECT id, url, status, attempts, last_error, delivered_at FROM callback_deliveries
		WHERE request_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	req.Callbacks = []Callback{}
	for rows.Next() {
		var c Callback
		if err := rows.Scan(&c.ID, &c.URL, &c.Status, &c.Attempts, &c.LastError, &c.DeliveredAt); err != nil {
			return nil, err
		}
		req.Callbacks = append(req.Callbacks, c)
	}
	return req, rows.Err()
}

// List returns the latest requests, optionally with one status ("open" means not final yet).
func (r *Requests) List(ctx context.Context, status string, limit int) ([]Request, error) {
	query := `SELECT ` + requestColumns + ` FROM requests`
	args := []any{limit}
	switch status {
	case "":
	case "open":
		query += ` WHERE status IN ('requested', 'signed', 'sent')`
	default:
		query += ` WHERE status = $2`
		args = append(args, status)
	}
	query += ` ORDER BY id DESC LIMIT $1`
	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		req, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *req)
	}
	return out, rows.Err()
}

// Counts returns how many requests are in each status.
func (r *Requests) Counts(ctx context.Context) (map[string]int, error) {
	rows, err := r.DB.Query(ctx, `SELECT status, count(*) FROM requests GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		out[status] = n
	}
	return out, rows.Err()
}
