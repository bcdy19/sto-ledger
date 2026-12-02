package ops

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CallbackPayload is the JSON body posted to a request's callbackUrl once it reaches a final status.
type CallbackPayload struct {
	RequestID   int64   `json:"requestId"`
	Kind        string  `json:"kind"`
	Instruction *string `json:"instruction"`
	Status      string  `json:"status"`
	TxHash      *string `json:"txHash"`
	BlockNumber *int64  `json:"blockNumber"`
	Error       *string `json:"error"`
	Params      Input   `json:"params"`
}

func callbackPayload(r *Request) CallbackPayload {
	return CallbackPayload{RequestID: r.ID, Kind: r.Kind, Instruction: r.Instruction, Status: r.Status,
		TxHash: r.TxHash, BlockNumber: r.BlockNumber, Error: r.Error, Params: r.Params}
}

// Sign returns the X-STO-Signature value for a body sent at the given unix time:
// "sha256=" + hex(HMAC-SHA256(secret, "<timestamp>.<body>")). Receivers recompute it and
// reject old timestamps to stop replays.
func Sign(secret []byte, timestamp int64, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "%d.", timestamp)
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// Deliverer posts queued callbacks, retrying with exponential backoff.
type Deliverer struct {
	DB          *pgxpool.Pool
	Secret      []byte
	Client      *http.Client
	MaxAttempts int
	// Base delay of the backoff: base, 2×base, 4×base, ... capped at ten minutes.
	Backoff time.Duration
	now     func() time.Time
}

// Step delivers callbacks that are due and returns how many it tried.
// Each one is leased for a minute first, so two processors never post the same callback at once.
func (d *Deliverer) Step(ctx context.Context) (int, error) {
	rows, err := d.DB.Query(ctx, `
		UPDATE callback_deliveries SET next_attempt_at = now() + interval '1 minute'
		WHERE id IN (SELECT id FROM callback_deliveries WHERE status = 'pending' AND next_attempt_at <= now()
		             ORDER BY next_attempt_at LIMIT 10 FOR UPDATE SKIP LOCKED)
		RETURNING id, request_id, url, payload, attempts`)
	if err != nil {
		return 0, err
	}
	type due struct {
		id, requestID int64
		url           string
		payload       []byte
		attempts      int
	}
	var list []due
	for rows.Next() {
		var x due
		if err := rows.Scan(&x.id, &x.requestID, &x.url, &x.payload, &x.attempts); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	for _, x := range list {
		deliveryErr := d.post(ctx, x.requestID, x.url, x.payload)
		attempts := x.attempts + 1
		if deliveryErr == nil {
			_, err = d.DB.Exec(ctx, `UPDATE callback_deliveries SET status = 'delivered', attempts = $2, delivered_at = now(),
				last_error = NULL WHERE id = $1`, x.id, attempts)
		} else if attempts >= d.maxAttempts() {
			_, err = d.DB.Exec(ctx, `UPDATE callback_deliveries SET status = 'failed', attempts = $2, last_error = $3 WHERE id = $1`,
				x.id, attempts, deliveryErr.Error())
		} else {
			_, err = d.DB.Exec(ctx, `UPDATE callback_deliveries SET attempts = $2, last_error = $3,
				next_attempt_at = now() + make_interval(secs => $4) WHERE id = $1`,
				x.id, attempts, deliveryErr.Error(), d.delay(attempts).Seconds())
		}
		if err != nil {
			return len(list), err
		}
	}
	return len(list), nil
}

func (d *Deliverer) post(ctx context.Context, requestID int64, url string, body []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	timestamp := time.Now().Unix()
	if d.now != nil {
		timestamp = d.now().Unix()
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-STO-Request-Id", strconv.FormatInt(requestID, 10))
	req.Header.Set("X-STO-Timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("X-STO-Signature", Sign(d.Secret, timestamp, body))
	client := d.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("receiver answered %s", resp.Status)
	}
	return nil
}

func (d *Deliverer) maxAttempts() int {
	if d.MaxAttempts > 0 {
		return d.MaxAttempts
	}
	return 8
}

func (d *Deliverer) delay(attempts int) time.Duration {
	base := d.Backoff
	if base <= 0 {
		base = 2 * time.Second
	}
	delay := base << (attempts - 1)
	if delay > 10*time.Minute || delay <= 0 {
		delay = 10 * time.Minute
	}
	return delay
}
